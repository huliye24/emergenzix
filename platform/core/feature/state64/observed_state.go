package state64

import (
	"errors"
	"fmt"
	"regexp"
)

var observedSymbolPattern = regexp.MustCompile(`^[A-Z0-9]+USDT$`)

// ObservedState is a point-in-time snapshot with explicit observation cutoffs.
// Bits are stored in the declared state64 BitNames order; Direction is separate
// and is never inferred from a bit or a packed code.
type ObservedState struct {
	Symbol    string
	Bits      [6]int
	Direction int
	BarEnd    int64
	Inputs    [6]int64
}

// ObservedStateFromCode builds a valid synthetic snapshot with all inputs
// available at the cutoff. The packed code is MSB-first and must be 0..63.
func ObservedStateFromCode(code int, direction int, cutoff int64) (ObservedState, error) {
	if code < 0 || code > 63 {
		return ObservedState{}, fmt.Errorf("code %d out of range 0..63", code)
	}
	if direction < -1 || direction > 1 {
		return ObservedState{}, fmt.Errorf("direction %d must be -1, 0 or 1", direction)
	}
	if cutoff <= 0 {
		return ObservedState{}, errors.New("cutoff must be > 0")
	}
	var bits [6]int
	for i := 0; i < 6; i++ {
		bits[i] = (code >> (5 - i)) & 1
	}
	var inputs [6]int64
	for i := range inputs {
		inputs[i] = cutoff
	}
	return ObservedState{
		Symbol:    "BTCUSDT",
		Bits:      bits,
		Direction: direction,
		BarEnd:    cutoff,
		Inputs:    inputs,
	}, nil
}

// ObservedStateValidate fails closed on invalid symbols, bits, direction,
// bar-end availability, or any input later than the observation cutoff.
func (o ObservedState) ObservedStateValidate(cutoff int64) error {
	if !observedSymbolPattern.MatchString(o.Symbol) {
		return errors.New("invalid symbol")
	}
	if o.Direction < -1 || o.Direction > 1 {
		return fmt.Errorf("invalid direction %d", o.Direction)
	}
	if o.BarEnd <= 0 {
		return errors.New("bar end must be > 0")
	}
	if cutoff <= 0 {
		return errors.New("cutoff must be > 0")
	}
	if o.BarEnd > cutoff {
		return errors.New("bar end after cutoff")
	}
	for i, v := range o.Bits {
		if v != 0 && v != 1 {
			return fmt.Errorf("bit %d is not binary: %d", i, v)
		}
	}
	for i, ts := range o.Inputs {
		if ts <= 0 {
			return fmt.Errorf("input %d availability missing", i)
		}
		if ts > cutoff {
			return fmt.Errorf("input %d available after cutoff", i)
		}
	}
	return nil
}

// ObservedStateBitsToCode packs the six binary bits in declared MSB-first order.
func (o ObservedState) ObservedStateBitsToCode() (int, error) {
	code := 0
	for i, v := range o.Bits {
		if v != 0 && v != 1 {
			return 0, fmt.Errorf("bit %d is not binary: %d", i, v)
		}
		code = (code << 1) | v
	}
	return code, nil
}
