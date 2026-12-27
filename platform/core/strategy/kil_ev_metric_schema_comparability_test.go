package strategy

import (
	"math"
	"testing"
)

func kilev09Metric() KILEV09Metric {
	return KILEV09Metric{ID: "ev.metric.v1", SchemaVersion: "v1", Scope: "cross_section", ICKind: "ic",
		ICIRConvention: "mean_std", Horizon: "24h", Frequency: "4h", Support: 100, Weighting: "equal",
		GrossNet: "net", MDDDenominator: "peak", TurnoverConvention: "one_way", SharpeAnnualization: "sqrt365",
		RiskFreeConvention: "zero", DataID: "d1", WorldID: "w1", SplitID: "oos", CohortID: "c1", CostID: "cost1",
		Receipt: "receipt1", Value: 0.2, Known: true}
}

func TestKILEV09ComparableAndDigestStable(t *testing.T) {
	a, b := kilev09Metric(), kilev09Metric()
	b.Value = 0.35
	c, err := KILEV09Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != KILEV09StatusComparable || !c.HasDelta || math.Abs(c.AllowedDelta-0.15) > 1e-12 {
		t.Fatalf("unexpected comparison: %+v", c)
	}
	if c.SchemaDigest != KILEV09SchemaDigest(a) || c.SchemaDigest == "" {
		t.Fatalf("digest not stable: %+v", c)
	}
}

func TestKILEV09MismatchesRejectComparability(t *testing.T) {
	cases := []struct {
		name   string
		change func(*KILEV09Metric)
	}{
		{"horizon", func(m *KILEV09Metric) { m.Horizon = "12h" }},
		{"cost", func(m *KILEV09Metric) { m.CostID = "cost2" }},
		{"frequency", func(m *KILEV09Metric) { m.Frequency = "1d" }},
		{"gross_net", func(m *KILEV09Metric) { m.GrossNet = "gross" }},
		{"annualization", func(m *KILEV09Metric) { m.SharpeAnnualization = "sqrt4h" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := kilev09Metric()
			tc.change(&b)
			c, err := KILEV09Compare(kilev09Metric(), b)
			if err != nil {
				t.Fatal(err)
			}
			if c.Status != KILEV09StatusIncompatible || c.HasDelta {
				t.Fatalf("must be incompatible: %+v", c)
			}
		})
	}
}

func TestKILEV09MissingSupportIsUnknownNotZero(t *testing.T) {
	b := kilev09Metric()
	b.Support = 0
	c, err := KILEV09Compare(kilev09Metric(), b)
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != KILEV09StatusUnknown || c.HasDelta {
		t.Fatalf("missing support must be UNKNOWN, not zero: %+v", c)
	}
}

func TestKILEV09NegativeBaselineAndIncompleteSchema(t *testing.T) {
	a, b := kilev09Metric(), kilev09Metric()
	a.Value, b.Value = -0.4, -0.1
	c, err := KILEV09Compare(a, b)
	if err != nil || c.Status != KILEV09StatusComparable || c.AllowedDelta <= 0 {
		t.Fatalf("negative baseline should still compare: %+v err=%v", c, err)
	}
	bad := kilev09Metric()
	bad.SchemaVersion = ""
	if _, err := KILEV09Compare(bad, kilev09Metric()); err == nil {
		t.Fatal("incomplete schema must be invalid")
	}
}
