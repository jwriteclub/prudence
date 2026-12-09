// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"math"
	"sort"

	parser "github.com/jwriteclub/prudence/internal/generated/sanyparser"
	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

// ValueOrder lists the strings and model values a model can hold in the order
// TLC 1.8.0 interns them as UniqueStrings. TLC compares strings and model
// values by that intern ordinal, so a consumer needs only the relative order.
type ValueOrder struct {
	Version int      `json:"version"`
	Source  string   `json:"source"`
	Values  []string `json:"values"`
}

// sanyStaticNames are the names TLC 1.8.0 interns after parsing the cfg and
// before the first module token: SANY's built-in operators (Context) and the
// parser's operator table (Operators), in that order. Captured from the
// pinned tla2tools-1.8.0.jar; identical across every probed specification.
var sanyStaticNames = [...]string{
	"STRING", "FALSE", "TRUE", "BOOLEAN", "=", "/=", ".", "'", "\\lnot", "\\neg", "\\land", "\\lor",
	"\\equiv", "=>", "SUBSET", "UNION", "DOMAIN", "\\subseteq", "\\in", "\\notin", "\\",
	"\\intersect", "\\union", "\\times", "~>", "[]", "<>", "ENABLED", "UNCHANGED", "\\cdot", "-+->",
	"$AngleAct", "$BoundedChoose", "$BoundedExists", "$BoundedForall", "$CartesianProd", "$Case",
	"$ConjList", "$DisjList", "$Except", "$FcnApply", "$FcnConstructor", "$IfThenElse",
	"$NonRecursiveFcnSpec", "$Pair", "$RcdConstructor", "$RcdSelect", "$RecursiveFcnSpec", "$Seq",
	"$SetEnumerate", "$SetOfAll", "$SetOfFcns", "$SetOfRcds", "$SF", "$SquareAct", "$SubsetOf",
	"$TemporalExists", "$TemporalForall", "$TemporalWhile", "$Tuple", "$UnboundedChoose",
	"$UnboundedExists", "$UnboundedForall", "$WF", "$Nop", "$Qed", "$Pfcase", "$Have", "$Take",
	"$Pick", "$Witness", "$Suffices", "***I do not exist***", "--TLA+ BUILTINS--", "Formal_0",
	"Formal_1", "Formal_2", "[", "^", "/", "*", "-", "-.", "+", "^+", "^*", "^#", "<", "\\leq", ">",
	"\\geq", "...", "..", "|", "||", "&&", "&", "$$", "$", "??", "%%", "%", "##", "++", "--", "**",
	"//", "^^", "@@", "!!", "|-", "|=", "-|", "=|", "<:", ":>", ":=", "::=", "\\oplus", "\\ominus",
	"\\odot", "\\oslash", "\\otimes", "\\uplus", "\\sqcap", "\\sqcup", "\\div", "\\wr", "\\star",
	"\\o", "\\bigcirc", "\\bullet", "\\prec", "\\succ", "\\preceq", "\\succeq", "\\sim", "\\simeq",
	"\\ll", "\\gg", "\\asymp", "\\subset", "\\supset", "\\supseteq", "\\approx", "\\cong",
	"\\sqsubset", "\\sqsubseteq", "\\sqsupset", "\\sqsupseteq", "\\doteq", "\\propto", "~", "\u00ac",
	"\u25a1", "\u25c7", "/\\", "\u2227", "\\/", "\u2228", "<=>", "\u2261", "\u21d4", "#", "\u2260",
	"<=", "=<", "\u2264", ">=", "\u2265", "\\X", "\u00d7", "\\cap", "\u2229", "\\cup", "\u222a",
	"\\circ", "\u2218", "(+)", "\u2295", "(-)", "\u2296", "(.)", "\u2299", "(/)", "\u2298", "(\\X)",
	"\u2297", "\u2248", "\u2254", "\u224d", "\u25ef", "\u2a74", "\u25cf", "\u22c5", "\u2245",
	"\u00f7", "\u2250", "\u2025", "\u2026", "\u203c", "\u226b", "\u21d2", "\u2208", "\u2ae4",
	"\u219d", "\u226a", "\u22a3", "\u2209", "\u21f8", "\u227a", "\u2aaf", "\u221d", "\u2047",
	"\u22a8", "\u22a2", "\u223c", "\u2243", "\u2293", "\u2294", "\u228f", "\u2291", "\u2290",
	"\u2292", "\u22c6", "\u2282", "\u2286", "\u227b", "\u2ab0", "\u2283", "\u2287", "\u228e",
	"\u2016", "\u2240", "\u207a", "@",
}

