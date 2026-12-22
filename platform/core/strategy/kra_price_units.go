package strategy

import (
	"errors"
	"fmt"
	"math/big"
)

// KRATrace models a simplified trade snapshot.
// All numeric fields are integer representations in the contract's native precision.
// The struct is lightweight and only used for unit conversion tests.

type KRATrace struct {
	Price  int64
	Tick   int64
	Amount int64
	Fee    int64
	Qty    int64
}

// KRAPriceUnits converts between different unit multipliers.
// multiplier maps the integer value to the decimal representation.
// Only pure arithmetic is performed; no domain semantics are assumed.

type KRAPriceUnits struct {
	multiplier int64
}

// NewKRAPriceUnits validates the multiplier and returns a normaliser.
func NewKRAPriceUnits(m int64) (*KRAPriceUnits, error) {
	if m <= 0 {
		return nil, errors.New("multiplier must be > 0")
	}
	return &KRAPriceUnits{multiplier: m}, nil
}

// Convert scales a trace from the instance’s multiplier to targetMult.
// The conversion is performed as: value * targetMult / sourceMultiplier.
// An error is returned if the arithmetic would overflow a 64‑bit integer.
func (k *KRAPriceUnits) Convert(t KRATrace, targetMult int64) (KRATrace, error) {
	if targetMult <= 0 {
		return KRATrace{}, errors.New("target multiplier <= 0")
	}
	if targetMult == k.multiplier {
		return t, nil
	}

	convField := func(v int64) (int64, error) {
		bigV := big.NewInt(0).SetInt64(v)
		bigTarget := big.NewInt(0).SetInt64(targetMult)
		bigSource := big.NewInt(0).SetInt64(k.multiplier)
		// compute v*targetMult / source
		bigV.Mul(bigV, bigTarget)
		bigV.Div(bigV, bigSource)
		if !bigV.IsInt64() {
			return 0, fmt.Errorf("overflow converting %d", v)
		}
		return bigV.Int64(), nil
	}

	up, err := convField(t.Price)
	if err != nil {
		return KRATrace{}, err
	}
	ut, err := convField(t.Tick)
	if err != nil {
		return KRATrace{}, err
	}
	ua, err := convField(t.Amount)
	if err != nil {
		return KRATrace{}, err
	}
	uf, err := convField(t.Fee)
	if err != nil {
		return KRATrace{}, err
	}
	uq, err := convField(t.Qty)
	if err != nil {
		return KRATrace{}, err
	}
	return KRATrace{Price: up, Tick: ut, Amount: ua, Fee: uf, Qty: uq}, nil
}

// Equal normalises b to the instance’s multiplier and compares to a.
func (k *KRAPriceUnits) Equal(a, b KRATrace) (bool, error) {
	normA, err := k.Convert(a, k.multiplier)
	if err != nil {
		return false, err
	}
	normB, err := k.Convert(b, k.multiplier)
	if err != nil {
		return false, err
	}
	return normA == normB, nil
}

// NormSlice normalises a slice of traces to a target multiplier.
func (k *KRAPriceUnits) NormSlice(traces []KRATrace, targetMult int64) ([]KRATrace, error) {
	out := make([]KRATrace, 0, len(traces))
	for _, t := range traces {
		nt, err := k.Convert(t, targetMult)
		if err != nil {
			return nil, err
		}
		out = append(out, nt)
	}
	return out, nil
}
