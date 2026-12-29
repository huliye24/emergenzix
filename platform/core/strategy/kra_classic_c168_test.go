package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func c168Fixture() (C168Plan, []KRAEX07ArmReceipt, []C168ArmEvidence) {
	start := time.UnixMilli(1700000000000).UTC()
	end := start.Add(3 * time.Minute)
	budget := ArmMetadata{World: "SYNTH-WORLD", Cohort: "DEV1", InitialCapital: 100000, Currency: "SYNTH-QUOTE", FixedNotional: 1000, RiskBudget: 100, Leverage: 1, MarginMode: "SYNTHETIC"}
	m := KRAEX07Manifest{ExperimentID: "C168", CompletenessEvidenceID: "SYNTH-CENSUS", WorldID: budget.World, WorldManifestSHA256: "SYNTH-WORLD-MANIFEST",
		DataSnapshotID: "SYNTH-GRID", WindowStartUTC: start, WindowEndUTC: end, CostModelID: "COST-V1", EvaluationSchemaID: "SYNTH-BP-PATH",
		Seeds: []uint64{7}, FixtureIDs: []string{"FIX-A"}, Attempt: 1, Source: "SYNTH-FIXTURE", AvailableAtUTC: start.Add(-time.Minute)}
	ids := C168ArmIDs()
	for i, id := range ids {
		role := KRAEX07RoleBaseline
		if i == 0 {
			role = KRAEX07RoleCandidate
		}
		m.Arms = append(m.Arms, KRAEX07ArmSpec{ArmID: id, Role: role})
	}
	p := C168Plan{Scope: C168Mode, Unit: C168Unit, DatasetVersion: "SYNTH-V1", SplitID: "DEV1", Manifest: m, CommonBudget: budget,
		Versions: [4]string{"HYP-V1", "BH-V1", "RSI-V1", "TR-V1"}, StepMillis: 60000, Cutoff: end.Add(time.Minute)}
	p.PlanSHA = C168PlanDigest(p)
	gross := [4][3]int64{{100, -200, 0}, {10, 20, -10}, {0, 0, 0}, {50, -20, 30}}
	r := make([]KRAEX07ArmReceipt, 0, 4)
	e := make([]C168ArmEvidence, 0, 4)
	for i, id := range ids {
		a := C168ArmEvidence{ArmID: id, Version: p.Versions[i], PlanSHA: p.PlanSHA, Budget: budget}
		for j, v := range gross[i] {
			at := start.Add(time.Duration(j+1) * time.Minute)
			x := C168Slot{End: at, AvailableAt: at, Status: "FILLED", Direction: "LONG", GrossKnown: true, CostKnown: true, RiskKnown: true, GrossBP: v, RiskUsedBP: 50}
			if i == 0 && j == 0 {
				x.FeeBP = 10
			}
			if i == 0 && j == 1 {
				x.Status = "FAILED"
				x.Direction = "SHORT"
				x.FailureCostBP = 10
			}
			if v == 0 {
				x.Status = "FLAT"
				if i == 0 {
					x.Status = "NO_FILL"
				}
				x.Direction = ""
				x.RiskUsedBP = 0
			}
			a.Slots = append(a.Slots, x)
		}
		e = append(e, a)
		r = append(r, KRAEX07ArmReceipt{ReceiptID: id + "-R", ArmID: id, WorldID: m.WorldID, WorldManifestSHA256: m.WorldManifestSHA256, Seed: 7, FixtureID: "FIX-A",
			DataSnapshotID: m.DataSnapshotID, WindowStartUTC: start, WindowEndUTC: end, CostModelID: m.CostModelID, EvaluationSchemaID: m.EvaluationSchemaID,
			Attempt: 1, Status: KRAEX07OutcomeComplete, OutcomeDigest: C168EvidenceDigest(a), ObservedThroughUTC: end, Source: "SYNTH-RECEIPT", AvailableAtUTC: end})
	}
	return p, r, e
}
func TestC168ReferenceNegativeResult(t *testing.T) {
	p, r, e := c168Fixture()
	before := C168EvidenceDigest(e[0])
	a, err := C168Compare(p, r, e)
	if err != nil || a.Status != "SYNTHETIC_PAIRED_DIAGNOSTIC_ONLY" || a.ActualVerified || a.TradingPermitted {
		t.Fatalf("%+v %v", a, err)
	}
	x := a.Arms[0]
	if !x.MetricsKnown || x.Expected != 3 || x.Observed != 3 || x.NetKnown != 3 || x.RiskKnown != 3 || x.Failed != 1 || x.NoFill != 1 || x.NetBP != -120 || x.ClosedStepDrawdownBP != 210 || x.WorstNetBP != -210 || x.TailCount != 1 || x.TailSumBP != -210 {
		t.Fatalf("reference: %+v", x)
	}
	if a.Arms[1].NetBP != 20 || a.Arms[2].NetBP != 0 || a.Arms[3].NetBP != 60 || a.Contrasts[0].NetDeltaBP != -140 || a.Contrasts[1].NetDeltaBP != -120 || a.Contrasts[2].NetDeltaBP != -180 {
		t.Fatalf("negative result discarded: %+v %+v", a.Arms, a.Contrasts)
	}
	// Receipt/path-list order does not select a winner. Results and original digests remain equal.
	b, err := C168Compare(p, []KRAEX07ArmReceipt{r[3], r[2], r[1], r[0]}, []C168ArmEvidence{e[3], e[2], e[1], e[0]})
	if err != nil || !reflect.DeepEqual(a, b) || before != C168EvidenceDigest(e[0]) {
		t.Fatal("non-determinism or mutation")
	}
}
func TestC168FailureAndMissingNoSubsetComparison(t *testing.T) {
	for _, mode := range []string{"absent", "failed", "missing-path", "missing-slot", "unknown-risk", "unknown-cost", "late-receipt", "late-slot"} {
		t.Run(mode, func(t *testing.T) {
			p, r, e := c168Fixture()
			switch mode {
			case "absent":
				r = r[:3]
			case "failed":
				r[3].Status = KRAEX07OutcomeFailed
			case "missing-path":
				e = e[:3]
			case "missing-slot":
				e[3].Slots = e[3].Slots[:2]
				r[3].OutcomeDigest = C168EvidenceDigest(e[3])
			case "unknown-risk":
				e[3].Slots[0].RiskKnown = false
				e[3].Slots[0].RiskUsedBP = 0
				r[3].OutcomeDigest = C168EvidenceDigest(e[3])
			case "unknown-cost":
				e[3].Slots[0].CostKnown = false
				r[3].OutcomeDigest = C168EvidenceDigest(e[3])
			case "late-receipt":
				r[3].AvailableAtUTC = p.Cutoff.Add(time.Millisecond)
			case "late-slot":
				e[3].Slots[0].AvailableAt = p.Cutoff.Add(time.Millisecond)
				r[3].OutcomeDigest = C168EvidenceDigest(e[3])
			}
			a, err := C168Compare(p, r, e)
			if err != nil || a.Status != "UNKNOWN_INCOMPLETE_SYNTHETIC_EVIDENCE" || len(a.Arms) != 4 || a.Arms[3].Expected != 3 || a.Arms[3].MetricsKnown || a.Contrasts[0].Known || a.Contrasts[1].Known || a.Contrasts[2].Known {
				t.Fatalf("expected retained UNKNOWN: %+v %v", a, err)
			}
		})
	}
}
func TestC168InvalidParityAndBoundaries(t *testing.T) {
	for _, mode := range []string{"risk-cap", "unequal-budget", "nonfinite", "wrong-cost", "wrong-window", "unknown-arm", "duplicate", "changed-digest", "wrong-train-version", "time-conflict", "nonzero-unknown", "unfilled-cost", "wrong-frozen-plan", "overnight-unit", "duplicate-slot", "too-early-receipt", "future-claim", "empty"} {
		t.Run(mode, func(t *testing.T) {
			p, r, e := c168Fixture()
			switch mode {
			case "risk-cap":
				e[0].Slots[0].RiskUsedBP = 101
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "unequal-budget":
				e[0].Budget.RiskBudget = 101
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "nonfinite":
				e[0].Budget.Leverage = math.NaN()
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "wrong-cost":
				r[0].CostModelID = "DIFFERENT"
			case "wrong-window":
				r[0].WindowStartUTC = r[0].WindowStartUTC.Add(time.Millisecond)
			case "unknown-arm":
				r[0].ArmID = "NOT-PREREGISTERED"
			case "duplicate":
				r[3] = r[0]
			case "changed-digest":
				e[0].Slots[0].GrossBP++
			case "wrong-train-version":
				e[0].Version = "TUNED"
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "time-conflict":
				e[0].Slots[0].AvailableAt = e[0].Slots[0].End.Add(-time.Millisecond)
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "nonzero-unknown":
				e[0].Slots[0].GrossKnown = false
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "unfilled-cost":
				e[0].Slots[2].FeeBP = 5
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "wrong-frozen-plan":
				p.DatasetVersion = "DIFFERENT"
			case "overnight-unit":
				p.Unit = "DECIMAL"
				p.PlanSHA = C168PlanDigest(p)
			case "duplicate-slot":
				e[0].Slots[1] = e[0].Slots[0]
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
			case "too-early-receipt":
				r[0].AvailableAtUTC = r[0].WindowEndUTC.Add(-time.Millisecond)
			case "future-claim":
				r[0].ObservedThroughUTC = r[0].WindowEndUTC.Add(time.Millisecond)
			case "empty":
				p = C168Plan{}
				r = nil
				e = nil
			}
			a, err := C168Compare(p, r, e)
			if err == nil || a.Status != "INVALID" || a.ActualVerified || a.TradingPermitted {
				t.Fatalf("unexpected valid: %+v %v", a, err)
			}
		})
	}
}

