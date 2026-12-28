package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILNE02fixture() (KILNE02Plan, []KILNE02FeatureValue) {
	return KILNE02Plan{Nodes: []KILNE02Node{
		{ID: 1, Op: KILNE02Feature}, {ID: 2, Op: KILNE02Feature},
		{ID: 3, Op: KILNE02Linear, Inputs: []uint64{2, 1}, Weight: 2, Bias: -1},
		{ID: 4, Op: KILNE02ReLU, Inputs: []uint64{3}},
		{ID: 5, Op: KILNE02Linear, Inputs: []uint64{4}, Weight: .5, Bias: 1},
	}, Outputs: []uint64{5, 3}}, []KILNE02FeatureValue{{ID: 2, Value: 3, AvailableAt: 9, Present: true}, {ID: 1, Value: 2, AvailableAt: 10, Present: true}}
}

func TestKILNE02HandReferenceAndOrder(t *testing.T) {
	p, f := KILNE02fixture()
	originalP, originalF := KILNE02fixture()
	got, err := KILNE02Forward(p, f, 10)
	want := KILNE02Result{Status: KILNE02StatusScore, Scores: []KILNE02Score{{3, 9}, {5, 5.5}}, Nodes: 5, Edges: 4, RequiredFeatures: 2}
	if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(p, originalP) || !reflect.DeepEqual(f, originalF) {
		t.Fatal(got, err, want)
	}
	p.Nodes[0], p.Nodes[1] = p.Nodes[1], p.Nodes[0]
	p.Nodes[2].Inputs = []uint64{1, 2}
	p.Outputs = []uint64{3, 5}
	f[0], f[1] = f[1], f[0]
	again, err := KILNE02Forward(p, f, 10)
	if err != nil || !reflect.DeepEqual(got, again) {
		t.Fatal(again, err)
	}
	// Zero is a valid measured feature and tanh(0) is exactly zero.
	q := KILNE02Plan{Nodes: []KILNE02Node{{ID: 1, Op: KILNE02Feature}, {ID: 2, Op: KILNE02Tanh, Inputs: []uint64{1}}}, Outputs: []uint64{2}}
	z, e := KILNE02Forward(q, []KILNE02FeatureValue{{ID: 1, Value: 0, AvailableAt: 10, Present: true}}, 10)
	if e != nil || z.Status != KILNE02StatusScore || !reflect.DeepEqual(z.Scores, []KILNE02Score{{2, 0}}) {
		t.Fatal(z, e)
	}
}

func TestKILNE02LiteralAccumulationOrder(t *testing.T) {
	p := KILNE02Plan{Nodes: []KILNE02Node{
		{ID: 1, Op: KILNE02Feature}, {ID: 2, Op: KILNE02Feature}, {ID: 3, Op: KILNE02Feature},
		{ID: 4, Op: KILNE02Linear, Inputs: []uint64{3, 1, 2}, Weight: 1},
	}, Outputs: []uint64{4}}
	f := []KILNE02FeatureValue{{ID: 1, Value: 1e16, AvailableAt: 1, Present: true}, {ID: 2, Value: -1e16, AvailableAt: 1, Present: true}, {ID: 3, Value: 1, AvailableAt: 1, Present: true}}
	a, e := KILNE02Forward(p, f, 1)
	if e != nil || !reflect.DeepEqual(a.Scores, []KILNE02Score{{4, 1}}) {
		t.Fatal(a, e)
	}
	p.Nodes[3].Inputs = []uint64{2, 3, 1}
	q, e := KILNE02Forward(p, f, 1)
	if e != nil || !reflect.DeepEqual(q, a) {
		t.Fatal(q, e, a)
	}
}

func TestKILNE02ArchiveMissingReluAbstainsAndFuture(t *testing.T) {
	p := KILNE02Plan{Nodes: []KILNE02Node{{ID: 1, Op: KILNE02Feature}, {ID: 2, Op: KILNE02ReLU, Inputs: []uint64{1}}}, Outputs: []uint64{2}}
	for _, tc := range []struct {
		name   string
		f      []KILNE02FeatureValue
		cutoff int64
		reason string
	}{
		{"archive_red", nil, 10, "UNKNOWN_REQUIRED_FEATURE"},
		{"explicit_missing", []KILNE02FeatureValue{{ID: 1, Value: 999, AvailableAt: 1}}, 10, "UNKNOWN_REQUIRED_FEATURE"},
		{"missing_availability", []KILNE02FeatureValue{{ID: 1, Value: 5, Present: true}}, 10, "UNKNOWN_REQUIRED_FEATURE"},
		{"future", []KILNE02FeatureValue{{ID: 1, Value: 5, AvailableAt: 11, Present: true}}, 10, "UNKNOWN_FUTURE_FEATURE"},
		{"nan", []KILNE02FeatureValue{{ID: 1, Value: math.NaN(), AvailableAt: 10, Present: true}}, 10, "UNKNOWN_NONFINITE_FEATURE"},
		{"inf", []KILNE02FeatureValue{{ID: 1, Value: math.Inf(-1), AvailableAt: 10, Present: true}}, 10, "UNKNOWN_NONFINITE_FEATURE"},
		{"missing_cutoff", nil, 0, "UNKNOWN_DECISION_CUTOFF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, e := KILNE02Forward(p, tc.f, tc.cutoff)
			if e != nil || got.Status != KILNE02StatusAbstain || got.Reason != tc.reason || got.Scores != nil {
				t.Fatal(got, e)
			}
		})
	}
}

