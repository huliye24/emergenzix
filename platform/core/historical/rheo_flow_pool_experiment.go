package historical

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// RHEOFlowPool v0 is a synthetic-only, 1 UTC-day predictive experiment.
// Evidence fields bind caller-supplied identities; they do not authenticate rights.
// Every model consumes the same complete cohort; no denominator substitution.
type RHEOFlowPoolSpec struct {
	Source, Asset, Venue, Universe, Unit, Version, DatasetSHA256, RightsID string
	MaxAge, Window                                                         time.Duration // Window for turnover; depth fixed bps encoded separately
	DepthBPS                                                               int
}
type RHEOFlowPoolValue struct {
	Spec                 RHEOFlowPoolSpec
	EventAt, AvailableAt time.Time
	Value                float64
	Present, Synthetic   bool
	WindowStart          time.Time
}
type RHEOFlowPoolRow struct {
	Cutoff                                                      time.Time
	Flow, AUM, MarketCap, Turnover, Depth, PriorReturn, Outcome RHEOFlowPoolValue
}
type RHEOFlowPoolConfig struct {
	Flow, AUM, MarketCap, Turnover, Depth, PriorReturn, Outcome RHEOFlowPoolSpec
	Start, Split, End                                           time.Time // End exclusive cutoff and latest eligible label availability
	IncludeDepth, Synthetic                                     bool
	Ridge                                                       float64 // frozen positive penalty on standardized predictors sum-of-squares
}
type RHEOFlowPoolMetrics struct {
	Model, FeatureUnit                   string
	Coefficients                         []float64 // intercept and standardized feature effects, in log-return units
	Centers, Scales                      []float64
	TrainN, TestN, SignN, SignCorrect    int
	R2, RMSE, SignAccuracy, TestErrorSD  float64
	R2Known, SignKnown, TestErrorSDKnown bool
}
type RHEOFlowPoolResult struct {
	Status              string
	Synthetic           bool
	Config              RHEOFlowPoolConfig
	RowN, TrainN, TestN int
	Excluded            map[string]int
	Models              []RHEOFlowPoolMetrics
	MissingEvidence     []string
}

