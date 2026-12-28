package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// RHEO-BELIEF is an offline, binary thesis filter. It is not a trained
// classifier, permission to trade, or an order/position executor.
const rheoBeliefEpsilon = 1e-12

type RHEOBeliefConfig struct {
	Version string
	// BaseAsset is caller-supplied provenance metadata, not independent evidence of source identity.
	BaseAsset string
	// Retention = P(H_t | H_{t-1}); Recovery = P(H_t | !H_{t-1}).
	Retention, Recovery float64
	Enter, Exit         float64
	// Evidence groups must represent conditionally independent, calibrated
	// likelihoods. Groups maps an expected group to its frozen calibration ID.
	// Group names alone do not establish independence.
	Groups map[string]string
	// A positive and a negative log LR of at least this magnitude are conflict.
	ConflictLogLR float64
}

type RHEOBeliefState struct {
	ConfigDigest string
	Cutoff       time.Time
	Probability  float64
	// Event watermarks prevent an already-consumed observation (including a
	// revision with a later publication time) from being used again.
	LastEvent map[string]time.Time
}

type RHEOBeliefEvidence struct {
	Group, CalibrationID string
	BaseAsset            string
	Known                bool
	EventAt, AvailableAt time.Time
	// Conditional likelihoods of the actually observed evidence, not
	// P(H|evidence). Caller must calibrate on an isolated past sample.
	GivenThesis, GivenNotThesis float64
}

type RHEOBeliefPosition string

const (
	RHEOBeliefFlat RHEOBeliefPosition = "FLAT"
	RHEOBeliefLong RHEOBeliefPosition = "LONG"
)

type RHEOBeliefRisk string

const (
	RHEOBeliefRiskClear   RHEOBeliefRisk = "CLEAR"
	RHEOBeliefRiskNoNew   RHEOBeliefRisk = "NO_NEW"
	RHEOBeliefRiskExit    RHEOBeliefRisk = "EXIT"
	RHEOBeliefRiskUnknown RHEOBeliefRisk = "UNKNOWN"
)

type RHEOBeliefAction string

const (
	RHEOBeliefEnter   RHEOBeliefAction = "ENTER_CANDIDATE"
	RHEOBeliefKeep    RHEOBeliefAction = "KEEP_CANDIDATE"
	RHEOBeliefExit    RHEOBeliefAction = "EXIT_CANDIDATE"
	RHEOBeliefWait    RHEOBeliefAction = "WAIT"
	RHEOBeliefUnknown RHEOBeliefAction = "UNKNOWN"
)

type RHEOBeliefResult struct {
	State                     RHEOBeliefState
	PredictedPrior, Posterior float64
	LogLikelihoodRatio        float64
	Used, Missing             []string
	Conflict, Saturated       bool
	Action                    RHEOBeliefAction
	Reason                    string
}

func rheoBeliefFinite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func rheoBeliefUnit(x float64) bool   { return rheoBeliefFinite(x) && x >= 0 && x <= 1 }
func rheoBeliefInterior(x float64) bool {
	return rheoBeliefFinite(x) && x >= rheoBeliefEpsilon && x <= 1-rheoBeliefEpsilon
}
func rheoBeliefDay(t time.Time) bool {
	return rheoBeliefUTC(t) && t.Hour() == 0 &&
		t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0
}
func rheoBeliefUTC(t time.Time) bool {
	if t.IsZero() || t.Location() != time.UTC {
		return false
	}
	seconds := t.Unix()
	epoch := time.Unix(0, 0).UTC()
	return time.Unix(seconds, int64(t.Nanosecond())).UTC().Equal(t) &&
		(t.Before(epoch) == (seconds < 0))
}

