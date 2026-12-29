package historical

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func trendContractFixture() (TrendProposition, []TrendEvidenceObservation) {
	t := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p := TrendProposition{
		ID: "hypothesis", Version: "v1", Instrument: "fixture", Direction: TrendDown, Horizon: time.Hour, DecisionAt: t,
		Drivers: []TrendDriverSpec{
			{ID: "driver-b", Hypothesis: "candidate B", Evidence: []TrendEvidenceRequirement{{ID: "direct-b", Kind: TrendDriverEvidence}}},
			{ID: "driver-a", Hypothesis: "candidate A", Evidence: []TrendEvidenceRequirement{
				{ID: "proxy-a", Kind: TrendObservableProxy}, {ID: "price-a", Kind: TrendPriceConfirmation},
				{ID: "direct-a", Kind: TrendDriverEvidence}, {ID: "context-a", Kind: TrendContextEvidence},
			}},
		},
		Invalidations: []TrendInvalidationCondition{
			{ID: "falsify-b", EvidenceID: "direct-b", Predicate: "predeclared observation opposes B", TriggerWhen: TrendEvidenceOpposes},
			{ID: "falsify-a", EvidenceID: "direct-a", Predicate: "predeclared observation opposes A", TriggerWhen: TrendEvidenceOpposes},
		},
		Rivals: []TrendRivalExplanation{{ID: "rival-b", Explanation: "alternative B"}, {ID: "rival-a", Explanation: "alternative A"}},
	}
	obs := make([]TrendEvidenceObservation, 0)
	for _, d := range p.Drivers {
		for _, ref := range d.Evidence {
			o := TrendEvidenceObservation{
				ID: ref.ID, Kind: ref.Kind, PropositionID: p.ID, PropositionVersion: p.Version,
				DriverID: d.ID, DriverHypothesis: d.Hypothesis, Instrument: p.Instrument,
				Direction: p.Direction, Horizon: p.Horizon,
				EventAt: t.Add(-2 * time.Minute), ObservedAt: t.Add(-time.Minute), AvailableAt: t,
				ValidUntil: t.Add(time.Minute), Status: TrendEvidenceSupports,
			}
			if ref.Kind == TrendContextEvidence {
				o.Status = TrendEvidenceOpposes
			}
			obs = append(obs, o)
		}
	}
	return p, obs
}
func trendContractFind(s TrendPropositionSnapshot, id string) TrendEvidenceView {
	for _, d := range s.Drivers {
		for _, e := range d.Evidence {
			if e.Requirement.ID == id {
				return e
			}
		}
	}
	panic("missing fixture evidence")
}
func trendContractObs(obs []TrendEvidenceObservation, id string) *TrendEvidenceObservation {
	for i := range obs {
		if obs[i].ID == id {
			return &obs[i]
		}
	}
	panic("missing fixture observation")
}

func TestTrendContractSupported(t *testing.T) {
	p, obs := trendContractFixture()
	s, err := EvaluateTrendProposition(p, obs)
	if err != nil || s.Status != TrendHypothesisSupported || !s.HorizonEnd.Equal(p.DecisionAt.Add(time.Hour)) {
		t.Fatalf("supported fixture: %+v %v", s, err)
	}
	if len(s.Drivers) != 2 || s.Drivers[0].ID != "driver-a" || s.Drivers[1].Status != TrendHypothesisSupported {
		t.Fatalf("driver results incomplete: %+v", s.Drivers)
	}
	if c := trendContractFind(s, "context-a"); c.Status != TrendEvidenceOpposes || c.Observation == nil {
		t.Fatalf("context evidence lost: %+v", c)
	}
	for _, v := range s.Invalidations {
		if v.Status != TrendInvalidationClear {
			t.Fatalf("falsifier: %+v", v)
		}
	}
}

