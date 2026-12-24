package historical

import (
	"reflect"
	"testing"
	"time"
)

func c323Sample(symbol, tf string, f Consensus323DataFeature, status Consensus323DataStatus, age time.Duration, asOf time.Time) Consensus323DataSample {
	return Consensus323DataSample{
		Symbol: symbol, Timeframe: tf, Feature: f, Status: status,
		Source: "public-fixture", LastClosedAt: asOf.Add(-age),
	}
}

func c323AllSamples(asOf time.Time) []Consensus323DataSample {
	reqs := Consensus323DataDefaultETHShortRequirements()
	out := make([]Consensus323DataSample, 0, len(reqs))
	for _, r := range reqs {
		out = append(out, c323Sample(r.Symbol, r.Timeframe, r.Feature, Consensus323DataAvailable, time.Minute, asOf))
	}
	return out
}

func TestConsensus323DataETHShortComplete(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	report := Consensus323DataAudit(Consensus323DataDefaultETHShortRequirements(), c323AllSamples(asOf), asOf, time.Hour)
	if !report.Complete {
		t.Fatalf("expected complete, reasons=%v", report.Reasons)
	}
	if report.Counts[Consensus323DataAvailable] != len(Consensus323DataDefaultETHShortRequirements()) {
		t.Fatalf("available count=%d", report.Counts[Consensus323DataAvailable])
	}
	for _, row := range report.Rows {
		if row.Status != Consensus323DataAvailable {
			t.Fatalf("row %+v not available", row)
		}
	}
}

func TestConsensus323DataMissingAndNoSubstitution(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	reqs := []Consensus323DataRequirement{
		{Symbol: "ETHUSDT", Timeframe: "15m", Feature: Consensus323DataOHLCV, Required: true},
		{Symbol: "ETHUSDT", Timeframe: "1h", Feature: Consensus323DataOHLCV, Required: true},
	}
	samples := []Consensus323DataSample{
		c323Sample("BTCUSDT", "15m", Consensus323DataOHLCV, Consensus323DataAvailable, time.Minute, asOf),
		c323Sample("ETHUSDT", "4h", Consensus323DataOHLCV, Consensus323DataAvailable, time.Minute, asOf),
	}
	report := Consensus323DataAudit(reqs, samples, asOf, time.Hour)
	if report.Complete {
		t.Fatal("must not substitute BTC or 4h for ETH 15m/1h")
	}
	if report.Counts[Consensus323DataMissing] != 2 {
		t.Fatalf("missing=%d rows=%+v reasons=%v", report.Counts[Consensus323DataMissing], report.Rows, report.Reasons)
	}
}

func TestConsensus323DataStatusPrecedence(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	reqs := []Consensus323DataRequirement{{Symbol: "ETHUSDT", Timeframe: "1h", Feature: Consensus323DataFunding, Required: true}}
	cases := []struct {
		name string
		s    Consensus323DataSample
		want Consensus323DataStatus
	}{
		{"stale", c323Sample("ETHUSDT", "1h", Consensus323DataFunding, Consensus323DataAvailable, 2*time.Hour, asOf), Consensus323DataStale},
		{"partial", c323Sample("ETHUSDT", "1h", Consensus323DataFunding, Consensus323DataPartial, time.Minute, asOf), Consensus323DataPartial},
		{"reported stale", c323Sample("ETHUSDT", "1h", Consensus323DataFunding, Consensus323DataStale, time.Minute, asOf), Consensus323DataStale},
		{"future", c323Sample("ETHUSDT", "1h", Consensus323DataFunding, Consensus323DataAvailable, -time.Minute, asOf), Consensus323DataUnknown},
		{"missing status", c323Sample("ETHUSDT", "1h", Consensus323DataFunding, Consensus323DataMissing, time.Minute, asOf), Consensus323DataMissing},
		{"missing source", Consensus323DataSample{Symbol: "ETHUSDT", Timeframe: "1h", Feature: Consensus323DataFunding, Status: Consensus323DataAvailable, LastClosedAt: asOf.Add(-time.Minute)}, Consensus323DataUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := Consensus323DataAudit(reqs, []Consensus323DataSample{tc.s}, asOf, time.Hour)
			if len(report.Rows) != 1 || report.Rows[0].Status != tc.want {
				t.Fatalf("status=%+v want=%s reasons=%v", report.Rows, tc.want, report.Reasons)
			}
			if report.Complete {
				t.Fatal("non-available row must not complete")
			}
		})
	}
}

