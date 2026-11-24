// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package modulegraph

import (
	"context"
	"regexp"
)

// maxMonolithHeaders bounds the distinct module names one root file can index.
const maxMonolithHeaders = 100_000

// anyHeader captures the name of a line that ExtractMonolith's header pattern
// could match. For a name of identifier characters (every module name the
// SANY grammar produces) the lazy capture is the name exactly when the
// name's own pattern matches the line.
var anyHeader = regexp.MustCompile(`^-{4,}[\t\x0B\f ]*MODULE[\t\x0B\f ]+([^\t\x0B\f ]+?)[\t\x0B\f ]*-{3,}$`)

var identifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// MonolithIndex records where each module header of a root file first occurs,
// from one pass over its lines, so that looking up a later module of the file
// does not rescan it from byte 0.
type MonolithIndex struct {
	root   Input
	first  map[string]int // name -> offset of its first header line
	budget int            // bytes left for extractions and fallback scans
}

// IndexMonolith reads root's lines once, splitting them as ExtractMonolith
// does. The pass costs the file's length out of budget; the rest is left for
// the extractions. A file longer than budget is explicitly incomplete.
func IndexMonolith(ctx context.Context, root Input, budget int) (*MonolithIndex, error) {
	if len(root.Text) > budget {
		return nil, ErrIncomplete
	}
	x := &MonolithIndex{root: root, first: map[string]int{}, budget: budget - len(root.Text)}
	for pos := 0; pos < len(root.Text); {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		start, end, next := monolithLine(root.Text, pos)
		pos = next
		line := root.Text[start:end]
		if len(line) < 4 || string(line[:4]) != "----" || containsJavaLineTerminator(line) {
			continue
		}
		m := anyHeader.FindSubmatch(line)
		if m == nil {
			continue
		}
		name := string(m[1])
		if _, seen := x.first[name]; seen {
			continue
		}
		if len(x.first) >= maxMonolithHeaders {
			return nil, ErrIncomplete
		}
		x.first[name] = start
	}
	return x, nil
}

// Extract returns what ExtractMonolith returns for name. A name that is not
// an identifier falls back to ExtractMonolith's scan within the budget left.
func (x *MonolithIndex) Extract(ctx context.Context, name string) (Input, bool, error) {
	if err := ctx.Err(); err != nil {
		return Input{}, false, err
	}
	if !identifier.MatchString(name) {
		return ExtractMonolith(ctx, x.root, name, &x.budget)
	}
	start, ok := x.first[name]
	if !ok {
		return Input{}, false, nil
	}
	return extractModuleAt(ctx, x.root, start, &x.budget)
}
