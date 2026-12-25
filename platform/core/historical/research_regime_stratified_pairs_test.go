package historical

import (
	"math"
	"testing"
)

func TestAttributeStratifiedEvaluation_Valid(t *testing.T) {
	namedPairs := []PairResult{
		{Regime: "bin1", Opportunity: "opp1", Outcome: "filled", NetDiff: 10},
		{Regime: "bin1", Opportunity: "opp2", Outcome: "filled", NetDiff: -5},
		{Regime: "bin2", Opportunity: "opp3", Outcome: "skip", NetDiff: 0},
		{Regime: "bin2", Opportunity: "opp4", Outcome: "no_fill", NetDiff: 0},
		{Regime: "bin2", Opportunity: "opp5", Outcome: "filled", NetDiff: 3},
		{Regime: "bin3", Opportunity: "opp6", Outcome: "filled", NetDiff: -2},
		{Regime: "bin3", Opportunity: "opp7", Outcome: "filled", NetDiff: -2},
		{Regime: "bin3", Opportunity: "opp8", Outcome: "filled", NetDiff: -2},
	}

	summary, err := AttributeStratifiedEvaluation(namedPairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// check bin stats
	nb := summary.BinStats["bin1"]
	if nb.Count != 2 || math.Abs(nb.MeanDiff-2.5) > 1e-9 || nb.PosCount != 1 || nb.ZeroCount != 0 || nb.NegCount != 1 || !nb.Known {
		t.Errorf("bin1 stats incorrect: %+v", nb)
	}
	nb = summary.BinStats["bin2"]
	if nb.Count != 3 || math.Abs(nb.MeanDiff-1.0) > 1e-9 || nb.PosCount != 1 || nb.ZeroCount != 2 || nb.NegCount != 0 || !nb.Known {
		t.Errorf("bin2 stats incorrect: %+v", nb)
	}
	nb = summary.BinStats["bin3"]
	if nb.Count != 3 || math.Abs(nb.MeanDiff-(-2.0)) > 1e-9 || nb.PosCount != 0 || nb.ZeroCount != 0 || nb.NegCount != 3 || !nb.Known {
		t.Errorf("bin3 stats incorrect: %+v", nb)
	}

	// overall
	if summary.OverallCount != 8 {
		t.Errorf("overall count expected 8, got %d", summary.OverallCount)
	}
	if math.Abs(summary.WeightedMeanDifference-0.25) > 1e-9 {
		t.Errorf("overall mean expected 0.25, got %f", summary.WeightedMeanDifference)
	}
}

func TestAttributeStratifiedEvaluationPreregisteredBins(t *testing.T) {
    pairs := []PairResult{
        {Regime: "bin1", Opportunity: "p1", Outcome: "filled", NetDiff: 2, Comparator: 10, Candidate: 12},
        {Regime: "bin1", Opportunity: "p2", Outcome: "filled", NetDiff: -1, Comparator: 11, Candidate: 10},
    }
    summary, err := AttributeStratifiedEvaluation(pairs, []string{"bin1", "empty"})
    if err != nil {
        t.Fatal(err)
    }
    if len(summary.BinStats) != 2 || summary.BinStats["empty"].Known || len(summary.UnknownBins) != 1 || summary.UnknownBins[0] != "empty" {
        t.Fatalf("empty preregistered bin was not preserved: %+v", summary)
    }
    _, err = AttributeStratifiedEvaluation([]PairResult{{Regime: "unknown", Opportunity: "p3", Outcome: "filled", NetDiff: 1}}, []string{"bin1"})
    if err == nil {
        t.Fatal("unknown pair bin was accepted")
    }
    _, err = AttributeStratifiedEvaluation([]PairResult{{Regime: "bin1", Opportunity: "p4", Outcome: "filled", NetDiff: 999, Comparator: 1, Candidate: 2}}, []string{"bin1"})
    if err == nil {
        t.Fatal("inconsistent paired evidence was accepted")
    }
}

func TestAttributeStratifiedEvaluation_Errors(t *testing.T) {
	types := []struct {
		name string
		pairs []PairResult
	}{
		{"duplicate opportunity", []PairResult{{Regime:"b",Opportunity:"x",Outcome:"filled",NetDiff:1},{Regime:"b",Opportunity:"x",Outcome:"filled",NetDiff:1}}},
		{"unknown outcome", []PairResult{{Regime:"b",Opportunity:"x",Outcome:"boom",NetDiff:1}}},
		{"nonzero no_fill", []PairResult{{Regime:"b",Opportunity:"x",Outcome:"no_fill",NetDiff:5}}},
	}

	for _, tt := range types {
		_, err := AttributeStratifiedEvaluation(tt.pairs)
		if err == nil {
			t.Errorf("%s: expected error but got nil", tt.name)
		}
	}
}

func TestAttributeStratifiedEvaluationRejectsSumOverflow(t *testing.T) {
	maxInt := int64(^uint64(0) >> 1)
	pairs := []PairResult{
		{Regime: "b", Opportunity: "x", Outcome: "filled", NetDiff: maxInt},
		{Regime: "b", Opportunity: "y", Outcome: "filled", NetDiff: 1},
	}
	if _, err := AttributeStratifiedEvaluation(pairs); err == nil {
		t.Fatal("net outcome sum overflow was not rejected")
	}
}

func TestAttributeStratifiedEvaluation_Immutability(t *testing.T) {
	pairs := []PairResult{{Regime:"b",Opportunity:"x",Outcome:"filled",NetDiff:10}}

	summary1, _ := AttributeStratifiedEvaluation(pairs)
	// mutate input
	pairs[0].NetDiff = -10

	summary2, _ := AttributeStratifiedEvaluation(pairs)

	if summary1.BinStats["b"].MeanDiff == summary2.BinStats["b"].MeanDiff {
		// if mean same then summary unaffected? actually should differ
		if summary1.BinStats["b"].MeanDiff == -10 { // unlikely
			return
		}
	}

	if math.Abs(summary1.BinStats["b"].MeanDiff-10.0) > 1e-9 {
		t.Errorf("expected first mean 10, got %f", summary1.BinStats["b"].MeanDiff)
	}
	if math.Abs(summary2.BinStats["b"].MeanDiff+10.0) > 1e-9 {
		t.Errorf("expected second mean -10, got %f", summary2.BinStats["b"].MeanDiff)
	}
}
