package historical

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const T900x186MaxObservations = 100000
const T900x186MaxBuckets = 10000
const T900x186SyntheticScope = "SYNTHETIC_OFFLINE"
const T900x186SuppliedScope = "OFFLINE_CALLER_SUPPLIED"

// T900x186TradeObservation is an explicitly sided, caller supplied frozen
// trade observation. No tick-rule, inferred intent, or capital-flow claim.
// Quantity is finite and nonnegative; zero counts as an observed row.
type T900x186TradeObservation struct {
	ID        string
	Timestamp time.Time
	Qty       float64
	Side      string
}

// T900x186Plan declares a frozen source, instrument, common quantity unit,
// complete expected count and decision cutoff. Times use canonical time.UTC.
// This metadata is a caller claim, not authentication of data or source rights.
type T900x186Plan struct {
	Scope, Source, DatasetVersion, Instrument, QuantityUnit string
	FrozenAt, RangeStart, RangeEnd, Cutoff                  time.Time
	BucketWidth                                             time.Duration
	ExpectedObservations                                    int
}
type T900x186FrozenObservation struct {
	Observation                                             T900x186TradeObservation
	Scope, Source, DatasetVersion, Instrument, QuantityUnit string
	AvailableAt                                             time.Time
}

// T900x186FlowTotals reports each exact side sum rounded once to binary64,
// denominator volumes, counts, and ratios. Undefined ratios remain NaN and
// have Known=false. Valid zero volume is distinct from no observations.
type T900x186FlowTotals struct {
	BuyVolume, SellVolume, UnknownVolume, KnownVolume, TotalVolume float64
	BuyCount, SellCount, UnknownCount, Count                       int
	Imbalance, UnknownFraction                                     float64
	ImbalanceKnown, UnknownFractionKnown                           bool
}
type T900x186Bucket struct {
	Start, End time.Time // half-open, last bucket truncated to range end
	Empty      bool
	Totals     T900x186FlowTotals
}

// Existing summary fields remain available. PITBound records whether the
// optional typed audit verified the supplied identity/availability contract;
// not actual source authenticity or eligibility for any real-world use.
type T900x186Summary struct {
	BuyVolume, SellVolume, UnknownVolume                    float64
	BuyCount, SellCount, UnknownCount                       int
	Imbalance, UnknownFraction                              float64
	EmptyBuckets                                            int
	Count, ExpectedObservations                             int
	KnownVolume, TotalVolume                                float64
	ImbalanceKnown, UnknownFractionKnown                    bool
	RangeStart, RangeEnd                                    time.Time
	BucketWidth                                             time.Duration
	Buckets                                                 []T900x186Bucket
	Scope, Source, DatasetVersion, Instrument, QuantityUnit string
	PITBound                                                bool
	Cutoff                                                  time.Time
}

