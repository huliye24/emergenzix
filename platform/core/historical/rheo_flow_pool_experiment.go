package historical

import (
	"fmt"
	"math"
	"strings"
	"time"
	_ "time/tzdata"
)

// RHEOFlowPool v0 is a synthetic-only UTC predictive experiment.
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
	SessionID            string
}
type RHEOFlowPoolRow struct {
	Cutoff                                                      time.Time
	Flow, AUM, MarketCap, Turnover, Depth, PriorReturn, Outcome RHEOFlowPoolValue
}

// RHEOFlowPoolSession is a caller-frozen completed session, NOT an exchange calendar oracle.
type RHEOFlowPoolSession struct {
	ID          string
	Open, Close time.Time
}
type RHEOFlowPoolConfig struct {
	Flow, AUM, MarketCap, Turnover, Depth, PriorReturn, Outcome RHEOFlowPoolSpec
	Start, ValidationStart, Split, End                          time.Time // train / validation / test boundaries; End exclusive label availability
	IncludeDepth, Synthetic                                     bool
	Horizon, DecisionStep, LabelLag                             time.Duration // label start is cutoff + strictly positive lag
	Calendar                                                    string        // SYNTHETIC_SESSIONS or ETF_NY; no inferred sessions
	Sessions                                                    []RHEOFlowPoolSession
	BlockDuration                                               time.Duration // fixed ex ante; no inference from IID assumption
	Ridge                                                       float64       // frozen positive penalty on standardized predictors sum-of-squares
}
type RHEOFlowPoolMetrics struct {
	Model, FeatureUnit                   string
	Coefficients                         []float64 // intercept and standardized feature effects, in log-return units
	Centers, Scales                      []float64
	TrainN, TestN, SignN, SignCorrect    int
	EvalN                                int
	EvaluationSplit                      string
	TrainMean                            float64 // identical baseline across all models
	R2, RMSE, SignAccuracy, TestErrorSD  float64
	R2Known, SignKnown, TestErrorSDKnown bool
	BlockN                               int
	PairedMSEMin, PairedMSEMax           float64 // block mean(model squared loss - train-mean baseline squared loss)
	BlockSensitivityKnown                bool
	InferentialUncertaintyKnown          bool // always false absent validated sampling assumptions
}

// RHEOFlowPoolSelection is determined exclusively by the first valid feature/PIT
// row for each frozen ETF session. Future label absence never changes selection.
type RHEOFlowPoolSelection struct {
	SessionID string
	Cutoff    time.Time
}
type RHEOFlowPoolCoverage struct {
	Rows, SelectedN, EligibleN int
	Excluded                   map[string]int
}
type RHEOFlowPoolResult struct {
	ValidationN                                     int
	TrainCoverage, ValidationCoverage, TestCoverage RHEOFlowPoolCoverage
	ValidationModels                                []RHEOFlowPoolMetrics
	DescriptiveStatus, HeldoutPolicy, FitPolicy     string
	Selected                                        []RHEOFlowPoolSelection
	Status                                          string
	Synthetic                                       bool
	Config                                          RHEOFlowPoolConfig
	RowN, TrainN, TestN                             int
	Excluded                                        map[string]int
	Models                                          []RHEOFlowPoolMetrics
	MissingEvidence                                 []string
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
	x                            []float64
	y                            float64
	cutoff, labelStart, labelEnd time.Time
}

