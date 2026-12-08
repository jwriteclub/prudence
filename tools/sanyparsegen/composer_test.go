// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

//go:build sany_tooling_integration

package sanyparsegen

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestIncompleteCompositionAndDrift(t *testing.T) {
	source, regions := integrationGrammar(t)
	report, err := compose(source, regions, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Complete != nil || !report.MissingClassAudit || len(report.MissingProductions) != 89 || len(report.MissingRegions) != 1656 {
		t.Fatalf("unexpected empty report: %+v", report)
	}
	var sig javaRegion
	for _, r := range regions.Regions {
		if r.Role == "signature" {
			sig = r
			break
		}
	}
	ref := regionRef{Role: sig.Role, Production: sig.Production, SHA256: sig.SHA256}
	data, err := json.Marshal(contribution{Regions: []refBinding{{Region: ref}}})
	if err != nil {
		t.Fatal(err)
	}
	report, err = compose(source, regions, nil, data)
	if err != nil {
		t.Fatal(err)
	}
	if report.Complete != nil || len(report.MissingRegions) != 1655 {
		t.Fatal("single signature must stay incomplete")
	}
	if _, err = compose(source, regions, nil, data, data); err == nil || !strings.Contains(err.Error(), "duplicate region") {
		t.Fatalf("duplicate: %v", err)
	}
	bad := ref
	bad.SHA256 = strings.Repeat("0", 64)
	data, err = json.Marshal(contribution{Regions: []refBinding{{Region: bad}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = compose(source, regions, nil, data); err == nil || !strings.Contains(err.Error(), "drifted region") {
		t.Fatalf("region drift: %v", err)
	}
	changed := append([]byte(nil), source...)
	changed[0] ^= 1
	if _, err = compose(changed, regions, nil); err == nil || !strings.Contains(err.Error(), "source drift") {
		t.Fatalf("grammar drift: %v", err)
	}
	if _, err = compose(source, regions, nil, []byte(`{"productions":[],"regions":[],"class":{}}`)); err == nil {
		t.Fatal("unexpected contribution class accepted")
	}
}

func TestCompleteSANYCoverageAndDrift(t *testing.T) {
	source, regions := integrationGrammar(t)
	isStatic := false
	audit := audit{Entry: "CompilationUnit", ParserSourceSHA256: "4efaf6aebafe635854c3be6d1a2237d656daeeb250c2dcd507259e4c0c7e185e", Role: "bound-parser-source", Reason: "Review disposition", StaticLifecycle: "One shot", Static: &isStatic}
	inputs := [][]byte{tokenContribution, moduleContribution, proofContribution, expressionContribution, engineContribution}
	report, err := compose(source, regions, &audit, inputs...)
	if err != nil {
		t.Fatal(err)
	}
	if report.Complete == nil || len(report.MissingProductions) != 0 || len(report.MissingRegions) != 0 || report.MissingClassAudit {
		t.Fatal("complete contributions reported missing coverage")
	}
	invalid := audit
	invalid.Static = nil
	if _, err = compose(source, regions, &invalid, inputs...); err == nil || !strings.Contains(err.Error(), "reviewed class audit") {
		t.Fatalf("missing STATIC decision: %v", err)
	}
	static := true
	invalid.Static = &static
	if _, err = compose(source, regions, &invalid, inputs...); err == nil || !strings.Contains(err.Error(), "reviewed class audit") {
		t.Fatalf("STATIC=true: %v", err)
	}
	inputs = append(inputs, tokenContribution)
	if _, err = compose(source, regions, &audit, inputs...); err == nil || !strings.Contains(err.Error(), "duplicate frame") {
		t.Fatalf("duplicate contribution: %v", err)
	}
}

func integrationGrammar(t *testing.T) ([]byte, discovery) {
	t.Helper()
	grammar := os.Getenv("SANY_GRAMMAR")
	source, err := os.ReadFile(grammar)
	if err != nil {
		t.Fatal(err)
	}
	regions, err := discover(os.Getenv("JIGO"), grammar)
	if err != nil {
		t.Fatal(err)
	}
	return source, regions
}

func compose(source []byte, reader discovery, classAudit *audit, inputs ...[]byte) (compositionReport, error) {
	schema, err := checkedSchema(source)
	if err != nil {
		return compositionReport{}, err
	}
	return composeChecked(source, schema, reader, classAudit, inputs...)
}
