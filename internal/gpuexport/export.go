// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Package gpuexport exports a checked semantic graph and ordered model
// configuration for compiler backends. File paths are labels and all source
// bytes and state belong to a single request.
package gpuexport

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jwriteclub/prudence/internal/community"
	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/recursion"
	"github.com/jwriteclub/prudence/internal/semantic"
	"github.com/jwriteclub/prudence/internal/standard"
	"github.com/jwriteclub/prudence/internal/tlapm"
)

const MaxSourceBytes = 32 << 20
const MaxConfigBytes = 1 << 20

// MaxTotalMonolithBytes bounds the root-file bytes read for later modules of the root's own file: one indexing
// pass plus the extracted modules.
const MaxTotalMonolithBytes = 128 << 20

type InputIdentity struct {
	Module string `json:"module"`
	Path   string `json:"path"`
	Origin string `json:"origin"`
	// SHA256 is the digest of the module's text as found (before any override).
	SHA256 string `json:"sha256"`
	// FiniteOverrides names the operators ("Module!Name") whose release definition was replaced by its finite
	// equivalent (community.Overrides) in the text parsed. Additive within version 1; the JSON name is kept
	// for existing consumers.
	FiniteOverrides []string `json:"claros_overrides,omitempty"`
}
type Document struct {
	Schema  string `json:"schema"`
	Version int    `json:"version"`
	*semantic.ResolvedGraph
	ConfigSHA256 string          `json:"cfg_sha256"`
	RootSHA256   string          `json:"root_source_sha256"`
	Sources      []InputIdentity `json:"sources"`
	Config       []Directive     `json:"cfg"`
	// ConfigOverrides and ConfigIgnored are additive within version 1. The
	// overrides are already resolved in the graph unless
	// ConfigOverridesUnapplied is set, in which case the `<-` directives
	// travel only here; the ignored directives (ALIAS) cannot change a
	// verdict or a state count.
	ConfigOverrides []Override  `json:"cfg_overrides,omitempty"`
	ConfigIgnored   []Directive `json:"cfg_ignored,omitempty"`
	// ConfigOverridesUnapplied is true when the graph was left as parsed:
	// every use of an override's target still references the target, and
	// the root symbol still names it (Options.KeepOverridesUnapplied).
	ConfigOverridesUnapplied bool `json:"cfg_overrides_unapplied,omitempty"`
	// ValueOrder is additive within version 1; readers that predate it ignore it.
	ValueOrder *ValueOrder `json:"value_order,omitempty"`
}

// Options select export variants. The zero value is the GPU compiler's
// input: cfg overrides already resolved in the graph.
type Options struct {
	// KeepOverridesUnapplied leaves the graph as parsed and sends each
	// `<-` override only as a cfg_overrides record, for a consumer that
	// applies overrides itself.
	KeepOverridesUnapplied bool
	// CommunityModules resolves a module that is neither a caller-provided
	// (workspace) module nor a standard module from the bundled
	// CommunityModules release, with source origin "community", or else from
	// the bundled tlapm library modules (TLAPS, ...), with origin "tlapm". A
	// module found nowhere is refused by name.
	CommunityModules bool
}

func digest(blob []byte) string { return fmt.Sprintf("%x", sha256.Sum256(blob)) }

// Export parses a separate cfg and acquires the complete semantic graph.
// A missing dependency (fs.ErrNotExist) falls through to the embedded standard
// library. Caller-provided sources always have workspace provenance.
func Export(ctx context.Context, root modulegraph.Input, resolve modulegraph.Resolver, cfgPath string, cfg []byte) (*Document, error) {
	return ExportWith(ctx, root, resolve, cfgPath, cfg, Options{})
}