func TestConsensus323DataConflictsAndInvalidSamples(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	req := []Consensus323DataRequirement{{Symbol: "ETHUSDT", Timeframe: "15m", Feature: Consensus323DataOHLCV, Required: true}}
	good := c323Sample("ETHUSDT", "15m", Consensus323DataOHLCV, Consensus323DataAvailable, time.Minute, asOf)
	conflict := good
	conflict.Status = Consensus323DataPartial
	report := Consensus323DataAudit(req, []Consensus323DataSample{good, conflict}, asOf, time.Hour)
	if report.Rows[0].Status != Consensus323DataUnknown || report.Complete {
		t.Fatalf("conflict should be UNKNOWN: %+v", report)
	}
	bad := Consensus323DataSample{Symbol: "ETHUSDT", Timeframe: "2m", Feature: Consensus323DataOHLCV, Status: Consensus323DataAvailable, Source: "x", LastClosedAt: asOf.Add(-time.Minute)}
	report = Consensus323DataAudit(req, []Consensus323DataSample{bad}, asOf, time.Hour)
	if report.Rows[0].Status != Consensus323DataMissing || len(report.Reasons) == 0 {
		t.Fatalf("unsupported timeframe sample must be rejected and leave requirement missing: %+v", report)
	}
	badFeature := req[0]
	badFeature.Feature = Consensus323DataFeature("account_balance")
	report = Consensus323DataAudit([]Consensus323DataRequirement{badFeature}, nil, asOf, time.Hour)
	if report.Rows[0].Status != Consensus323DataUnknown || report.Complete {
		t.Fatalf("unsupported feature must be rejected: %+v", report)
	}
}

func TestConsensus323DataOrderIndependenceAndNoMutation(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	reqs := Consensus323DataDefaultETHShortRequirements()
	samples := c323AllSamples(asOf)
	rev := append([]Consensus323DataSample(nil), samples...)
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	snapshotReqs := append([]Consensus323DataRequirement(nil), reqs...)
	snapshotSamples := append([]Consensus323DataSample(nil), samples...)
	a := Consensus323DataAudit(reqs, samples, asOf, time.Hour)
	b := Consensus323DataAudit(reqs, rev, asOf, time.Hour)
	if !reflect.DeepEqual(a.Rows, b.Rows) || a.Complete != b.Complete || !reflect.DeepEqual(a.Reasons, b.Reasons) {
		t.Fatalf("order changed report: %+v vs %+v", a, b)
	}
	if !reflect.DeepEqual(reqs, snapshotReqs) || !reflect.DeepEqual(samples, snapshotSamples) {
		t.Fatal("audit mutated inputs")
	}
}

func TestConsensus323DataEmptyAndInvalidCutoff(t *testing.T) {
	asOf := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	report := Consensus323DataAudit(nil, nil, asOf, time.Hour)
	if report.Complete || len(report.Reasons) == 0 {
		t.Fatalf("empty requirements must not be complete: %+v", report)
	}
	report = Consensus323DataAudit(Consensus323DataDefaultETHShortRequirements(), nil, time.Time{}, time.Hour)
	if report.Complete || len(report.Reasons) == 0 {
		t.Fatalf("zero cutoff must not be complete: %+v", report)
	}
	report = Consensus323DataAudit(Consensus323DataDefaultETHShortRequirements(), nil, asOf, 0)
	if report.Complete || len(report.Reasons) == 0 {
		t.Fatalf("zero max age must not be complete: %+v", report)
	}
}
