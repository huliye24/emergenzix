package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C302MaxEvidence = 128

// Legacy function had no evidence, just identifiers. Always UNKNOWN.
func Confidence(_ []string) float64 { return math.NaN() }
func c302Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c302Synthetic(s string) bool { return c302Token(s) && strings.HasPrefix(s, "SYNTH_") }
func c302SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}

type C302Expected struct {
	ID, Source, Category string
	At                   int64
}
type C302Plan struct {
	Scope, Dataset, Version, Unit, Split, AbstractPairID string
	FrozenAt, Cutoff                                     int64
	Expected                                             []C302Expected
}
type C302Evidence struct {
	ID, PlanSHA, Source, Category, ReceiptSHA string
	At, AvailableAt                           int64
	Known, Supports, Contradicts              bool
}
type C302Report struct {
	PlanSHA, Status, EvidenceGrade, CalibrationStatus, AttributionStatus, EconomicStatus    string
	Expected, Known, Missing, NotDue, TimingSupport, ContextSupport, Contradictory, Neutral int
	ActualVerified, TradingPermitted                                                        bool
}

func C302PlanSHA(p C302Plan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.Unit != "UTC_UNIX_MS" || p.Split != "SYNTHETIC_DEV" || !c302Token(p.Dataset) || !c302Token(p.Version) || !c302Synthetic(p.AbstractPairID) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Expected) < 1 || len(p.Expected) > C302MaxEvidence {
		return ""
	}
	seen := map[string]bool{}
	prev := p.FrozenAt
	for _, x := range p.Expected {
		if !c302Synthetic(x.ID) || !c302Synthetic(x.Source) || seen[x.ID] || x.At <= prev || (x.Category != "TIMING_ONLY" && x.Category != "CONTEXT_ASSERTION") {
			return ""
		}
		prev = x.At
		seen[x.ID] = true
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C302-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C302ReceiptSHA(x C302Evidence) string {
	if !c302Synthetic(x.ID) || !c302Synthetic(x.Source) || !c302SHA(x.PlanSHA) || !x.Known || x.At <= 0 || x.AvailableAt < x.At || x.Supports && x.Contradicts || (x.Category != "TIMING_ONLY" && x.Category != "CONTEXT_ASSERTION") {
		return ""
	}
	x.ReceiptSHA = ""
	b, e := json.Marshal(x)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C302-evidence-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Grade only the completeness and consistency of abstract caller assertions.
// No chain access, identifier resolution, person/control attribution, graph
// traversal, real-wallet scoring, calibrated probability or market advice.
func C302Audit(p C302Plan, obs []C302Evidence) (C302Report, error) {
	var z C302Report
	bad := func() (C302Report, error) { return z, fmt.Errorf("invalid C302 synthetic evidence census") }
	sha := C302PlanSHA(p)
	if sha == "" || len(obs) > 2*C302MaxEvidence {
		return bad()
	}
	expected := map[string]C302Expected{}
	for _, w := range p.Expected {
		expected[w.ID] = w
	}
	by := map[string]C302Evidence{}
	sources := map[string]bool{}
	for _, x := range obs {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.At > p.Cutoff) {
			continue
		}
		if !c302Synthetic(x.ID) {
			return bad()
		}
		w, ok := expected[x.ID]
		if !ok || x.At != w.At || x.At > p.Cutoff || x.PlanSHA != sha || x.Source != w.Source || x.Category != w.Category {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.Supports || x.Contradicts || x.ReceiptSHA != "" {
				return bad()
			}
			continue
		}
		if _, ok := by[x.ID]; ok {
			return bad()
		}
		if !c302SHA(x.ReceiptSHA) || x.ReceiptSHA != C302ReceiptSHA(x) {
			return bad()
		}
		by[x.ID] = x
	}
	r := C302Report{PlanSHA: sha, Status: "SYNTHETIC_EVIDENCE_GRADE_ONLY", EvidenceGrade: "UNKNOWN_INCOMPLETE", CalibrationStatus: "UNKNOWN_NO_CALIBRATION", AttributionStatus: "UNKNOWN_NO_CONTROL_OR_PERSON_INFERENCE", EconomicStatus: "UNKNOWN_NO_EXECUTION", Expected: len(p.Expected)}
	for _, w := range p.Expected {
		if w.At > p.Cutoff {
			r.NotDue++
			continue
		}
		x, ok := by[w.ID]
		if !ok {
			r.Missing++
			continue
		}
		r.Known++
		if x.Contradicts {
			r.Contradictory++
		} else if x.Supports {
			if x.Category == "TIMING_ONLY" {
				r.TimingSupport++
			} else {
				r.ContextSupport++
				sources[x.Source] = true
			}
		} else {
			r.Neutral++
		}
	}
	if r.Contradictory > 0 {
		r.EvidenceGrade = "CONFLICTED_ABSTRACT_EVIDENCE"
	} else if r.Known == r.Expected {
		if len(sources) >= 2 {
			r.EvidenceGrade = "MULTI_SOURCE_CALLER_ASSERTIONS_UNVERIFIED"
		} else if r.ContextSupport > 0 || r.TimingSupport > 0 {
			r.EvidenceGrade = "WEAK_ABSTRACT_EVIDENCE"
		} else {
			r.EvidenceGrade = "NO_SUPPORT_IN_SYNTHETIC_CENSUS"
		}
	}
	return r, nil
}
