package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c294Fixture() (C294Plan, []C294TrainingRow) {
	id := C294Identity{C294Scope, "synthetic", "v1", "regime-v1", "BTC", "fixture", "cost-v1", "BP_FIXED_SYNTHETIC_NOTIONAL"}
	p := C294Plan{Identity: id, TrainStart: 1, TrainEnd: 8, TrainCutoff: 9, FrozenAt: 9, DevStart: 10, DevEnd: 20, StepMillis: 1, BlockBars: 3, JumpAbsGrossBP: 25, Regimes: []string{"TREND", "RANGE", "OTHER"},
		Requests: []C294Request{{"a", "TREND", 1, 10, 10}, {"b", "RANGE", 2, 11, 11}}}
	vals := []int64{-5, -7, -50, 20, 30, 0, 3}
	reg := []string{"TREND", "TREND", "TREND", "RANGE", "RANGE", "RANGE", "TREND"}
	var rows []C294TrainingRow
	for i, v := range vals {
		at := int64(i + 1)
		r := C294TrainingRow{Identity: id, At: at, StateAvailableAt: at, OutcomeAvailableAt: at + 1, Regime: reg[i], Status: "FILLED", Direction: "LONG", GrossKnown: true, CostKnown: true, GrossBP: v, FeeBP: 1, SpreadBP: 1, SlippageBP: 1, FundingBP: -1}
		if i == 2 {
			r.Status = "FAILED"
			r.FailureCostBP = 3
			r.Direction = "SHORT"
		}
		if i == 5 {
			r.Status = "NO_FILL"
			r.Direction = ""
			r.GrossBP = 0
			r.FeeBP = 0
			r.SpreadBP = 0
			r.SlippageBP = 0
			r.FundingBP = 0
		}
		rows = append(rows, r)
	}
	return p, rows
}
func TestC294ConditionalContiguousReference(t *testing.T) {
	p, rows := c294Fixture()
	before := append([]C294TrainingRow(nil), rows...)
	r, e := AuditC294(p, rows)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.ActualVerified || r.ExpectedTrainSlots != 7 || r.ObservedTrainSlots != 7 || r.ExpectedStarts != 5 || r.EligibleStarts != 5 || r.UnavailableStarts != 0 || r.PairedKnown != 2 || !r.FullKnown || !reflect.DeepEqual(before, rows) {
		t.Fatal(r, e)
	}
	for i, q := range p.Requests {
		got := r.Results[i]
		universe := []int64{1, 2, 3, 4, 5}
		conditional := []int64{}
		for _, a := range universe {
			if rows[a-1].Regime == q.Regime {
				conditional = append(conditional, a)
			}
		}
		if got.ConditionalStarts != len(conditional) || got.Conditional.StartAt != conditional[c294Word(q.Seed)%uint64(len(conditional))] ||
			got.Unconditional.StartAt != universe[c294Word(q.Seed)%uint64(len(universe))] || !got.PairedKnown || got.NoTrade.FullNetBP != 0 || got.NoTrade.Flat != 3 {
			t.Fatal(got)
		}
		for _, path := range []C294Path{got.Conditional, got.Unconditional} {
			sum, peak, dd, worst := int64(0), int64(0), int64(0), int64(math.MaxInt64)
			neg, run, long, jumps, fail, no := 0, 0, 0, 0, 0, 0
			for j, s := range path.Steps {
				row := rows[int(path.StartAt)-1+j]
				want := row.GrossBP - row.FeeBP - row.SpreadBP - row.SlippageBP - row.FundingBP - row.FailureCostBP
				if s.TrainAt != path.StartAt+int64(j) || s.NetBP != want || s.Regime != row.Regime || s.Direction != row.Direction {
					t.Fatal(s, row)
				}
				sum += want
				if sum > peak {
					peak = sum
				}
				if peak-sum > dd {
					dd = peak - sum
				}
				if want < worst {
					worst = want
				}
				if want < 0 {
					neg++
					run++
					if run > long {
						long = run
					}
				} else {
					run = 0
				}
				if row.GrossBP >= p.JumpAbsGrossBP || row.GrossBP <= -p.JumpAbsGrossBP {
					jumps++
				}
				if row.Status == "FAILED" {
					fail++
				}
				if row.Status == "NO_FILL" {
					no++
				}
			}
			if path.FullNetBP != sum || path.ClosedStepDrawdownBP != dd || path.WorstNetBP != worst || path.TailSumBP != worst || path.TailCount != 1 || path.Negative != neg || path.LongestKnownLossRun != long || path.JumpCount != jumps || path.Failed != fail || path.NoFill != no {
				t.Fatal(path)
			}
		}
		if got.DifferenceBP != got.Conditional.FullNetBP-got.Unconditional.FullNetBP {
			t.Fatal(got)
		}
	}
	again, e := AuditC294(p, rows)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
}
func TestC294ContinuousLossExtremeAndUnknownPayload(t *testing.T) {
	p, rows := c294Fixture()
	p.BlockBars = 3
	p.TrainEnd = 4
	p.TrainCutoff = 4
	p.FrozenAt = 4
	p.DevStart = 5
	p.Requests = []C294Request{{"only", "TREND", 0, 5, 5}}
	rows = rows[:3]
	r, e := AuditC294(p, rows)
	if e != nil || r.Results[0].Conditional.LongestKnownLossRun != 3 || r.Results[0].Conditional.JumpCount != 1 || r.Results[0].Conditional.Failed != 1 || r.Results[0].Conditional.FullNetBP != -71 || r.Results[0].Conditional.ClosedStepDrawdownBP != 71 {
		t.Fatal(r, e)
	}
	rows[1].CostKnown = false
	rows[1].FeeBP = 0
	rows[1].SpreadBP = 0
	rows[1].SlippageBP = 0
	rows[1].FundingBP = 0
	r, e = AuditC294(p, rows)
	if e != nil || r.EligibleStarts != 1 || r.PairedKnown != 0 || r.Results[0].Conditional.FullKnown || r.Results[0].Conditional.Unknown != 1 || r.Results[0].Conditional.LongestKnownLossRun != 1 || r.Results[0].Conditional.TailCount != 0 {
		t.Fatal(r, e)
	}
	rows[1].OutcomeAvailableAt = 5
	rows[1].GrossBP = math.MaxInt64 // after cutoff payload ignored
	r, e = AuditC294(p, rows)
	if e != nil || r.LateTrainSlots != 1 || r.MissingTrainSlots != 1 || r.EligibleStarts != 0 || r.Results[0].Conditional.Observed != 0 || r.Status != "UNKNOWN_INCOMPLETE_BLOCK_EVIDENCE" {
		t.Fatal(r, e)
	}
}
func TestC294NoRegimeMissingAndBoundaries(t *testing.T) {
	p, rows := c294Fixture()
	p.Requests[0].Regime = "OTHER"
	r, e := AuditC294(p, rows)
	if e != nil || r.Results[0].ConditionalStarts != 0 || r.Results[0].Conditional.Status != "UNKNOWN" || r.Results[0].PairedKnown || !r.Results[0].Unconditional.FullKnown {
		t.Fatal(r, e)
	}
	p, rows = c294Fixture()
	rows = append(rows[:2], rows[3:]...)
	r, e = AuditC294(p, rows)
	if e != nil || r.ExpectedStarts != 5 || r.EligibleStarts != 2 || r.UnavailableStarts != 3 || r.MissingTrainSlots != 1 || r.Status != "UNKNOWN_INCOMPLETE_BLOCK_EVIDENCE" {
		t.Fatal(r, e)
	}
	for _, x := range r.Results {
		for _, path := range []C294Path{x.Conditional, x.Unconditional} {
			if path.Observed > 0 && path.StartAt < 4 {
				t.Fatal("gap crossed", path)
			}
		}
	}
}
func TestC294InvalidNoPartialAndLegacy(t *testing.T) {
	if SimulateC294(12, 3) != nil {
		t.Fatal("legacy unbound")
	}
	for _, alter := range []func(*C294Plan, []C294TrainingRow){
		func(p *C294Plan, r []C294TrainingRow) { p.DevStart = p.TrainCutoff },
		func(p *C294Plan, r []C294TrainingRow) { p.TrainEnd = math.MaxInt64 },
		func(p *C294Plan, r []C294TrainingRow) { p.Identity.Scope = "REAL" },
		func(p *C294Plan, r []C294TrainingRow) { p.Requests[1].Seed = p.Requests[0].Seed },
		func(p *C294Plan, r []C294TrainingRow) { p.Requests[0].StateAvailableAt = p.Requests[0].DecisionAt + 1 },
		func(p *C294Plan, r []C294TrainingRow) { r[0].Identity.Instrument = "other" },
		func(p *C294Plan, r []C294TrainingRow) { r[1] = r[0] },
		func(p *C294Plan, r []C294TrainingRow) { r[0].OutcomeAvailableAt = r[0].At },
		func(p *C294Plan, r []C294TrainingRow) { r[0].SlippageBP = -1 },
		func(p *C294Plan, r []C294TrainingRow) { r[0].GrossBP = math.MaxInt64 },
		func(p *C294Plan, r []C294TrainingRow) { r[0].Status = "UNKNOWN" },
	} {
		p, r := c294Fixture()
		alter(&p, r)
		if got, e := AuditC294(p, r); e == nil || got.Status != "INVALID" || got.Results != nil {
			t.Fatal(got, e)
		}
	}
}