func TestTrendContractEvidenceGates(t *testing.T) {
	cases := []struct {
		name         string
		edit         func(*TrendProposition, []TrendEvidenceObservation)
		id           string
		reason       string
		driverStatus TrendHypothesisStatus
	}{
		{"contradicting proxy", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").Status = TrendEvidenceOpposes
		}, "proxy-a", "as_of", TrendHypothesisConflict},
		{"explicit unknown", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").Status = TrendEvidenceUnknown
		}, "proxy-a", "explicit_unknown", TrendHypothesisUnknown},
		{"expired half-open interval", func(p *TrendProposition, o []TrendEvidenceObservation) {
			v := trendContractObs(o, "proxy-a")
			v.AvailableAt = p.DecisionAt.Add(-time.Second)
			v.ValidUntil = p.DecisionAt
		}, "proxy-a", "stale", TrendHypothesisUnknown},
		{"late observation", func(p *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").AvailableAt = p.DecisionAt.Add(time.Nanosecond)
		}, "proxy-a", "missing", TrendHypothesisUnknown},
		{"availability before observation", func(p *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").AvailableAt = p.DecisionAt.Add(-3 * time.Minute)
		}, "proxy-a", "malformed", TrendHypothesisUnknown},
		{"invalid status", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").Status = TrendEvidenceStatus("NaN")
		}, "proxy-a", "malformed", TrendHypothesisUnknown},
		{"invalid UTC zone", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			v := trendContractObs(o, "proxy-a")
			v.AvailableAt = v.AvailableAt.In(time.FixedZone("not UTC", 0))
		}, "proxy-a", "malformed", TrendHypothesisUnknown},
		{"different driver", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").DriverID = "driver-b"
		}, "proxy-a", "malformed", TrendHypothesisUnknown},
		{"different instrument", func(_ *TrendProposition, o []TrendEvidenceObservation) {
			trendContractObs(o, "proxy-a").Instrument = "other"
		}, "proxy-a", "malformed", TrendHypothesisUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, o := trendContractFixture()
			tc.edit(&p, o)
			s, err := EvaluateTrendProposition(p, o)
			if err != nil || s.Status != TrendHypothesisUnknown || s.Drivers[0].Status != tc.driverStatus {
				t.Fatalf("unexpected result: %+v %v", s, err)
			}
			e := trendContractFind(s, tc.id)
			if e.Reason != tc.reason {
				t.Fatalf("reason: %+v", e)
			}
			if tc.reason != "as_of" && tc.reason != "explicit_unknown" && (e.Observation != nil || e.Status != TrendEvidenceUnknown) {
				t.Fatalf("inadmissible observation leaked: %+v", e)
			}
		})
	}
}

func TestTrendContractMissingProxyAndProxyOnly(t *testing.T) {
	p, o := trendContractFixture()
	without := make([]TrendEvidenceObservation, 0, len(o))
	for _, v := range o {
		if v.ID != "proxy-a" {
			without = append(without, v)
		}
	}
	s, err := EvaluateTrendProposition(p, without)
	if err != nil || s.Status != TrendHypothesisUnknown || trendContractFind(s, "proxy-a").Reason != "missing" {
		t.Fatalf("missing proxy: %+v %v", s, err)
	}
	// A favorable proxy and favorable price confirmation alone do not
	// establish support for the underlying hypothesized causal driver.
	for i := range p.Drivers[1].Evidence {
		if p.Drivers[1].Evidence[i].ID == "direct-a" {
			p.Drivers[1].Evidence[i].Kind = TrendObservableProxy
			trendContractObs(o, "direct-a").Kind = TrendObservableProxy
		}
	}
	s, err = EvaluateTrendProposition(p, o)
	if err != nil || s.Status != TrendHypothesisUnknown || s.Drivers[0].Status != TrendHypothesisUnknown {
		t.Fatalf("proxy-only: %+v %v", s, err)
	}
}

func TestTrendContractFalsification(t *testing.T) {
	p, o := trendContractFixture()
	trendContractObs(o, "direct-a").Status = TrendEvidenceOpposes
	s, err := EvaluateTrendProposition(p, o)
	if err != nil || s.Status != TrendHypothesisInvalidated || s.Invalidations[0].Status != TrendInvalidationTriggered || s.Drivers[0].Status != TrendHypothesisConflict {
		t.Fatalf("visible falsifier: %+v %v", s, err)
	}
	// A contradiction learned after the cutoff is not an as-of falsifier.
	trendContractObs(o, "direct-a").AvailableAt = p.DecisionAt.Add(time.Nanosecond)
	s, err = EvaluateTrendProposition(p, o)
	if err != nil || s.Status != TrendHypothesisUnknown || s.Invalidations[0].Status != TrendInvalidationUnknown || trendContractFind(s, "direct-a").Observation != nil {
		t.Fatalf("late falsifier: %+v %v", s, err)
	}
}

func TestTrendContractMalformedPreregistration(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*TrendProposition, *[]TrendEvidenceObservation)
	}{
		{"missing rival", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Rivals = nil }},
		{"missing falsifier", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Invalidations = nil }},
		{"missing evidence reference", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Invalidations[0].EvidenceID = "unregistered"
		}},
		{"context falsifier", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Invalidations[0].EvidenceID = "context-a" }},
		{"duplicate driver", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Drivers = append(p.Drivers, p.Drivers[0]) }},
		{"shared evidence ID", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers[0].Evidence = append(p.Drivers[0].Evidence, p.Drivers[1].Evidence[0])
		}},
		{"duplicate observation", func(_ *TrendProposition, o *[]TrendEvidenceObservation) { *o = append(*o, (*o)[0]) }},
		{"unregistered observation", func(_ *TrendProposition, o *[]TrendEvidenceObservation) { (*o)[0].ID = "unregistered" }},
		{"unknown direction", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Direction = TrendDirection("unknown") }},
		{"invalid UTC horizon", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.DecisionAt = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
		}},
		{"nonpositive horizon", func(p *TrendProposition, _ *[]TrendEvidenceObservation) { p.Horizon = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, o := trendContractFixture()
			tc.edit(&p, &o)
			s, err := EvaluateTrendProposition(p, o)
			if err == nil || !reflect.DeepEqual(s, TrendPropositionSnapshot{}) {
				t.Fatalf("expected invalid declaration, got %+v %v", s, err)
			}
		})
	}
}