func rheoBeliefDigest(c RHEOBeliefConfig) (string, error) {
	validID := func(s string) bool { return utf8.ValidString(s) && strings.TrimSpace(s) != "" }
	if c.BaseAsset != "BTC" || !validID(c.Version) || len(c.Groups) == 0 || len(c.Groups) > 16 ||
		!rheoBeliefUnit(c.Retention) || !rheoBeliefUnit(c.Recovery) ||
		(c.Retention == 0 && c.Recovery == 0) || (c.Retention == 1 && c.Recovery == 1) ||
		!rheoBeliefInterior(c.Enter) || !rheoBeliefInterior(c.Exit) || c.Exit >= c.Enter ||
		!rheoBeliefFinite(c.ConflictLogLR) || c.ConflictLogLR < 0 {
		return "", errors.New("invalid belief configuration")
	}
	for g, id := range c.Groups {
		if !validID(g) || !validID(id) {
			return "", errors.New("missing evidence group or calibration ID")
		}
	}
	b, err := json.Marshal(c) // encoding/json sorts string map keys.
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// RHEONewBelief freezes config identity and a caller-supplied research prior.
func RHEONewBelief(c RHEOBeliefConfig, cutoff time.Time, prior float64) (RHEOBeliefState, error) {
	digest, err := rheoBeliefDigest(c)
	if err != nil {
		return RHEOBeliefState{}, err
	}
	if !rheoBeliefDay(cutoff) || !rheoBeliefInterior(prior) {
		return RHEOBeliefState{}, errors.New("invalid UTC initial cutoff or prior")
	}
	return RHEOBeliefState{ConfigDigest: digest, Cutoff: cutoff, Probability: prior, LastEvent: make(map[string]time.Time)}, nil
}

func rheoBeliefClamp(p float64) (float64, bool) {
	if p < rheoBeliefEpsilon {
		return rheoBeliefEpsilon, true
	}
	if p > 1-rheoBeliefEpsilon {
		return 1 - rheoBeliefEpsilon, true
	}
	return p, false
}
func rheoBeliefLogistic(x float64) float64 {
	if x >= 0 {
		return 1 / (1 + math.Exp(-x))
	}
	z := math.Exp(x)
	return z / (1 + z)
}

// RHEOUpdateBelief performs exactly one closed daily step. All expected
// groups must supply valid calibrated evidence before a model action is
// eligible. Partial evidence updates the probability but produces UNKNOWN.
// An independently supplied risk exit is not overridden by belief or missing
// observations. Invalid input returns an error and no valid candidate action;
// the caller's independent risk system must never depend on this function.
func RHEOUpdateBelief(c RHEOBeliefConfig, prev RHEOBeliefState, cutoff time.Time,
	evidence []RHEOBeliefEvidence, position RHEOBeliefPosition, risk RHEOBeliefRisk) (RHEOBeliefResult, error) {
	var out RHEOBeliefResult
	digest, err := rheoBeliefDigest(c)
	if err != nil {
		return out, err
	}
	if prev.ConfigDigest != digest || !rheoBeliefDay(prev.Cutoff) || !rheoBeliefDay(cutoff) ||
		!cutoff.After(prev.Cutoff) || cutoff.Sub(prev.Cutoff) != 24*time.Hour ||
		!cutoff.Equal(prev.Cutoff.Add(24*time.Hour)) || !rheoBeliefInterior(prev.Probability) ||
		prev.LastEvent == nil {
		return out, errors.New("invalid state, changed configuration, or nonconsecutive daily cutoff")
	}
	if position != RHEOBeliefFlat && position != RHEOBeliefLong {
		return out, errors.New("invalid position")
	}
	switch risk {
	case RHEOBeliefRiskClear, RHEOBeliefRiskNoNew, RHEOBeliefRiskExit, RHEOBeliefRiskUnknown:
	default:
		return out, errors.New("invalid risk state")
	}
	nextEvents := make(map[string]time.Time, len(prev.LastEvent))
	for g, t := range prev.LastEvent {
		if _, ok := c.Groups[g]; !ok || !rheoBeliefUTC(t) || t.After(prev.Cutoff) {
			return out, errors.New("invalid event watermark")
		}
		nextEvents[g] = t
	}
	if len(evidence) > len(c.Groups) {
		return out, errors.New("too many evidence records")
	}
	byGroup := make(map[string]RHEOBeliefEvidence, len(evidence))
	for _, e := range evidence {
		id, ok := c.Groups[e.Group]
		if !ok {
			return out, fmt.Errorf("unconfigured group %q", e.Group)
		}
		if _, exists := byGroup[e.Group]; exists {
			return out, fmt.Errorf("duplicate evidence group %q", e.Group)
		}
		byGroup[e.Group] = e
		if !e.Known {
			continue
		}
		if e.BaseAsset != c.BaseAsset || e.CalibrationID != id || !rheoBeliefUTC(e.EventAt) || !rheoBeliefUTC(e.AvailableAt) ||
			e.EventAt.After(e.AvailableAt) || e.AvailableAt.After(cutoff) ||
			!e.AvailableAt.After(prev.Cutoff) ||
			!rheoBeliefInterior(e.GivenThesis) || !rheoBeliefInterior(e.GivenNotThesis) {
			return out, fmt.Errorf("invalid or not-new calibrated observation in %q", e.Group)
		}
		if old, exists := prev.LastEvent[e.Group]; exists && !e.EventAt.After(old) {
			return out, fmt.Errorf("reused or revised observation in %q", e.Group)
		}
	}

	names := make([]string, 0, len(c.Groups))
	for g := range c.Groups {
		names = append(names, g)
	}
	sort.Strings(names)
	pred, satPrior := rheoBeliefClamp(c.Retention*prev.Probability + c.Recovery*(1-prev.Probability))
	var ll float64
	var supporting, opposing bool
	for _, g := range names {
		e, ok := byGroup[g]
		if !ok || !e.Known {
			out.Missing = append(out.Missing, g)
			continue
		}
		lr := math.Log(e.GivenThesis) - math.Log(e.GivenNotThesis)
		ll += lr
		if lr > 0 && lr >= c.ConflictLogLR {
			supporting = true
		}
		if lr < 0 && -lr >= c.ConflictLogLR {
			opposing = true
		}
		out.Used = append(out.Used, g)
		nextEvents[g] = e.EventAt
	}
	// A neutral update must preserve the prior exactly at decision thresholds.
	post, satPost := pred, false
	if ll != 0 {
		post, satPost = rheoBeliefClamp(rheoBeliefLogistic(math.Log(pred) - math.Log1p(-pred) + ll))
	}
	out.State = RHEOBeliefState{ConfigDigest: digest, Cutoff: cutoff, Probability: post, LastEvent: nextEvents}
	out.PredictedPrior = pred
	out.Posterior = post
	out.LogLikelihoodRatio = ll
	out.Conflict = supporting && opposing
	out.Saturated = satPrior || satPost
	// Independent risk veto has precedence over belief and completeness.
	switch {
	case risk == RHEOBeliefRiskExit:
		if position == RHEOBeliefLong {
			out.Action = RHEOBeliefExit
		} else {
			out.Action = RHEOBeliefWait
		}
		out.Reason = "independent_risk_exit"
	case risk == RHEOBeliefRiskUnknown:
		out.Action = RHEOBeliefUnknown
		out.Reason = "risk_unknown"
	case len(out.Missing) > 0:
		out.Action = RHEOBeliefUnknown
		out.Reason = "incomplete_calibrated_evidence"
	case position == RHEOBeliefLong && post <= c.Exit:
		out.Action = RHEOBeliefExit
		out.Reason = "thesis_falsified"
	case position == RHEOBeliefLong:
		out.Action = RHEOBeliefKeep
		out.Reason = "thesis_not_falsified"
	case risk == RHEOBeliefRiskNoNew:
		out.Action = RHEOBeliefWait
		out.Reason = "risk_no_new"
	case out.Conflict:
		out.Action = RHEOBeliefWait
		out.Reason = "conflicting_evidence"
	case post >= c.Enter:
		out.Action = RHEOBeliefEnter
		out.Reason = "thesis_supported"
	default:
		out.Action = RHEOBeliefWait
		out.Reason = "insufficient_posterior"
	}
	return out, nil
}
