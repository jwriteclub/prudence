// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Command sanytrace exercises the generated SANY lexer over independent inputs.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	sany "github.com/jwriteclub/prudence/internal/generated/sany"
	"github.com/jwriteclub/prudence/internal/lexer"
)

type imageUnits []uint16

func (u imageUnits) MarshalJSON() ([]byte, error) {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range u {
		fmt.Fprintf(&b, `\u%04x`, c)
	}
	b.WriteByte('"')
	return []byte(b.String()), nil
}

type pos struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}
type token struct {
	Kind       int        `json:"kind"`
	Name       string     `json:"name,omitempty"`
	Image      imageUnits `json:"image"`
	Begin      pos        `json:"begin"`
	End        pos        `json:"end"`
	Before     string     `json:"state_before"`
	After      string     `json:"state_after"`
	RuleBefore string     `json:"rule_state_before"`
	RuleAfter  string     `json:"rule_state_after"`
	Specials   []token    `json:"specials,omitempty"`
}
type result struct {
	Path   string  `json:"path"`
	Tokens []token `json:"tokens"`
	Error  string  `json:"error,omitempty"`
}

func run(args []string) error {
	stateName := "DEFAULT"
	single := len(args) > 0 && args[0] == "--single"
	if single {
		args = args[1:]
	}
	for len(args) > 0 && strings.HasPrefix(args[0], "--state=") {
		stateName = strings.TrimPrefix(args[0], "--state=")
		args = args[1:]
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: sanytrace [--single] [--state=NAME] MANIFEST_OR_INPUT")
	}
	stateID := -1
	for i, name := range sany.StateNames() {
		if name == stateName {
			stateID = i
		}
	}
	if stateID < 0 {
		return fmt.Errorf("unknown lexical state %q", stateName)
	}
	encoder := json.NewEncoder(os.Stdout)
	if single {
		return emit(encoder, args[0], stateID, true)
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		path := strings.TrimSpace(scanner.Text())
		if path == "" || strings.HasPrefix(path, "#") {
			continue
		}
		if err := emit(encoder, path, stateID, false); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func emit(encoder *json.Encoder, path string, stateID int, single bool) error {
	input, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	l := sany.New(string(input))
	l.State = stateID
	out := result{Path: path, Tokens: []token{}}
	stateNames, tokenNames := sany.StateNames(), sany.TokenNames()
	state := func(id int) string {
		if id < 0 || id >= len(stateNames) {
			return ""
		}
		return stateNames[id]
	}
	convert := func(t *lexer.Token) token {
		name := ""
		if t.Kind >= 0 && t.Kind < len(tokenNames) {
			name = tokenNames[t.Kind]
		}
		return token{Kind: t.Kind, Name: name, Image: imageUnits(t.ImageUnits), Begin: pos{t.Begin.Line, t.Begin.Column}, End: pos{t.End.Line, t.End.Column}, Before: state(t.StateBefore), After: state(t.StateAfter), RuleBefore: state(t.StateBefore), RuleAfter: state(t.StateAfter)}
	}
	for {
		before := l.State
		t, e := l.NextToken()
		if e != nil {
			out.Error = e.Error()
			break
		}
		item := convert(t)
		item.Before = state(before)
		item.After = state(l.State)
		for _, s := range t.Specials() {
			item.Specials = append(item.Specials, convert(s))
		}
		out.Tokens = append(out.Tokens, item)
		if t.Kind == 0 {
			break
		}
	}
	if err := encoder.Encode(out); err != nil {
		return err
	}
	if single && out.Error != "" {
		return fmt.Errorf("%s", out.Error)
	}
	return nil
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
