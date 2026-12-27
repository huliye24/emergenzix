package strategy

import (
	"errors"
	"math"
)

const (
	KILRL16StatusOK      = "OK"
	KILRL16StatusUnknown = "UNKNOWN"
	KILRL16StatusInvalid = "INVALID"
)

type KILRL16Step struct {
	EpisodeID      string
	Reward         float64
	Value          float64
	NextValue      float64
	Done           bool
	Truncated      bool
	BootstrapKnown bool
}

type KILRL16Config struct {
	Gamma        float64
	Lambda       float64
	ValueVersion string
}

type KILRL16Result struct {
	Status       string
	Advantages   []float64
	ValueTargets []float64
	ValueVersion string
	Reasons      []string
}

// KILRL16Compute computes GAE(lambda) for bounded offline trajectories.
// A true terminal uses no bootstrap; time-limit truncation requires a known
// NextValue. Recursion never crosses an episode boundary.
func KILRL16Compute(steps []KILRL16Step, cfg KILRL16Config) (KILRL16Result, error) {
	out := KILRL16Result{Status: KILRL16StatusInvalid, ValueVersion: cfg.ValueVersion}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(steps) == 0 || len(steps) > 1_000_000 || cfg.ValueVersion == "" ||
		!finite(cfg.Gamma) || !finite(cfg.Lambda) || cfg.Gamma < 0 || cfg.Gamma > 1 || cfg.Lambda < 0 || cfg.Lambda > 1 {
		out.Reasons = append(out.Reasons, "invalid_config_or_bounds")
		return out, errors.New("invalid GAE config")
	}
	for _, s := range steps {
		if s.EpisodeID == "" || !finite(s.Reward) || !finite(s.Value) || !finite(s.NextValue) || (s.Done && s.Truncated) {
			out.Reasons = append(out.Reasons, "invalid_step")
			return out, errors.New("invalid GAE step")
		}
		if s.Truncated && !s.BootstrapKnown {
			out.Status = KILRL16StatusUnknown
			out.Reasons = append(out.Reasons, "missing_truncation_bootstrap")
			return out, errors.New("missing truncation bootstrap")
		}
	}
	n := len(steps)
	out.Advantages = make([]float64, n)
	out.ValueTargets = make([]float64, n)
	nextAdv := 0.0
	for i := n - 1; i >= 0; i-- {
		s := steps[i]
		sameEpisodeNext := i+1 < n && steps[i+1].EpisodeID == s.EpisodeID
		continuation := 0.0
		nextV := 0.0
		aNext := 0.0
		if s.Done {
			continuation = 0
		} else if s.Truncated {
			// Time-limit bootstrap: known next value, no return recursion.
			continuation = 1
			nextV = s.NextValue
			aNext = 0
		} else if sameEpisodeNext {
			continuation = 1
			nextV = steps[i+1].Value
			aNext = nextAdv
		}
		delta := s.Reward + cfg.Gamma*nextV*continuation - s.Value
		adv := delta + cfg.Gamma*cfg.Lambda*continuation*aNext
		if !finite(delta) || !finite(adv) || !finite(adv+s.Value) {
			out.Status = KILRL16StatusInvalid
			out.Reasons = append(out.Reasons, "numeric_overflow")
			return out, errors.New("GAE overflow")
		}
		out.Advantages[i] = adv
		out.ValueTargets[i] = adv + s.Value
		nextAdv = adv
	}
	out.Status = KILRL16StatusOK
	return out, nil
}
