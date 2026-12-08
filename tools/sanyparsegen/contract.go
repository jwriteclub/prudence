// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package sanyparsegen

// These structures describe the JSON files exchanged with the jigo executable.
// Source spans refer to physical bytes of the same pinned grammar.
type span struct {
	Start  int `json:"start"`
	End    int `json:"end"`
	Line   int `json:"line"`
	Column int `json:"column"`
}

type javaRegion struct {
	Role       string `json:"role"`
	Production string `json:"production"`
	Span       span   `json:"span"`
	SHA256     string `json:"sha256"`
}

type discovery struct {
	ParserSourceSHA256 string       `json:"parser_source_sha256"`
	Regions            []javaRegion `json:"regions"`
}

type audit struct {
	Entry              string `json:"entry"`
	ParserSourceSHA256 string `json:"parser_source_sha256"`
	Role               string `json:"role"`
	Reason             string `json:"reason"`
	StaticLifecycle    string `json:"static_lifecycle"`
	Static             *bool  `json:"static"`
}

type boundClass struct {
	Region     javaRegion `json:"region"`
	StateType  string     `json:"state_type"`
	Initialize string     `json:"initialize"`
}

type field struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Role     string `json:"role"`
	JavaName string `json:"java_name,omitempty"`
}

type boundProduction struct {
	Name   string  `json:"name"`
	Fields []field `json:"fields"`
}

type regionBinding struct {
	Region    javaRegion `json:"region"`
	Callback  string     `json:"callback,omitempty"`
	Arguments []string   `json:"arguments,omitempty"`
	Target    string     `json:"target,omitempty"`
}

type lexicalBindings struct {
	Declarations map[string]int `json:"declarations"`
	Actions      map[string]int `json:"actions"`
}

type bindings struct {
	Class       *boundClass       `json:"class"`
	Productions []boundProduction `json:"productions"`
	Regions     []regionBinding   `json:"regions"`
	Lexical     *lexicalBindings  `json:"lexical"`
}
