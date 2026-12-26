package kilne

import (
	"strings"
	"testing"
)

func contractRequest(t *testing.T, node NodeName, seed int64) NodeRequest {
	t.Helper()
	g := sampleGenome()
	gh, _ := g.Hash()
	b := TrialBinding{
		GenomeSHA256: gh, DataVersion: strings.Repeat("d", 64), Split: SplitSearch,
		CostRiskVersion: strings.Repeat("b", 64), BaselineID: "zero", Seed: seed,
		CodeTree: strings.Repeat("c", 40), EvaluatorVersion: "eval-v0",
	}
	id, err := TrialIDFor(b)
	if err != nil {
		t.Fatal(err)
	}
	return NodeRequest{
		SchemaVersion: NodeContractSchemaVersion, RequestID: "req-1", Node: node,
		GenomeSHA256: gh, TrialID: id, DataHash: b.DataVersion,
		CostRiskVersion: b.CostRiskVersion, DecisionCutoff: 1000, TestedTree: b.CodeTree,
		EvaluatorVersion: b.EvaluatorVersion, BaselineID: b.BaselineID, Seed: b.Seed, Split: b.Split,
	}
}

func contractReceipt(t *testing.T, req NodeRequest, outcome NodeOutcome) NodeReceipt {
	t.Helper()
	res := TrialResult{TrialID: req.TrialID, GenomeSHA256: req.GenomeSHA256, Status: TrialStatusEvaluated, Fitness: validFitness()}
	fc := FailureNone
	reason := ""
	if outcome != NodeOutcomePass {
		res.Status = TrialStatusRejected
		res.FailureClass = FailureRiskViolation
		res.FailureReason = "test failure"
		fc = FailureRiskViolation
		reason = "test failure"
	}
	rh, err := res.Hash()
	if err != nil {
		t.Fatal(err)
	}
	return NodeReceipt{
		SchemaVersion: NodeContractSchemaVersion, ReceiptID: "rec-" + string(req.Node),
		RequestID: req.RequestID, Node: req.Node, GenomeSHA256: req.GenomeSHA256,
		TrialID: req.TrialID, DataHash: req.DataHash, CostRiskVersion: req.CostRiskVersion,
		DecisionCutoff: req.DecisionCutoff, TestedTree: req.TestedTree,
		EvaluatorVersion: req.EvaluatorVersion, BaselineID: req.BaselineID, Seed: req.Seed,
		Split: req.Split, Result: res, ResultHash: rh, Outcome: outcome,
		FailureClass: fc, FailureReason: reason, EvidenceSource: "test://receipt",
		Independent: req.Node == NodeKTB, ReceivedAt: 1001,
	}
}

func TestNodeRequestReceiptAndGateBinding(t *testing.T) {
	req := contractRequest(t, NodeKHS, 1)
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := req
	bad.TrialID = "trial-wrong"
	if err := bad.Validate(); err == nil {
		t.Fatal("trial binding mismatch accepted")
	}
	bad = req
	bad.DataHash = "short"
	if err := bad.Validate(); err == nil {
		t.Fatal("bad data hash accepted")
	}
	bad = req
	bad.DecisionCutoff = 0
	if err := bad.Validate(); err == nil {
		t.Fatal("zero decision cutoff accepted")
	}
	receipt := contractReceipt(t, req, NodeOutcomePass)
	if err := receipt.Validate(); err != nil {
		t.Fatal(err)
	}
	badRec := receipt
	badRec.ResultHash = strings.Repeat("0", 64)
	if err := badRec.Validate(); err == nil {
		t.Fatal("result hash mismatch accepted")
	}
	badRec = receipt
	badRec.Independent = true
	if err := badRec.Validate(); err == nil {
		t.Fatal("non-KTB independence claim accepted")
	}
	ktbReq := contractRequest(t, NodeKTB, 2)
	ktbRec := contractReceipt(t, ktbReq, NodeOutcomePass)
	if err := ktbRec.Validate(); err != nil {
		t.Fatal(err)
	}
	ktbRec.Independent = false
	if err := ktbRec.Validate(); err == nil {
		t.Fatal("KTB non-independent receipt accepted")
	}
}

