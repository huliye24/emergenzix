package ktb

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
)

// Legacy API cannot express a metric direction, preregistered cohort or
// independent external sources. Retain its source signature but fail closed;
// the historical package owns the typed V2 forecast/manifest/paired scoring.
type SampleKey struct {
	Currency                    string
	Start                       int64
	Period, Version, PathDigest string
}
type Sample struct {
	Key    SampleKey
	Scores map[int]float64
}
type Result struct {
	TotalPairs      int
	DiscardReasons  map[string]int
	AvgImprovement  float64
	ExternalReports int
	DailyWinRate    map[SampleKey]float64
}

func CompareSynthScores(samples []Sample, _ map[SampleKey]float64, _ map[SampleKey]int) (Result, error) {
	return Result{DiscardReasons: map[string]int{"explicit_metric_and_cohort_required": len(samples)}}, errors.New("SN50 V2 requires explicit metric and frozen paired cohort")
}

// Independent data-only SN50 receipt wire. KTB cache validators may not
// import historical or strategy. This intentionally verifies only paired
// ledger consistency, not a second evaluator/manifest registry/bootstrap,
// source authentication, external ranking, or market/economic conclusions.
type SN50LedgerKey struct {
	SampleID, Asset, WindowID, DirectionStratum, StateStratum string
	DataSHA, PathSHA                                          string
	DecisionAt, TargetAt, HorizonSeconds                      int64
}
type SN50LedgerStratum struct {
	Asset, WindowID, Direction, MarketState string
	HorizonSeconds                          int64
}
type SN50LedgerCell struct {
	Status, Reason string
	Known          bool
	Score          float64
	DeltaKnown     bool
	Delta          float64
}
type SN50LedgerRow struct {
	Key              SN50LedgerKey
	Primary, Control [8]SN50LedgerCell
}
type SN50LedgerSummary struct {
	Mask, Expected, Scored, Matched int
	MeanKnown                       bool
	MeanDelta                       float64
}
type SN50LedgerGroup struct {
	Stratum                           SN50LedgerStratum
	Expected, Matched, ControlMatched int
	Status, ControlStatus             string
	Primary, Control                  [8]SN50LedgerSummary
	Rows                              []SN50LedgerRow
}
type SN50PairLedger struct {
	Schema, PlanSHA, LogicalExperimentKey, MetricKind, MetricDirection, Status string
	Expected, Matched                                                          int
	Strata                                                                     []SN50LedgerGroup
}
type SN50PairVerification struct {
	Status, Scope, ReceiptSHA, PlanSHA, LogicalExperimentKey string
	Expected, Matched, ControlMatched                        int
}

const sn50LedgerMaxBytes = 1 << 20
const sn50LedgerMaxRows = 64
const sn50LedgerMaxMagnitude = 1e12