func r186ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func r186UTC(t time.Time) bool {
	// A canonical UTC instant with round-trip nanosecond representation.
	return !t.IsZero() && t.Location() == time.UTC && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func r186Range(width time.Duration, start, end time.Time) (time.Duration, int, error) {
	if width <= 0 || !r186UTC(start) || !r186UTC(end) || !start.Before(end) {
		return 0, 0, fmt.Errorf("signed flow: invalid UTC range or bucket width")
	}
	d := end.Sub(start)
	// time.Sub saturates on elapsed time beyond int64 nanoseconds.
	if d <= 0 || !start.Add(d).Equal(end) {
		return 0, 0, fmt.Errorf("signed flow: range duration overflow")
	}
	n := int64(d / width)
	if d%width != 0 {
		n++
	}
	if n <= 0 || n > T900x186MaxBuckets {
		return 0, 0, fmt.Errorf("signed flow: bucket work budget exceeded")
	}
	return d, int(n), nil
}

type r186Accum struct {
	buy, sell, unknown big.Rat
	bc, sc, uc         int
}

func (a *r186Accum) add(o T900x186TradeObservation) {
	var q big.Rat
	q.SetFloat64(o.Qty)
	switch o.Side {
	case "buy":
		a.buy.Add(&a.buy, &q)
		a.bc++
	case "sell":
		a.sell.Add(&a.sell, &q)
		a.sc++
	case "unknown":
		a.unknown.Add(&a.unknown, &q)
		a.uc++
	}
}
func r186Float(q *big.Rat) (float64, error) {
	v, _ := q.Float64()
	if math.IsNaN(v) || math.IsInf(v, 0) || (v == 0 && q.Sign() != 0) {
		return 0, fmt.Errorf("signed flow: arithmetic outside representable range")
	}
	return v, nil
}
func (a *r186Accum) finish() (T900x186FlowTotals, error) {
	var known, total, ratio big.Rat
	known.Add(&a.buy, &a.sell)
	total.Add(&known, &a.unknown)
	out := T900x186FlowTotals{BuyCount: a.bc, SellCount: a.sc, UnknownCount: a.uc, Count: a.bc + a.sc + a.uc, Imbalance: math.NaN(), UnknownFraction: math.NaN()}
	for _, p := range []struct {
		dst *float64
		src *big.Rat
	}{{&out.BuyVolume, &a.buy}, {&out.SellVolume, &a.sell}, {&out.UnknownVolume, &a.unknown}, {&out.KnownVolume, &known}, {&out.TotalVolume, &total}} {
		v, e := r186Float(p.src)
		if e != nil {
			return T900x186FlowTotals{}, e
		}
		*p.dst = v
	}
	if known.Sign() > 0 {
		ratio.Sub(&a.buy, &a.sell)
		ratio.Quo(&ratio, &known)
		v, e := r186Float(&ratio)
		if e != nil {
			return T900x186FlowTotals{}, e
		}
		out.Imbalance = v
		out.ImbalanceKnown = true
	}
	if total.Sign() > 0 {
		ratio.Quo(&a.unknown, &total)
		v, e := r186Float(&ratio)
		if e != nil {
			return T900x186FlowTotals{}, e
		}
		out.UnknownFraction = v
		out.UnknownFractionKnown = true
	}
	return out, nil
}

// T900x186ComputeSignedFlow preserves the original caller-supplied API.
// It validates UTC range and unique rows without requiring sorted input:
// exact accumulation makes the result permutation-invariant even at extreme
// scales. No source/receipt availability metadata exists in this signature;
// therefore PITBound stays false. Use AuditSignedFlow for explicit frozen
// source/count/cutoff binding. No actual trade admission is implied.
func T900x186ComputeSignedFlow(obs []T900x186TradeObservation, bucketWidth time.Duration, rangeStart, rangeEnd time.Time) (T900x186Summary, error) {
	var zero T900x186Summary
	d, n, e := r186Range(bucketWidth, rangeStart, rangeEnd)
	if e != nil {
		return zero, e
	}
	if len(obs) > T900x186MaxObservations {
		return zero, fmt.Errorf("signed flow: observation budget exceeded")
	}
	seen := make(map[string]bool, len(obs))
	// Validate all rows before accumulating. Chronology is represented by their
	// explicit UTC event timestamps, not caller iteration order.
	for i, o := range obs {
		if !r186ID(o.ID) || seen[o.ID] {
			return zero, fmt.Errorf("signed flow: missing/duplicate identity at row %d", i)
		}
		seen[o.ID] = true
		if !r186UTC(o.Timestamp) || o.Timestamp.Before(rangeStart) || !o.Timestamp.Before(rangeEnd) {
			return zero, fmt.Errorf("signed flow: malformed or outside UTC timestamp row %d", i)
		}
		if math.IsNaN(o.Qty) || math.IsInf(o.Qty, 0) || o.Qty < 0 {
			return zero, fmt.Errorf("signed flow: quantity must be finite nonnegative at row %d", i)
		}
		if o.Side != "buy" && o.Side != "sell" && o.Side != "unknown" {
			return zero, fmt.Errorf("signed flow: invalid side at row %d", i)
		}
	}
	buckets := make([]r186Accum, n)
	var all r186Accum
	for _, o := range obs {
		index := int(o.Timestamp.Sub(rangeStart) / bucketWidth)
		if index < 0 || index >= n {
			return zero, fmt.Errorf("signed flow: bucket invariant failure")
		}
		buckets[index].add(o)
		all.add(o)
	}
	tot, e := all.finish()
	if e != nil {
		return zero, e
	}
	out := T900x186Summary{BuyVolume: tot.BuyVolume, SellVolume: tot.SellVolume, UnknownVolume: tot.UnknownVolume, BuyCount: tot.BuyCount, SellCount: tot.SellCount, UnknownCount: tot.UnknownCount, Imbalance: tot.Imbalance, UnknownFraction: tot.UnknownFraction, Count: tot.Count, ExpectedObservations: len(obs), KnownVolume: tot.KnownVolume, TotalVolume: tot.TotalVolume, ImbalanceKnown: tot.ImbalanceKnown, UnknownFractionKnown: tot.UnknownFractionKnown, RangeStart: rangeStart, RangeEnd: rangeEnd, BucketWidth: bucketWidth, Buckets: make([]T900x186Bucket, n), Scope: "UNVERIFIED_CALLER_BATCH"}
	for i := range buckets {
		t, e := buckets[i].finish()
		if e != nil {
			return zero, e
		}
		offset := time.Duration(i) * bucketWidth // always < d
		hi := rangeEnd
		if d-offset > bucketWidth {
			hi = rangeStart.Add(offset + bucketWidth)
		}
		empty := t.Count == 0
		if empty {
			out.EmptyBuckets++
		}
		out.Buckets[i] = T900x186Bucket{Start: rangeStart.Add(offset), End: hi, Empty: empty, Totals: t}
	}
	return out, nil
}

// T900x186AuditSignedFlow additionally requires explicitly frozen identity,
// full expected row count and actual availability by declared cutoff. A
// missing or unavailable row rejects the entire report; it cannot become zero.
// The offline scope is caller-supplied, not authorization to ingest real data.
func T900x186AuditSignedFlow(plan T900x186Plan, rows []T900x186FrozenObservation) (T900x186Summary, error) {
	var zero T900x186Summary
	if _, _, e := r186Range(plan.BucketWidth, plan.RangeStart, plan.RangeEnd); e != nil {
		return zero, e
	}
	if (plan.Scope != T900x186SyntheticScope && plan.Scope != T900x186SuppliedScope) || !r186ID(plan.Source) || !r186ID(plan.DatasetVersion) || !r186ID(plan.Instrument) || !r186ID(plan.QuantityUnit) || !r186UTC(plan.FrozenAt) || !r186UTC(plan.Cutoff) || plan.FrozenAt.After(plan.RangeStart) || plan.Cutoff.Before(plan.RangeEnd) || plan.ExpectedObservations < 0 || plan.ExpectedObservations > T900x186MaxObservations || len(rows) != plan.ExpectedObservations {
		return zero, fmt.Errorf("signed flow: invalid or incomplete frozen plan")
	}
	obs := make([]T900x186TradeObservation, len(rows))
	for i, row := range rows {
		if row.Scope != plan.Scope || row.Source != plan.Source || row.DatasetVersion != plan.DatasetVersion || row.Instrument != plan.Instrument || row.QuantityUnit != plan.QuantityUnit || !r186UTC(row.AvailableAt) || row.AvailableAt.Before(row.Observation.Timestamp) || row.AvailableAt.After(plan.Cutoff) {
			return zero, fmt.Errorf("signed flow: identity/availability mismatch at row %d", i)
		}
		obs[i] = row.Observation
	}
	out, e := T900x186ComputeSignedFlow(obs, plan.BucketWidth, plan.RangeStart, plan.RangeEnd)
	if e != nil {
		return zero, e
	}
	out.Scope = plan.Scope
	out.Source = plan.Source
	out.DatasetVersion = plan.DatasetVersion
	out.Instrument = plan.Instrument
	out.QuantityUnit = plan.QuantityUnit
	out.Cutoff = plan.Cutoff
	out.PITBound = true
	return out, nil
}

// T900x186formatQty retains the historical formatting helper.
func T900x186formatQty(q float64) string { return fmt.Sprintf("%g", q) }
