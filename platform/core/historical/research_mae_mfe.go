package historical

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"time"
)

type Direction string

const (
	Long  Direction = "long"
	Short Direction = "short"
)
const MAEMFEMaxBars = 100000

// A Bar.Time-only caller cannot establish full post-reference bar coverage,
// actual availability or a frozen grid. Preserve the historical signature,
// but never present a legacy close-only input as a complete excursion.
type ExcursionWindow struct{ Start, Cutoff time.Time }

func ComputeExcursions(reference float64, dir Direction, bars []Bar, window ...ExcursionWindow) (*ExcursionResult, error) {
	return nil, errors.New("full frozen MAE/MFE grid and actual availability required")
}

type MAEMFEIdentity struct{ Scope, DatasetVersion, Instrument, Venue, Source, PriceUnit, ReferenceID string }
type MAEMFEPlan struct {
	Identity                                                                                MAEMFEIdentity
	Reference                                                                               float64
	Direction                                                                               Direction
	ReferenceAt, ReferenceAvailableAt, FrozenAt, WindowStart, WindowEnd, Cutoff, GridAnchor time.Time
	Step                                                                                    time.Duration
}
type MAEMFEBar struct {
	Identity                     MAEMFEIdentity
	OpenAt, CloseAt, AvailableAt time.Time
	Known                        bool
	Open, High, Low, Close       float64
}
type MAEMFEExtreme struct {
	Value             float64
	Time, AvailableAt time.Time
	Count             int
	Known             bool
}
type ExcursionResult struct {
	Reference                                                  float64
	Direction                                                  Direction
	Identity                                                   MAEMFEIdentity
	Scope, Unit, Status                                        string
	Favourable, Adverse                                        MAEMFEExtreme
	Expected, Observed, Missing, Late, ExplicitUnknown         int
	Partial, FullBarsComplete, LeadingPartial, TrailingPartial bool
	ExpectedFirstOpen, ExpectedLastClose, SummaryKnownAt       time.Time
}

func maeMfePositive(x float64) bool { return x > 0 && !math.IsNaN(x) && !math.IsInf(x, 0) }
func maeMfeUTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.UnixNano() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func maeMfeID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func maeMfeRatio(extreme, ref float64, up bool) (float64, error) {
	// Select extrema in exact price space before computing a single ratio,
	// preventing rounded-price ties and cancellation around the reference.
	a, b := new(big.Rat).SetFloat64(extreme), new(big.Rat).SetFloat64(ref)
	if up {
		a.Sub(a, b)
	} else {
		a.Sub(b, a)
	}
	if a.Sign() <= 0 {
		return 0, nil
	}
	a.Quo(a, b)
	v, _ := a.Float64()
	if math.IsNaN(v) || math.IsInf(v, 0) || v == 0 {
		return 0, errors.New("MAE/MFE ratio unrepresentable")
	}
	return v, nil
}