// ExportWith is Export with the variants of opts.
func ExportWith(ctx context.Context, root modulegraph.Input, resolve modulegraph.Resolver, cfgPath string, cfg []byte, opts Options) (*Document, error) {
	if ctx == nil {
		return nil, fmt.Errorf("missing context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(cfg) > MaxConfigBytes {
		return nil, fmt.Errorf("%s: cfg exceeds %d bytes", cfgPath, MaxConfigBytes)
	}
	directives, err := parseConfig(ctx, cfgPath, cfg)
	if err != nil {
		return nil, err
	}
	root.Origin = modulegraph.OriginWorkspace
	// The origin ("community" or "tlapm") of each bundled module taken. They
	// are workspace sources to the module graph; only the export's source list
	// names their origin.
	bundledOrigin := map[string]string{}
	// Overrides applied per module, and the digest of each overridden module's text as found.
	overridden := map[string][]string{}
	foundDigest := map[string]string{}
	withOverrides := func(name string, in modulegraph.Input) modulegraph.Input {
		if !opts.CommunityModules {
			return in
		}
		text, applied := community.Apply(name, in.Text)
		if len(applied) > 0 {
			overridden[name] = applied
			foundDigest[name] = digest(in.Text)
			in.Text = text
		}
		return in
	}
	// The root file's later modules are indexed in one pass on the first lookup that reaches it; the pass and
	// every extraction share one budget.
	var monolith *modulegraph.MonolithIndex
	source := func(ctx context.Context, name string) (modulegraph.Input, error) {
		if resolve != nil {
			in, err := resolve(ctx, name)
			if err == nil {
				in.Origin = modulegraph.OriginWorkspace
				return withOverrides(name, in), nil
			}
			if !errors.Is(err, fs.ErrNotExist) {
				return modulegraph.Input{}, err
			}
		}
		if err := ctx.Err(); err != nil {
			return modulegraph.Input{}, err
		}
		if buf := standard.Lookup(name); buf != nil {
			return modulegraph.Input{Path: name + ".tla", Text: buf, Origin: modulegraph.OriginStandard}, nil
		}
		if opts.CommunityModules {
			if buf := community.Lookup(name); buf != nil {
				bundledOrigin[name] = "community"
				return withOverrides(name, modulegraph.Input{Path: name + ".tla", Text: buf, Origin: modulegraph.OriginWorkspace}), nil
			}
			if buf := tlapm.Lookup(name); buf != nil {
				bundledOrigin[name] = "tlapm"
				return modulegraph.Input{Path: name + ".tla", Text: buf, Origin: modulegraph.OriginWorkspace}, nil
			}
		}
		// SANY's last resort: a later module of the root's file (FileUtil.createNamedInputStream falls back to
		// MonolithSpecExtractor.module once the resolver finds no file).
		if monolith == nil {
			x, err := modulegraph.IndexMonolith(ctx, root, MaxTotalMonolithBytes)
			if err != nil {
				return modulegraph.Input{}, fmt.Errorf("module %q in the root's file: indexing the root's file: %w", name, err)
			}
			monolith = x
		}
		if in, found, err := monolith.Extract(ctx, name); err != nil {
			if errors.Is(err, modulegraph.ErrIncomplete) {
				return modulegraph.Input{}, fmt.Errorf("module %q in the root's file: root-file scan budget of %d bytes exhausted: %w", name, MaxTotalMonolithBytes, err)
			}
			return modulegraph.Input{}, fmt.Errorf("module %q in the root's file: %w", name, err)
		} else if found {
			return in, nil
		}
		if !opts.CommunityModules {
			return modulegraph.Input{}, fmt.Errorf("module %q: %w", name, fs.ErrNotExist)
		}
		return modulegraph.Input{}, fmt.Errorf("module %q is not in the workspace, the standard modules, the bundled CommunityModules release, the bundled tlapm modules or the root module's file: %w", name, fs.ErrNotExist)
	}
	limits := modulegraph.AcquisitionLimits{MaxDepth: recursion.DefaultMaxDepth, MaxVisits: 1_000_000, MaxUnits: 10_000, MaxEdges: 100_000, MaxNodes: 1_000_000, MaxSourceBytes: MaxSourceBytes, MaxTotalBytes: 128 << 20}
	a, err := modulegraph.AcquireFlatExternal(ctx, root, source, limits)
	if err != nil {
		if a != nil && a.Failed != nil {
			return nil, fmt.Errorf("%s: %w", a.Failed.Input.Path, err)
		}
		return nil, fmt.Errorf("%s: %w", root.Path, err)
	}
	if len(a.Validation) > 0 {
		return nil, fmt.Errorf("%s: PlusCal translation validation failed", a.Validation[0].Input.Path)
	}
	graph, releveler, err := semantic.ExportResolvedRelevel(ctx, a, limits.MaxDepth)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", root.Path, err)
	}
	// TLC interns the cfg's values as it parses them, so the value order reads every parsed line, those a later
	// setting replaces or a module-scoped assignment to nothing included.
	parsed := directives
	directives, overrides, ignored, err := resolveOverrides(graph, directives, !opts.KeepOverridesUnapplied, releveler.Relevel)
	if err != nil {
		return nil, err
	}
	doc := &Document{Schema: "prudence.resolved", Version: 1, ResolvedGraph: graph, ConfigSHA256: digest(cfg), RootSHA256: digest(a.Root.Input.Text), Config: directives, ConfigOverrides: overrides, ConfigIgnored: ignored, ConfigOverridesUnapplied: opts.KeepOverridesUnapplied}
	for _, d := range a.Units {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		origin := "workspace"
		if d.Input.Origin == modulegraph.OriginStandard {
			origin = "standard"
		} else if bundled, ok := bundledOrigin[d.Name]; ok {
			origin = bundled
		}
		id := InputIdentity{Module: d.Name, Path: d.Input.Path, Origin: origin, SHA256: digest(d.Input.Text)}
		if applied, ok := overridden[d.Name]; ok {
			id.SHA256 = foundDigest[d.Name]
			id.FiniteOverrides = applied
		}
		doc.Sources = append(doc.Sources, id)
	}
	sort.Slice(doc.Sources, func(i, j int) bool { return doc.Sources[i].Module < doc.Sources[j].Module })
	doc.ValueOrder = nativeValueOrder(a, graph, parsed)
	return doc, nil
}
