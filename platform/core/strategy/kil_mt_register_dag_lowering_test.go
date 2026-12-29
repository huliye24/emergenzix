package strategy

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func KILMT04Fixture() KILMT04RegisterProgram {
	t := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	typ := KILMT04Type{Kind: "number"}
	return KILMT04RegisterProgram{
		Cutoff: t, MaxNodes: 32, MaxEdges: 32, MaxWarmup: 16, Output: KILMT04Ref{"out", 5},
		Instructions: []KILMT04RegisterInstruction{
			{Dest: "a", Op: "const", OpVersion: 1, Type: typ, LiteralBits: math.Float64bits(2)},
			{Dest: "saved", Op: "copy", OpVersion: 1, Type: typ, Srcs: []KILMT04Ref{{"a", 1}}},
			{Dest: "a", Op: "const", OpVersion: 1, Type: typ, LiteralBits: math.Float64bits(5)},
			{Dest: "both", Op: "sub", OpVersion: 1, Type: typ, Srcs: []KILMT04Ref{{"a", 3}, {"saved", 2}}},
			{Dest: "out", Op: "add", OpVersion: 1, Type: typ, Srcs: []KILMT04Ref{{"both", 4}, {"both", 4}}},
		},
	}
}
func TestKILMT04OverwriteSharedReference(t *testing.T) {
	p := KILMT04Fixture()
	d, e := KILMT04LowerRegisterProgram(p)
	if e != nil {
		t.Fatal(e)
	}
	r := d.KILMT04Receipt()
	want := [][]int{nil, {0}, nil, {2, 1}, {3, 3}}
	// Independent direct scalar calculation on this tiny fixed fixture only.
	values := make([]float64, len(r.Nodes))
	for i, n := range r.Nodes {
		if !n.Reachable || !reflect.DeepEqual(n.Srcs, want[i]) || n.Definition.Version != i+1 {
			t.Fatalf("node %d: %+v", i, n)
		}
		switch n.Op {
		case "const":
			values[i] = math.Float64frombits(n.LiteralBits)
		case "copy":
			values[i] = values[n.Srcs[0]]
		case "sub":
			values[i] = values[n.Srcs[0]] - values[n.Srcs[1]]
		case "add":
			values[i] = values[n.Srcs[0]] + values[n.Srcs[1]]
		default:
			t.Fatal("unexpected op")
		}
	}
	if r.Output != 4 || values[r.Output] != 2*(5-2) {
		t.Fatal("reference mismatch")
	}
	again, e := KILMT04LowerRegisterProgram(p)
	if e != nil || again.KILMT04Digest() != d.KILMT04Digest() {
		t.Fatal("determinism")
	}
	p.Instructions[3].Srcs[0].Version = 1
	if _, e = KILMT04LowerRegisterProgram(p); !errors.Is(e, KILMT04Invalid) {
		t.Fatal("stale register accepted")
	}
	r.Nodes[3].Srcs[0] = 99
	if d.KILMT04Receipt().Nodes[3].Srcs[0] != 2 {
		t.Fatal("receipt aliases output")
	}
}
func TestKILMT04Invalid(t *testing.T) {
	tests := []struct {
		name string
		edit func(*KILMT04RegisterProgram)
	}{
		{"empty", func(p *KILMT04RegisterProgram) { p.Instructions = nil }},
		{"unknown", func(p *KILMT04RegisterProgram) { p.Instructions[0].Op = "anything" }},
		{"forward", func(p *KILMT04RegisterProgram) { p.Instructions[1].Srcs[0] = KILMT04Ref{"a", 3} }},
		{"unknown ref", func(p *KILMT04RegisterProgram) { p.Instructions[1].Srcs[0] = KILMT04Ref{"x", 1} }},
		{"arity", func(p *KILMT04RegisterProgram) { p.Instructions[4].Srcs = nil }},
		{"version", func(p *KILMT04RegisterProgram) { p.Instructions[0].OpVersion = 2 }},
		{"missing output", func(p *KILMT04RegisterProgram) { p.Output = KILMT04Ref{"absent", 2} }},
		{"overwritten output", func(p *KILMT04RegisterProgram) { p.Output = KILMT04Ref{"a", 1} }},
		{"orphan", func(p *KILMT04RegisterProgram) { p.Output = KILMT04Ref{"both", 4} }},
		{"invalid unit", func(p *KILMT04RegisterProgram) { p.Instructions[0].Type.Unit[0] = 9 }},
		{"mismatched unit", func(p *KILMT04RegisterProgram) { p.Instructions[2].Type.Unit[0] = 1 }},
		{"nan", func(p *KILMT04RegisterProgram) { p.Instructions[0].LiteralBits = math.Float64bits(math.NaN()) }},
		{"inf", func(p *KILMT04RegisterProgram) { p.Instructions[0].LiteralBits = math.Float64bits(math.Inf(1)) }},
		{"edge cap", func(p *KILMT04RegisterProgram) { p.MaxEdges = 4 }},
		{"node cap", func(p *KILMT04RegisterProgram) { p.MaxNodes = 4 }},
		{"bad params", func(p *KILMT04RegisterProgram) { p.Instructions[3].Window = 1 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := KILMT04Fixture()
			tc.edit(&p)
			d, e := KILMT04LowerRegisterProgram(p)
			if d != nil || !errors.Is(e, KILMT04Invalid) {
				t.Fatalf("invalid fixture accepted: %v %v", d, e)
			}
		})
	}
}
func TestKILMT04FeatureWarmupAndVersion(t *testing.T) {
	p := KILMT04Fixture()
	typ := KILMT04Type{Kind: "number"}
	f := KILMT04Feature{ID: "f", Schema: "schema", Version: "v1", Type: typ, EventAt: p.Cutoff.Add(-time.Second), AvailableAt: p.Cutoff, AvailableBars: 5}
	p.Features = []KILMT04Feature{f}
	p.Instructions = []KILMT04RegisterInstruction{
		{Dest: "a", Op: "feature", OpVersion: 1, Type: typ, FeatureID: "f", FeatureSchema: "schema", FeatureVersion: "v1"},
		{Dest: "a", Op: "lag", OpVersion: 1, Type: typ, Srcs: []KILMT04Ref{{"a", 1}}, Window: 2},
		{Dest: "out", Op: "mean", OpVersion: 1, Type: typ, Srcs: []KILMT04Ref{{"a", 2}}, Window: 3},
	}
	p.Output = KILMT04Ref{"out", 3}
	d, e := KILMT04LowerRegisterProgram(p)
	if e != nil {
		t.Fatal(e)
	}
	if d.KILMT04Receipt().Nodes[2].Warmup != 5 {
		t.Fatal("warmup")
	}
	x := d.KILMT04Receipt()
	x.Nodes[0].Feature.Version = "mutated"
	if d.KILMT04Receipt().Nodes[0].Feature.Version != "v1" {
		t.Fatal("feature alias")
	}
	p.Features[0].Version = "v2"
	if d, e := KILMT04LowerRegisterProgram(p); d != nil || !errors.Is(e, KILMT04Invalid) {
		t.Fatal("metadata mismatch")
	}
	p.Instructions[0].FeatureVersion = "v2"
	d2, e := KILMT04LowerRegisterProgram(p)
	if e != nil || d2.KILMT04Digest() == d.KILMT04Digest() {
		t.Fatal("same text changed version must differ")
	}
	p.Features[0].AvailableBars = 4
	if d, e := KILMT04LowerRegisterProgram(p); d != nil || !errors.Is(e, KILMT04Unknown) {
		t.Fatal("insufficient warmup")
	}
	p.Features[0].AvailableBars = 5
	p.Features[0].AvailableAt = p.Cutoff.Add(time.Nanosecond)
	if d, e := KILMT04LowerRegisterProgram(p); d != nil || !errors.Is(e, KILMT04Unknown) {
		t.Fatal("future feature")
	}
	p.Features[0].AvailableAt = p.Cutoff
	p.MaxWarmup = 4
	if d, e := KILMT04LowerRegisterProgram(p); d != nil || !errors.Is(e, KILMT04Invalid) {
		t.Fatal("warmup cap")
	}
}
func TestKILMT04OrphanPolicyAndIdentity(t *testing.T) {
	p := KILMT04Fixture()
	p.Output = KILMT04Ref{"both", 4}
	p.AllowOrphans = true
	d, e := KILMT04LowerRegisterProgram(p)
	if e != nil || d.KILMT04Receipt().Nodes[4].Reachable {
		t.Fatal("orphan policy")
	}
	p.Instructions[0].LiteralBits = math.Float64bits(math.Copysign(0, -1))
	a, e := KILMT04LowerRegisterProgram(p)
	if e != nil {
		t.Fatal(e)
	}
	p.Instructions[0].LiteralBits = 0
	b, e := KILMT04LowerRegisterProgram(p)
	if e != nil || a.KILMT04Digest() == b.KILMT04Digest() {
		t.Fatal("signed-zero identity")
	}
}

func TestKILMT04BoundedReferenceNames(t *testing.T) {
	for _, target := range []string{"source", "output"} {
		t.Run(target, func(t *testing.T) {
			p := KILMT04Fixture()
			tooLong := strings.Repeat("x", KILMT04MaxText+1)
			if target == "source" {
				p.Instructions[1].Srcs[0].Register = tooLong
			} else {
				p.Output.Register = tooLong
			}
			if d, e := KILMT04LowerRegisterProgram(p); d != nil || !errors.Is(e, KILMT04Invalid) {
				t.Fatal("overlong reference accepted")
			}
		})
	}
}