func TestC294CompleteBlockCensusCannotHideUnselectedUnknown(t *testing.T) {
	p, r := c294Fixture()
	p.BlockBars = 1
	p.TrainEnd = 4
	p.TrainCutoff = 4
	p.FrozenAt = 4
	p.DevStart = 5
	p.Requests = []C294Request{{"review", "TREND", 0, 5, 5}}
	for c294Word(p.Requests[0].Seed)%3 == 2 {
		p.Requests[0].Seed++
	}
	r = r[:3]
	r[2] = C294TrainingRow{Identity: p.Identity, At: 3, StateAvailableAt: 3, OutcomeAvailableAt: 4, Regime: "TREND", Status: "UNKNOWN"}
	got, e := AuditC294(p, r)
	if e != nil || got.EligibleStarts != 3 || got.NetCompleteStarts != 2 || got.NetUnknownStarts != 1 || got.UnavailableStarts != 0 ||
		got.PairedKnown != 1 || got.FullKnown || got.Status != "UNKNOWN_INCOMPLETE_BLOCK_EVIDENCE" ||
		got.Results[0].ConditionalStarts != 3 || got.Results[0].ConditionalNetCompleteStarts != 2 || got.Results[0].ConditionalNetUnknownStarts != 1 {
		t.Fatal(got, e)
	}
	// A block with a received fill but unknown cost also remains eligible,
	// not silently filtered out of its conditional universe.
	r[2] = r[1]
	r[2].At = 3
	r[2].StateAvailableAt = 3
	r[2].OutcomeAvailableAt = 4
	r[2].CostKnown = false
	r[2].FeeBP = 0
	r[2].SpreadBP = 0
	r[2].SlippageBP = 0
	r[2].FundingBP = 0
	got, e = AuditC294(p, r)
	if e != nil || got.EligibleStarts != 3 || got.NetUnknownStarts != 1 || got.FullKnown {
		t.Fatal(got, e)
	}
	r[2].CostKnown = true
	got, e = AuditC294(p, r)
	if e != nil || got.NetCompleteStarts != 3 || got.NetUnknownStarts != 0 || !got.FullKnown {
		t.Fatal(got, e)
	}
}
func TestC294NoPositionRequiresKnownZeroReceipt(t *testing.T) {
	p, _ := c294Fixture()
	p.BlockBars = 1
	p.TrainEnd = 2
	p.TrainCutoff = 2
	p.FrozenAt = 2
	p.DevStart = 3
	p.Requests = []C294Request{{"review", "TREND", 1, 3, 3}}
	for _, status := range []string{"FLAT", "NO_FILL"} {
		for _, flags := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			rows := []C294TrainingRow{{Identity: p.Identity, At: 1, StateAvailableAt: 1, OutcomeAvailableAt: 2, Regime: "TREND", Status: status, GrossKnown: flags[0], CostKnown: flags[1]}}
			got, e := AuditC294(p, rows)
			want := flags[0] && flags[1]
			if e != nil || got.EligibleStarts != 1 || got.FullKnown != want || got.Results[0].Conditional.FullKnown != want || got.Results[0].Conditional.Steps[0].GrossKnown != flags[0] {
				t.Fatal(status, flags, got, e)
			}
			if want && got.NetCompleteStarts != 1 || !want && got.NetUnknownStarts != 1 {
				t.Fatal(status, flags, got)
			}
		}
	}
}
