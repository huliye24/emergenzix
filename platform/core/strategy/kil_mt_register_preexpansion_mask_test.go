package strategy

import "testing"

func kilmt03Input() KILMT03Input {
	return KILMT03Input{
		Version: 1,
		Registers: []KILMT03Register{
			{Name: "p", Dim: "price", Version: 1},
			{Name: "q", Dim: "price", Version: 1},
		},
		Signatures: []KILMT03Signature{
			{Name: "addpp", Op: "add", ArgDims: []string{"price", "price"}, ResultDim: "price"},
			{Name: "addpv", Op: "add", ArgDims: []string{"price", "volume"}, ResultDim: "price"},
			{Name: "div", Op: "div", ArgDims: []string{"price", "price"}, ResultDim: "ratio"},
			{Name: "const", Op: "const", ResultDim: "price", LiteralOnly: true},
		},
		Literals: []float64{1, 2}, Windows: []int{5}, Budget: 20, MaxCandidates: 50,
	}
}

func TestKILMT03DimensionPruningAndCandidates(t *testing.T) {
	in := kilmt03Input()
	before := len(in.Signatures)
	res, err := KILMT03Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Signatures) != before {
		t.Fatal("input mutated")
	}
	if res.Pruned["undefined_or_stale_register"] == 0 {
		t.Fatalf("price+volume must be pruned: %+v", res)
	}
	if res.Pruned["zero_denominator_not_guaranteed"] == 0 {
		t.Fatalf("dimension-only div must be pruned: %+v", res)
	}
	if len(res.Candidates) != 6 { // addpp 2x2=4 + const literals 2
		t.Fatalf("unexpected candidate count %d: %+v", len(res.Candidates), res.Candidates)
	}
	for i := 1; i < len(res.Candidates); i++ {
		if res.Candidates[i-1].ActionID >= res.Candidates[i].ActionID {
			t.Fatalf("not deterministic sorted order")
		}
	}
}

func TestKILMT03ZeroDenominatorGuard(t *testing.T) {
	in := kilmt03Input()
	in.Signatures = []KILMT03Signature{{Name: "divok", Op: "div", ArgDims: []string{"price", "price"}, ResultDim: "ratio", ZeroDivisorGuaranteed: true}}
	in.Registers = []KILMT03Register{{Name: "p", Dim: "price", Version: 1}}
	in.Literals, in.Windows, in.Budget, in.MaxCandidates = nil, nil, 10, 10
	res, err := KILMT03Generate(in)
	if err != nil || res.Pruned["zero_denominator_not_guaranteed"] != 0 || len(res.Candidates) != 1 {
		t.Fatalf("guarded div should emit: %+v err=%v", res, err)
	}
}

func TestKILMT03StaleUndefinedAndBudget(t *testing.T) {
	in := kilmt03Input()
	in.Registers = []KILMT03Register{{Name: "p", Dim: "price", Version: 0}}
	// stale register must not be used
	in.Signatures = []KILMT03Signature{{Name: "unary", Op: "neg", ArgDims: []string{"price"}, ResultDim: "price"}}
	res, err := KILMT03Generate(in)
	if err != nil || len(res.Candidates) != 0 || res.Pruned["undefined_or_stale_register"] == 0 {
		t.Fatalf("stale register not pruned: %+v err=%v", res, err)
	}
	in = kilmt03Input()
	in.Budget = 2
	res, err = KILMT03Generate(in)
	if err != nil || len(res.Candidates) > 2 || res.Pruned["budget_exhausted"] == 0 {
		t.Fatalf("budget not enforced: %+v err=%v", res, err)
	}
	empty := KILMT03Input{Version: 1, Budget: 2}
	res, err = KILMT03Generate(empty)
	if err != nil || res.Status != "UNKNOWN" || len(res.Candidates) != 0 {
		t.Fatalf("empty/dead-end should be UNKNOWN: %+v err=%v", res, err)
	}
}
