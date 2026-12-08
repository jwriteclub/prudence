// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTraceReportsSpecialRuleStateSeparately(t *testing.T) {
	dir := t.TempDir()
	input, manifest := filepath.Join(dir, "module.tla"), filepath.Join(dir, "manifest")
	if err := os.WriteFile(input, []byte("---- MODULE M ----\n(* c *) A\n===="), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte(input+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	err = run([]string{manifest})
	os.Stdout = old
	_ = w.Close()
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Tokens []struct {
			Specials []struct {
				RuleBefore string `json:"rule_state_before"`
				RuleAfter  string `json:"rule_state_after"`
			} `json:"specials"`
		} `json:"tokens"`
	}
	if err := json.NewDecoder(r).Decode(&result); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	for _, tok := range result.Tokens {
		for _, special := range tok.Specials {
			if special.RuleBefore == "IN_COMMENT" && special.RuleAfter == "SPEC" {
				return
			}
		}
	}
	t.Fatalf("missing comment-closing rule state transition: %+v", result)
}
