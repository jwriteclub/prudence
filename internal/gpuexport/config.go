// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Based on TLC ModelConfig.java, Copyright 2003 Compaq Corporation and
// Microsoft Corporation, under the MIT license.
package gpuexport

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	sany "github.com/jwriteclub/prudence/internal/generated/sany"
	"github.com/jwriteclub/prudence/internal/lexer"
	"github.com/jwriteclub/prudence/internal/semantic"
)

type Directive struct {
	Kind  string       `json:"kind"`
	Name  string       `json:"name,omitempty"`
	Value *ConfigValue `json:"value,omitempty"`
	// Override names the root definition of a `CONSTANT Name <- Override`
	// substitution. Export resolves it in the graph and reports it under
	// cfg_overrides; it never reaches the cfg list.
	Override string `json:"override,omitempty"`
	// Module names M of a module-scoped `CONSTANT Name <-[M] Override` or
	// `CONSTANT Name = [M] value`.
	Module string `json:"module,omitempty"`
	// Target and Scope are set on the CONSTANT directives a module-scoped
	// assignment `Name = [M] value` resolves to: the definition the value
	// replaces (one directive per INSTANCE copy, see scopedAssignment) and
	// M's module node. A root directive resolves Name in the root module.
	Target uint64 `json:"target,omitempty"`
	Scope  uint64 `json:"scope,omitempty"`
	// Args holds the argument values of one line `F(a1, ..., an) = value`
	// of a TLC operator table.
	Args []ConfigValue       `json:"args,omitempty"`
	Span semantic.SourceSpan `json:"span"`
}
type ConfigValue struct {
	Kind  string        `json:"kind"`
	Text  string        `json:"text"`
	Items []ConfigValue `json:"items,omitempty"`
}
type configParser struct {
	ctx   context.Context
	lex   *lexer.Lexer
	token *lexer.Token
	names []string
	path  string
	end   [2]int
}

func configSection(s string) (kind string, list bool) {
	switch s {
	case "CONSTANT", "CONSTANTS":
		return "CONSTANT", true
	case "CONSTRAINT", "CONSTRAINTS":
		return "CONSTRAINT", true
	case "ACTION_CONSTRAINT", "ACTION_CONSTRAINTS":
		return "ACTION_CONSTRAINT", true
	case "INVARIANT", "INVARIANTS":
		return "INVARIANT", true
	case "PROPERTY", "PROPERTIES":
		return "PROPERTY", true
	case "POSTCONDITION", "POSTCONDITIONS":
		// TLC evaluates each named postcondition once after the run; the
		// consumer checks it, so it is exported like an invariant name.
		return "POSTCONDITION", true
	case "_POSSIBLE":
		// TLC checks that each named state predicate holds in some reachable
		// state (SpecProcessor.processConfigPossible); exported by name.
		return "_POSSIBLE", true
	case "INIT", "NEXT", "VIEW", "SYMMETRY", "SPECIFICATION", "CHECK_DEADLOCK", "ALIAS":
		return s, false
	// TLC keywords must terminate a list even when unsupported. Otherwise a
	// following ALIAS, for example, would be misread as an invariant name.
	case "_PERIODIC", "_RL_REWARD":
		return "unsupported", false
	default:
		return "", false
	}
}

func parseConfig(ctx context.Context, path string, data []byte) ([]Directive, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%s: unsupported cfg encoding", path)
	}
	// ModelConfig uses the SANY manager in SPEC state and appends a newline
	// to terminate a possible final line comment.
	lex := sany.New(string(data) + "\n")
	if err := lex.SwitchTo(2); err != nil {
		return nil, err
	}
	p := configParser{ctx: ctx, lex: lex, names: sany.TokenNames(), path: path}
	if err := p.next(); err != nil {
		return nil, err
	}
	directives := []Directive{}
	single := make(map[string]bool)
	for p.token.Kind != 0 {
		kind, list := configSection(p.token.Image)
		if kind == "" || kind == "unsupported" {
			return nil, p.invalid("unsupported configuration directive")
		}
		// ModelConfig stores CHECK_DEADLOCK and ALIAS with a table put, so a
		// repeat replaces the earlier setting.
		repeatable := kind == "CHECK_DEADLOCK" || kind == "ALIAS"
		if !list && single[kind] {
			if !repeatable {
				return nil, p.invalid("duplicate " + kind)
			}
			kept := directives[:0]
			for _, d := range directives {
				if d.Kind != kind {
					kept = append(kept, d)
				}
			}
			directives = kept
		}
		single[kind] = true
		if err := p.next(); err != nil {
			return nil, err
		}
		// ModelConfig ends a list at the next keyword or the end of the
		// file, so a list may be empty (`PROPERTIES` followed by another
		// section, or by nothing but comments).
		if following, _ := configSection(p.token.Image); list && (p.token.Kind == 0 || following != "") {
			continue
		}
		for {
			start := [2]int{p.token.Begin.Line, p.token.Begin.Column}
			d := Directive{Kind: kind}
			var err error
			if kind == "CHECK_DEADLOCK" {
				if p.token.Image != "TRUE" && p.token.Image != "FALSE" {
					return nil, p.invalid("expected TRUE or FALSE")
				}
				d.Value = &ConfigValue{Kind: "boolean", Text: p.token.Image}
				err = p.next()
			} else if kind == "CONSTANT" {
				err = p.constant(&d)
			} else {
				d.Name, err = p.identifier()
			}
			if err != nil {
				return nil, err
			}
			d.Span = semantic.SourceSpan{Source: path, Start: start, End: p.end}
			directives = append(directives, d)
			following, _ := configSection(p.token.Image)
			if !list || p.token.Kind == 0 || following != "" {
				break
			}
		}
	}
	return directives, nil
}