func TestC168ReceiptObservedThrough(t *testing.T) {
	for _, status := range []KRAEX07OutcomeStatus{KRAEX07OutcomeFailed, KRAEX07OutcomeMissing} {
		for _, zero := range []bool{false, true} {
			name := string(status) + "/partial"
			if zero {
				name = string(status) + "/zero"
			}
			t.Run(name+"/conflicting-visible-rows", func(t *testing.T) {
				p, r, e := c168Fixture()
				r[0].Status = status
				r[0].ObservedThroughUTC = p.Manifest.WindowStartUTC.Add(time.Minute)
				if zero {
					r[0].ObservedThroughUTC = time.Time{}
				}
				// Digest still matches the full declared path. It cannot prove
				// observations in slots the receipt declares unobserved.
				a, err := C168Compare(p, r, e)
				if err == nil || a.Status != "INVALID" {
					t.Fatalf("claimed unobserved slots admitted: %+v %v", a.Arms, err)
				}
			})
			t.Run(name+"/honest-incomplete", func(t *testing.T) {
				p, r, e := c168Fixture()
				r[0].Status = status
				r[0].ObservedThroughUTC = p.Manifest.WindowStartUTC.Add(time.Minute)
				want := 1
				if zero {
					r[0].ObservedThroughUTC = time.Time{}
					want = 0
				}
				e[0].Slots = e[0].Slots[:want]
				r[0].OutcomeDigest = C168EvidenceDigest(e[0])
				a, err := C168Compare(p, r, e)
				if err != nil || a.Status != "UNKNOWN_INCOMPLETE_SYNTHETIC_EVIDENCE" ||
					a.Arms[0].MetricsKnown || a.Arms[0].Expected != 3 ||
					a.Arms[0].Observed != want || a.Arms[0].Missing != 3-want ||
					a.Arms[0].RiskKnown != want || a.Arms[0].NetKnown != want ||
					a.Contrasts[0].Known {
					t.Fatalf("honest partial path not retained as unknown: %+v %v", a, err)
				}
			})
		}
	}
}
