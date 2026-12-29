package historical

import (
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// TrendDirection is a preregistered hypothesis direction, never a trade signal.
type TrendDirection string
const (
	TrendUp TrendDirection = "UP"
	TrendDown TrendDirection = "DOWN"
)

type TrendEvidenceKind string
const (
	// Driver evidence bears on the proposed driver. It does not establish causation.
	TrendDriverEvidence TrendEvidenceKind = "CAUSAL_DRIVER_EVIDENCE"
	TrendObservableProxy TrendEvidenceKind = "OBSERVABLE_PROXY"
	TrendPriceConfirmation TrendEvidenceKind = "PRICE_CONFIRMATION"
	TrendContextEvidence TrendEvidenceKind = "CONTEXTUAL_NOISE"
)

type TrendEvidenceStatus string
const (
	TrendEvidenceSupports TrendEvidenceStatus = "SUPPORTS"
	TrendEvidenceOpposes TrendEvidenceStatus = "OPPOSES"
	TrendEvidenceUnknown TrendEvidenceStatus = "UNKNOWN"
)

type TrendHypothesisStatus string
const (
	TrendHypothesisUnknown TrendHypothesisStatus = "UNKNOWN"
	TrendHypothesisSupported TrendHypothesisStatus = "HYPOTHESIS_SUPPORTED"
	TrendHypothesisOpposed TrendHypothesisStatus = "HYPOTHESIS_OPPOSED"
	TrendHypothesisConflict TrendHypothesisStatus = "CONFLICT"
	TrendHypothesisInvalidated TrendHypothesisStatus = "INVALIDATED"
)

type TrendEvidenceRequirement struct {
	ID string `json:"id"`
	Kind TrendEvidenceKind `json:"kind"`
}
type TrendDriverSpec struct {
	ID string `json:"id"`
	Hypothesis string `json:"hypothesis"`
	Evidence []TrendEvidenceRequirement `json:"evidence"`
}
type TrendInvalidationCondition struct {
	ID string `json:"id"`
	EvidenceID string `json:"evidence_id"`
	Predicate string `json:"predicate"`
	// TriggerWhen refers only to a caller-evaluated, categorical, frozen observation.
	TriggerWhen TrendEvidenceStatus `json:"trigger_when"`
}
type TrendRivalExplanation struct {
	ID string `json:"id"`
	Explanation string `json:"explanation"`
}
type TrendProposition struct {
	ID string `json:"id"`
	Version string `json:"version"`
	Instrument string `json:"instrument"`
	Direction TrendDirection `json:"direction"`
	Horizon time.Duration `json:"horizon_ns"`
	DecisionAt time.Time `json:"decision_at"`
	Drivers []TrendDriverSpec `json:"drivers"`
	Invalidations []TrendInvalidationCondition `json:"invalidations"`
	Rivals []TrendRivalExplanation `json:"rival_explanations"`
}
// TrendEvidenceObservation contains no price, score, threshold or inferred
// causal weight. All identities and timestamps are caller-supplied provenance.
type TrendEvidenceObservation struct {
	ID string `json:"id"`
	DriverID string `json:"driver_id"`
	Instrument string `json:"instrument"`
	EventAt time.Time `json:"event_at"`
	ObservedAt time.Time `json:"observed_at"`
	AvailableAt time.Time `json:"available_at"`
	ValidUntil time.Time `json:"valid_until"`
	Status TrendEvidenceStatus `json:"status"`
}

type TrendEvidenceView struct {
	Requirement TrendEvidenceRequirement `json:"requirement"`
	Status TrendEvidenceStatus `json:"status"`
	Reason string `json:"reason"`
	// Only admissible point-in-time records are returned. Raw input is never
	// modified; late/invalid observations cannot enter downstream evaluation.
	Observation *TrendEvidenceObservation `json:"observation,omitempty"`
}
type TrendDriverView struct {
	ID string `json:"id"`
	Status TrendHypothesisStatus `json:"status"`
	Evidence []TrendEvidenceView `json:"evidence"`
}
type TrendInvalidationStatus string
const (
	TrendInvalidationUnknown TrendInvalidationStatus = "UNKNOWN"
	TrendInvalidationClear TrendInvalidationStatus = "NOT_TRIGGERED"
	TrendInvalidationTriggered TrendInvalidationStatus = "TRIGGERED"
)
type TrendInvalidationView struct {
	ID string `json:"id"`
	EvidenceID string `json:"evidence_id"`
	Status TrendInvalidationStatus `json:"status"`
}
type TrendPropositionSnapshot struct {
	Proposition TrendProposition `json:"proposition"`
	HorizonEnd time.Time `json:"horizon_end"`
	Status TrendHypothesisStatus `json:"status"`
	Drivers []TrendDriverView `json:"drivers"`
	Invalidations []TrendInvalidationView `json:"invalidations"`
}

func trendContractText(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.ValidString(s)
}
func trendContractUTC(t time.Time) bool {
	if t.IsZero() || t.Location() != time.UTC || t.Year() < 1 || t.Year() > 9999 { return false }
	return time.Unix(t.Unix(), int64(t.Nanosecond())).UTC().Equal(t)
}
func trendContractKind(k TrendEvidenceKind) bool {
	switch k {
	case TrendDriverEvidence, TrendObservableProxy, TrendPriceConfirmation, TrendContextEvidence:
		return true
	}
	return false
}
func trendContractStatus(s TrendEvidenceStatus) bool {
	return s == TrendEvidenceSupports || s == TrendEvidenceOpposes || s == TrendEvidenceUnknown
}

// EvaluateTrendProposition creates a deterministic research snapshot of a
// frozen hypothesis. Hypothesis support is descriptive, not proof of causality,
// market validity, or a decision to trade. Missing or conflicting required
// evidence cannot be hidden by aggregation; a triggered, predeclared
// falsifier invalidates even a proposition with otherwise supportive evidence.
func EvaluateTrendProposition(p TrendProposition, observations []TrendEvidenceObservation) (TrendPropositionSnapshot, error) {
	if !trendContractText(p.ID) || !trendContractText(p.Version) || !trendContractText(p.Instrument) ||
		(p.Direction != TrendUp && p.Direction != TrendDown) || !trendContractUTC(p.DecisionAt) || p.Horizon <= 0 ||
		len(p.Drivers) == 0 || len(p.Invalidations) == 0 || len(p.Rivals) == 0 {
		return TrendPropositionSnapshot{}, errors.New("invalid proposition identity, horizon or missing preregistration")
	}
	end := p.DecisionAt.Add(p.Horizon)
	if !trendContractUTC(end) || !end.After(p.DecisionAt) || end.Sub(p.DecisionAt) != p.Horizon {
		return TrendPropositionSnapshot{}, errors.New("unrepresentable horizon end")
	}
	// Canonicalize copies rather than rearranging caller-owned slices.
	p.Drivers = append([]TrendDriverSpec(nil), p.Drivers...)
	p.Invalidations = append([]TrendInvalidationCondition(nil), p.Invalidations...)
	p.Rivals = append([]TrendRivalExplanation(nil), p.Rivals...)
	sort.Slice(p.Drivers, func(i,j int) bool { return p.Drivers[i].ID < p.Drivers[j].ID })
	sort.Slice(p.Invalidations, func(i,j int) bool { return p.Invalidations[i].ID < p.Invalidations[j].ID })
	sort.Slice(p.Rivals, func(i,j int) bool { return p.Rivals[i].ID < p.Rivals[j].ID })
	required := make(map[string]TrendEvidenceKind)
	owners := make(map[string]string)
	for i := range p.Drivers {
		d := &p.Drivers[i]
		if !trendContractText(d.ID) || !trendContractText(d.Hypothesis) || len(d.Evidence) == 0 ||
			(i > 0 && d.ID == p.Drivers[i-1].ID) {
			return TrendPropositionSnapshot{}, errors.New("invalid or duplicate driver")
		}
		d.Evidence = append([]TrendEvidenceRequirement(nil), d.Evidence...)
		sort.Slice(d.Evidence, func(i,j int) bool { return d.Evidence[i].ID < d.Evidence[j].ID })
		for j, ref := range d.Evidence {
			if !trendContractText(ref.ID) || !trendContractKind(ref.Kind) ||
				(j > 0 && ref.ID == d.Evidence[j-1].ID) {
				return TrendPropositionSnapshot{}, errors.New("invalid or duplicate evidence requirement")
			}
			// A categorical assessment is relative to exactly one driver.
			// Different assessments of the same underlying source need distinct IDs.
			if _, ok := required[ref.ID]; ok {
				return TrendPropositionSnapshot{}, errors.New("ambiguous evidence identity across drivers")
			}
			required[ref.ID] = ref.Kind
			owners[ref.ID] = d.ID
		}
	}
	for i, c := range p.Invalidations {
		k, exists := required[c.EvidenceID]
		if !trendContractText(c.ID) || !trendContractText(c.Predicate) ||
			!exists || k == TrendContextEvidence || !trendContractStatus(c.TriggerWhen) || c.TriggerWhen == TrendEvidenceUnknown ||
			(i > 0 && c.ID == p.Invalidations[i-1].ID) {
			return TrendPropositionSnapshot{}, errors.New("invalid or duplicate falsifier")
		}
	}
	for i, r := range p.Rivals {
		if !trendContractText(r.ID) || !trendContractText(r.Explanation) || (i > 0 && r.ID == p.Rivals[i-1].ID) {
			return TrendPropositionSnapshot{}, errors.New("invalid or duplicate rival explanation")
		}
	}
	byID := make(map[string]TrendEvidenceObservation, len(observations))
	for _, o := range observations {
		if _, exists := required[o.ID]; !exists {
			return TrendPropositionSnapshot{}, errors.New("unregistered evidence")
		}
		if _, exists := byID[o.ID]; exists {
			return TrendPropositionSnapshot{}, errors.New("duplicate evidence observation")
		}
		byID[o.ID] = o
	}
	views := make(map[string]TrendEvidenceView, len(required))
	for id, kind := range required {
		v := TrendEvidenceView{Requirement: TrendEvidenceRequirement{ID:id, Kind:kind}, Status:TrendEvidenceUnknown, Reason:"missing"}
		if o, ok := byID[id]; ok {
			switch {
			case trendContractUTC(o.AvailableAt) && o.AvailableAt.After(p.DecisionAt):
				v.Reason = "not_available"
			case o.DriverID != owners[id] || o.Instrument != p.Instrument ||
				!trendContractStatus(o.Status) || !trendContractUTC(o.EventAt) || !trendContractUTC(o.ObservedAt) ||
				!trendContractUTC(o.AvailableAt) || !trendContractUTC(o.ValidUntil) ||
				o.ObservedAt.Before(o.EventAt) || o.AvailableAt.Before(o.ObservedAt) || !o.ValidUntil.After(o.AvailableAt):
				v.Reason = "malformed"
			case !p.DecisionAt.Before(o.ValidUntil):
				v.Reason = "stale"
			default:
				v.Status = o.Status
				v.Reason = "as_of"
				if o.Status == TrendEvidenceUnknown { v.Reason = "explicit_unknown" }
				copy := o
				v.Observation = &copy
			}
		}
		views[id] = v
	}
	s := TrendPropositionSnapshot{Proposition:p, HorizonEnd:end, Status:TrendHypothesisUnknown}
	allSupported := true
	for _, d := range p.Drivers {
		v := TrendDriverView{ID:d.ID, Status:TrendHypothesisUnknown}
		positive, negative, unknown, driverSupport := false,false,false,false
		for _, ref := range d.Evidence {
			e := views[ref.ID]
			// Return distinct observation copies for independent mutable views.
			if e.Observation != nil { copy := *e.Observation; e.Observation = &copy }
			v.Evidence = append(v.Evidence, e)
			if ref.Kind == TrendContextEvidence { continue } // visible only; not directional evidence
			switch e.Status {
			case TrendEvidenceSupports:
				positive = true
				if ref.Kind == TrendDriverEvidence { driverSupport = true }
			case TrendEvidenceOpposes:
				negative = true
			default:
				unknown = true
			}
		}
		switch {
		case positive && negative:
			v.Status = TrendHypothesisConflict
		case unknown:
			v.Status = TrendHypothesisUnknown
		case negative:
			v.Status = TrendHypothesisOpposed
		case positive && driverSupport:
			v.Status = TrendHypothesisSupported
		}
		if v.Status != TrendHypothesisSupported { allSupported = false }
		s.Drivers = append(s.Drivers, v)
	}
	triggered, allClear := false,true
	for _, c := range p.Invalidations {
		e := views[c.EvidenceID]
		v := TrendInvalidationView{ID:c.ID, EvidenceID:c.EvidenceID, Status:TrendInvalidationUnknown}
		if e.Status == c.TriggerWhen {
			v.Status = TrendInvalidationTriggered
			triggered = true
		} else if e.Status != TrendEvidenceUnknown {
			v.Status = TrendInvalidationClear
		}
		if v.Status != TrendInvalidationClear { allClear = false }
		s.Invalidations = append(s.Invalidations, v)
	}
	if triggered {
		s.Status = TrendHypothesisInvalidated
	} else if allSupported && allClear {
		s.Status = TrendHypothesisSupported
	}
	return s,nil
}
