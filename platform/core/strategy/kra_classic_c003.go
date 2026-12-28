package strategy

import "math"

// KRA Classic C003: Soros Reflexivity Theory
// This file implements a deterministic, offline model that captures the core
// feedback loop described in the rumored Soros reflexivity theory.
//
// The model is a discrete‑time dynamical system:
//
//	Price_{t+1}       = Price_t + α * (Expectation_t - BaseState)
//	Expectation_{t+1} = Expectation_t + β * (Price_{t+1} - BaseState)
//	MoneySupply_t+1   remains constant in this simplified offline model.
//
// Constants:
const (
	KRAC003priceAlpha      = 0.1
	KRAC003expectationBeta = 0.05
)

// ReflexivityModel represents a single state of the KRA C003 system.
// The fields are exported for testing purposes.

type KRAC003ReflexivityModel struct {
	Price       float64
	Expectation float64
	MoneySupply float64
	BaseState   float64
}

// ErrInvalidInput represents an error used for input validation.
type KRAC003ErrInvalidInput struct{ msg string }

func (e *KRAC003ErrInvalidInput) Error() string { return e.msg }

// NewReflexivityModel creates a new model instance with the supplied
// initial state. The function performs minimal validation and returns an
// error if the state is mathematically invalid.
func KRAC003NewReflexivityModel(price, expectation, moneySupply, baseState float64) (*KRAC003ReflexivityModel, error) {
	if math.IsNaN(price) || math.IsNaN(expectation) || math.IsNaN(moneySupply) || math.IsNaN(baseState) {
		return nil, &KRAC003ErrInvalidInput{msg: "NaN values are not allowed"}
	}
	if math.IsInf(price, 0) || math.IsInf(expectation, 0) || math.IsInf(moneySupply, 0) || math.IsInf(baseState, 0) {
		return nil, &KRAC003ErrInvalidInput{msg: "Infinite values are not allowed"}
	}
	return &KRAC003ReflexivityModel{
		Price:       price,
		Expectation: expectation,
		MoneySupply: moneySupply,
		BaseState:   baseState,
	}, nil
}

// Step advances the model by one discrete time unit, updating all state
// variables according to the reflexivity equations defined above.
func (m *KRAC003ReflexivityModel) Step() {
	// Money supply is a neutral multiplier in this offline model.
	moneyWeight := 1.0

	// Price update based on current expectation.
	deltaP := KRAC003priceAlpha * (m.Expectation - m.BaseState) * moneyWeight
	m.Price += deltaP

	// Expectation update based on the new price after the adjustment.
	deltaE := KRAC003expectationBeta * (m.Price - m.BaseState) * moneyWeight
	m.Expectation += deltaE
}

// CurrentSnapshot returns a snapshot of the current state. The snapshot
// is a copy, so callers cannot alter the original model via the returned
// struct.
func (m *KRAC003ReflexivityModel) CurrentSnapshot() *KRAC003ReflexivityModel {
	return &KRAC003ReflexivityModel{
		Price:       m.Price,
		Expectation: m.Expectation,
		MoneySupply: m.MoneySupply,
		BaseState:   m.BaseState,
	}
}