func sn50LedgerDigest(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func sn50LedgerID(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for i, c := range []byte(s) {
		alnum := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !alnum && (i == 0 || !(c == '_' || c == '-' || c == '.' || c == ':')) {
			return false
		}
	}
	return true
}
func sn50LedgerBound(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= sn50LedgerMaxMagnitude
}
func sn50LedgerKeyOK(k SN50LedgerKey) bool {
	return sn50LedgerID(k.SampleID) && sn50LedgerID(k.Asset) && sn50LedgerID(k.WindowID) && sn50LedgerID(k.DirectionStratum) && sn50LedgerID(k.StateStratum) &&
		sn50LedgerDigest(k.DataSHA) && sn50LedgerDigest(k.PathSHA) && k.DecisionAt > 0 && k.TargetAt > k.DecisionAt && k.TargetAt <= 253402300799 &&
		k.HorizonSeconds > 0 && k.HorizonSeconds <= 315360000 && k.TargetAt-k.DecisionAt == k.HorizonSeconds
}
func sn50LedgerDirection(metric string) (direction string, binary bool) {
	switch metric {
	case "PRICE_MAPE", "RETURN_ABS_ERROR":
		return "LOWER_IS_BETTER", false
	case "DIRECTION_ACCURACY", "STATE_ACCURACY":
		return "HIGHER_IS_BETTER", true
	default:
		return "", false
	}
}
func sn50LedgerAllKnown(cells [8]SN50LedgerCell, binary bool) (complete, valid bool) {
	complete = true
	for _, c := range cells {
		if !sn50LedgerBound(c.Score) || !sn50LedgerBound(c.Delta) {
			return false, false
		}
		if c.Known {
			if c.Status != "COMPLETE" || c.Reason != "" || c.Score < 0 || binary && (c.Score != 0 && c.Score != 1) {
				return false, false
			}
		} else {
			complete = false
			if c.Score != 0 || len(c.Reason) == 0 || len(c.Reason) > 128 {
				return false, false
			}
			switch c.Status {
			case "UNKNOWN", "PENDING", "INVALID", "FAILED", "MISSING":
			default:
				return false, false
			}
		}
	}
	return complete, true
}
func sn50LedgerMean(sum *big.Rat, n int) (float64, bool) {
	if n == 0 {
		return 0, false
	}
	q := new(big.Rat).Quo(sum, big.NewRat(int64(n), 1))
	f, _ := q.Float64()
	return f, sn50LedgerBound(f) && !(f == 0 && q.Sign() != 0)
}

type sn50LedgerTotals struct {
	scored, matched int
	sum             big.Rat
}

func sn50LedgerCheckPanel(cells [8]SN50LedgerCell, complete bool, direction string, totals *[8]sn50LedgerTotals) bool {
	for i, c := range cells {
		if c.Known {
			totals[i].scored++
		}
		if c.DeltaKnown != complete {
			return false
		}
		if !complete {
			if c.Delta != 0 {
				return false
			}
			continue
		}
		want := c.Score - cells[0].Score
		if direction == "LOWER_IS_BETTER" {
			want = -want
		}
		if c.Delta != want {
			return false
		}
		totals[i].matched++
		totals[i].sum.Add(&totals[i].sum, new(big.Rat).SetFloat64(c.Delta))
	}
	return true
}
func sn50LedgerSummaryOK(xs [8]SN50LedgerSummary, t *[8]sn50LedgerTotals, expected, matched int) bool {
	for i, x := range xs {
		a := &t[i]
		v, known := sn50LedgerMean(&a.sum, a.matched)
		if x.Mask != i || x.Expected != expected || x.Scored != a.scored || x.Matched != a.matched || x.Matched != matched ||
			x.MeanKnown != known || !sn50LedgerBound(x.MeanDelta) || x.MeanDelta != v {
			return false
		}
	}
	return true
}
func sn50LedgerGroupStatus(n, matched int) string {
	if n == matched {
		return "FIXTURE_ONLY"
	}
	return "HOLD"
}

// VerifySN50PairLedger validates the exact bytes against a caller-held
// expected digest, logical experiment key and frozen plan SHA. Canonical
// re-encoding rejects duplicate/unknown/missing fields, alias spellings or
// alternate encodings. The completed result certifies only internal paired
// ledger consistency for this wire, not independent source or KTB execution.
func VerifySN50PairLedger(raw []byte, expectedDigest, expectedPlan, expectedLogicalKey string) (SN50PairVerification, error) {
	fail := func() (SN50PairVerification, error) {
		return SN50PairVerification{}, errors.New("INVALID SN50 pair ledger")
	}
	if len(raw) == 0 || len(raw) > sn50LedgerMaxBytes || !sn50LedgerDigest(expectedDigest) || !sn50LedgerDigest(expectedPlan) || !sn50LedgerDigest(expectedLogicalKey) {
		return fail()
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != expectedDigest {
		return fail()
	}
	var a SN50PairLedger
	if json.Unmarshal(raw, &a) != nil {
		return fail()
	}
	canonical, e := json.Marshal(a)
	if e != nil || !bytes.Equal(raw, canonical) {
		return fail()
	}
	direction, binary := sn50LedgerDirection(a.MetricKind)
	if direction == "" || direction != a.MetricDirection || a.Schema != "sn50.pair-ledger.v2" || a.PlanSHA != expectedPlan ||
		a.LogicalExperimentKey != expectedLogicalKey || a.Expected < 2 || a.Expected > sn50LedgerMaxRows ||
		len(a.Strata) == 0 || len(a.Strata) > a.Expected {
		return fail()
	}
	seenIDs := map[string]bool{}
	seenTimes := map[int64]bool{}
	seenStrata := map[SN50LedgerStratum]bool{}
	var common SN50LedgerKey
	expected, matched, controlMatched := 0, 0, 0
	for _, s := range a.Strata {
		if seenStrata[s.Stratum] || s.Expected < 1 || s.Expected > a.Expected-expected || len(s.Rows) != s.Expected {
			return fail()
		}
		seenStrata[s.Stratum] = true
		var primary, control [8]sn50LedgerTotals
		n, cn := 0, 0
		var previous int64
		for _, r := range s.Rows {
			k := r.Key
			if !sn50LedgerKeyOK(k) || seenIDs[k.SampleID] || seenTimes[k.DecisionAt] || k.DecisionAt <= previous ||
				s.Stratum != (SN50LedgerStratum{k.Asset, k.WindowID, k.DirectionStratum, k.StateStratum, k.HorizonSeconds}) {
				return fail()
			}
			if expected == 0 && previous == 0 {
				common = k
			}
			if k.Asset != common.Asset || k.WindowID != common.WindowID || k.HorizonSeconds != common.HorizonSeconds || k.DataSHA != common.DataSHA {
				return fail()
			}
			previous = k.DecisionAt
			seenIDs[k.SampleID] = true
			seenTimes[k.DecisionAt] = true
			p, pok := sn50LedgerAllKnown(r.Primary, binary)
			c, cok := sn50LedgerAllKnown(r.Control, binary)
			if !pok || !cok {
				return fail()
			}
			c = p && c
			if !sn50LedgerCheckPanel(r.Primary, p, direction, &primary) || !sn50LedgerCheckPanel(r.Control, c, direction, &control) {
				return fail()
			}
			if p {
				n++
			}
			if c {
				cn++
			}
		}
		if s.Matched != n || s.ControlMatched != cn || s.Status != sn50LedgerGroupStatus(s.Expected, n) ||
			s.ControlStatus != sn50LedgerGroupStatus(s.Expected, cn) ||
			!sn50LedgerSummaryOK(s.Primary, &primary, s.Expected, n) || !sn50LedgerSummaryOK(s.Control, &control, s.Expected, cn) {
			return fail()
		}
		expected += s.Expected
		matched += n
		controlMatched += cn
	}
	status := "HOLD"
	if matched == expected && controlMatched == expected {
		status = "FIXTURE_ONLY"
	}
	if expected != a.Expected || matched != a.Matched || a.Status != status {
		return fail()
	}
	return SN50PairVerification{Status: "VERIFIED_PAIR_LEDGER", Scope: "INTERNAL_SYNTHETIC_PAIR_LEDGER_ONLY", ReceiptSHA: expectedDigest, PlanSHA: expectedPlan, LogicalExperimentKey: expectedLogicalKey, Expected: expected, Matched: matched, ControlMatched: controlMatched}, nil
}
