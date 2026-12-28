package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/big"
)

const (
	T900x322momentumThreshold = 0.01
	T900x322volumeThreshold   = 1000.0
)

type T900x322ClassicC010 struct{}

func (s *T900x322ClassicC010) ID() string   { return "C010" }
func (s *T900x322ClassicC010) Version() int { return 1 }

// No verified point-in-time fundamentals, valuation definition or rights
// receipt can be bound to the Bar interface. Therefore it is always a WAIT;
// the former price/volume trigger was only a momentum comparator, not value.
func (s *T900x322ClassicC010) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: bar.Instrument, Side: domain.Flat, Reason: "UNKNOWN_NO_VERIFIED_FUNDAMENTALS"}}
}

// C010MomentumResult is solely the original frozen 1% bar-open-to-close
// and volume>=1000 comparator, in dimensionless return units. Direction
// labels only; not a decision/entry or evidence of actual momentum alpha.
type C010MomentumResult struct {
	Defined   bool
	Direction int
	Return    float64
	Status    string
}

func C010FrozenMomentumComparator(open, close, volume float64) C010MomentumResult {
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if !finite(open) || !finite(close) || !finite(volume) || open <= 0 || close <= 0 || volume < 0 {
		return C010MomentumResult{Status: "UNKNOWN_INVALID_INPUT"}
	}
	// Exact rational arithmetic avoids overflow and threshold cancellation.
	o, c := new(big.Rat).SetFloat64(open), new(big.Rat).SetFloat64(close)
	q := new(big.Rat).Quo(new(big.Rat).Sub(c, o), o)
	value, _ := q.Float64()
	if !finite(value) || (value == 0 && q.Sign() != 0) {
		return C010MomentumResult{Status: "UNKNOWN_UNREPRESENTABLE"}
	}
	out := C010MomentumResult{Defined: true, Return: value, Status: "DEFINED_MOMENTUM_ONLY"}
	// Threshold is the declared exact decimal 1/100, not a rounded float.
	threshold := big.NewRat(1, 100)
	if volume >= T900x322volumeThreshold && new(big.Rat).Abs(q).Cmp(threshold) >= 0 {
		out.Direction = q.Sign()
	}
	return out
}
