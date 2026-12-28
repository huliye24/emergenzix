package strategy

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

const C055MaxEvents = 8192
const C055MaxBricks = 65536
const C055MaxPrice int64 = 1000000000000

// Legacy ordinal-only helper; no timing, fills, or execution semantics.
// Invalid or too-large series returns nil rather than partial synthetic bricks.
type T900x368Renko struct{ BrickSize float64 }

func T900x368NewRenko(brickSize float64) *T900x368Renko { return &T900x368Renko{BrickSize: brickSize} }
func c055Finite(v float64) bool                         { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func (r *T900x368Renko) BuildBricks(prices []float64) []float64 {
	if r == nil || !c055Finite(r.BrickSize) || r.BrickSize <= 0 || len(prices) == 0 || len(prices) > C055MaxEvents {
		return nil
	}
	for _, p := range prices {
		if !c055Finite(p) || p <= 0 {
			return nil
		}
	}
	size := new(big.Rat).SetFloat64(r.BrickSize)
	current := new(big.Rat).SetFloat64(prices[0])
	display := prices[0]
	var bricks []float64
	for _, p := range prices[1:] {
		d := new(big.Rat).Sub(new(big.Rat).SetFloat64(p), current)
		sign := d.Sign()
		q := new(big.Rat).Quo(new(big.Rat).Abs(d), size)
		num := new(big.Int).Quo(q.Num(), q.Denom())
		if num.Cmp(big.NewInt(int64(C055MaxBricks-len(bricks)))) > 0 {
			return nil
		}
		for i := int64(0); i < num.Int64(); i++ {
			if sign > 0 {
				current.Add(current, size)
			} else {
				current.Sub(current, size)
			}
			v, _ := current.Float64()
			if !c055Finite(v) || v <= 0 || (sign > 0 && v <= display) || (sign < 0 && v >= display) {
				return nil
			}
			display = v
			bricks = append(bricks, v)
		}
	}
	return bricks
}

// C055 is a synthetic fixed one-brick reversal/continuation geometry
// diagnostic in integer price ticks. It is not claimed as a canonical
// vendor Renko convention. A multi-brick jump is one aggregate event:
// there is no claim of intermediate trade timing, fills, or price traversal.
type C055Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit string }
type C055Plan struct {
	Identity                                      C055Identity
	FrozenAt, Cutoff, BrickTicks                  int64
	AnchorEventAt, AnchorAvailableAt, AnchorPrice int64
	ExpectedEvents                                []int64
	MaxBricks                                     int
}
type C055Tick struct {
	Identity             C055Identity
	EventAt, AvailableAt int64
	Known                bool
	Price                int64
}
type C055Group struct {
	EventAt, AvailableAt      int64
	Status, Direction         string
	Count                     int
	AnchorBefore, AnchorAfter int64
	PathKnown                 bool
}
type C055Report struct {
	Identity                                                                                C055Identity
	FrozenAt, Cutoff, BrickTicks, InitialAnchor                                             int64
	Expected, Observed, Missing, PathUnknown, Groups, Bricks, UpBricks, DownBricks, NoBrick int
	PathKnownAtCutoff                                                                       bool
	Rows                                                                                    []C055Group
	EconomicStatus                                                                          string
}