// ComputeFrozenExcursions uses independently specified grid/interval and
// reference actual availability. Partial entry/tail bars are excluded even
// when a close stamp appears inside the window. Missing or late full bars
// never become zero observations. Observed extrema are descriptive lower
// bounds when coverage is incomplete, timestamps are BAR CLOSES (not fills).
func ComputeFrozenExcursions(p MAEMFEPlan, rows []MAEMFEBar) (*ExcursionResult, error) {
	fail := func() (*ExcursionResult, error) {
		return nil, errors.New("invalid frozen MAE/MFE window or observation")
	}
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.Source, id.PriceUnit, id.ReferenceID} {
		if !maeMfeID(s) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || !maeMfePositive(p.Reference) || (p.Direction != Long && p.Direction != Short) || p.Step <= 0 || len(rows) > MAEMFEMaxBars {
		return fail()
	}
	for _, v := range []time.Time{p.ReferenceAt, p.ReferenceAvailableAt, p.FrozenAt, p.WindowStart, p.WindowEnd, p.Cutoff, p.GridAnchor} {
		if !maeMfeUTC(v) {
			return fail()
		}
	}
	if p.ReferenceAvailableAt.Before(p.ReferenceAt) || p.FrozenAt.Before(p.ReferenceAvailableAt) || p.WindowStart.Before(p.FrozenAt) || !p.WindowEnd.After(p.WindowStart) || p.Cutoff.Before(p.FrozenAt) {
		return fail()
	}
	start, end, anchor, step := p.WindowStart.UnixNano(), p.WindowEnd.UnixNano(), p.GridAnchor.UnixNano(), int64(p.Step)
	rem := (start - anchor) % step
	if rem < 0 {
		rem += step
	}
	offset := int64(0)
	if rem != 0 {
		offset = step - rem
	}
	// First open must be strictly after the reference event. Equal-time
	// entry/open sequencing is not assumed from a full candle.
	if offset == 0 && start == p.ReferenceAt.UnixNano() {
		offset = step
	}
	n := int64(0)
	first := int64(0)
	if offset <= end-start {
		first = start + offset
		n = (end - first) / step
	}
	if n > MAEMFEMaxBars || int64(len(rows)) > n {
		return fail()
	}
	r := &ExcursionResult{Identity: id, Reference: p.Reference, Direction: p.Direction, Scope: "SYNTHETIC_FULL_BAR_EXCURSIONS_NOT_EXECUTION", Unit: "DECIMAL_PRICE_EXCURSION", Status: "UNKNOWN_NO_FULL_BARS", Expected: int(n), Partial: true}
	if n == 0 {
		if len(rows) != 0 {
			return fail()
		}
		r.LeadingPartial = offset > 0
		r.TrailingPartial = true
		return r, nil
	}
	last := first + n*step
	r.ExpectedFirstOpen = time.Unix(0, first).UTC()
	r.ExpectedLastClose = time.Unix(0, last).UTC()
	r.LeadingPartial = first > start
	r.TrailingPartial = last < end
	previous := int64(-1)
	var bestUp, bestDown float64 = p.Reference, p.Reference
	var upAt, downAt, upKnown, downKnown time.Time
	for _, b := range rows {
		if b.Identity != id || !maeMfeUTC(b.OpenAt) || !maeMfeUTC(b.CloseAt) {
			return fail()
		}
		o, c := b.OpenAt.UnixNano(), b.CloseAt.UnixNano()
		if o < first || c > last || c-o != step || (o-first)%step != 0 || o <= previous {
			return fail()
		}
		previous = o
		if !b.Known {
			if !b.AvailableAt.IsZero() || b.Open != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 {
				return fail()
			}
			r.ExplicitUnknown++
			continue
		}
		if !maeMfeUTC(b.AvailableAt) || b.AvailableAt.Before(b.CloseAt) {
			return fail()
		}
		// Late routing metadata is known, but its price payload is not part
		// of this historical as-of snapshot. Ignore even malformed OHLC.
		if b.AvailableAt.After(p.Cutoff) {
			r.Late++
			continue
		}
		if !maeMfePositive(b.Open) || !maeMfePositive(b.High) || !maeMfePositive(b.Low) || !maeMfePositive(b.Close) || b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return fail()
		}
		r.Observed++
		if b.AvailableAt.After(r.SummaryKnownAt) {
			r.SummaryKnownAt = b.AvailableAt
		}
		if r.Observed == 1 {
			upAt = b.CloseAt
			downAt = b.CloseAt
			upKnown = b.AvailableAt
			downKnown = b.AvailableAt
		}
		if b.High > bestUp {
			bestUp = b.High
			upAt = b.CloseAt
			upKnown = b.AvailableAt
		}
		if b.Low < bestDown {
			bestDown = b.Low
			downAt = b.CloseAt
			downKnown = b.AvailableAt
		}
	}
	r.Missing = r.Expected - r.Observed - r.Late - r.ExplicitUnknown
	r.FullBarsComplete = r.Observed == r.Expected
	r.Partial = !r.FullBarsComplete || r.LeadingPartial || r.TrailingPartial
	r.Status = "UNKNOWN_NO_OBSERVED_BARS"
	if r.Observed == 0 {
		return r, nil
	}
	u, e := maeMfeRatio(bestUp, p.Reference, true)
	if e != nil {
		return nil, e
	}
	d, e := maeMfeRatio(bestDown, p.Reference, false)
	if e != nil {
		return nil, e
	}
	up := MAEMFEExtreme{u, upAt, upKnown, r.Observed, true}
	down := MAEMFEExtreme{d, downAt, downKnown, r.Observed, true}
	if p.Direction == Long {
		r.Favourable, r.Adverse = up, down
	} else {
		r.Favourable, r.Adverse = down, up
	}
	if r.Partial {
		r.Status = "PARTIAL_OBSERVED_EXTREMA_ONLY"
	} else {
		r.Status = "COMPLETE_SYNTHETIC_FULL_BARS"
	}
	return r, nil
}
