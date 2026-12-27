package strategy

// KILMT02Dimension defines a bounded integer exponent algebra for crypto research.
// Each exponent represents the power of a canonical dimension: base, quote, time, contract, and rate.
// All operations produce a new Dimension value; no mutation of the original.
// The algebra is intentionally simple and fully validated to avoid silent dimensional errors.
//
// The numeric range is bounded by KILMT02MaxExp to guard against overflow. Values outside the
// range are considered an invalid operation.

import (
	"errors"
	"fmt"
)

// KILMT02MaxExp bounds the absolute value of any exponent in a dimension.
// The chosen bound is conservative but sufficient for typical financial calculations.
const KILMT02MaxExp = 10

// KILMT02Dimension represents a fully-qualified dimension with integer exponents.
// Fields
//   Base     - exponent of the base asset
//   Quote    - exponent of the quote currency
//   Time     - exponent of the duration (seconds, days, etc.)
//   Contract - exponent of the contract count
//   Rate     - exponent of a dimensionless rate
// All fields are signed integers, bounded by KILMT02MaxExp.
//
// An empty KILMT02Dimension (all zeros) is dimensionless.
//
// The struct intentionally contains no helper methods that mutate settings.
// All operations return new instances.

type KILMT02Dimension struct {
	Base     int32
	Quote    int32
	Time     int32
	Contract int32
	Rate     int32
}

// IsDimensionless reports whether the dimension has all zero exponents.
func (d KILMT02Dimension) IsDimensionless() bool {
	return d.Base == 0 && d.Quote == 0 && d.Time == 0 && d.Contract == 0 && d.Rate == 0
}

// eq returns whether all exponents match.
func (d KILMT02Dimension) eq(other KILMT02Dimension) bool {
	return d.Base == other.Base && d.Quote == other.Quote && d.Time == other.Time && d.Contract == other.Contract && d.Rate == other.Rate
}

// kilmt02CheckOverflow verifies that all exponents are within bounds.
func kilmt02CheckOverflow(a, b int32) error {
	if a > KILMT02MaxExp || a < -KILMT02MaxExp || b > KILMT02MaxExp || b < -KILMT02MaxExp {
		return errors.New("dimension exponent out of bounds")
	}
	return nil
}

// Add returns a new dimension representing the sum of the operands.
// Only permitted when the operands have exactly identical exponents.
func (d KILMT02Dimension) Add(other KILMT02Dimension) (KILMT02Dimension, error) {
	if !d.eq(other) {
		return KILMT02Dimension{}, errors.New("addition requires congruent dimensions")
	}
	res := KILMT02Dimension{Base: d.Base + other.Base, Quote: d.Quote + other.Quote, Time: d.Time + other.Time, Contract: d.Contract + other.Contract, Rate: d.Rate + other.Rate}
	if err := kilmt02CheckOverflow(res.Base, res.Quote); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Time, res.Contract); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Rate, 0); err != nil {
		return KILMT02Dimension{}, err
	}
	return res, nil
}

// Sub returns a new dimension representing the difference of the operands.
// Only permitted when the operands have exactly identical exponents.
func (d KILMT02Dimension) Sub(other KILMT02Dimension) (KILMT02Dimension, error) {
	if !d.eq(other) {
		return KILMT02Dimension{}, errors.New("subtraction requires congruent dimensions")
	}
	res := KILMT02Dimension{Base: d.Base - other.Base, Quote: d.Quote - other.Quote, Time: d.Time - other.Time, Contract: d.Contract - other.Contract, Rate: d.Rate - other.Rate}
	if err := kilmt02CheckOverflow(res.Base, res.Quote); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Time, res.Contract); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Rate, 0); err != nil {
		return KILMT02Dimension{}, err
	}
	return res, nil
}

// isScalar determines if a dimension is a scalar multiplier, i.e. has non‑zero
// exponent only in Base and all other exponents are zero.
func (d KILMT02Dimension) isScalar() bool {
	if d.Base == 0 {
		return false
	}
	return d.Quote == 0 && d.Time == 0 && d.Contract == 0 && d.Rate == 0
}

// Mul returns a new dimension where each exponent is the sum of the operands.
// It permits multiplication only by a scalar dimension (non‑zero Base only).
func (d KILMT02Dimension) Mul(other KILMT02Dimension) (KILMT02Dimension, error) {
	if !other.isScalar() {
		return KILMT02Dimension{}, errors.New("multiplication requires a scalar multiplier")
	}
	res := KILMT02Dimension{Base: d.Base + other.Base, Quote: d.Quote + other.Quote, Time: d.Time + other.Time, Contract: d.Contract + other.Contract, Rate: d.Rate + other.Rate}
	if err := kilmt02CheckOverflow(res.Base, res.Quote); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Time, res.Contract); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Rate, 0); err != nil {
		return KILMT02Dimension{}, err
	}
	return res, nil
}

// Div returns a new dimension where each exponent is the difference between the operands.
func (d KILMT02Dimension) Div(other KILMT02Dimension) (KILMT02Dimension, error) {
	res := KILMT02Dimension{Base: d.Base - other.Base, Quote: d.Quote - other.Quote, Time: d.Time - other.Time, Contract: d.Contract - other.Contract, Rate: d.Rate - other.Rate}
	if err := kilmt02CheckOverflow(res.Base, res.Quote); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Time, res.Contract); err != nil {
		return KILMT02Dimension{}, err
	}
	if err := kilmt02CheckOverflow(res.Rate, 0); err != nil {
		return KILMT02Dimension{}, err
	}
	return res, nil
}

// Log returns a dimensionless dimension if the input is dimensionless.
// In case of a non‑dimensionless input the function returns an error.
func KILMT02Log(d KILMT02Dimension) (KILMT02Dimension, error) {
	if !d.IsDimensionless() {
		return KILMT02Dimension{}, errors.New("log requires dimensionless input")
	}
	return KILMT02Dimension{}, nil
}

// String formats the dimension for debugging purposes.
func (d KILMT02Dimension) String() string {
	if d.IsDimensionless() {
		return "dimensionless"
	}
	return fmt.Sprintf("B:%d Q:%d T:%d C:%d R:%d", d.Base, d.Quote, d.Time, d.Contract, d.Rate)
}

// Helper constructors for common dimensions used in tests.
// For the purpose of the tests the precise naming of currencies is abstracted.

// NewBaseAmount creates a dimension for a base asset amount.
func KILMT02BaseAmount() KILMT02Dimension { return KILMT02Dimension{Base: 1} }

// NewPrice creates a dimension for price = quote/base.
func KILMT02Price() KILMT02Dimension { return KILMT02Dimension{Base: -1, Quote: 1} }

// NewVolume creates a dimension for volume which is base amount.
func KILMT02Volume() KILMT02Dimension { return KILMT02Dimension{Base: 1} }

// NewContractQuantity creates a dimension for contract count.
func KILMT02Contract() KILMT02Dimension { return KILMT02Dimension{Contract: 1} }

// NewDimensionless returns a zero exponent dimension.
func KILMT02Dimensionless() KILMT02Dimension { return KILMT02Dimension{} }

// The following helpers enforce immutability by returning new values.
// They are not strictly necessary for the tests but provide a convenient API.

// Scale multiplies the dimensioning by a scalar factor considered cheap.
func (d KILMT02Dimension) Scale(factor KILMT02Dimension) KILMT02Dimension {
	return KILMT02Dimension{Base: d.Base * factor.Base, Quote: d.Quote * factor.Quote, Time: d.Time * factor.Time, Contract: d.Contract * factor.Contract, Rate: d.Rate * factor.Rate}
}
