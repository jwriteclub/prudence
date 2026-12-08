// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Package sanyparsegen assembles the reviewed SANY parser bindings and has
// jigo generate the bound SANY parser from them. Each binding is tied to its
// Java region in tla+.jj by content (role, production, SHA-256 of the Java
// text, occurrence), not by position, so a region that only moves still binds.
// The schema derives from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license; see NOTICE.
package sanyparsegen

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"reflect"
	"strconv"
	"strings"
)

//go:embed schema.json
var schemaData []byte

//go:embed lexical.json
var lexicalData []byte

type frameSchema struct {
	GrammarSHA256      string `json:"grammar_sha256"`
	ParserSourceSHA256 string `json:"parser_source_sha256"`
	Productions        []struct {
		Production   boundProduction `json:"production"`
		Signature    regionRef       `json:"signature"`
		Declarations regionRef       `json:"declarations"`
	} `json:"productions"`
}

// Contributions use only these two fields. Class/lexical ownership is centralized.
type contribution struct {
	Productions []boundProduction `json:"productions"`
	Regions     []refBinding      `json:"regions"`
}

// regionRef names a Java region by content, not by position: its role, its
// production, the SHA-256 of its exact source bytes, and its occurrence among
// the regions with the same role, production and digest, counted from zero in
// source order. A region that only moves keeps its ref and its callback name,
// so a grammar edit changes only the bindings whose Java changed. Spans come
// from the reader on every run.
type regionRef struct {
	Role       string `json:"role"`
	Production string `json:"production"`
	SHA256     string `json:"sha256"`
	Occurrence int    `json:"occurrence,omitempty"`
}

// refBinding is a contribution's binding of one region; composition resolves
// it to a regionBinding with the region's current span.
type refBinding struct {
	Region    regionRef `json:"region"`
	Callback  string    `json:"callback,omitempty"`
	Arguments []string  `json:"arguments,omitempty"`
	Target    string    `json:"target,omitempty"`
}

var roleTags = map[string]string{"declarations": "Decl", "action": "Action", "predicate": "Pred", "assignment": "Assign"}

// callbackName is the only accepted callback for a bound region:
// sany<Production><Role>_<first 8 hex digits of its digest>, with _<n> added
// for the nth identical region (n >= 2).
func callbackName(r regionRef) string {
	name := "sany" + r.Production + roleTags[r.Role] + "_" + r.SHA256[:8]
	if r.Occurrence > 0 {
		name += "_" + strconv.Itoa(r.Occurrence+1)
	}
	return name
}
func strict(data []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("trailing JSON value")
		}
		return err
	}
	return nil
}

type envelope struct {
	Audit    audit    `json:"audit"`
	Bindings bindings `json:"bindings"`
}
type compositionReport struct {
	MissingProductions []string
	MissingRegions     []javaRegion
	MissingClassAudit  bool
	// Complete is nil until every expected production and region is supplied.
	Complete *envelope
}

func checkedSchema(source []byte) (frameSchema, error) {
	var schema frameSchema
	if err := strict(schemaData, &schema); err != nil {
		return schema, fmt.Errorf("schema: %w", err)
	}
	sum := sha256.Sum256(source)
	if hex.EncodeToString(sum[:]) != schema.GrammarSHA256 {
		return schema, fmt.Errorf("SANY grammar source drift")
	}
	return schema, nil
}

