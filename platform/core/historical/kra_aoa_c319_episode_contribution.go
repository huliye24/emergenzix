package historical

import (
	"math"
	"sort"
	"strings"
	"time"
)

// KRA AOA C319: holding-duration, profit-concentration and loss-tail
// decomposition over caller-supplied closed episode summaries. Offline
// synthetic verification only; no reconstruction of individual fills.

const (
	KRAAOAC319StatusOK       = "OK"
	KRAAOAC319StatusPartial  = "PARTIAL"
	KRAAOAC319StatusUnknown  = "UNKNOWN"
	KRAAOAC319StatusConflict = "CONFLICT"
)

// KRAAOAC319Episode is one caller-supplied position episode summary. A closed
// episode has all flags false. Open/right-censored, left-censored and missing
// episodes are excluded from buckets and listed separately.
type KRAAOAC319Episode struct {
	EpisodeID    string
	Start        time.Time
	End          time.Time
	NetPnL       float64
	Currency     string
	Open         bool
	LeftCensored bool
	Missing      bool
}

// KRAAOAC319Bucket is one predeclared elapsed-duration bucket.
type KRAAOAC319Bucket struct {
	Label     string
	Lower     time.Duration
	Upper     time.Duration
	OpenEnded bool
}

var KRAAOAC319Buckets = []KRAAOAC319Bucket{
	{Label: "[0,5m)", Lower: 0, Upper: 5 * time.Minute},
	{Label: "[5m,30m)", Lower: 5 * time.Minute, Upper: 30 * time.Minute},
	{Label: "[30m,2h)", Lower: 30 * time.Minute, Upper: 2 * time.Hour},
	{Label: "[2h,24h)", Lower: 2 * time.Hour, Upper: 24 * time.Hour},
	{Label: "[24h,inf)", Lower: 24 * time.Hour, OpenEnded: true},
}

// KRAAOAC319BucketResult is a descriptive summary. NetShare has meaning only
// when net PnL is strictly positive; TopKPositiveShare is relative to positive
// gross contribution only and is never treated as a counterfactual strategy
// result.
type KRAAOAC319BucketResult struct {
	Label             string
	EpisodeIDs        []string
	ClosedCount       int
	NetPnL            float64
	Mean              float64
	Median            float64
	PositiveTotal     float64
	NegativeTotal     float64
	MaxLoss           float64
	HasLoss           bool
	TopKPositive      float64
	NetExcludingTopK  float64
	TopKPositiveShare float64
	HasPositiveShare  bool
	NetShare          float64
	HasNetShare       bool
}

type KRAAOAC319Report struct {
	Status          string
	Currency        string
	TopK            int
	Buckets         []KRAAOAC319BucketResult
	OpenIDs         []string
	LeftCensoredIDs []string
	MissingIDs      []string
	TotalClosed     int
	TotalNetPnL     float64
	Conflicts       []string
	Notes           []string
}

func krac319Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func krac319UpperBound(b KRAAOAC319Bucket, d time.Duration) bool {
	return d >= b.Lower && (b.OpenEnded || d < b.Upper)
}

func krac319Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	x := append([]float64(nil), values...)
	sort.Float64s(x)
	if len(x)%2 == 1 {
		return x[len(x)/2]
	}
	return (x[len(x)/2-1] + x[len(x)/2]) / 2
}

