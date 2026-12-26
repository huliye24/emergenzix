package historical

import (
	"errors"
	"math"
	"time"
)

// Side represents the trade direction.
// SideLong (1) expects fill price <= arrival for favorable pricing.
// SideShort (-1) expects fill price >= arrival for favorable pricing.
// The sign is used directly in slippage calculation.
type Side int

const (
	SideLong  Side = 1
	SideShort Side = -1
)

// Outcome represents the state of a hypothetical execution.
// OutcomeFilled indicates the order would have executed.
// OutcomeNoFill indicates an execution failure.
// OutcomeSkip indicates the order was not considered.
type Outcome int

const (
	OutcomeFilled Outcome = iota
	OutcomeNoFill
	OutcomeSkip
)

// Opportunity packages all attributes needed to evaluate slippage.
// It intentionally contains only scalar fields and simple pointers for optional data.
// All fields are exported for ease of use in tests.
//
// ID  uniquely identifies the opportunity. Mutations to ID are prohibited.
// Side  length direction to apply the appropriate slippage sign.
// ArrivalPrice is the price recorded at the time the order is created.
// EvaluationMidpoint is an optional diagnostic; slippage always uses ArrivalPrice as its base.
// Quantity is the executed quantity; used for weighted aggregations.
// FillPrice is the hypothetically executed price.
// Fee is the cost associated with the execution, separate from slippage.
// ArrivalTS and FillTS must satisfy ArrivalTS <= FillTS.
// Outcome indicates the simulated execution status.
// PostObservationMarkMove is not used in current implementation but reserved for future.
type Opportunity struct {
	ID                      string
	Side                    Side
	ArrivalPrice            float64
	EvaluationMidpoint      *float64
	Quantity                float64
	FillPrice               float64
	Fee                     float64
	ArrivalTS               time.Time
	FillTS                  time.Time
	Outcome                 Outcome
	PostObservationMarkMove *float64
}

// ComputeSlippage returns signed adverse slippage in basis points, the fee,
// a boolean indicating a valid computation, and an error if inputs are invalid.
// The calculation follows: sideSign*(price-arrival)/arrival*10000.
// When Outcome is not OutcomeFilled, the function returns ok=false.
func ComputeSlippage(op *Opportunity) (bps float64, fee float64, ok bool, err error) {
	if op == nil {
		return 0, 0, false, errors.New("opportunity is nil")
	}
	if op.Outcome != OutcomeFilled {
		return 0, op.Fee, false, nil
	}
	// Validate timestamps
	if op.FillTS.Before(op.ArrivalTS) {
		return 0, op.Fee, false, errors.New("arrival timestamp after fill timestamp")
	}
	if op.ID == "" {
		return 0, 0, false, errors.New("missing opportunity id")
	}
	if op.Side != SideLong && op.Side != SideShort {
		return 0, 0, false, errors.New("invalid side enum")
	}
	if op.Outcome != OutcomeFilled && op.Outcome != OutcomeNoFill && op.Outcome != OutcomeSkip {
		return 0, 0, false, errors.New("invalid outcome enum")
	}
	if math.IsNaN(op.Quantity) || math.IsInf(op.Quantity, 0) || op.Quantity < 0 {
		return 0, 0, false, errors.New("invalid quantity")
	}
	if math.IsNaN(op.Fee) || math.IsInf(op.Fee, 0) || op.Fee < 0 {
		return 0, 0, false, errors.New("invalid fee")
	}
	if op.EvaluationMidpoint != nil {
		if math.IsNaN(*op.EvaluationMidpoint) || math.IsInf(*op.EvaluationMidpoint, 0) || *op.EvaluationMidpoint <= 0 {
			return 0, 0, false, errors.New("invalid evaluation midpoint")
		}
	}
	// Slippage is always measured against the preregistered arrival price.
	arrival := op.ArrivalPrice
	if math.IsNaN(arrival) || math.IsInf(arrival, 0) || arrival <= 0 {
		return 0, 0, false, errors.New("invalid arrival price")
	}
	if op.Outcome != OutcomeFilled {
		return 0, op.Fee, false, nil
	}
	if math.IsNaN(op.FillPrice) || math.IsInf(op.FillPrice, 0) || op.FillPrice <= 0 {
		return 0, op.Fee, false, errors.New("invalid fill price")
	}
	sideSign := float64(op.Side)
	r := (op.FillPrice - arrival) / arrival * 10000 * sideSign
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return 0, op.Fee, false, errors.New("slippage calculation overflow")
	}
	return r, op.Fee, true, nil
}

// WeightedAvgSlippage aggregates slippage values weighted by quantity.
// Opportunities with zero quantity are ignored. The function returns a
// weighted average in basis points. If there are no weighted opportunities
// the returned value is zero and ok=false.
func WeightedAvgSlippage(ops []*Opportunity) (avg float64, ok bool) {
	var totalWeight, totalWork float64
	for _, op := range ops {
		if op == nil {
			continue
		}
		bps, _, ow, _ := ComputeSlippage(op)
		if !ow || op.Quantity <= 0 {
			continue
		}
		totalWeight += op.Quantity
		totalWork += bps * op.Quantity
	}
	if totalWeight == 0 {
		return 0, false
	}
	return totalWork / totalWeight, true
}