// Intern phases, in the order TLC runs them. A name keeps the ordinal of the
// first phase that interns it.
const (
	phaseConfig   = iota // ModelConfig.parse: model and string values, cfg order
	phaseStatic          // SANY class initialization (sanyStaticNames)
	phaseTokens          // SANY parse: every token image, units in parse order
	phaseSemantic        // SANY semantic analysis: stripped strings, by node UID
)

type orderKey struct{ phase, index int }

// nativeValueOrder predicts TLC's intern order for every cfg model or string
// value and every string literal of the checked graph. Not modeled, because
// no admitted value can collide with them: SyntaxTreeNode kind images
// ("N_..."), parser-synthesized names, names interned during semantic analysis
// other than strings, and names TLC interns afterwards (Java override method
// names, whose reflection order varies between JVM runs).
func nativeValueOrder(a *modulegraph.Acquisition, graph *semantic.ResolvedGraph, cfg []Directive) *ValueOrder {
	keys := map[string]orderKey{}
	first := func(m map[string]int, s string) {
		if _, ok := m[s]; !ok {
			m[s] = len(m)
		}
	}
	configured := map[string]int{}
	var walk func(v *ConfigValue)
	walk = func(v *ConfigValue) {
		if v == nil {
			return
		}
		if v.Kind == "model" || v.Kind == "string" {
			first(configured, v.Text)
		}
		for i := range v.Items {
			walk(&v.Items[i])
		}
	}
	for i := range cfg {
		// ModelConfig parses an operator table line's arguments before its value.
		for j := range cfg[i].Args {
			walk(&cfg[i].Args[j])
		}
		walk(cfg[i].Value)
	}
	static := map[string]int{}
	for _, s := range sanyStaticNames {
		first(static, s)
	}
	tokens := map[string]int{}
	for _, d := range a.Units {
		for _, image := range tokenImages(d.Parse.Tree) {
			first(tokens, image)
		}
	}
	// Every string literal SANY created counts, those under the theorems and
	// proofs the graph omits included; the exported ones (record fields too)
	// merge in by node ID, which follows SANY's UID order.
	created := append([]semantic.Literal(nil), graph.Literals...)
	exported := map[string]bool{}
	for _, n := range graph.Nodes {
		if n.Kind == "string" && n.Value != nil {
			created = append(created, semantic.Literal{ID: n.ID, Value: *n.Value})
			exported[*n.Value] = true
		}
	}
	sort.SliceStable(created, func(i, j int) bool { return created[i].ID < created[j].ID })
	strings := map[string]int{}
	for _, s := range created {
		first(strings, s.Value)
	}
	rank := func(s string) orderKey {
		for phase, m := range []map[string]int{configured, static, tokens, strings} {
			if i, ok := m[s]; ok {
				return orderKey{phase, i}
			}
		}
		return orderKey{math.MaxInt, 0}
	}
	// Only values a model can hold are listed: cfg values and strings of the
	// graph, not literals that live only in omitted theorems.
	for s := range configured {
		keys[s] = rank(s)
	}
	for s := range exported {
		keys[s] = rank(s)
	}
	values := make([]string, 0, len(keys))
	for s := range keys {
		values = append(values, s)
	}
	sort.Slice(values, func(i, j int) bool {
		x, y := keys[values[i]], keys[values[j]]
		if x.phase != y.phase {
			return x.phase < y.phase
		}
		return x.index < y.index
	})
	return &ValueOrder{Version: 1, Source: "native", Values: values}
}

// tokenImages returns a unit's token images in source order. SANY interns a
// token's image when it builds the token's SyntaxTreeNode, which follows the
// lexical order of the unit. Kind nodes carry no source position.
func tokenImages(root *parser.SyntaxTreeNode) []string {
	type leaf struct {
		line, column int32
		image        string
	}
	var leaves []leaf
	stack := []*parser.SyntaxTreeNode{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil {
			continue
		}
		heirs := n.Heirs()
		if len(heirs) == 0 {
			image := n.OriginalImage()
			if image == nil {
				image = n.Image()
			}
			loc := n.Location()
			if image != nil && loc != nil && loc.BeginLine() != math.MaxInt32 {
				leaves = append(leaves, leaf{loc.BeginLine(), loc.BeginColumn(), image.String()})
			}
		}
		stack = append(stack, heirs...)
	}
	sort.SliceStable(leaves, func(i, j int) bool {
		if leaves[i].line != leaves[j].line {
			return leaves[i].line < leaves[j].line
		}
		return leaves[i].column < leaves[j].column
	})
	images := make([]string, len(leaves))
	for i, l := range leaves {
		images[i] = l.image
	}
	return images
}
