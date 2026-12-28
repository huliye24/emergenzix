package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"unicode/utf8"
)

type T900x331Trade struct{ Price, Volume float64 }

// T900x331ComputeVWAP is a legacy quote-only helper. It reports a VWAP only
// for a complete target; partial and absent completion require the typed
// diagnostic below. It does not infer fills from actual market trades.
func T900x331ComputeVWAP(trades []T900x331Trade, targetVolume float64) (float64, error) {
	if math.IsNaN(targetVolume) || math.IsInf(targetVolume, 0) || targetVolume <= 0 || targetVolume > 1e6 || len(trades) > 4096 {
		return 0, fmt.Errorf("invalid target")
	}
	for _, tr := range trades {
		if math.IsNaN(tr.Price) || math.IsInf(tr.Price, 0) || tr.Price <= 0 || tr.Price > 1e9 || math.IsNaN(tr.Volume) || math.IsInf(tr.Volume, 0) || tr.Volume < 0 || tr.Volume > 1e6 {
			return 0, fmt.Errorf("invalid trade")
		}
	}
	// Exact binary64-rational accumulation avoids underflow in Price*Volume
	// and false completion from rounding volume sums.
	target := new(big.Rat).SetFloat64(targetVolume)
	used, weighted := new(big.Rat), new(big.Rat)
	for _, tr := range trades {
		remaining := new(big.Rat).Sub(target, used)
		if remaining.Sign() <= 0 {
			break
		}
		v := new(big.Rat).SetFloat64(tr.Volume)
		if v.Cmp(remaining) > 0 {
			v = remaining
		}
		weighted.Add(weighted, new(big.Rat).Mul(new(big.Rat).SetFloat64(tr.Price), v))
		used.Add(used, v)
	}
	if used.Cmp(target) != 0 {
		return 0, fmt.Errorf("incomplete synthetic target")
	}
	vwap, _ := new(big.Rat).Quo(weighted, used).Float64()
	if vwap <= 0 || math.IsInf(vwap, 0) || math.IsNaN(vwap) {
		return 0, fmt.Errorf("unrepresentable vwap")
	}
	return vwap, nil
}

func T900x331vwapBenchmark(price, volumePerTrade float64, count int) []T900x331Trade {
	if count < 0 || count > 4096 {
		return nil
	}
	trades := make([]T900x331Trade, count)
	for i := range trades {
		trades[i] = T900x331Trade{price, volumePerTrade}
	}
	return trades
}

type C019Plan struct {
	Scope, Dataset, Version, Source, Instrument, Venue, Unit, Side                       string
	FrozenAt, ForecastAvailableAt, Start, Step, Cutoff, Target, ArrivalTicks, FeePerUnit int64
	// ForecastWeights are frozen ex-ante, never realized future volume.
	ForecastWeights []int64
}
type C019Receipt struct {
	PlanSHA, Arm                             string
	Slot                                     int
	EventAt, AvailableAt, PriceTicks, Filled int64
}
type C019Slot struct {
	DueAt, Target, Filled, Delay int64
	Status                       string
}
type C019Arm struct {
	Status                                                                                    string
	ExpectedSlots, KnownSlots, PendingSlots, MissingSlots, NoFillSlots, DelayedSlots          int
	Target, Filled, UnfilledOrUnknown, KnownUnfilled, FeeTicks, KnownShortfallTicks, MaxDelay int64
	PartialVWAP                                                                               float64
	PartialVWAPKnown                                                                          bool
	Slots                                                                                     []C019Slot
}
type C019Report struct {
	PlanSHA, Source, Economics string
	EqualTime, VolumeWeighted  C019Arm
	ActualVerified             bool
}