// constant parses one CONSTANT item as ModelConfig does: `Name <- Def`,
// `Name <-[M] Def`, `Name = value`, `Name = [M] value` or an operator table
// line `Name(a1, ..., an) = value`. Name and Def may be operator symbols
// (`++ <- PlusPlus`, `Plus <- +`): ModelConfig takes the token's image and
// SpecProcessor looks it up among the definitions by name.
func (p *configParser) constant(d *Directive) error {
	var err error
	if d.Name, err = p.symbol(); err != nil {
		return err
	}
	switch p.token.Image {
	case "<-":
		if err = p.next(); err != nil {
			return err
		}
		if d.Module, err = p.scope("<-[M]"); err != nil {
			return err
		}
		d.Override, err = p.symbol()
		return err
	case "(":
		for {
			if err = p.next(); err != nil {
				return err
			}
			arg, err := p.value(1)
			if err != nil {
				return err
			}
			d.Args = append(d.Args, *arg)
			if p.token.Image != "," {
				break
			}
		}
		if p.token.Image != ")" {
			return p.invalid("expected ) after the arguments of an operator table line")
		}
		if err = p.next(); err != nil {
			return err
		}
		if p.token.Image != "=" {
			return p.invalid("expected =")
		}
	case "=":
	default:
		return p.invalid("expected = or <-")
	}
	if err = p.next(); err != nil {
		return err
	}
	if d.Module, err = p.scope("=[M]"); err != nil {
		return err
	}
	if d.Module != "" && len(d.Args) > 0 {
		return p.invalid("module-scoped operator table line unsupported")
	}
	d.Value, err = p.value(1)
	return err
}

// scope reads the optional `[M]` of a module-scoped form and returns M.
func (p *configParser) scope(form string) (string, error) {
	if p.token.Image != "[" {
		return "", nil
	}
	if err := p.next(); err != nil {
		return "", err
	}
	module, err := p.identifier()
	if err != nil {
		return "", err
	}
	if p.token.Image != "]" {
		return "", p.invalid("expected ] after the module of " + form)
	}
	return module, p.next()
}

func (p *configParser) next() error {
	if p.token != nil {
		p.end = [2]int{p.token.End.Line, p.token.End.Column}
	}
	t, err := p.lex.NextTokenContext(p.ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", p.path, err)
	}
	p.token = t
	return nil
}
func (p *configParser) invalid(why string) error {
	return fmt.Errorf("%s:%d:%d: %s near %q", p.path, p.token.Begin.Line, p.token.Begin.Column, why, p.token.Image)
}
func (p *configParser) identifier() (string, error) {
	if s, _ := configSection(p.token.Image); s != "" || p.names[p.token.Kind] != "IDENTIFIER" {
		return "", p.invalid("expected identifier")
	}
	name := p.token.Image
	return name, p.next()
}

// symbol reads a name that may also be an operator symbol such as ++, +
// or \o (the lexer's op_ tokens), as the two sides of a substitution.
func (p *configParser) symbol() (string, error) {
	if strings.HasPrefix(p.names[p.token.Kind], "op_") {
		name := p.token.Image
		return name, p.next()
	}
	return p.identifier()
}
func (p *configParser) value(depth int) (*ConfigValue, error) {
	if depth > 128 {
		return nil, p.invalid("cfg set nesting exceeds 128")
	}
	t := p.token
	v := &ConfigValue{Text: t.Image}
	switch {
	case t.Image == "{":
		v.Kind = "set"
		v.Text = ""
		if err := p.next(); err != nil {
			return nil, err
		}
		if p.token.Image != "}" {
			for {
				item, err := p.value(depth + 1)
				if err != nil {
					return nil, err
				}
				v.Items = append(v.Items, *item)
				if p.token.Image != "," {
					break
				}
				if err := p.next(); err != nil {
					return nil, err
				}
			}
		}
		if p.token.Image != "}" {
			return nil, p.invalid("expected }")
		}
	case t.Image == "TRUE" || t.Image == "FALSE":
		v.Kind = "boolean"
	case p.names[t.Kind] == "NUMBER_LITERAL":
		if _, err := strconv.ParseInt(t.Image, 10, 32); err != nil {
			return nil, p.invalid("expected TLC 32-bit decimal integer")
		}
		v.Kind = "integer"
	case p.names[t.Kind] == "STRING_LITERAL":
		v.Kind = "string"
		v.Text = t.Image[1 : len(t.Image)-1]
		if strings.Contains(v.Text, "\\") {
			return nil, p.invalid("escapes unsupported in cfg strings")
		}
	case p.names[t.Kind] == "IDENTIFIER":
		if section, _ := configSection(t.Image); section != "" {
			return nil, p.invalid("expected constant value")
		}
		v.Kind = "model"
	default:
		return nil, p.invalid("expected constant value")
	}
	return v, p.next()
}