func TestEvaluateGatePassHoldRejectAndVersionMismatch(t *testing.T) {
	reqs := []NodeRequest{
		contractRequest(t, NodeKHS, 1),
		contractRequest(t, NodeKRA, 2),
		contractRequest(t, NodePaper, 3),
		contractRequest(t, NodeKTB, 4),
	}
	// All receipts must bind to the same candidate; use KHS request as canonical
	// identity for this gate test, changing only node kind/source.
	base := reqs[0]
	receipts := []NodeReceipt{}
	for _, node := range []NodeName{NodeKHS, NodeKRA, NodePaper, NodeKTB} {
		r := base
		r.Node = node
		r.RequestID = base.RequestID
		r.Seed = base.Seed
		rec := contractReceipt(t, r, NodeOutcomePass)
		rec.RequestID = base.RequestID
		receipts = append(receipts, rec)
	}
	// A multi-node gate compares frozen candidate identity, not per-node
	// RequestID/Node labels; all required nodes must pass.
	resAll, err := EvaluateGate(base, receipts, []NodeName{NodeKHS, NodeKRA, NodePaper, NodeKTB})
	if err != nil || resAll.Decision != GatePass {
		t.Fatalf("multi-node gate failed: %+v err=%v", resAll, err)
	}
	// Build receipts with matching request identity but per-node receipt ID.
	for i := range receipts {
		receipts[i].RequestID = base.RequestID
	}
	// Test each node alone with its request.
	for _, req := range reqs {
		rec := contractReceipt(t, req, NodeOutcomePass)
		res, err := EvaluateGate(req, []NodeReceipt{rec}, []NodeName{req.Node})
		if err != nil || res.Decision != GatePass {
			t.Fatalf("single gate %s: %+v err=%v", req.Node, res, err)
		}
		// Missing receipt => HOLD.
		res, err = EvaluateGate(req, nil, []NodeName{req.Node})
		if err != nil || res.Decision != GateHold {
			t.Fatalf("missing gate %s: %+v err=%v", req.Node, res, err)
		}
		// Version/identity mismatch => HOLD.
		other := req
		other.GenomeSHA256 = strings.Repeat("e", 64)
		otherReceipt := contractReceipt(t, other, NodeOutcomePass)
		res, err = EvaluateGate(req, []NodeReceipt{otherReceipt}, []NodeName{req.Node})
		if err != nil || res.Decision != GateHold {
			t.Fatalf("mismatch gate %s: %+v err=%v", req.Node, res, err)
		}
		// Explicit reject => REJECT.
		rej := contractReceipt(t, req, NodeOutcomeReject)
		res, err = EvaluateGate(req, []NodeReceipt{rej}, []NodeName{req.Node})
		if err != nil || res.Decision != GateReject {
			t.Fatalf("reject gate %s: %+v err=%v", req.Node, res, err)
		}
		// Hold receipt => HOLD.
		hold := contractReceipt(t, req, NodeOutcomeHold)
		res, err = EvaluateGate(req, []NodeReceipt{hold}, []NodeName{req.Node})
		if err != nil || res.Decision != GateHold {
			t.Fatalf("hold gate %s: %+v err=%v", req.Node, res, err)
		}
	}
	// Required set with a missing node must HOLD even if one node passes.
	req := reqs[0]
	rec := contractReceipt(t, req, NodeOutcomePass)
	res, err := EvaluateGate(req, []NodeReceipt{rec}, []NodeName{NodeKHS, NodeKTB})
	if err != nil || res.Decision != GateHold {
		t.Fatalf("multi-node missing not HOLD: %+v err=%v", res, err)
	}
}

func TestPaperAccountContractOfflineOnly(t *testing.T) {
	req := contractRequest(t, NodePaper, 9)
	c, err := NewPaperAccountContract(req, "x-paper-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	h, err := c.Hash()
	if err != nil || len(h) != 64 {
		t.Fatalf("bad contract hash: %s err=%v", h, err)
	}
	for _, mutate := range []func(*PaperAccountContract){
		func(x *PaperAccountContract) { x.LiveKeys = true },
		func(x *PaperAccountContract) { x.LiveOrders = true },
		func(x *PaperAccountContract) { x.Backfill = true },
		func(x *PaperAccountContract) { x.SharedLedger = true },
		func(x *PaperAccountContract) { x.Deployed = true },
		func(x *PaperAccountContract) { x.AccountCreated = true },
		func(x *PaperAccountContract) { x.Isolated = false },
		func(x *PaperAccountContract) { x.ForwardOnly = false },
	} {
		bad := c
		mutate(&bad)
		if err := bad.Validate(); err == nil {
			t.Fatalf("unsafe paper contract accepted: %+v", bad)
		}
	}
	if _, err := NewPaperAccountContract(contractRequest(t, NodeKHS, 9), "x"); err == nil {
		t.Fatal("non-Paper request accepted for paper contract")
	}
}

func TestFeedbackFromReceiptClassification(t *testing.T) {
	req := contractRequest(t, NodeKRA, 5)
	rec := contractReceipt(t, req, NodeOutcomeReject)
	fb, err := FeedbackFromReceipt(rec)
	if err != nil {
		t.Fatal(err)
	}
	if fb.FailureClass != FailureRiskViolation || fb.Node != NodeKRA || fb.Independent {
		t.Fatalf("bad feedback: %+v", fb)
	}
	passed := contractReceipt(t, req, NodeOutcomePass)
	fb2, err := FeedbackFromReceipt(passed)
	if err != nil || fb2.FailureClass != FailureNone {
		t.Fatalf("pass feedback wrong: %+v err=%v", fb2, err)
	}
}