func rheoFlowPoolGrid(t time.Time, step time.Duration) bool {
	return rheoFlowPoolUTC(t) && step > 0 && step%time.Hour == 0 && t.Nanosecond() == 0 && t.Unix()%int64(step/time.Second) == 0
}
func rheoFlowPoolHorizon(h time.Duration) bool {
	return h == time.Hour || h == 4*time.Hour || h == 24*time.Hour || h == 7*24*time.Hour
}
func rheoFlowPoolSessionIndex(c RHEOFlowPoolConfig) (map[string]int, error) {
	if c.Calendar != "SYNTHETIC_SESSIONS" && c.Calendar != "ETF_NY" {
		return nil, fmt.Errorf("unknown calendar")
	}
	if len(c.Sessions) < 2 || len(c.Sessions) > 100001 {
		return nil, fmt.Errorf("missing frozen sessions")
	}
	// Embedded timezone data is loaded only for named New York calendar validation.
	var ny *time.Location
	if c.Calendar == "ETF_NY" {
		var e error
		ny, e = time.LoadLocation("America/New_York")
		if e != nil {
			return nil, fmt.Errorf("NY timezone unavailable: %w", e)
		}
	}
	index := make(map[string]int, len(c.Sessions))
	for i, s := range c.Sessions {
		if s.ID == "" || strings.TrimSpace(s.ID) != s.ID || !rheoFlowPoolUTC(s.Open) || !rheoFlowPoolUTC(s.Close) || !s.Open.Before(s.Close) || (i > 0 && !s.Open.After(c.Sessions[i-1].Close)) {
			return nil, fmt.Errorf("invalid session %d", i)
		}
		if _, ok := index[s.ID]; ok {
			return nil, fmt.Errorf("duplicate session")
		}
		if ny != nil {
			a, b := s.Open.In(ny), s.Close.In(ny)
			if s.ID != a.Format("2006-01-02") || s.ID != b.Format("2006-01-02") || a.Weekday() == time.Saturday || a.Weekday() == time.Sunday || a.Hour() != 9 || a.Minute() != 30 || a.Second() != 0 || a.Nanosecond() != 0 || (b.Hour() != 13 && b.Hour() != 16) || b.Minute() != 0 || b.Second() != 0 || b.Nanosecond() != 0 {
				return nil, fmt.Errorf("NY session identity/time %d", i)
			}
		}
		index[s.ID] = i
	}
	return index, nil
}
func RunRHEOFlowPool(c RHEOFlowPoolConfig, rows []RHEOFlowPoolRow) (RHEOFlowPoolResult, error) {
	out := RHEOFlowPoolResult{DescriptiveStatus: "NOT_EVALUATED", HeldoutPolicy: "FIXED_ONE_EVALUATION_PER_MODEL_PER_CALL_NO_CROSS_CALL_GUARANTEE", FitPolicy: "FIXED_RIDGE_TRAIN_ONLY_NO_SELECTION", TrainCoverage: RHEOFlowPoolCoverage{Excluded: map[string]int{}}, ValidationCoverage: RHEOFlowPoolCoverage{Excluded: map[string]int{}}, TestCoverage: RHEOFlowPoolCoverage{Excluded: map[string]int{}}, Status: "HOLD", Synthetic: c.Synthetic, Config: c, RowN: len(rows), Excluded: map[string]int{}, MissingEvidence: []string{"actual publication and verified source/rights", "real AUM and depth", "independent ETF calendar completeness and session publication evidence", "formal inferential uncertainty", "new empirical holdout", "independent KTB"}}
	if !c.Synthetic {
		return out, nil
	}
	if !rheoFlowPoolHorizon(c.Horizon) || !rheoFlowPoolHorizon(c.DecisionStep) || c.LabelLag <= 0 || c.LabelLag%time.Hour != 0 || c.LabelLag > 7*24*time.Hour || c.End.Sub(c.Start) > 20*365*24*time.Hour || c.BlockDuration > 365*24*time.Hour || c.BlockDuration < c.Horizon || c.BlockDuration%c.DecisionStep != 0 || !rheoFlowPoolGrid(c.Start, c.DecisionStep) || !rheoFlowPoolGrid(c.ValidationStart, c.DecisionStep) || !rheoFlowPoolGrid(c.Split, c.DecisionStep) || !rheoFlowPoolGrid(c.End, c.DecisionStep) || !c.Start.Before(c.ValidationStart) || !c.ValidationStart.Before(c.Split) || !c.Split.Before(c.End) || !rheoFlowPoolFinite(c.Ridge) || c.Ridge <= 0 || len(rows) > 100000 {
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
	sessionIndex, e := rheoFlowPoolSessionIndex(c)
	if e != nil {
		return out, e
	}
	// Snapshot the slice so output protocol does not alias caller-owned memory.
	out.Config.Sessions = append([]RHEOFlowPoolSession(nil), c.Sessions...)
	var train, validation, test []rheoFlowPoolSample
	seen := map[string]bool{}
	var prev time.Time
	for _, r := range rows {
		cut := r.Cutoff
		if !rheoFlowPoolGrid(cut, c.DecisionStep) || (!prev.IsZero() && !cut.After(prev)) {
			return out, fmt.Errorf("cutoffs must be strictly increasing UTC decision grid")
		}
		prev = cut
		if cut.Before(c.Start) || !cut.Before(c.End) {
			out.Excluded["outside_protocol"]++
			continue
		}
		coverage := &out.TestCoverage
		boundary := c.End
		if cut.Before(c.ValidationStart) {
			coverage = &out.TrainCoverage
			boundary = c.ValidationStart
		} else if cut.Before(c.Split) {
			coverage = &out.ValidationCoverage
			boundary = c.Split
		}
		coverage.Rows++
		exclude := func(reason string) { out.Excluded[reason]++; coverage.Excluded[reason]++ }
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
			exclude(reason)
			continue
		}
		i, known := sessionIndex[r.Flow.SessionID]
		if !known || i < 1 || r.AUM.SessionID != c.Sessions[i-1].ID || !r.Flow.EventAt.Equal(c.Sessions[i].Close) || !r.AUM.EventAt.Equal(c.Sessions[i-1].Close) {
			exclude("etf:session_scope")
			continue
		}
		// The flow report is not imputed at session close; actual AvailableAt validated above.
		// Repeat use of a session is rejected, rather than presenting stale forward fills as independent samples.
		if seen[r.Flow.SessionID] {
			exclude("etf:session_reuse")
			continue
		}
		if !rheoFlowPoolUTC(r.PriorReturn.WindowStart) || !r.PriorReturn.WindowStart.Add(c.DecisionStep).Equal(r.PriorReturn.EventAt) {
			exclude("prior_return:window")
			continue
		}
		if !rheoFlowPoolDay(r.Turnover.EventAt) || !rheoFlowPoolDay(r.Turnover.WindowStart) || !r.Turnover.WindowStart.Add(c.Turnover.Window).Equal(r.Turnover.EventAt) {
			exclude("turnover:window")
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
			exclude("feature:numeric")
			continue
		}
		x := []float64{r.PriorReturn.Value, raw, a, m, t, inter}
		if c.IncludeDepth {
			d, good := RHEOFlowPoolRatio(flow, r.Depth.Value)
			if !good {
				exclude("depth:numeric")
				continue
			}
			x = append(x, d)
		}
		// Freeze first feature/PIT-eligible decision per session BEFORE looking at any
		// future outcome, including its availability or purge disposition.
		seen[r.Flow.SessionID] = true
		out.Selected = append(out.Selected, RHEOFlowPoolSelection{r.Flow.SessionID, cut})
		coverage.SelectedN++
		// Explicit label window on continuous UTC crypto time; ETF sessions only gate inputs.
		labelStart := cut.Add(c.LabelLag)
		end := labelStart.Add(c.Horizon)
		if !rheoFlowPoolUTC(labelStart) || !rheoFlowPoolUTC(end) || !labelStart.After(cut) || !end.After(labelStart) {
			return out, fmt.Errorf("invalid label time")
		}

		if !end.Before(boundary) {
			exclude("purge:crossing_label")
			continue
		}
		// Equality at split also purged; labels must actually be known strictly before split.
		if !r.Outcome.Present || !r.Outcome.Synthetic || r.Outcome.Spec != c.Outcome || !rheoFlowPoolFinite(r.Outcome.Value) || !rheoFlowPoolUTC(r.Outcome.EventAt) || !rheoFlowPoolUTC(r.Outcome.AvailableAt) || !r.Outcome.WindowStart.Equal(labelStart) || !rheoFlowPoolUTC(r.Outcome.WindowStart) || !r.Outcome.EventAt.Equal(end) || r.Outcome.AvailableAt.Before(end) {
			exclude("outcome:invalid")
			continue
		}
		if !r.Outcome.AvailableAt.Before(boundary) {
			exclude("purge:late_label")
			continue
		}

		s := rheoFlowPoolSample{x: x, y: r.Outcome.Value, cutoff: cut, labelStart: labelStart, labelEnd: end}
		coverage.EligibleN++
		if cut.Before(c.ValidationStart) {
			train = append(train, s)
		} else if cut.Before(c.Split) {
			validation = append(validation, s)
		} else {
			test = append(test, s)
		}
	}
	out.TrainN, out.ValidationN, out.TestN = len(train), len(validation), len(test)
	if len(train) < 8 || len(validation) < 4 || len(test) < 4 {
		return out, nil
	}
	models := []struct {
		name, unit string
		idx        []int
	}{
		{"M0", "prior log return", []int{0}},
		{"M0Mean", "training mean log return", nil},
		{"M0Flat", "zero log return", nil},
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
		m, err := rheoFlowPoolFit(train, model.idx, c.Ridge)
		if err != nil {
			return out, fmt.Errorf("%s: %w", model.name, err)
		}
		m.Model, m.FeatureUnit = model.name, model.unit
		if model.name == "M0Flat" {
			m.Coefficients[0] = 0
		}
		val, err := rheoFlowPoolEvaluate(m, validation, model.idx, c.ValidationStart, c.BlockDuration, "VALIDATION")
		if err != nil {
			return out, fmt.Errorf("%s validation: %w", model.name, err)
		}
		held, err := rheoFlowPoolEvaluate(m, test, model.idx, c.Split, c.BlockDuration, "TEST")
		if err != nil {
			return out, fmt.Errorf("%s test: %w", model.name, err)
		}
		out.ValidationModels = append(out.ValidationModels, val)
		out.Models = append(out.Models, held)
	}
	out.Status = "SYNTHETIC_COMPARISON_ONLY"
	return out, nil
}

