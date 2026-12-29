package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func sn50LedgerTestWire() SN50PairLedger {
	a := SN50PairLedger{Schema: "sn50.pair-ledger.v2", PlanSHA: strings.Repeat("a", 64), LogicalExperimentKey: strings.Repeat("b", 64), MetricKind: "DIRECTION_ACCURACY", MetricDirection: "HIGHER_IS_BETTER", Status: "FIXTURE_ONLY", Expected: 2, Matched: 2}
	s := SN50LedgerGroup{Stratum: SN50LedgerStratum{"BTCUSDT", "window", "BULL", "CALM", 3600}, Expected: 2, Matched: 2, ControlMatched: 2, Status: "FIXTURE_ONLY", ControlStatus: "FIXTURE_ONLY"}
	for mask := 0; mask < 8; mask++ {
		pd, cd := 0., 0.
		if mask > 0 {
			pd, cd = 1, -1
		}
		s.Primary[mask] = SN50LedgerSummary{mask, 2, 2, 2, true, pd}
		s.Control[mask] = SN50LedgerSummary{mask, 2, 2, 2, true, cd}
	}
	for i := 0; i < 2; i++ {
		path := "d"
		if i == 1 {
			path = "e"
		}
		k := SN50LedgerKey{SampleID: fmt.Sprintf("sample.%d", i), Asset: "BTCUSDT", WindowID: "window", DirectionStratum: "BULL", StateStratum: "CALM", DataSHA: strings.Repeat("c", 64), PathSHA: strings.Repeat(path, 64), DecisionAt: 1000 + int64(i)*3600, TargetAt: 4600 + int64(i)*3600, HorizonSeconds: 3600}
		row := SN50LedgerRow{Key: k}
		for mask := 0; mask < 8; mask++ {
			pv, cv, pd, cd := 0., 1., 0., 0.
			if mask > 0 {
				pv, cv, pd, cd = 1, 0, 1, -1
			}
			row.Primary[mask] = SN50LedgerCell{"COMPLETE", "", true, pv, true, pd}
			row.Control[mask] = SN50LedgerCell{"COMPLETE", "", true, cv, true, cd}
		}
		s.Rows = append(s.Rows, row)
	}
	a.Strata = []SN50LedgerGroup{s}
	return a
}
func sn50LedgerTestDigest(raw []byte) string {
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
func sn50VerifyFixture(t *testing.T, a SN50PairLedger, want bool) {
	t.Helper()
	raw, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	r, e := VerifySN50PairLedger(raw, sn50LedgerTestDigest(raw), a.PlanSHA, a.LogicalExperimentKey)
	if want && (e != nil || r.Status != "VERIFIED_PAIR_LEDGER" || r.Scope != "INTERNAL_SYNTHETIC_PAIR_LEDGER_ONLY") {
		t.Fatalf("valid wire rejected %+v %v", r, e)
	}
	if !want && e == nil {
		t.Fatalf("invalid wire accepted %+v", r)
	}
}
func TestCompareSynthScoresLegacyFailClosed(t *testing.T) {
	r, e := CompareSynthScores([]Sample{{Scores: map[int]float64{0: 10, 1: 2}}}, nil, nil)
	if e == nil || r.DiscardReasons["explicit_metric_and_cohort_required"] != 1 || r.TotalPairs != 0 || len(r.DailyWinRate) != 0 {
		t.Fatal("legacy implicit score direction accepted")
	}
}
func TestSN50LedgerGoldenCrossPackageDigestAndCompletePairs(t *testing.T) {
	a := sn50LedgerTestWire()
	raw, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	h := sn50LedgerTestDigest(raw)
	if h != "b0b32071346793a9eaa276cf85419fc66987be3433c966f58025324a431541d4" {
		t.Fatalf("cross-package golden digest mismatch %s", h)
	}
	r, e := VerifySN50PairLedger(raw, h, a.PlanSHA, a.LogicalExperimentKey)
	if e != nil || r.Expected != 2 || r.Matched != 2 || r.ControlMatched != 2 || r.Status != "VERIFIED_PAIR_LEDGER" {
		t.Fatalf("golden wire %+v %v", r, e)
	}
	if _, e = VerifySN50PairLedger(raw, h, strings.Repeat("f", 64), a.LogicalExperimentKey); e == nil {
		t.Fatal("wrong frozen plan accepted")
	}
}
func TestSN50LedgerMissingMaskRetainsDenominator(t *testing.T) {
	a := sn50LedgerTestWire()
	s := &a.Strata[0]
	// A single missing primary mask makes the entire row ineligible in
	// BOTH panels, even though the control forecasts themselves are known.
	s.Rows[0].Primary[7] = SN50LedgerCell{Status: "MISSING", Reason: "ABSENT_MASK_RECEIPT"}
	for i := 0; i < 8; i++ {
		s.Rows[0].Primary[i].DeltaKnown = false
		s.Rows[0].Primary[i].Delta = 0
		s.Rows[0].Control[i].DeltaKnown = false
		s.Rows[0].Control[i].Delta = 0
		s.Primary[i].Matched = 1
		s.Control[i].Matched = 1
	}
	s.Primary[7].Scored = 1
	s.Matched = 1
	s.ControlMatched = 1
	s.Status = "HOLD"
	s.ControlStatus = "HOLD"
	a.Matched = 1
	a.Status = "HOLD"
	sn50VerifyFixture(t, a, true)
	s.Rows[0].Primary[0].DeltaKnown = true
	sn50VerifyFixture(t, a, false)
}
func TestSN50LedgerRejectContradictoryDirectionScoreAndRoster(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*SN50PairLedger)
	}{
		{"metric direction", func(a *SN50PairLedger) { a.MetricDirection = "LOWER_IS_BETTER" }},
		{"wrong delta", func(a *SN50PairLedger) { a.Strata[0].Rows[0].Primary[1].Delta = -1 }},
		{"wrong mean", func(a *SN50PairLedger) { a.Strata[0].Primary[1].MeanDelta = 0 }},
		{"wrong matched", func(a *SN50PairLedger) { a.Strata[0].Matched = 1 }},
		{"duplicate key", func(a *SN50PairLedger) { a.Strata[0].Rows[1].Key = a.Strata[0].Rows[0].Key }},
		{"wrong asset", func(a *SN50PairLedger) { a.Strata[0].Rows[1].Key.Asset = "ETHUSDT" }},
		{"unknown imputed", func(a *SN50PairLedger) {
			a.Strata[0].Rows[0].Primary[1].Status = "UNKNOWN"
			a.Strata[0].Rows[0].Primary[1].Reason = "missing"
			a.Strata[0].Rows[0].Primary[1].Known = false
		}},
		{"negative sentinel", func(a *SN50PairLedger) { a.Strata[0].Rows[0].Primary[1].Score = -1 }},
		{"misaligned stratum", func(a *SN50PairLedger) { a.Strata[0].Rows[0].Key.StateStratum = "OTHER" }},
	} {
		t.Run(tc.name, func(t *testing.T) { a := sn50LedgerTestWire(); tc.mut(&a); sn50VerifyFixture(t, a, false) })
	}
	// A legitimate lower-is-better receipt must reverse the oriented delta.
	a := sn50LedgerTestWire()
	a.MetricKind = "PRICE_MAPE"
	a.MetricDirection = "LOWER_IS_BETTER"
	for i := range a.Strata[0].Rows {
		for m := range a.Strata[0].Rows[i].Primary {
			a.Strata[0].Rows[i].Primary[m].Delta *= -1
			a.Strata[0].Rows[i].Control[m].Delta *= -1
		}
	}
	for m := range a.Strata[0].Primary {
		a.Strata[0].Primary[m].MeanDelta *= -1
		a.Strata[0].Control[m].MeanDelta *= -1
	}
	sn50VerifyFixture(t, a, true)
}
func TestSN50LedgerRejectNoncanonicalAndMalformedWire(t *testing.T) {
	a := sn50LedgerTestWire()
	raw, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{
		append(append([]byte(nil), raw...), []byte(" ")...),
		[]byte(strings.Replace(string(raw), `"Schema":`, `"Schema":"bogus","Schema":`, 1)),
		[]byte(strings.Replace(string(raw), `"Score":1`, `"Score":1e999`, 1)),
		[]byte(strings.Replace(string(raw), `"MeanKnown":true,`, "", 1)),
	} {
		if _, e = VerifySN50PairLedger(bad, sn50LedgerTestDigest(bad), a.PlanSHA, a.LogicalExperimentKey); e == nil {
			t.Fatal("malformed/noncanonical wire accepted")
		}
	}
}