// KRAAOAC319Analyze summarizes closed episodes by elapsed UTC duration. It is
// deterministic: buckets use the fixed order above, ties in top-k use EpisodeID
// ascending, and input slices/maps are never modified.
func KRAAOAC319Analyze(episodes []KRAAOAC319Episode, topK int) KRAAOAC319Report {
	report := KRAAOAC319Report{Status: KRAAOAC319StatusUnknown, TopK: topK}
	if topK < 0 {
		report.Status = KRAAOAC319StatusConflict
		report.Conflicts = append(report.Conflicts, "negative_top_k")
		return report
	}
	if len(episodes) == 0 {
		return report
	}
	currency := ""
	buckets := make([][]KRAAOAC319Episode, len(KRAAOAC319Buckets))
	for _, e := range episodes {
		if strings.TrimSpace(e.EpisodeID) == "" {
			report.MissingIDs = append(report.MissingIDs, e.EpisodeID)
			report.Notes = append(report.Notes, "missing_episode_id")
			continue
		}
		if e.Missing {
			report.MissingIDs = append(report.MissingIDs, e.EpisodeID)
			continue
		}
		if e.Open {
			report.OpenIDs = append(report.OpenIDs, e.EpisodeID)
			continue
		}
		if e.LeftCensored {
			report.LeftCensoredIDs = append(report.LeftCensoredIDs, e.EpisodeID)
			continue
		}
		if e.Start.IsZero() || e.End.IsZero() || e.End.Before(e.Start) || !krac319Finite(e.NetPnL) {
			report.MissingIDs = append(report.MissingIDs, e.EpisodeID)
			report.Notes = append(report.Notes, "invalid_episode:"+e.EpisodeID)
			continue
		}
		if strings.TrimSpace(e.Currency) == "" {
			report.MissingIDs = append(report.MissingIDs, e.EpisodeID)
			report.Notes = append(report.Notes, "missing_currency:"+e.EpisodeID)
			continue
		}
		if currency == "" {
			currency = e.Currency
		} else if currency != e.Currency {
			report.Conflicts = append(report.Conflicts, "mixed_currency:"+e.EpisodeID)
			continue
		}
		duration := e.End.Sub(e.Start)
		placed := false
		for i, b := range KRAAOAC319Buckets {
			if krac319UpperBound(b, duration) {
				buckets[i] = append(buckets[i], e)
				placed = true
				break
			}
		}
		if !placed {
			report.MissingIDs = append(report.MissingIDs, e.EpisodeID)
			report.Notes = append(report.Notes, "negative_duration:"+e.EpisodeID)
		}
	}
	report.Currency = currency
	for i, b := range KRAAOAC319Buckets {
		result := KRAAOAC319BucketResult{Label: b.Label}
		items := append([]KRAAOAC319Episode(nil), buckets[i]...)
		sort.Slice(items, func(a, c int) bool { return items[a].EpisodeID < items[c].EpisodeID })
		values := make([]float64, 0, len(items))
		positives := make([]KRAAOAC319Episode, 0, len(items))
		for _, e := range items {
			result.EpisodeIDs = append(result.EpisodeIDs, e.EpisodeID)
			result.ClosedCount++
			result.NetPnL += e.NetPnL
			values = append(values, e.NetPnL)
			if e.NetPnL > 0 {
				result.PositiveTotal += e.NetPnL
				positives = append(positives, e)
			} else if e.NetPnL < 0 {
				result.NegativeTotal += e.NetPnL
				if !result.HasLoss || e.NetPnL < result.MaxLoss {
					result.MaxLoss = e.NetPnL
					result.HasLoss = true
				}
			}
		}
		result.Mean = 0
		if result.ClosedCount > 0 {
			result.Mean = result.NetPnL / float64(result.ClosedCount)
		}
		result.Median = krac319Median(values)
		sort.Slice(positives, func(a, c int) bool {
			if positives[a].NetPnL != positives[c].NetPnL {
				return positives[a].NetPnL > positives[c].NetPnL
			}
			return positives[a].EpisodeID < positives[c].EpisodeID
		})
		k := topK
		if k > len(positives) {
			k = len(positives)
		}
		for j := 0; j < k; j++ {
			result.TopKPositive += positives[j].NetPnL
		}
		result.NetExcludingTopK = result.NetPnL - result.TopKPositive
		if result.PositiveTotal > 0 {
			result.TopKPositiveShare = result.TopKPositive / result.PositiveTotal
			result.HasPositiveShare = true
		}
		if result.NetPnL > 0 {
			result.NetShare = result.TopKPositive / result.NetPnL
			result.HasNetShare = true
		}
		report.TotalClosed += result.ClosedCount
		report.TotalNetPnL += result.NetPnL
		report.Buckets = append(report.Buckets, result)
	}
	sort.Strings(report.OpenIDs)
	sort.Strings(report.LeftCensoredIDs)
	sort.Strings(report.MissingIDs)
	if len(report.Conflicts) > 0 {
		report.Status = KRAAOAC319StatusConflict
		return report
	}
	if report.TotalClosed == 0 {
		report.Status = KRAAOAC319StatusUnknown
		return report
	}
	if len(report.OpenIDs)+len(report.LeftCensoredIDs)+len(report.MissingIDs) > 0 {
		report.Status = KRAAOAC319StatusPartial
		return report
	}
	report.Status = KRAAOAC319StatusOK
	return report
}