// Train-only centering/scaling and deterministic centered ridge for <=2 features.
// A constant column is explicitly zero with scale 0; no test-time refitting.
// Metrics never award success; negative R² is retained, and 0 denominator is UNKNOWN.
// TestErrorSD is descriptive dispersion, not an IID confidence interval.
func rheoFlowPoolFit(tr []rheoFlowPoolSample, ids []int, ridge float64) (RHEOFlowPoolMetrics, error) {
	m := RHEOFlowPoolMetrics{TrainN: len(tr)}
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
	m.TrainMean = mean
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
	} else if p == 2 {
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
	return m, nil
}
func rheoFlowPoolEvaluate(m RHEOFlowPoolMetrics, te []rheoFlowPoolSample, ids []int, split time.Time, blockDuration time.Duration, which string) (RHEOFlowPoolMetrics, error) {
	m.EvaluationSplit = which
	m.EvalN = len(te)
	if which == "TEST" {
		m.TestN = len(te)
	}
	// Defensive copies keep validation and test reports independent for callers.
	m.Coefficients = append([]float64(nil), m.Coefficients...)
	m.Centers = append([]float64(nil), m.Centers...)
	m.Scales = append([]float64(nil), m.Scales...)
	p := len(ids)
	z := func(s rheoFlowPoolSample, j int) float64 {
		if m.Scales[j] == 0 {
			return 0
		}
		return (s.x[ids[j]] - m.Centers[j]) / m.Scales[j]
	}
	var se, base, errMean, errM2 float64
	// Paired block sensitivity over fully contained, nonoverlapping label windows.
	// Gaps are allowed but no IID confidence interval is asserted. This is descriptive only.
	type block struct {
		sum float64
		n   int
	}
	blocks := map[int64]block{}
	var lastLabelEnd time.Time
	overlapping := false
	for i, s := range te {
		pred := m.Coefficients[0]
		for j := 0; j < p; j++ {
			pred += m.Coefficients[j+1] * z(s, j)
		}
		e := s.y - pred
		d := s.y - m.TrainMean
		if !lastLabelEnd.IsZero() && s.labelStart.Before(lastLabelEnd) {
			overlapping = true
		}
		lastLabelEnd = s.labelEnd
		index := int64(s.labelStart.Sub(split) / blockDuration)
		blockEnd := split.Add(time.Duration(index+1) * blockDuration)
		if !s.labelEnd.After(blockEnd) {
			b := blocks[index]
			b.sum += e*e - d*d
			b.n++
			blocks[index] = b
		}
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
	if !overlapping && len(blocks) >= 4 {
		for _, b := range blocks {
			v := b.sum / float64(b.n)
			if !rheoFlowPoolFinite(v) {
				return m, fmt.Errorf("block sensitivity overflow")
			}
			if m.BlockN == 0 || v < m.PairedMSEMin {
				m.PairedMSEMin = v
			}
			if m.BlockN == 0 || v > m.PairedMSEMax {
				m.PairedMSEMax = v
			}
			m.BlockN++
		}
		m.BlockSensitivityKnown = true
	}
	return m, nil
}