func c055Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// ReplayC055 uses an immutable event roster and an anchor known before
// evaluation. No interpolation or recovery across missing/late events;
// a missing observation permanently interrupts this path, so later
// observations cannot fabricate a continuous brick sequence. Arrival must
// follow event time and be nondecreasing for the chronological replay.
func ReplayC055(p C055Plan, rows []C055Tick) (C055Report, error) {
	var z C055Report
	id := p.Identity
	if id.Scope != "SYNTHETIC" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c055Token(id.Dataset) || !c055Token(id.Version) || !c055Token(id.Instrument) || !c055Token(id.Venue) || !c055Token(id.Source) || p.FrozenAt <= 0 || p.Cutoff <= p.FrozenAt || p.AnchorEventAt <= 0 || p.AnchorAvailableAt < p.AnchorEventAt || p.AnchorAvailableAt > p.FrozenAt || p.AnchorPrice <= 0 || p.AnchorPrice > C055MaxPrice || p.BrickTicks <= 0 || p.BrickTicks > C055MaxPrice || len(p.ExpectedEvents) == 0 || len(p.ExpectedEvents) > C055MaxEvents || len(rows) > len(p.ExpectedEvents) || p.MaxBricks <= 0 || p.MaxBricks > C055MaxBricks {
		return z, fmt.Errorf("invalid C055 frozen replay")
	}
	expected := map[int64]bool{}
	for i, at := range p.ExpectedEvents {
		if at <= p.FrozenAt || at > p.Cutoff || (i > 0 && at <= p.ExpectedEvents[i-1]) {
			return z, fmt.Errorf("invalid event roster")
		}
		expected[at] = true
	}
	by := map[int64]C055Tick{}
	prev := int64(0)
	for _, v := range rows {
		if v.Identity != id || !expected[v.EventAt] || v.EventAt <= prev {
			return z, fmt.Errorf("invalid event identity/order")
		}
		prev = v.EventAt
		by[v.EventAt] = v
	}
	r := C055Report{Identity: id, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, BrickTicks: p.BrickTicks, InitialAnchor: p.AnchorPrice, Expected: len(p.ExpectedEvents), EconomicStatus: "NOT_EVALUATED_NO_TRADES_OR_FILL_ORDER"}
	current := p.AnchorPrice
	known := true
	lastAvailable := p.AnchorAvailableAt
	for _, at := range p.ExpectedEvents {
		q := C055Group{EventAt: at, Status: "UNKNOWN_MISSING"}
		v, ok := by[at]
		observed := false
		if ok {
			if !v.Known {
				if v.AvailableAt != 0 || v.Price != 0 {
					return z, fmt.Errorf("missing tick carries payload")
				}
			} else {
				if v.AvailableAt < v.EventAt || v.AvailableAt < lastAvailable {
					return z, fmt.Errorf("invalid actual arrival order")
				}
				lastAvailable = v.AvailableAt
				q.AvailableAt = v.AvailableAt
				if v.AvailableAt > p.Cutoff {
					q.Status = "UNKNOWN_LATE"
				} else {
					if v.Price <= 0 || v.Price > C055MaxPrice {
						return z, fmt.Errorf("invalid price")
					}
					observed = true
				}
			}
		}
		if !observed {
			known = false
			r.Missing++
			r.PathUnknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Observed++
		if !known {
			q.Status = "UNKNOWN_PATH_AFTER_GAP"
			r.PathUnknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		q.PathKnown = true
		q.AnchorBefore = current
		q.AnchorAfter = current
		q.Status = "NO_BRICK"
		q.Direction = "FLAT"
		delta := v.Price - current
		direction := int64(1)
		if delta < 0 {
			direction = -1
			delta = -delta
		}
		count := delta / p.BrickTicks
		if count > int64(p.MaxBricks-r.Bricks) {
			return z, fmt.Errorf("brick expansion budget exceeded")
		}
		if count == 0 {
			r.NoBrick++
		} else {
			current += direction * count * p.BrickTicks
			q.AnchorAfter = current
			q.Count = int(count)
			r.Bricks += q.Count
			r.Groups++
			if direction > 0 {
				q.Status = "BRICK_GROUP_UP"
				q.Direction = "UP"
				r.UpBricks += q.Count
			} else {
				q.Status = "BRICK_GROUP_DOWN"
				q.Direction = "DOWN"
				r.DownBricks += q.Count
			}
		}
		r.Rows = append(r.Rows, q)
	}
	r.PathKnownAtCutoff = known
	return r, nil
}
