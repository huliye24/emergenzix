package strategy

import (
	"errors"
	"math"
)

type T900x354C044Event struct {
	ID             string
	EventMs        int64
	AvailableMs    int64
	Actual         float64
	Expected       float64
	Revised        float64
	Registered     bool
	Policy         bool
	HasExpectation bool
}

type T900x354C044Result struct {
	Surprise     float64
	Direction    int
	Status       string
	UsedRevision bool
}

// C044EvaluateMacroSurprise simulates a registered macro event using the
// ex-ante expectation and the first available actual value; later revisions
// are carried only as metadata and never used for the surprise.
func T900x354C044EvaluateMacroSurprise(e T900x354C044Event, cutoffMs int64) (T900x354C044Result, error) {
	out := T900x354C044Result{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if e.ID == "" || e.EventMs <= 0 || e.AvailableMs <= 0 || cutoffMs <= 0 {
		return out, errors.New("invalid event identity or timestamps")
	}
	if !e.Registered || (!e.Policy && e.EventMs > cutoffMs) {
		return out, nil
	}
	if e.AvailableMs > cutoffMs {
		return out, nil
	}
	if !e.HasExpectation || !finite(e.Actual) || !finite(e.Expected) || !finite(e.Revised) {
		return out, nil
	}
	out.Surprise = e.Actual - e.Expected
	switch {
	case out.Surprise > 0:
		out.Direction = 1
	case out.Surprise < 0:
		out.Direction = -1
	}
	if math.IsNaN(out.Surprise) || math.IsInf(out.Surprise, 0) {
		return T900x354C044Result{Status: "UNKNOWN"}, errors.New("surprise overflow")
	}
	out.Status = "OK"
	out.UsedRevision = false
	return out, nil
}
