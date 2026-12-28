package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

type T900x335ConsistencyResult int

const (
	T900x335OK T900x335ConsistencyResult = iota
	T900x335ZERO
	T900x335UNKNOWN
)
const T900x335MaxRows = 10000

// Asset is the bare base asset; VolumeUnit equals Asset and PriceUnit is quote/base.
// Freeze the rule and source: a positive-volume up-close contributes +volume,
// a down-close -volume, unchanged close or known zero-volume contributes zero.
// OBV is base-volume, not quote value or a measure of money flowing in/out.
type T900x335Plan struct {
	Asset, Version, Source, PriceUnit, VolumeUnit, TimeUnit string
	Start, Step, Cutoff                                     int64
	Expected                                                int
}
type T900x335Sample struct {
	Asset, Version, Source, PriceUnit, VolumeUnit, TimeUnit string
	At, Available                                           int64
	PriceKnown, VolumeKnown                                 bool
	Close, Volume                                           float64
}
type T900x335Point struct {
	At, DecisionAt                              int64
	StepStatus, CumulativeStatus, ReceiptStatus string
	PriceDirection                              int
	Contribution                                float64
	// Exact rational volume avoids float overflow or lost small contributions.
	CumulativeExact string
}
type T900x335Report struct {
	Expected, Observed, PriceKnown, VolumeKnown, ExpectedTransitions, ValidTransitions, UnknownTransitions, ZeroTransitions int
	Up, Down, Flat, MissingRows, LateRows                                                                                   int
	Status, Execution, Costs, Empirical                                                                                     string
	Points                                                                                                                  []T900x335Point
}

