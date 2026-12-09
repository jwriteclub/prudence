// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package sanyparsegen

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed token.json
var tokenContribution []byte

//go:embed module.json
var moduleContribution []byte

//go:embed proof.json
var proofContribution []byte

//go:embed expression.json
var expressionContribution []byte

//go:embed engine.json
var engineContribution []byte

// parserHeader is passed to jigo's --header-file and written above the
// generated parser's "Code generated" line.
//
//go:embed parser_header.go.txt
var parserHeader []byte

// OwnerRuntime is the import prefix of Prudence's generated SANY parsers.
const OwnerRuntime = "github.com/jwriteclub/prudence/internal"

func classReview() audit {
	isStatic := false
	return audit{Entry: "CompilationUnit", ParserSourceSHA256: "4efaf6aebafe635854c3be6d1a2237d656daeeb250c2dcd507259e4c0c7e185e", Role: "bound-parser-source", Reason: "One-shot parser class state and grammar-root helpers are bound to the SANY support implementation; action and helper conformance remains subject to validation.", StaticLifecycle: "STATIC=false one-shot invocation; constructor, ReInit and parse wrapper equivalence are not established.", Static: &isStatic}
}

func invoke(binary string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(binary, args...)
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return nil, fmt.Errorf("%s: %s", args[0], message)
		}
		return nil, err
	}
	return data, nil
}

func discover(binary, grammar string) (discovery, error) {
	var regions discovery
	raw, err := invoke(binary, "java-regions", grammar)
	if err != nil {
		return regions, err
	}
	err = strict(raw, &regions)
	return regions, err
}

// Generate uses a private snapshot so discovery and rendering read the same bytes.
func Generate(binary string, source []byte, runtimePrefix string) ([]byte, error) {
	schema, err := checkedSchema(source)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "sanyparsegen-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	grammar := filepath.Join(dir, "grammar.jj")
	if err := os.WriteFile(grammar, source, 0600); err != nil {
		return nil, err
	}
	regions, err := discover(binary, grammar)
	if err != nil {
		return nil, err
	}
	review := classReview()
	report, err := composeChecked(source, schema, regions, &review, tokenContribution, moduleContribution, proofContribution, expressionContribution, engineContribution)
	if err != nil {
		return nil, err
	}
	if report.Complete == nil {
		return nil, fmt.Errorf("incomplete SANY registry: %d productions, %d regions, class audit missing %t", len(report.MissingProductions), len(report.MissingRegions), report.MissingClassAudit)
	}
	config, err := json.Marshal(report.Complete)
	if err != nil {
		return nil, err
	}
	configPath, headerPath, output := filepath.Join(dir, "bindings.json"), filepath.Join(dir, "header.go.txt"), filepath.Join(dir, "parser.go")
	if err := os.WriteFile(configPath, config, 0600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(headerPath, parserHeader, 0600); err != nil {
		return nil, err
	}
	if _, err := invoke(binary, "generate-bound-recognizer-experimental", "--runtime-import-prefix="+runtimePrefix, "--header-file="+headerPath, grammar, configPath, output); err != nil {
		return nil, err
	}
	return os.ReadFile(output)
}