func composeChecked(source []byte, schema frameSchema, reader discovery, classAudit *audit, inputs ...[]byte) (compositionReport, error) {
	var report compositionReport
	regions, digest := reader.Regions, reader.ParserSourceSHA256
	if digest != schema.ParserSourceSHA256 {
		return report, fmt.Errorf("parser-source audit drift")
	}
	if len(schema.Productions) != 89 {
		return report, fmt.Errorf("unexpected frame schema size %d", len(schema.Productions))
	}
	expected := make(map[regionRef]javaRegion, len(regions))
	refs := make([]regionRef, len(regions))
	occurrences := map[regionRef]int{}
	var class *javaRegion
	for i, r := range regions {
		if r.Span.Start < 0 || r.Span.End < r.Span.Start || r.Span.End > len(source) ||
			fmt.Sprintf("%x", sha256.Sum256(source[r.Span.Start:r.Span.End])) != r.SHA256 {
			return report, fmt.Errorf("reader source drift for %s %s at %d", r.Production, r.Role, r.Span.Start)
		}
		if r.Role == "parser-source" {
			if class != nil {
				return report, fmt.Errorf("duplicate parser-source")
			}
			rr := r
			class = &rr
			continue
		}
		k := regionRef{Role: r.Role, Production: r.Production, SHA256: r.SHA256}
		k.Occurrence = occurrences[k]
		occurrences[regionRef{Role: r.Role, Production: r.Production, SHA256: r.SHA256}]++
		refs[i] = k
		expected[k] = r
	}
	if class == nil {
		return report, fmt.Errorf("missing parser-source")
	}
	frames := map[string]boundProduction{}
	for _, entry := range schema.Productions {
		p := entry.Production
		if p.Name == "" {
			return report, fmt.Errorf("empty schema production")
		}
		if _, ok := frames[p.Name]; ok {
			return report, fmt.Errorf("duplicate schema production %s", p.Name)
		}
		for _, r := range []regionRef{entry.Signature, entry.Declarations} {
			if _, ok := expected[r]; !ok || r.Production != p.Name {
				return report, fmt.Errorf("schema source drift for %s %s", p.Name, r.Role)
			}
		}
		if entry.Signature.Role != "signature" || entry.Declarations.Role != "declarations" {
			return report, fmt.Errorf("invalid schema roles for %s", p.Name)
		}
		frames[p.Name] = p
	}
	seenP := map[string]bool{}
	seenR := map[regionRef]regionBinding{}
	callbacks := map[string]regionRef{}
	for i, data := range inputs {
		var c contribution
		if err := strict(data, &c); err != nil {
			return report, fmt.Errorf("contribution %d: %w", i, err)
		}
		for _, p := range c.Productions {
			want, ok := frames[p.Name]
			if !ok || !reflect.DeepEqual(p, want) {
				return report, fmt.Errorf("unknown or changed frame %s", p.Name)
			}
			if seenP[p.Name] {
				return report, fmt.Errorf("duplicate frame %s", p.Name)
			}
			seenP[p.Name] = true
		}
		for _, x := range c.Regions {
			k := x.Region
			r, ok := expected[k]
			if !ok {
				return report, fmt.Errorf("unknown or drifted region %s %s %s#%d", k.Production, k.Role, k.SHA256, k.Occurrence)
			}
			if _, ok = seenR[k]; ok {
				return report, fmt.Errorf("duplicate region %s %s at %d", r.Production, r.Role, r.Span.Start)
			}
			if err := validateBinding(source, frames[r.Production], x, r); err != nil {
				return report, err
			}
			if x.Callback != "" {
				if other, ok := callbacks[x.Callback]; ok && other != k {
					return report, fmt.Errorf("callback %s bound twice", x.Callback)
				}
				callbacks[x.Callback] = k
			}
			seenR[k] = regionBinding{Region: r, Callback: x.Callback, Arguments: x.Arguments, Target: x.Target}
		}
	}
	for _, entry := range schema.Productions {
		if !seenP[entry.Production.Name] {
			report.MissingProductions = append(report.MissingProductions, entry.Production.Name)
		}
	}
	for i, r := range regions {
		if r.Role != "parser-source" {
			if _, ok := seenR[refs[i]]; !ok {
				report.MissingRegions = append(report.MissingRegions, r)
			}
		}
	}
	if classAudit == nil {
		report.MissingClassAudit = true
	} else if classAudit.Entry != "CompilationUnit" || classAudit.ParserSourceSHA256 != digest || classAudit.Role != "bound-parser-source" || strings.TrimSpace(classAudit.Reason) == "" || strings.TrimSpace(classAudit.StaticLifecycle) == "" || classAudit.Static == nil || *classAudit.Static {
		return report, fmt.Errorf("invalid or drifted reviewed class audit")
	}
	if len(report.MissingProductions) > 0 || len(report.MissingRegions) > 0 || report.MissingClassAudit {
		return report, nil
	}
	var lexical lexicalBindings
	if err := strict(lexicalData, &lexical); err != nil {
		return report, fmt.Errorf("lexical bindings: %w", err)
	}
	b := bindings{Class: &boundClass{Region: *class, StateType: "*SANYState", Initialize: "initSANYClass"}, Lexical: &lexical}
	for _, p := range schema.Productions {
		b.Productions = append(b.Productions, p.Production)
	}
	for i, r := range regions {
		if r.Role != "parser-source" {
			b.Regions = append(b.Regions, seenR[refs[i]])
		}
	}
	report.Complete = &envelope{Audit: *classAudit, Bindings: b}
	return report, nil
}

func validateBinding(source []byte, p boundProduction, x refBinding, r javaRegion) error {
	fail := func() error { return fmt.Errorf("invalid %s binding in %s at %d", r.Role, r.Production, r.Span.Start) }
	noArgs := len(x.Arguments) == 0
	cb := callbackName(x.Region)
	switch r.Role {
	case "signature":
		if x.Callback != "" || x.Target != "" || !noArgs {
			return fail()
		}
	case "declarations", "action", "predicate":
		if x.Callback != cb || x.Target != "" || !noArgs {
			return fail()
		}
	case "arguments":
		if x.Callback != "" || x.Target != "" {
			return fail()
		}
		for _, a := range x.Arguments {
			if _, err := parser.ParseExpr(a); err != nil {
				return fail()
			}
		}
	case "assignment":
		if !noArgs || (x.Callback == "") == (x.Target == "") {
			return fail()
		}
		if x.Callback != "" {
			if x.Callback != cb {
				return fail()
			}
			return nil
		}
		if !token.IsIdentifier(x.Target) || x.Target == "_" {
			return fail()
		}
		// Generator's simple-target path also requires the exact JavaName.
		javaName := strings.TrimSpace(string(source[r.Span.Start:r.Span.End]))
		for _, f := range p.Fields {
			if f.Role == "local" && f.Name == x.Target && f.JavaName == javaName {
				return nil
			}
		}
		return fail()
	default:
		return fail()
	}
	return nil
}