func TestTrendContractDeterminismAndOwnership(t *testing.T) {
	p, o := trendContractFixture()
	beforeP, _ := json.Marshal(p)
	beforeO, _ := json.Marshal(o)
	a, err := EvaluateTrendProposition(p, o)
	if err != nil {
		t.Fatal(err)
	}
	afterP, _ := json.Marshal(p)
	afterO, _ := json.Marshal(o)
	if !bytes.Equal(beforeP, afterP) || !bytes.Equal(beforeO, afterO) {
		t.Fatal("caller mutated")
	}
	// Reverse every independently declared collection.
	p.Drivers[0], p.Drivers[1] = p.Drivers[1], p.Drivers[0]
	p.Rivals[0], p.Rivals[1] = p.Rivals[1], p.Rivals[0]
	p.Invalidations[0], p.Invalidations[1] = p.Invalidations[1], p.Invalidations[0]
	for i := range p.Drivers {
		e := p.Drivers[i].Evidence
		for j, k := 0, len(e)-1; j < k; j, k = j+1, k-1 {
			e[j], e[k] = e[k], e[j]
		}
	}
	for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
		o[i], o[j] = o[j], o[i]
	}
	b, err := EvaluateTrendProposition(p, o)
	if err != nil {
		t.Fatal(err)
	}
	aj, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	bj, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(aj, bj) {
		t.Fatalf("noncanonical snapshots: %s vs %s", aj, bj)
	}
	p.Drivers[0].Evidence[0].ID = "caller edit"
	o[0].Status = TrendEvidenceUnknown
	cj, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(aj, cj) {
		t.Fatal("snapshot aliases caller")
	}
}

func TestTrendContractFutureAppendInvariance(t *testing.T) {
	p, observations := trendContractFixture()
	base, err := EvaluateTrendProposition(p, observations)
	if err != nil {
		t.Fatal(err)
	}
	future := observations[0]
	future.EventAt = p.DecisionAt.Add(time.Second)
	future.ObservedAt = future.EventAt
	future.AvailableAt = future.EventAt
	future.ValidUntil = future.AvailableAt.Add(time.Minute)
	future.Status = TrendEvidenceOpposes
	unregistered := future
	unregistered.ID = "future-unregistered"
	// Known and malformed future-only IDs are never considered at the cutoff.
	malformed := future
	malformed.Status = TrendEvidenceStatus(strings.Repeat("x", trendMaxTextBytes+1))
	added := append(append([]TrendEvidenceObservation(nil), observations...), future, unregistered, malformed)
	replay, err := EvaluateTrendProposition(p, added)
	if err != nil || !reflect.DeepEqual(base, replay) {
		t.Fatalf("future append changed snapshot: %+v %v", replay, err)
	}
	missing := make([]TrendEvidenceObservation, 0, len(observations))
	for _, o := range observations {
		if o.ID != future.ID {
			missing = append(missing, o)
		}
	}
	a, err := EvaluateTrendProposition(p, missing)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EvaluateTrendProposition(p, append(missing, future))
	if err != nil || !reflect.DeepEqual(a, b) || trendContractFind(b, future.ID).Reason != "missing" {
		t.Fatalf("future-only observation leaks existence: %+v %v", b, err)
	}
}

func TestTrendContractInputBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*TrendProposition, *[]TrendEvidenceObservation)
	}{
		{"drivers", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers = make([]TrendDriverSpec, trendMaxDrivers+1)
		}},
		{"per driver", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers[0].Evidence = make([]TrendEvidenceRequirement, trendMaxPerDriver+1)
		}},
		{"total references", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers = make([]TrendDriverSpec, trendMaxReferences/trendMaxPerDriver+1)
			for i := range p.Drivers {
				p.Drivers[i] = TrendDriverSpec{ID: "driver", Hypothesis: "fixture", Evidence: make([]TrendEvidenceRequirement, trendMaxPerDriver)}
				for j := range p.Drivers[i].Evidence {
					p.Drivers[i].Evidence[j] = TrendEvidenceRequirement{ID: "ref", Kind: TrendDriverEvidence}
				}
			}
		}},
		{"observations", func(_ *TrendProposition, o *[]TrendEvidenceObservation) {
			*o = make([]TrendEvidenceObservation, trendMaxObservations+1)
		}},
		{"rivals", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Rivals = make([]TrendRivalExplanation, trendMaxRivals+1)
		}},
		{"invalidations", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Invalidations = make([]TrendInvalidationCondition, trendMaxInvalidations+1)
		}},
		{"ID", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers[0].ID = strings.Repeat("x", trendMaxIDBytes+1)
		}},
		{"text", func(p *TrendProposition, _ *[]TrendEvidenceObservation) {
			p.Drivers[0].Hypothesis = strings.Repeat("x", trendMaxTextBytes+1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, o := trendContractFixture()
			tc.edit(&p, &o)
			s, err := EvaluateTrendProposition(p, o)
			if err == nil || !reflect.DeepEqual(s, TrendPropositionSnapshot{}) {
				t.Fatalf("oversized input accepted: %+v %v", s, err)
			}
		})
	}
}

func TestTrendContractEvidenceClaimScope(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*TrendProposition)
	}{
		{"proposition ID", func(p *TrendProposition) { p.ID = "different" }},
		{"version", func(p *TrendProposition) { p.Version = "v2" }},
		{"direction", func(p *TrendProposition) { p.Direction = TrendUp }},
		{"horizon", func(p *TrendProposition) { p.Horizon = 2 * time.Hour }},
		{"driver statement", func(p *TrendProposition) { p.Drivers[1].Hypothesis = "changed claim" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, o := trendContractFixture()
			tc.change(&p)
			s, err := EvaluateTrendProposition(p, o)
			if err != nil || s.Status != TrendHypothesisUnknown || trendContractFind(s, "direct-a").Reason != "malformed" || trendContractFind(s, "direct-a").Observation != nil {
				t.Fatalf("cross-claim reuse accepted: %+v %v", s, err)
			}
		})
	}
}

func TestTrendContractCrossDriverDisagreement(t *testing.T) {
	p, o := trendContractFixture()
	// Only A is independently preregistered here as thesis invalidator.
	// B opposes, without triggering a proposition-level falsifier.
	p.Invalidations = p.Invalidations[1:]
	trendContractObs(o, "direct-b").Status = TrendEvidenceOpposes
	s, err := EvaluateTrendProposition(p, o)
	if err != nil || s.Status != TrendHypothesisUnknown || s.Drivers[0].Status != TrendHypothesisSupported ||
		s.Drivers[1].Status != TrendHypothesisOpposed || s.Invalidations[0].Status != TrendInvalidationClear {
		t.Fatalf("cross-driver disagreement obscured: %+v %v", s, err)
	}
}

func TestTrendContractEvidenceRoleBinding(t *testing.T) {
	p, obs := trendContractFixture()
	// Start with a genuine proxy-only claim and matching observations.
	for i := range p.Drivers[1].Evidence {
		if p.Drivers[1].Evidence[i].ID == "direct-a" {
			p.Drivers[1].Evidence[i].Kind = TrendObservableProxy
		}
	}
	o := trendContractObs(obs, "direct-a")
	o.Kind = TrendObservableProxy
	before, err := EvaluateTrendProposition(p, obs)
	if err != nil || before.Status != TrendHypothesisUnknown || trendContractFind(before, "direct-a").Status != TrendEvidenceSupports {
		t.Fatalf("proxy-only fixture invalid: %+v %v", before, err)
	}
	// Altering a declaration role alone must never elevate old proxy evidence.
	for i := range p.Drivers[1].Evidence {
		if p.Drivers[1].Evidence[i].ID == "direct-a" {
			p.Drivers[1].Evidence[i].Kind = TrendDriverEvidence
		}
	}
	for _, kind := range []TrendEvidenceKind{TrendObservableProxy, TrendPriceConfirmation, TrendContextEvidence, "", "unrecognized"} {
		o.Kind = kind
		s, err := EvaluateTrendProposition(p, obs)
		e := trendContractFind(s, "direct-a")
		if err != nil || s.Status != TrendHypothesisUnknown || s.Drivers[0].Status != TrendHypothesisUnknown ||
			e.Status != TrendEvidenceUnknown || e.Reason != "malformed" || e.Observation != nil ||
			s.Invalidations[0].Status != TrendInvalidationUnknown {
			t.Fatalf("old or unknown role %q silently elevated: %+v %v", kind, s, err)
		}
	}
	// Only explicitly supplied, matching driver-role evidence is admitted.
	o.Kind = TrendDriverEvidence
	s, err := EvaluateTrendProposition(p, obs)
	if err != nil || s.Status != TrendHypothesisSupported {
		t.Fatalf("matching role not supported: %+v %v", s, err)
	}
}
