package strategy

import "testing"

// helper to build a plan with given count and opcode.
func KILDSL07planWithNodes(count int, op string) KILDSL07Plan {
	nodes := make([]KILDSL07Node, count)
	for i := 0; i < count; i++ {
		nodes[i] = KILDSL07Node{Opcode: op, AssetCount: 1, Lag: 0, Window: 1}
	}
	return KILDSL07Plan{Nodes: nodes}
}

func TestKILDSL07EstimateCost_Accepted(t *testing.T) {
	plan := KILDSL07planWithNodes(3, "ADD")
	res, err := KILDSL07KILFEDSLEstimateCost(plan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != KILDSL07KILFEDSLCostStatusAccepted {
		t.Fatalf("expected Accepted, got %v: %s", res.Status, res.Reason)
	}
	expectedCost := uint64(3) // each ADD cost 1 * window 1
	if res.TotalCost != expectedCost {
		t.Fatalf("expected cost %d, got %d", expectedCost, res.TotalCost)
	}
}

func TestKILDSL07EstimateCost_UnknownOpcode(t *testing.T) {
	plan := KILDSL07planWithNodes(1, "FOO")
	res, err := KILDSL07KILFEDSLEstimateCost(plan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != KILDSL07KILFEDSLCostStatusHold {
		t.Fatalf("expected Hold, got %v", res.Status)
	}
	if res.Reason == "" || res.Reason != "unknown opcode FOO" {
		t.Fatalf("expected reason 'unknown opcode FOO', got %s", res.Reason)
	}
}

func TestKILDSL07EstimateCost_ExceedNodes(t *testing.T) {
	plan := KILDSL07planWithNodes(KILDSL07KILFEDSLMaxNodes+1, "ADD")
	res, err := KILDSL07KILFEDSLEstimateCost(plan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != KILDSL07KILFEDSLCostStatusHold {
		t.Fatalf("expected Hold, got %v", res.Status)
	}
}

func TestKILDSL07EstimateCost_WindowOverflow(t *testing.T) {
	plan := KILDSL07Plan{Nodes: []KILDSL07Node{{Opcode: "ADD", AssetCount: 1, Lag: 0, Window: KILDSL07KILFEDSLMaxWindow + 1}}}
	res, err := KILDSL07KILFEDSLEstimateCost(plan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != KILDSL07KILFEDSLCostStatusHold {
		t.Fatalf("expected Hold, got %v", res.Status)
	}
}

func TestKILDSL07EstimateCost_EmptyPlan(t *testing.T) {
	plan := KILDSL07Plan{}
	res, err := KILDSL07KILFEDSLEstimateCost(plan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != KILDSL07KILFEDSLCostStatusAccepted {
		t.Fatalf("expected Accepted, got %v", res.Status)
	}
	if res.TotalCost != 0 || res.TotalMemory != 0 {
		t.Fatalf("expected zero cost and memory, got %d %d", res.TotalCost, res.TotalMemory)
	}
}