func rheoFlowPoolFinite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func rheoFlowPoolUTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(t.Unix(), int64(t.Nanosecond())).UTC().Equal(t)
}
func rheoFlowPoolDay(t time.Time) bool {
	return rheoFlowPoolUTC(t) && t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0
}
func rheoFlowPoolSpec(s RHEOFlowPoolSpec, unit string) bool {
	if s.Asset != "BTC" || s.Unit != unit || s.MaxAge <= 0 || len(s.DatasetSHA256) != 64 {
		return false
	}
	for _, c := range s.DatasetSHA256 {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	for _, v := range []string{s.Source, s.Venue, s.Universe, s.Version, s.RightsID} {
		if v == "" || strings.TrimSpace(v) != v {
			return false
		}
	}
	return true
}
func rheoFlowPoolCheck(v RHEOFlowPoolValue, s RHEOFlowPoolSpec, cut time.Time, positive, prior bool) string {
	switch {
	case !v.Present:
		return "missing"
	case !v.Synthetic:
		return "not_synthetic"
	case v.Spec != s:
		return "scope"
	case !rheoFlowPoolFinite(v.Value) || (positive && v.Value <= 0):
		return "numeric"
	case !rheoFlowPoolUTC(v.EventAt) || !rheoFlowPoolUTC(v.AvailableAt) || v.AvailableAt.Before(v.EventAt):
		return "time"
	case v.EventAt.After(cut) || v.AvailableAt.After(cut):
		return "late"
	case prior && !v.EventAt.Before(cut):
		return "not_prior"
	case cut.Sub(v.EventAt) > s.MaxAge:
		return "stale"
	}
	return ""
}
func RHEOFlowPoolRatio(flow, pool float64) (float64, bool) {
	if !rheoFlowPoolFinite(flow) || !rheoFlowPoolFinite(pool) || pool <= 0 {
		return 0, false
	}
	v := flow / pool
	return v, rheoFlowPoolFinite(v) && (flow == 0 || v != 0)
}

type rheoFlowPoolSample struct {
	x []float64
	y float64
}

func RunRHEOFlowPool(c RHEOFlowPoolConfig, rows []RHEOFlowPoolRow) (RHEOFlowPoolResult, error) {
	out := RHEOFlowPoolResult{Status: "HOLD", Synthetic: c.Synthetic, Config: c, RowN: len(rows), Excluded: map[string]int{}, MissingEvidence: []string{"actual publication and verified source/rights", "real AUM and depth", "New York ETF calendar and 1h/4h/7d", "new empirical holdout", "independent KTB"}}
	if !c.Synthetic {
		return out, nil
	}
	if !rheoFlowPoolDay(c.Start) || !rheoFlowPoolDay(c.Split) || !rheoFlowPoolDay(c.End) || !c.Start.Before(c.Split) || !c.Split.Before(c.End) || !rheoFlowPoolFinite(c.Ridge) || c.Ridge <= 0 || len(rows) > 100000 {
		return out, fmt.Errorf("invalid frozen protocol")
	}
	for i, s := range []RHEOFlowPoolSpec{c.Flow, c.AUM, c.MarketCap, c.Turnover, c.PriorReturn, c.Outcome} {
		unit := "USD"
		if i >= 4 {
			unit = "LOG_RETURN"
		}
		if !rheoFlowPoolSpec(s, unit) {
			return out, fmt.Errorf("invalid manifest %d", i)
		}
	}
	if c.AUM.Source != c.Flow.Source || c.AUM.Universe != c.Flow.Universe || c.AUM.Venue != c.Flow.Venue {
		return out, fmt.Errorf("ETF universe mismatch")
	}
	if c.Turnover.Window <= 0 || c.Turnover.Window%(24*time.Hour) != 0 {
		return out, fmt.Errorf("turnover window must be fixed completed days")
	}
	if c.Turnover.Venue != c.PriorReturn.Venue || c.Turnover.Venue != c.Outcome.Venue || c.Turnover.Universe != c.PriorReturn.Universe || c.Turnover.Universe != c.Outcome.Universe {
		return out, fmt.Errorf("venue/universe mismatch")
	}
	if c.IncludeDepth && (c.Depth.DepthBPS <= 0 || !rheoFlowPoolSpec(c.Depth, "USD") || c.Depth.Venue != c.Turnover.Venue || c.Depth.Universe != c.Turnover.Universe) {
		return out, fmt.Errorf("invalid depth manifest")
	}
	var train, test []rheoFlowPoolSample
	var prev time.Time
	for _, r := range rows {
		cut := r.Cutoff
		if !rheoFlowPoolDay(cut) || (!prev.IsZero() && !cut.After(prev)) {
			return out, fmt.Errorf("cutoffs must be strictly increasing UTC days")
		}
		prev = cut
		if cut.Before(c.Start) || !cut.Before(c.End) {
			out.Excluded["outside_protocol"]++
			continue
		}
		values := []RHEOFlowPoolValue{r.Flow, r.AUM, r.MarketCap, r.Turnover, r.PriorReturn}
		specs := []RHEOFlowPoolSpec{c.Flow, c.AUM, c.MarketCap, c.Turnover, c.PriorReturn}
		names := []string{"flow", "aum", "market_cap", "turnover", "prior_return"}
		if c.IncludeDepth {
			values = append(values, r.Depth)
			specs = append(specs, c.Depth)
			names = append(names, "depth")
		}
		reason := ""
		for i, v := range values {
			if e := rheoFlowPoolCheck(v, specs[i], cut, i == 1 || i == 2 || i == 3 || i == 5, i == 1 || i == 2 || i == 3 || i == 4 || i == 5); e != "" {
				reason = names[i] + ":" + e
				break
			}
		}
		if reason != "" {
			out.Excluded[reason]++
			continue
		}
		if !rheoFlowPoolDay(r.Turnover.EventAt) || !rheoFlowPoolDay(r.Turnover.WindowStart) || !r.Turnover.WindowStart.Add(c.Turnover.Window).Equal(r.Turnover.EventAt) {
			out.Excluded["turnover:window"]++
			continue
		}
		// Synthetic outcome is the log return over the interval starting strictly AFTER
		// prediction cutoff (the first full future UTC day, from cut+24h to cut+48h).
		// EventAt binds its end; cutoff is immutable, not adjusted to publication time.
		end := cut.Add(48 * time.Hour)
		boundary := c.End
		if cut.Before(c.Split) {
			boundary = c.Split
		}
		if !end.Before(boundary) {
			out.Excluded["purge:crossing_label"]++
			continue
		}
		// Equality at split also purged; labels must actually be known strictly before split.
		if !r.Outcome.Present || !r.Outcome.Synthetic || r.Outcome.Spec != c.Outcome || !rheoFlowPoolFinite(r.Outcome.Value) || !rheoFlowPoolUTC(r.Outcome.EventAt) || !rheoFlowPoolUTC(r.Outcome.AvailableAt) || !r.Outcome.EventAt.Equal(end) || r.Outcome.AvailableAt.Before(end) {
			out.Excluded["outcome:invalid"]++
			continue
		}
		if !r.Outcome.AvailableAt.Before(boundary) {
			out.Excluded["purge:late_label"]++
			continue
		}
		flow := r.Flow.Value
		raw, ok := RHEOFlowPoolRatio(flow, 1e9)
		a, oka := RHEOFlowPoolRatio(flow, r.AUM.Value)
		m, okm := RHEOFlowPoolRatio(flow, r.MarketCap.Value)
		t, okt := RHEOFlowPoolRatio(flow, r.Turnover.Value)
		liquidity, okl := RHEOFlowPoolRatio(r.Turnover.Value, r.MarketCap.Value)
		inter := a * liquidity
		if !ok || !oka || !okm || !okt || !okl || !rheoFlowPoolFinite(inter) || (a != 0 && inter == 0) {
			out.Excluded["feature:numeric"]++
			continue
		}
		x := []float64{r.PriorReturn.Value, raw, a, m, t, inter}
		if c.IncludeDepth {
			d, good := RHEOFlowPoolRatio(flow, r.Depth.Value)
			if !good {
				out.Excluded["depth:numeric"]++
				continue
			}
			x = append(x, d)
		}
		s := rheoFlowPoolSample{x, r.Outcome.Value}
		if cut.Before(c.Split) {
			train = append(train, s)
		} else {
			test = append(test, s)
		}
	}
	out.TrainN, out.TestN = len(train), len(test)
	if len(train) < 8 || len(test) < 4 {
		return out, nil
	}
	models := []struct {
		name, unit string
		idx        []int
	}{
		{"M0", "prior log return", []int{0}},
		{"M1", "signed USD billions", []int{1}},
		{"M2a", "flow / same-universe AUM", []int{2}},
		{"M2b", "flow / market cap (size proxy)", []int{3}},
		{"M3a", "flow / completed turnover", []int{4}},
		{"M4", "AUM ratio; AUM ratio x prior turnover/market cap", []int{2, 5}},
	}
	if c.IncludeDepth {
		models = append(models, struct {
			name, unit string
			idx        []int
		}{"M3b", "flow / fixed-bps depth (caller-frozen universe)", []int{6}})
	}
	for _, model := range models {
		m, err := rheoFlowPoolFit(train, test, model.idx, c.Ridge)
		if err != nil {
			return out, fmt.Errorf("%s: %w", model.name, err)
		}
		m.Model, m.FeatureUnit = model.name, model.unit
		out.Models = append(out.Models, m)
	}
	out.Status = "SYNTHETIC_COMPARISON_ONLY"
	return out, nil
}

// Train-only centering/scaling and deterministic centered ridge for <=2 features.
// A constant column is explicitly zero with scale 0; no test-time refitting.
// Metrics never award success; negative R² is retained, and 0 denominator is UNKNOWN.
// TestErrorSD is descriptive dispersion, not an IID confidence interval.
func rheoFlowPoolFit(tr, te []rheoFlowPoolSample, ids []int, ridge float64) (RHEOFlowPoolMetrics, error) {
	m := RHEOFlowPoolMetrics{TrainN: len(tr), TestN: len(te)}
	n := float64(len(tr))
	p := len(ids)
	m.Centers = make([]float64, p)
	m.Scales = make([]float64, p)
	m.Coefficients = make([]float64, p+1)
	for _, s := range tr {
		m.Coefficients[0] += s.y / n
		for j, id := range ids {
			m.Centers[j] += s.x[id] / n
		}
	}
	mean := m.Coefficients[0]
	for _, s := range tr {
		for j, id := range ids {
			d := s.x[id] - m.Centers[j]
			m.Scales[j] += d * d / n
		}
	}
	for j := range ids {
		m.Scales[j] = math.Sqrt(m.Scales[j])
		if !rheoFlowPoolFinite(m.Scales[j]) || !rheoFlowPoolFinite(m.Centers[j]) {
			return m, fmt.Errorf("scale overflow")
		}
	}
	z := func(s rheoFlowPoolSample, j int) float64 {
		if m.Scales[j] == 0 {
			return 0
		}
		return (s.x[ids[j]] - m.Centers[j]) / m.Scales[j]
	}
	var g [2][2]float64
	var b [2]float64
	for j := 0; j < p; j++ {
		g[j][j] = ridge
	}
	for _, s := range tr {
		for j := 0; j < p; j++ {
			v := z(s, j)
			b[j] += v * (s.y - mean)
			for k := 0; k < p; k++ {
				g[j][k] += v * z(s, k)
			}
		}
	}
	if p == 1 {
		m.Coefficients[1] = b[0] / g[0][0]
	} else {
		// Cholesky, avoid explicit determinant cancellation.
		l := math.Sqrt(g[0][0])
		off := g[1][0] / l
		q := g[1][1] - off*off
		if !rheoFlowPoolFinite(q) || q <= 0 {
			return m, fmt.Errorf("rank/numeric failure")
		}
		u := b[0] / l
		v := (b[1] - off*u) / math.Sqrt(q)
		m.Coefficients[2] = v / math.Sqrt(q)
		m.Coefficients[1] = (u - off*m.Coefficients[2]) / l
	}
	for _, v := range m.Coefficients {
		if !rheoFlowPoolFinite(v) {
			return m, fmt.Errorf("nonfinite fit")
		}
	}
	var se, base, errMean, errM2 float64
	for i, s := range te {
		pred := mean
		for j := 0; j < p; j++ {
			pred += m.Coefficients[j+1] * z(s, j)
		}
		e := s.y - pred
		d := s.y - mean
		se += e * e
		base += d * d
		w := e - errMean
		errMean += w / float64(i+1)
		errM2 += w * (e - errMean)
		// Flat predictions or labels do not silently count as successful signs.
		if s.y != 0 && pred != 0 {
			m.SignN++
			if (pred > 0) == (s.y > 0) {
				m.SignCorrect++
			}
		}
	}
	if !rheoFlowPoolFinite(se) || !rheoFlowPoolFinite(base) || !rheoFlowPoolFinite(errM2) || errM2 < 0 {
		return m, fmt.Errorf("metric overflow")
	}
	m.RMSE = math.Sqrt(se / float64(len(te)))
	if base > 0 {
		m.R2 = 1 - se/base
		m.R2Known = rheoFlowPoolFinite(m.R2)
		if !m.R2Known {
			return m, fmt.Errorf("R2 overflow")
		}
	}
	if m.SignN > 0 {
		m.SignKnown = true
		m.SignAccuracy = float64(m.SignCorrect) / float64(m.SignN)
	}
	if len(te) > 1 {
		m.TestErrorSDKnown = true
		m.TestErrorSD = math.Sqrt(errM2 / float64(len(te)-1))
	}
	return m, nil
}