func t900x335Units(asset, price, volume string) bool {
	if !t900x335Label(asset) || volume != asset {
		return false
	}
	q, b, ok := strings.Cut(price, "/")
	return ok && b == asset && q != asset && t900x335Label(q) && !strings.Contains(q, "/") && !strings.Contains(asset, "/")
}
func t900x335Label(s string) bool   { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x335Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// T900x335VerifyOBV is the deprecated legacy price/volume equality check.
// Its three scalars cannot establish adjacent prices, reliable volume, units
// or chronology. Never infer consistency from equality of different units.
func T900x335VerifyOBV(price, volume, tradeVol float64) T900x335ConsistencyResult {
	return T900x335UNKNOWN
}

// T900x335AuditOBV computes an offline descriptive synthetic trace only.
// Missing slots/reliable data remain UNKNOWN. Observed counts visible input
// rows including explicit missing placeholders; MissingRows counts absent or
// explicitly missing slots, LateRows counts visible receipts after their own
// deadline. DecisionAt is nominal for UNKNOWN, not a known decision time. Once a cumulative path loses
// a transition, never fabricate its missing contribution or bridge the gap.
// A later contiguous pair can still produce its own local step. No signals,
// orders, execution, P&L, cost assessment, or empirical admission.
func T900x335AuditOBV(p T900x335Plan, in []T900x335Sample) (T900x335Report, error) {
	bad := T900x335Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	if !t900x335Label(p.Asset) || !t900x335Label(p.Version) || !t900x335Label(p.Source) || !t900x335Units(p.Asset, p.PriceUnit, p.VolumeUnit) || p.TimeUnit != "UTC-ms" || p.Start < 0 || p.Step <= 0 || p.Cutoff < p.Start || p.Expected <= 0 || p.Expected > T900x335MaxRows || len(in) > T900x335MaxRows || (p.Cutoff-p.Start)/p.Step != int64(p.Expected-1) {
		return bad, errors.New("invalid frozen OBV plan")
	}
	rows := make([]T900x335Sample, p.Expected)
	r := T900x335Report{Expected: p.Expected, MissingRows: p.Expected, ExpectedTransitions: p.Expected - 1, Status: "OK", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	prev := -1
	receipts := make([]string, p.Expected)
	for _, s := range in {
		// An unreceived physical row cannot affect an as-of report.
		// A future no-receipt placeholder is also not an observation.
		if s.Available > p.Cutoff || (!s.PriceKnown && !s.VolumeKnown && s.Available == 0 && s.At > p.Cutoff) {
			continue
		}
		r.Observed++
		if r.Observed > p.Expected {
			return bad, errors.New("too many visible OBV samples")
		}
		if s.Asset != p.Asset || s.Version != p.Version || s.Source != p.Source || s.PriceUnit != p.PriceUnit || s.VolumeUnit != p.VolumeUnit || s.TimeUnit != p.TimeUnit || s.At < p.Start || s.At > p.Cutoff || (s.At-p.Start)%p.Step != 0 {
			return bad, errors.New("invalid OBV scope or grid")
		}
		i := int((s.At - p.Start) / p.Step)
		if i <= prev || i >= p.Expected {
			return bad, errors.New("duplicate or unsorted OBV sample")
		}
		prev = i
		if s.PriceKnown || s.VolumeKnown {
			if s.Available < s.At {
				return bad, errors.New("invalid OBV availability")
			}
			r.MissingRows--
			if s.Available-s.At >= p.Step {
				// Visible retrospectively at cutoff, but unavailable within
				// its own exclusive next-slot boundary: no payload consumed.
				receipts[i] = "LATE"
				r.LateRows++
				continue
			}
			receipts[i] = "TIMELY"
		} else if s.Available != 0 {
			return bad, errors.New("missing row has availability")
		}
		if (s.PriceKnown && (!t900x335Finite(s.Close) || s.Close <= 0)) || (!s.PriceKnown && s.Close != 0) || (s.VolumeKnown && (!t900x335Finite(s.Volume) || s.Volume < 0)) || (!s.VolumeKnown && s.Volume != 0) {
			return bad, errors.New("invalid OBV observation")
		}
		rows[i] = s
		if s.PriceKnown {
			r.PriceKnown++
		}
		if s.VolumeKnown {
			r.VolumeKnown++
		}
	}
	var cumulative, v big.Rat
	cumulativeOK := rows[0].PriceKnown
	for i, row := range rows {
		at := p.Start + int64(i)*p.Step
		receipt := receipts[i]
		if receipt == "" {
			receipt = "MISSING"
		}
		point := T900x335Point{At: at, DecisionAt: at, StepStatus: "UNKNOWN", CumulativeStatus: "UNKNOWN", ReceiptStatus: receipt}
		if row.Available > at {
			point.DecisionAt = row.Available
		}
		if i == 0 {
			if cumulativeOK {
				point.StepStatus = "ANCHOR"
				point.CumulativeStatus = "OK"
				point.CumulativeExact = "0"
			}
		} else {
			prior := rows[i-1]
			if prior.PriceKnown && row.PriceKnown && row.VolumeKnown {
				if row.Close > prior.Close {
					point.PriceDirection = 1
					r.Up++
				} else if row.Close < prior.Close {
					point.PriceDirection = -1
					r.Down++
				} else {
					r.Flat++
				}
				point.Contribution = float64(point.PriceDirection) * row.Volume
				if point.Contribution == 0 {
					point.Contribution = 0
					r.ZeroTransitions++
					point.StepStatus = "ZERO"
				} else {
					point.StepStatus = "OK"
				}
				r.ValidTransitions++
				if cumulativeOK {
					cumulative.Add(&cumulative, v.SetFloat64(point.Contribution))
				}
			} else {
				r.UnknownTransitions++
				cumulativeOK = false
			}
			if cumulativeOK {
				point.CumulativeStatus = "OK"
				point.CumulativeExact = cumulative.RatString()
			}
		}
		if point.StepStatus == "UNKNOWN" || point.CumulativeStatus == "UNKNOWN" {
			r.Status = "UNKNOWN"
		}
		r.Points = append(r.Points, point)
	}
	// One observed anchor is not an indicator transition.
	if r.ExpectedTransitions == 0 {
		r.Status = "UNKNOWN"
	}
	return r, nil
}
