package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

const KILDA13MaxFeatures = 1024
const KILDA13MaxAgeSeconds = 315360000

type KILDA13Observation struct {
	DecisionID, Instrument, Venue, Contract, SourceEvent          string
	Timestamp                                                     time.Time // actual source event time, not availability
	FeatureID, EvaluatorVersion, StrategyVersion, DatasetRevision string
	AvailableAt                                                   time.Time
	ModelVersion, Source, Kind, Quality, EvidenceSHA, ValueSHA    string
}
type KILDA13Feature struct {
	FeatureID, Kind, Source string
	MaxAgeSeconds           int64
}
type KILDA13Plan struct {
	DecisionID, Instrument, Venue, Contract, DatasetRevision, EvaluatorVersion, ModelVersion, StrategyVersion string
	Cutoff                                                                                                    time.Time
	Features                                                                                                  []KILDA13Feature
}
type KILDA13Slot struct {
	FeatureID, Kind, Source, Mask string
}
type KILDA13Snapshot struct {
	CanonicalHash               string
	Observations                []KILDA13Observation
	PlanSHA, Status             string
	Slots                       []KILDA13Slot
	Expected, Complete, Missing int
	// Late is a later audit-only counter, never part of the predecision hash.
	Late int
}

// The old API lacks an independently declared feature roster and exact plan
// identity. Retain signature but fail closed; it cannot mint trusted snapshots.
func KILDA13BuildSnapshot(observations []KILDA13Observation, decisionCutoff time.Time) (KILDA13Snapshot, error) {
	return KILDA13Snapshot{Status: "INVALID"}, errors.New("explicit frozen decision plan required")
}
func KILDA13ID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range []byte(s) {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}
func KILDA13SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILDA13Time(t time.Time) bool {
	return t.Location() == time.UTC && !t.IsZero() && t.Year() >= 1970 && t.Year() <= 9999
}
func KILDA13Kind(s string) bool {
	return s == "TICK" || s == "BAR" || s == "ORDER_FLOW" || s == "FUNDING" || s == "OPEN_INTEREST"
}
func KILDA13Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KILDA13CanonicalPlan(p KILDA13Plan) (KILDA13Plan, bool) {
	if len(p.Features) == 0 || len(p.Features) > KILDA13MaxFeatures || !KILDA13Time(p.Cutoff) {
		return KILDA13Plan{}, false
	}
	for _, v := range []string{p.DecisionID, p.Instrument, p.Venue, p.Contract, p.DatasetRevision, p.EvaluatorVersion, p.ModelVersion, p.StrategyVersion} {
		if !KILDA13ID(v) {
			return KILDA13Plan{}, false
		}
	}
	seen := map[string]bool{}
	for _, f := range p.Features {
		if !KILDA13ID(f.FeatureID) || seen[f.FeatureID] || !KILDA13Kind(f.Kind) || !KILDA13ID(f.Source) || f.MaxAgeSeconds <= 0 || f.MaxAgeSeconds > KILDA13MaxAgeSeconds {
			return KILDA13Plan{}, false
		}
		seen[f.FeatureID] = true
	}
	p.Features = append([]KILDA13Feature(nil), p.Features...)
	sort.Slice(p.Features, func(i, j int) bool { return p.Features[i].FeatureID < p.Features[j].FeatureID })
	return p, true
}
func KILDA13PlanSHA(p KILDA13Plan) string {
	p, ok := KILDA13CanonicalPlan(p)
	if !ok {
		return ""
	}
	return KILDA13Hash(struct {
		Domain string
		Plan   KILDA13Plan
	}{"KILDA13/plan/v1", p})
}

