package historical

import (
	"math"
	"testing"
	"time"
)

// helper timestamp
func c187Time(year int, month time.Month, day, hour, min, sec int) time.Time {
	return time.Date(year, month, day, hour, min, sec, 0, time.UTC)
}

func TestComputeSlippage_BuyFavorable(t *testing.T) {
	op := &Opportunity{
		ID:           "bid1",
		Side:         SideLong,
		ArrivalPrice: 100,
		FillPrice:    99,
		Fee:          0.1,
		ArrivalTS:    c187Time(2022, 1, 1, 10, 0, 0),
		FillTS:       c187Time(2022, 1, 1, 10, 0, 1),
		Outcome:      OutcomeFilled,
	}
	bps, _, ok, err := ComputeSlippage(op)
	if err != nil || !ok {
		t.Fatalf("expected valid slippage, got err=%v ok=%v", err, ok)
	}
	if math.Abs(bps-(-100)) > 1e-6 {
		t.Fatalf("expected -100 bps, got %v", bps)
	}
}

func TestComputeSlippage_BuyAdverse(t *testing.T) {
	op := &Opportunity{ID: "bid2", Side: SideLong, ArrivalPrice: 100, FillPrice: 101, Fee: 0.1, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	bps, _, ok, err := ComputeSlippage(op)
	if err != nil || !ok {
		t.Fatalf("unexpected err %v ok %v", err, ok)
	}
	if math.Abs(bps-100) > 1e-6 {
		t.Fatalf("expected 100 bps got %v", bps)
	}
}

func TestComputeSlippage_SellFavorable(t *testing.T) {
	op := &Opportunity{ID: "sid1", Side: SideShort, ArrivalPrice: 100, FillPrice: 101, Fee: 0.1, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	bps, _, ok, err := ComputeSlippage(op)
	if err != nil || !ok {
		t.Fatalf("unexpected %v %v", err, ok)
	}
	if math.Abs(bps-(-100)) > 1e-6 {
		t.Fatalf("expected -100 bps got %v", bps)
	}
}

func TestComputeSlippage_EqualPrice(t *testing.T) {
	op := &Opportunity{ID: "eq1", Side: SideLong, ArrivalPrice: 100, FillPrice: 100, Fee: 0.0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	bps, _, ok, err := ComputeSlippage(op)
	if err != nil || !ok {
		t.Fatalf("unexpected %v %v", err, ok)
	}
	if math.Abs(bps) > 1e-6 {
		t.Fatalf("expected 0 bps got %v", bps)
	}
}

func TestComputeSlippage_NoFill(t *testing.T) {
	op := &Opportunity{ID: "skip1", Side: SideLong, ArrivalPrice: 100, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeNoFill}
	_, _, ok, err := ComputeSlippage(op)
	if err != nil || ok {
		t.Fatalf("expected no slippage, got err %v ok %v", err, ok)
	}
}

func TestComputeSlippage_Skip(t *testing.T) {
	op := &Opportunity{ID: "skip2", Side: SideLong, ArrivalPrice: 100, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeSkip}
	_, _, ok, err := ComputeSlippage(op)
	if err != nil || ok {
		t.Fatalf("expected no slippage, got err %v ok %v", err, ok)
	}
}

func TestComputeSlippage_InvalidTimestamps(t *testing.T) {
	op := &Opportunity{ID: "badts", Side: SideLong, ArrivalPrice: 100, FillPrice: 101, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 5), FillTS: c187Time(2022, 1, 1, 10, 0, 0), Outcome: OutcomeFilled}
	_, _, _, err := ComputeSlippage(op)
	if err == nil {
		t.Fatalf("expected error for future fill timestamp")
	}
}

func TestComputeSlippage_NonFiniteArrival(t *testing.T) {
	op := &Opportunity{ID: "nan", Side: SideLong, ArrivalPrice: math.NaN(), FillPrice: 101, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	_, _, _, err := ComputeSlippage(op)
	if err == nil {
		t.Fatalf("expected error for NaN arrival")
	}
}

func TestComputeSlippage_Overflow(t *testing.T) {
	op := &Opportunity{ID: "over", Side: SideLong, ArrivalPrice: 0, FillPrice: 1, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	_, _, _, err := ComputeSlippage(op)
	if err == nil {
		t.Fatalf("expected error due to zero arrival")
	}
}

func TestComputeSlippage_NoMutation(t *testing.T) {
	op := &Opportunity{ID: "mut1", Side: SideLong, ArrivalPrice: 100, FillPrice: 101, Fee: 0.2, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	original := *op
	_, _, _, _ = ComputeSlippage(op)
	if op.ID != original.ID || op.Side != original.Side || op.ArrivalPrice != original.ArrivalPrice || op.FillPrice != original.FillPrice || op.Fee != original.Fee {
		t.Fatalf("opportunity mutated during ComputeSlippage")
	}
}

func TestWeightedAvgSlippage(t *testing.T) {
	ops := []*Opportunity{
		{ID: "a", Side: SideLong, ArrivalPrice: 100, FillPrice: 105, Quantity: 10, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled},
		{ID: "b", Side: SideLong, ArrivalPrice: 100, FillPrice: 95, Quantity: 5, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 2), FillTS: c187Time(2022, 1, 1, 10, 0, 3), Outcome: OutcomeFilled},
	}
	avg, ok := WeightedAvgSlippage(ops)
	if !ok {
		t.Fatalf("expected weighted average")
	}
	expected := ((500.0 * 10) + (-500.0 * 5)) / 15.0
	if math.Abs(avg-expected) > 1e-6 {
		t.Fatalf("expected %v got %v", expected, avg)
	}
}

func TestComputeSlippage_UsesArrivalBase(t *testing.T) {
	mid := 102.0
	op := &Opportunity{ID: "mid1", Side: SideLong, ArrivalPrice: 100, EvaluationMidpoint: &mid, FillPrice: 101, Quantity: 1, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	bps, _, ok, err := ComputeSlippage(op)
	if err != nil || !ok {
		t.Fatalf("unexpected err=%v ok=%v", err, ok)
	}
	if math.Abs(bps-100) > 1e-9 {
		t.Fatalf("expected +100 bps from arrival base, got %v", bps)
	}
}
func TestComputeSlippage_RejectsInvalidSideAndOutcome(t *testing.T) {
	base := Opportunity{ID: "bad", Side: Side(2), ArrivalPrice: 100, FillPrice: 101, Quantity: 1, Fee: 0, ArrivalTS: c187Time(2022, 1, 1, 10, 0, 0), FillTS: c187Time(2022, 1, 1, 10, 0, 1), Outcome: OutcomeFilled}
	if _, _, _, err := ComputeSlippage(&base); err == nil {
		t.Fatal("expected invalid side error")
	}
	base.Side = SideLong
	base.Outcome = Outcome(9)
	if _, _, _, err := ComputeSlippage(&base); err == nil {
		t.Fatal("expected invalid outcome error")
	}
	base.Outcome = OutcomeFilled
	base.Fee = math.Inf(1)
	if _, _, _, err := ComputeSlippage(&base); err == nil {
		t.Fatal("expected invalid fee error")
	}
}