func C019PlanSHA(p C019Plan) string {
	n := len(p.ForecastWeights)
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS" || (p.Side != "BUY" && p.Side != "SELL") || p.FrozenAt <= 0 || p.ForecastAvailableAt <= 0 || p.ForecastAvailableAt > p.FrozenAt || p.Start <= p.FrozenAt || p.Step <= 0 || p.Cutoff < p.FrozenAt || n < 2 || n > 4096 || p.Step > (math.MaxInt64-p.Start)/int64(n-1) || p.Target < 1 || p.Target > 1e6 || p.ArrivalTicks < 1 || p.ArrivalTicks > 1e9 || p.FeePerUnit < 0 || p.FeePerUnit > 1e9 {
		return ""
	}
	for _, s := range []string{p.Dataset, p.Version, p.Source, p.Instrument, p.Venue} {
		if len(s) < 1 || len(s) > 128 || !utf8.ValidString(s) {
			return ""
		}
	}
	var total int64
	for _, v := range p.ForecastWeights {
		if v < 0 || v > 1e6 {
			return ""
		}
		total += v
	}
	if total == 0 {
		return ""
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// C019Compare compares two precommitted schedules using caller-supplied
// terminal synthetic receipts, not historical traded-volume imputation.
// Price is the hypothetical execution price (spread/slippage relative to
// arrival already included); explicit fees are additionally charged. No
// mark-to-market, funding, realized returns or actual orders are inferred.
func C019Compare(p C019Plan, receipts []C019Receipt) (C019Report, error) {
	var z C019Report
	h := C019PlanSHA(p)
	n := len(p.ForecastWeights)
	if h == "" || len(receipts) > 2*n {
		return z, fmt.Errorf("invalid protocol")
	}
	var total int64
	for _, w := range p.ForecastWeights {
		total += w
	}
	alloc := [2][]int64{make([]int64, n), make([]int64, n)}
	var prefix int64
	for i, w := range p.ForecastWeights {
		alloc[0][i] = p.Target*int64(i+1)/int64(n) - p.Target*int64(i)/int64(n)
		alloc[1][i] = p.Target*(prefix+w)/total - p.Target*prefix/total
		prefix += w
	}
	by := [2][]*C019Receipt{make([]*C019Receipt, n), make([]*C019Receipt, n)}
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		arm := 0
		if r.Arm == "VOLUME_WEIGHTED" {
			arm = 1
		} else if r.Arm != "EQUAL_TIME" {
			return z, fmt.Errorf("invalid arm")
		}
		if r.PlanSHA != h || r.Slot < 0 || r.Slot >= n || alloc[arm][r.Slot] == 0 || by[arm][r.Slot] != nil {
			return z, fmt.Errorf("invalid receipt identity")
		}
		due := p.Start + int64(r.Slot)*p.Step
		if r.EventAt < due || r.AvailableAt < r.EventAt || r.Filled < 0 || r.Filled > alloc[arm][r.Slot] || (r.Filled == 0 && r.PriceTicks != 0) || (r.Filled > 0 && (r.PriceTicks < 1 || r.PriceTicks > 1e9)) {
			return z, fmt.Errorf("invalid receipt")
		}
		copy := r
		by[arm][r.Slot] = &copy
	}
	calc := func(arm int) C019Arm {
		a := C019Arm{Target: p.Target}
		var weighted int64
		for i, q := range alloc[arm] {
			row := C019Slot{DueAt: p.Start + int64(i)*p.Step, Target: q, Status: "NO_ALLOCATION"}
			if q > 0 {
				a.ExpectedSlots++
				r := by[arm][i]
				if row.DueAt > p.Cutoff {
					row.Status = "PENDING"
					a.PendingSlots++
				} else if r == nil {
					row.Status = "UNKNOWN_MISSING"
					a.MissingSlots++
				} else {
					a.KnownSlots++
					row.Filled = r.Filled
					row.Delay = r.EventAt - row.DueAt
					row.Status = "PARTIAL"
					a.KnownUnfilled += q - r.Filled
					if row.Delay > 0 {
						a.DelayedSlots++
						if row.Delay > a.MaxDelay {
							a.MaxDelay = row.Delay
						}
					}
					if r.Filled == 0 {
						row.Status = "NO_FILL"
						a.NoFillSlots++
					} else if r.Filled == q {
						row.Status = "COMPLETE"
					}
					a.Filled += r.Filled
					weighted += r.Filled * r.PriceTicks
					fee := p.FeePerUnit * r.Filled
					a.FeeTicks += fee
					move := r.PriceTicks - p.ArrivalTicks
					if p.Side == "SELL" {
						move = -move
					}
					a.KnownShortfallTicks += move*r.Filled + fee
				}
			}
			a.Slots = append(a.Slots, row)
		}
		a.UnfilledOrUnknown = a.Target - a.Filled
		a.Status = "PARTIAL"
		if a.Filled == a.Target {
			a.Status = "COMPLETE"
		} else if a.MissingSlots > 0 {
			a.Status = "UNKNOWN"
		} else if a.PendingSlots > 0 {
			a.Status = "PENDING"
		} else if a.Filled == 0 {
			a.Status = "NO_FILL"
		}
		if a.Filled > 0 {
			a.PartialVWAPKnown = true
			a.PartialVWAP = float64(weighted) / float64(a.Filled)
		}
		return a
	}
	return C019Report{PlanSHA: h, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "HYPOTHETICAL_IMPLEMENTATION_SHORTFALL_ONLY_NO_REALIZED_RETURNS_OR_TAIL", EqualTime: calc(0), VolumeWeighted: calc(1)}, nil
}