func TestKILNE02RejectShapeAndOrder(t *testing.T) {
	for _, change := range []func(*KILNE02Plan){
		func(p *KILNE02Plan) { p.Nodes[1].ID = p.Nodes[0].ID },
		func(p *KILNE02Plan) { p.Nodes[0].ID = 0 },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = []uint64{4} },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = []uint64{3} },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = []uint64{99} },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = []uint64{1, 1} },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = nil },
		func(p *KILNE02Plan) { p.Nodes[2].Weight = math.Inf(1) },
		func(p *KILNE02Plan) { p.Nodes[3].Bias = 1 },
		func(p *KILNE02Plan) { p.Nodes[3].Op = 255 },
		func(p *KILNE02Plan) { p.Outputs = []uint64{5, 5} },
		func(p *KILNE02Plan) { p.Outputs = []uint64{99} },
		func(p *KILNE02Plan) { p.Nodes = append(p.Nodes, KILNE02Node{ID: 6, Op: 255}) },
		func(p *KILNE02Plan) { p.Nodes = make([]KILNE02Node, KILNE02MaxNodes+1) },
		func(p *KILNE02Plan) { p.Nodes[2].Inputs = make([]uint64, KILNE02MaxNodes+1) },
	} {
		p, _ := KILNE02fixture()
		change(&p)
		// The whole plan is invalid even when required features are absent.
		r, e := KILNE02Forward(p, nil, 10)
		if e == nil || r.Status != KILNE02StatusInvalid || r.Scores != nil {
			t.Fatal("invalid plan accepted", r, e)
		}
	}
}

func TestKILNE02OverflowCannotBeMaskedByActivation(t *testing.T) {
	p := KILNE02Plan{Nodes: []KILNE02Node{{ID: 1, Op: KILNE02Feature}, {ID: 2, Op: KILNE02Feature}, {ID: 3, Op: KILNE02Tanh, Inputs: []uint64{1, 2}}}, Outputs: []uint64{3}}
	f := []KILNE02FeatureValue{{ID: 1, Value: math.MaxFloat64, AvailableAt: 1, Present: true}, {ID: 2, Value: math.MaxFloat64, AvailableAt: 1, Present: true}}
	for _, kind := range []KILNE02Node{
		{ID: 3, Op: KILNE02Tanh, Inputs: []uint64{1, 2}},
		{ID: 3, Op: KILNE02ReLU, Inputs: []uint64{1, 2}},
		{ID: 3, Op: KILNE02Linear, Inputs: []uint64{1}, Weight: 2, Bias: -math.MaxFloat64},
		{ID: 3, Op: KILNE02Linear, Inputs: []uint64{1}, Weight: 1, Bias: math.MaxFloat64},
	} {
		p.Nodes[2] = kind
		r, e := KILNE02Forward(p, f, 1)
		if e != nil || r.Status != KILNE02StatusAbstain || r.Reason != "UNKNOWN_ARITHMETIC_OVERFLOW" || r.Scores != nil {
			t.Fatal(r, e)
		}
	}
}

func TestKILNE02FeatureIdentityAndCaps(t *testing.T) {
	p, f := KILNE02fixture()
	for _, rows := range [][]KILNE02FeatureValue{
		append(append([]KILNE02FeatureValue(nil), f...), f[0]),
		append(append([]KILNE02FeatureValue(nil), f...), KILNE02FeatureValue{ID: 3, Present: true, AvailableAt: 1}),
		make([]KILNE02FeatureValue, KILNE02MaxNodes+1),
	} {
		r, e := KILNE02Forward(p, rows, 10)
		if e == nil || r.Status != KILNE02StatusInvalid {
			t.Fatal(r, e)
		}
	}
}

func TestKILNE02StableOverflowEvidenceAcrossTopoOrder(t *testing.T) {
	p := KILNE02Plan{Nodes: []KILNE02Node{
		{ID: 1, Op: KILNE02Feature},
		{ID: 2, Op: KILNE02Linear, Inputs: []uint64{1}, Weight: 2},
		{ID: 3, Op: KILNE02Linear, Inputs: []uint64{1}, Weight: 3},
	}, Outputs: []uint64{2, 3}}
	f := []KILNE02FeatureValue{{ID: 1, Value: math.MaxFloat64, AvailableAt: 1, Present: true}}
	a, e := KILNE02Forward(p, f, 1)
	if e != nil || a.Status != KILNE02StatusAbstain || a.EvidenceID != 2 {
		t.Fatal(a, e)
	}
	p.Nodes[1], p.Nodes[2] = p.Nodes[2], p.Nodes[1]
	b, e := KILNE02Forward(p, f, 1)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("equivalent topological order changed evidence: %+v vs %+v (%v)", a, b, e)
	}
}

func TestKILNE02NonzeroTanhAndDepthOrder(t *testing.T) {
	// IDs deliberately do not sort topologically; the planner must use depth.
	p := KILNE02Plan{Nodes: []KILNE02Node{
		{ID: 90, Op: KILNE02Feature},
		{ID: 50, Op: KILNE02Linear, Inputs: []uint64{90}, Weight: 2, Bias: -1},
		{ID: 1, Op: KILNE02Tanh, Inputs: []uint64{50}},
	}, Outputs: []uint64{1, 50}}
	for _, tc := range []struct{ x, y, want float64 }{{1, 1, .7615941559557649}, {0, -1, -.7615941559557649}} {
		r, e := KILNE02Forward(p, []KILNE02FeatureValue{{ID: 90, Value: tc.x, AvailableAt: 1, Present: true}}, 1)
		if e != nil || r.Status != KILNE02StatusScore || len(r.Scores) != 2 || r.Scores[0].ID != 1 || math.Abs(r.Scores[0].Value-tc.want) > 1e-15 || r.Scores[1] != (KILNE02Score{50, tc.y}) {
			t.Fatal(r, e, tc)
		}
	}
}