// KILDA13BuildBoundSnapshot checks caller-supplied synthetic metadata and
// hashes canonical predecision rows. It neither authenticates source receipts
// nor asserts actual data eligibility. Late/missing observations have the
// same UNKNOWN mask and no returned payload; later correction cannot replace
// a prior digest. Callers independently retain the expected frozen plan SHA.
func KILDA13BuildBoundSnapshot(p KILDA13Plan, expectedPlanSHA string, obs []KILDA13Observation) (KILDA13Snapshot, error) {
	invalid := func() (KILDA13Snapshot, error) {
		return KILDA13Snapshot{Status: "INVALID"}, errors.New("invalid decision context, evidence or budget")
	}
	p, ok := KILDA13CanonicalPlan(p)
	if !ok || len(obs) > len(p.Features) {
		return invalid()
	}
	plan := KILDA13PlanSHA(p)
	if expectedPlanSHA == "" {
		return KILDA13Snapshot{Status: "UNKNOWN"}, nil
	}
	if expectedPlanSHA != plan {
		return invalid()
	}
	wanted := map[string]KILDA13Feature{}
	for _, f := range p.Features {
		wanted[f.FeatureID] = f
	}
	seen := map[string]bool{}
	available := map[string]KILDA13Observation{}
	mask := map[string]string{}
	out := KILDA13Snapshot{PlanSHA: plan, Status: "UNKNOWN", Expected: len(p.Features)}
	for _, o := range obs {
		f, exists := wanted[o.FeatureID]
		if !exists || seen[o.FeatureID] || o.DecisionID != p.DecisionID || o.Instrument != p.Instrument || o.Venue != p.Venue || o.Contract != p.Contract || o.Kind != f.Kind || o.Source != f.Source || o.EvaluatorVersion != p.EvaluatorVersion || o.StrategyVersion != p.StrategyVersion || o.ModelVersion != p.ModelVersion || o.DatasetRevision != p.DatasetRevision {
			return invalid()
		}
		seen[o.FeatureID] = true
		if !KILDA13ID(o.SourceEvent) || !KILDA13Time(o.Timestamp) || !KILDA13Time(o.AvailableAt) || o.AvailableAt.Before(o.Timestamp) || !(o.Quality == "GOOD" || o.Quality == "BAD" || o.Quality == "UNKNOWN") {
			return invalid()
		}
		for _, v := range []string{o.EvidenceSHA, o.ValueSHA} {
			if v != "" && !KILDA13SHA(v) {
				return invalid()
			}
		}
		if o.AvailableAt.After(p.Cutoff) {
			out.Late++
			continue
		}
		if o.Timestamp.After(p.Cutoff) {
			return invalid()
		}
		if p.Cutoff.Sub(o.Timestamp) > time.Duration(f.MaxAgeSeconds)*time.Second {
			mask[o.FeatureID] = "STALE"
			continue
		}
		if o.Quality == "BAD" {
			mask[o.FeatureID] = "BAD_QUALITY"
			continue
		}
		if o.Quality == "UNKNOWN" || o.EvidenceSHA == "" || o.ValueSHA == "" {
			mask[o.FeatureID] = "UNKNOWN"
			continue
		}
		mask[o.FeatureID] = "GOOD"
		available[o.FeatureID] = o
	}
	// The roster is sorted and copied; observation structs contain no slices,
	// pointers or mutable payload. Canonical hash covers all semantic fields.
	for _, f := range p.Features {
		m := mask[f.FeatureID]
		if m == "" {
			m = "UNKNOWN"
		}
		out.Slots = append(out.Slots, KILDA13Slot{f.FeatureID, f.Kind, f.Source, m})
		if m == "GOOD" {
			out.Observations = append(out.Observations, available[f.FeatureID])
			out.Complete++
		}
	}
	out.Missing = out.Expected - out.Complete
	if out.Missing == 0 {
		out.Status = "OK"
	}
	out.CanonicalHash = KILDA13Hash(struct {
		Domain, PlanSHA string
		Slots           []KILDA13Slot
		Observations    []KILDA13Observation
	}{"KILDA13/snapshot/v1", plan, out.Slots, out.Observations})
	if out.CanonicalHash == "" {
		return invalid()
	}
	return out, nil
}
