package historical

import (
	"fmt"
	"sort"
	"time"
)

// JLM09 audits caller-supplied first-event labels, not a warning predictor.
// JLM03 owns the pressure profile and JLM07 owns clocks. JLM03 does not
// automatically establish the outcome onset or predict a future cascade.
const JLM09Schema = "jiangliu-bear-early-warning-v1"
const JLM09MaxSlots = 4096
const JLM09MaxRows = 10 * JLM09MaxSlots

const (
	JLM09Precursor    = "PRECURSOR"
	JLM09Pressure     = "PRESSURE_CONFIRMED"
	JLM09Acceleration = "ACCELERATION_ONSET"
	JLM09Cascade      = "CASCADE_ONSET"
	JLM09Withdrawal   = "WARNING_WITHDRAWAL"
	JLM09Present      = "PRESENT"
	JLM09Absent       = "ABSENT"
	JLM09Unknown      = "UNKNOWN"
	JLM09Pending      = "PENDING"
)

type JLM09Definition struct {
	Kind, SourceID, SourceVersion, DefinitionSHA256, ThresholdSHA256 string
	MaxDeliveryDelay                                                 time.Duration
}
type JLM09Proxy struct {
	ID, SourceID, SourceVersion string
	Required                    bool
	MaxAge                      time.Duration
}
type JLM09Slot struct {
	ID             string
	StartAt, EndAt time.Time // half open [StartAt,EndAt); absence attests through EndAt
}
type JLM09Plan struct {
	Schema, ID, Symbol, DataID string
	FrozenAt, DecisionAt       time.Time         // overall retrospective audit cutoff, never a warning issuance
	MinLead, MaxLead           time.Duration     // inclusive positive lead bounds; never fitted here
	Definitions                []JLM09Definition // exactly the five independent label/withdrawal kinds
	Proxies                    []JLM09Proxy      // preregistered warning provenance coverage, not a calculation
	Slots                      []JLM09Slot       // independent nonoverlapping cohort; no cross-slot event matching
}
type JLM09ProxyState struct {
	ID, Status                              string // KNOWN, MISSING, UNKNOWN, STALE; no numeric imputation
	SourceID, SourceVersion, EvidenceSHA256 string
	Clocks                                  *JLM07Clocks // per-input decision is the actual precursor issue time
}
type JLM09Receipt struct {
	SlotID, Symbol, DataID, Kind, SourceID, SourceVersion, DefinitionSHA256, ThresholdSHA256, EvidenceSHA256 string
	Status, Reason                                                                                           string // PRESENT (first onset), ABSENT (full window), UNKNOWN
	Clocks                                                                                                   JLM07Clocks
	IssuedAt                                                                                                 time.Time         // actual external label/decision issue time, not the overall audit cutoff
	Proxies                                                                                                  []JLM09ProxyState // only precursor receipt; absent entries remain missing
}
type JLM09Phase struct {
	Kind, Status, Reason string
	EvidenceSHA256       string
	Clocks               *JLM07Clocks
	IssuedAt, UsableAt   *time.Time // effective availability=max(AvailableAt,IssuedAt)
}
type JLM09TargetResult struct {
	Kind, Outcome, Reason string         // TP/FP/FN/TN/UNKNOWN/PENDING, one per eligible target-slot
	Lead                  *time.Duration // signed actual lead if both timestamps observed, including nonhits
}
type JLM09Duration struct {
	Status, Reason             string // COMPLETE, RIGHT_CENSORED, UNKNOWN, NOT_APPLICABLE, PENDING
	From, End, ObservedThrough *time.Time
	Elapsed                    *time.Duration // complete usable warning-to-withdrawal duration only
}
type JLM09SlotResult struct {
	Slot                                                 JLM09Slot
	Warning, Pressure, Acceleration, Cascade, Withdrawal JLM09Phase
	ProxyCoverage                                        []JLM09ProxyState
	RequiredCoverage                                     JLM01Coverage
	AccelerationResult, CascadeResult                    JLM09TargetResult
	Duration                                             JLM09Duration
}
type JLM09Rate struct {
	Numerator, Denominator int
	Value                  *float64 // undefined denominator remains nil
}
type JLM09Summary struct {
	Kind                                                                    string
	Expected, Matured, Pending, TP, FP, FN, TN, Unknown                     int
	HitRate, FalseAlarmRate, MissRate, Precision, UnknownFraction, Coverage JLM09Rate
	MatchedLead, ObservedLead                                               []time.Duration // separate hit-only and all observed lead times
}
type JLM09DurationSummary struct {
	Complete, RightCensored, Unknown, NotApplicable, Pending int
	Lengths                                                  []time.Duration
}
type JLM09Report struct {
	PlanSHA256, Status, Reason     string
	ExpectedSlots                  int
	PressureKnown, PressureUnknown int
	Slots                          []JLM09SlotResult
	Acceleration, Cascade          JLM09Summary
	Durations                      JLM09DurationSummary
}

func jlm09Kinds() []string {
	return []string{JLM09Precursor, JLM09Pressure, JLM09Acceleration, JLM09Cascade, JLM09Withdrawal}
}
func JLM09PlanSHA(p JLM09Plan) (string, error) {
	bad := fmt.Errorf("invalid JLM09 preregistration")
	if p.Schema != JLM09Schema || !jlm01Identifier(p.ID) || !jlm01Identifier(p.Symbol) || !jlm01Identifier(p.DataID) ||
		!jlm02UTC(p.FrozenAt) || !jlm02UTC(p.DecisionAt) || p.DecisionAt.Before(p.FrozenAt) ||
		p.MinLead <= 0 || p.MaxLead < p.MinLead || len(p.Slots) == 0 || len(p.Slots) > JLM09MaxSlots ||
		len(p.Definitions) != len(jlm09Kinds()) || len(p.Proxies) == 0 || len(p.Proxies) > 64 {
		return "", bad
	}
	kinds := map[string]bool{}
	for _, k := range jlm09Kinds() {
		kinds[k] = false
	}
	for _, s := range p.Definitions {
		seen, ok := kinds[s.Kind]
		if !ok || seen || !jlm01Identifier(s.SourceID) || !jlm01Identifier(s.SourceVersion) || !KILDA13SHA(s.DefinitionSHA256) || !KILDA13SHA(s.ThresholdSHA256) || s.MaxDeliveryDelay <= 0 {
			return "", bad
		}
		kinds[s.Kind] = true
	}
	seen := map[string]bool{}
	required := false
	for _, x := range p.Proxies {
		if !jlm01Identifier(x.ID) || !jlm01Identifier(x.SourceID) || !jlm01Identifier(x.SourceVersion) || x.MaxAge <= 0 || seen[x.ID] {
			return "", bad
		}
		seen[x.ID] = true
		required = required || x.Required
	}
	if !required {
		return "", bad
	}
	seen = map[string]bool{}
	var last time.Time
	for _, s := range p.Slots {
		if !jlm01Identifier(s.ID) || seen[s.ID] || !jlm02UTC(s.StartAt) || !jlm02UTC(s.EndAt) || !s.EndAt.After(s.StartAt) ||
			s.StartAt.Before(p.FrozenAt) || (!last.IsZero() && s.StartAt.Before(last)) {
			return "", bad
		}
		if _, ok := jlm07Elapsed(s.StartAt, s.EndAt); !ok {
			return "", bad
		}
		seen[s.ID] = true
		last = s.EndAt
	}
	return jlm07Hash(JLM09Schema, p)
}
func jlm09Time(t time.Time) *time.Time                { return &t }
func jlm09DurationPtr(t time.Duration) *time.Duration { return &t }
func jlm09UnknownPhase(k, reason string) JLM09Phase {
	return JLM09Phase{Kind: k, Status: JLM09Unknown, Reason: reason}
}

func jlm09EffectiveTime(x JLM09Receipt) time.Time {
	return jlm07MaxTime(x.Clocks.AvailableAt, x.IssuedAt)
}

func jlm09Phase(s JLM09Slot, p JLM09Plan, d JLM09Definition, x JLM09Receipt) (JLM09Phase, bool) {
	bad := jlm09UnknownPhase(d.Kind, "INVALID_RECEIPT")
	c := x.Clocks
	if x.Symbol != p.Symbol || x.DataID != p.DataID || x.SourceID != d.SourceID || x.SourceVersion != d.SourceVersion ||
		x.DefinitionSHA256 != d.DefinitionSHA256 || x.ThresholdSHA256 != d.ThresholdSHA256 || !KILDA13SHA(x.EvidenceSHA256) ||
		!jlm02UTC(c.EventTime) || !jlm02UTC(c.ObservedAt) || !jlm02UTC(c.AvailableAt) || !jlm02UTC(c.DecisionAt) || !jlm02UTC(x.IssuedAt) ||
		!c.DecisionAt.Equal(p.DecisionAt) || JLM07ClockStatus(c) != JLM07Visible || x.IssuedAt.Before(c.ObservedAt) ||
		c.EventTime.Before(s.StartAt) || c.EventTime.After(s.EndAt) || len(x.Proxies) > len(p.Proxies) || (x.Kind != JLM09Precursor && len(x.Proxies) != 0) {
		return bad, false
	}
	switch x.Status {
	case JLM09Present:
		if !c.EventTime.Before(s.EndAt) || x.Reason != "" {
			return bad, false
		}
	case JLM09Absent:
		// Negative label is a complete-window observation, not a missing row.
		if !c.EventTime.Equal(s.EndAt) || x.Reason != "" {
			return bad, false
		}
	case JLM09Unknown:
		if !jlm01Identifier(x.Reason) {
			return bad, false
		}
	default:
		return bad, false
	}
	usable := jlm09EffectiveTime(x)
	phase := JLM09Phase{Kind: d.Kind, Status: x.Status, Reason: x.Reason, EvidenceSHA256: x.EvidenceSHA256, Clocks: &c, IssuedAt: jlm09Time(x.IssuedAt), UsableAt: jlm09Time(usable)}
	age, ok := jlm07Elapsed(c.EventTime, usable)
	if !ok || age > d.MaxDeliveryDelay {
		phase.Status = JLM09Unknown
		phase.Reason = "DELIVERY_DELAY_EXCEEDED"
	}
	// Positive precursor appearing only outside the opportunity window
	// cannot be treated as observed no-warning or as a valid alert.
	if x.Kind == JLM09Precursor && x.Status == JLM09Present && !usable.Before(s.EndAt) {
		phase.Status = JLM09Unknown
		phase.Reason = "WARNING_UNAVAILABLE_IN_WINDOW"
	}
	return phase, true
}

func jlm09ProxyCoverage(p JLM09Plan, x *JLM09Receipt) ([]JLM09ProxyState, JLM01Coverage, bool) {
	known := map[string]JLM09ProxyState{}
	ids := map[string]JLM09Proxy{}
	for _, v := range p.Proxies {
		ids[v.ID] = v
	}
	valid := true
	if x != nil {
		for _, v := range x.Proxies {
			spec, exists := ids[v.ID]
			if !exists || known[v.ID].ID != "" {
				valid = false
				continue
			}
			switch v.Status {
			case "KNOWN":
				c := v.Clocks
				if c == nil || v.SourceID != spec.SourceID || v.SourceVersion != spec.SourceVersion || !KILDA13SHA(v.EvidenceSHA256) ||
					!jlm02UTC(c.EventTime) || !jlm02UTC(c.ObservedAt) || !jlm02UTC(c.AvailableAt) || !jlm02UTC(c.DecisionAt) ||
					!c.DecisionAt.Equal(x.IssuedAt) || JLM07ClockStatus(*c) != JLM07Visible || c.EventTime.After(x.Clocks.EventTime) ||
					(x.Status == JLM09Absent && !c.EventTime.Equal(x.Clocks.EventTime)) {
					valid = false
					known[v.ID] = JLM09ProxyState{ID: v.ID, Status: "UNKNOWN"}
					continue
				}
				age, ok := jlm07Elapsed(c.EventTime, x.IssuedAt)
				if !ok || age > spec.MaxAge {
					v.Status = "STALE"
				}
				copyClock := *c
				v.Clocks = &copyClock
			case "MISSING", "UNKNOWN", "STALE":
				if v.Clocks != nil || v.SourceID != "" || v.SourceVersion != "" || v.EvidenceSHA256 != "" {
					valid = false
				}
				v = JLM09ProxyState{ID: v.ID, Status: v.Status}
			default:
				valid = false
				v = JLM09ProxyState{ID: v.ID, Status: "UNKNOWN"}
			}
			known[v.ID] = v
		}
	}
	out := make([]JLM09ProxyState, 0, len(p.Proxies))
	cov := JLM01Coverage{}
	for _, v := range p.Proxies {
		s := known[v.ID]
		if s.ID == "" {
			s = JLM09ProxyState{ID: v.ID, Status: "MISSING"}
		}
		if v.Required {
			cov.Expected++
			if s.Status == "KNOWN" {
				cov.Observed++
			}
		}
		out = append(out, s)
	}
	return out, cov, valid
}

func jlm09SignedLead(warning, onset time.Time) (time.Duration, bool) {
	if onset.Before(warning) {
		d, ok := jlm07Elapsed(onset, warning)
		return -d, ok
	}
	return jlm07Elapsed(warning, onset)
}

// One opportunity is one target and one frozen window. A late or too early
// precursor paired with a positive label is a missed timely detection (FN),
// not a second false alarm. Its observed signed lead remains in diagnostics.
// Warning dwell time is independent of onset matching, which asks whether
// a first precursor occurred within the preregistered lead range.
func jlm09Classify(p JLM09Plan, w, t JLM09Phase, matured bool) JLM09TargetResult {
	r := JLM09TargetResult{Kind: t.Kind, Outcome: JLM09Unknown, Reason: "UNRESOLVED_WARNING_OR_LABEL"}
	if !matured {
		r.Outcome = JLM09Pending
		r.Reason = "WINDOW_NOT_MATURE"
		return r
	}
	if w.Status == JLM09Unknown || t.Status == JLM09Unknown {
		return r
	}
	if w.Status == JLM09Absent {
		if t.Status == JLM09Absent {
			r.Outcome = "TN"
			r.Reason = "OBSERVED_NO_WARNING_OR_EVENT"
		} else {
			r.Outcome = "FN"
			r.Reason = "OBSERVED_NO_WARNING"
		}
		return r
	}
	if t.Status == JLM09Absent {
		r.Outcome = "FP"
		r.Reason = "WARNING_WITH_OBSERVED_NO_EVENT"
		return r
	}
	d, ok := jlm09SignedLead(*w.UsableAt, t.Clocks.EventTime)
	if !ok {
		return r
	}
	r.Lead = jlm09DurationPtr(d)
	if d >= p.MinLead && d <= p.MaxLead {
		r.Outcome = "TP"
		r.Reason = "WITHIN_FROZEN_LEAD_RANGE"
		return r
	}
	r.Outcome = "FN"
	r.Reason = "OUTSIDE_FROZEN_LEAD_RANGE"
	if d <= 0 {
		r.Reason = "AT_OR_AFTER_ONSET"
	}
	return r
}
func jlm09Duration(s JLM09Slot, w, e JLM09Phase, matured bool) JLM09Duration {
	d := JLM09Duration{Status: JLM09Unknown, Reason: "UNRESOLVED_WARNING_OR_WITHDRAWAL"}
	if !matured {
		d.Status = JLM09Pending
		d.Reason = "WINDOW_NOT_MATURE"
		return d
	}
	if w.Status == JLM09Absent {
		d.Status = "NOT_APPLICABLE"
		d.Reason = "OBSERVED_NO_WARNING"
		return d
	}
	if w.Status != JLM09Present {
		return d
	}
	d.From = jlm09Time(*w.UsableAt)
	if e.Status == JLM09Unknown {
		return d
	}
	if e.Status == JLM09Absent {
		d.Status = "RIGHT_CENSORED"
		d.Reason = "NO_WITHDRAWAL_THROUGH_WINDOW"
		d.ObservedThrough = jlm09Time(s.EndAt)
		return d
	}
	if e.Clocks.EventTime.Before(w.Clocks.EventTime) || e.UsableAt.Before(*w.UsableAt) {
		d.Reason = "CONTRADICTORY_WITHDRAWAL"
		return d
	}
	if !e.UsableAt.Before(s.EndAt) {
		d.Status = "RIGHT_CENSORED"
		d.Reason = "WITHDRAWAL_UNAVAILABLE_IN_WINDOW"
		d.ObservedThrough = jlm09Time(s.EndAt)
		return d
	}
	elapsed, ok := jlm07Elapsed(*w.UsableAt, *e.UsableAt)
	if !ok {
		return d
	}
	d.Status = "COMPLETE"
	d.Reason = "OBSERVED_WITHDRAWAL"
	d.End = jlm09Time(*e.UsableAt)
	d.Elapsed = jlm09DurationPtr(elapsed)
	return d
}
func jlm09Rate(n, d int) JLM09Rate {
	r := JLM09Rate{Numerator: n, Denominator: d}
	if d > 0 {
		v := float64(n) / float64(d)
		r.Value = &v
	}
	return r
}
func jlm09Summarize(kind string, slots []JLM09SlotResult) JLM09Summary {
	r := JLM09Summary{Kind: kind, Expected: len(slots)}
	for _, s := range slots {
		x := s.AccelerationResult
		if kind == JLM09Cascade {
			x = s.CascadeResult
		}
		if x.Outcome == JLM09Pending {
			r.Pending++
			continue
		}
		r.Matured++
		switch x.Outcome {
		case "TP":
			r.TP++
			r.MatchedLead = append(r.MatchedLead, *x.Lead)
		case "FP":
			r.FP++
		case "FN":
			r.FN++
		case "TN":
			r.TN++
		default:
			r.Unknown++
		}
		if x.Lead != nil {
			r.ObservedLead = append(r.ObservedLead, *x.Lead)
		}
	}
	r.HitRate = jlm09Rate(r.TP, r.TP+r.FN)
	r.MissRate = jlm09Rate(r.FN, r.TP+r.FN)
	r.FalseAlarmRate = jlm09Rate(r.FP, r.FP+r.TN)
	r.Precision = jlm09Rate(r.TP, r.TP+r.FP)
	r.UnknownFraction = jlm09Rate(r.Unknown, r.Matured)
	r.Coverage = jlm09Rate(r.Matured-r.Unknown, r.Matured)
	sort.Slice(r.MatchedLead, func(i, j int) bool { return r.MatchedLead[i] < r.MatchedLead[j] })
	sort.Slice(r.ObservedLead, func(i, j int) bool { return r.ObservedLead[i] < r.ObservedLead[j] })
	return r
}

// JLM09Audit evaluates only mature retrospective windows and visible evidence.
// A trusted effective receipt bound after the overall cutoff excludes the
// row before identity, content, order or duplicate checks. No future receipt
// rewrites an earlier as-of ledger (within the bounded raw transport).
func jlm09Fail(p JLM09Plan, h, reason string) JLM09Report {
	r := JLM09Report{PlanSHA256: h, ExpectedSlots: len(p.Slots), Status: "HOLD", Reason: reason}
	for _, s := range p.Slots {
		v := JLM09SlotResult{Slot: s, Warning: jlm09UnknownPhase(JLM09Precursor, reason), Pressure: jlm09UnknownPhase(JLM09Pressure, reason), Acceleration: jlm09UnknownPhase(JLM09Acceleration, reason), Cascade: jlm09UnknownPhase(JLM09Cascade, reason), Withdrawal: jlm09UnknownPhase(JLM09Withdrawal, reason)}
		v.ProxyCoverage, v.RequiredCoverage, _ = jlm09ProxyCoverage(p, nil)
		matured := !p.DecisionAt.Before(s.EndAt)
		v.AccelerationResult = jlm09Classify(p, v.Warning, v.Acceleration, matured)
		v.CascadeResult = jlm09Classify(p, v.Warning, v.Cascade, matured)
		v.Duration = jlm09Duration(s, v.Warning, v.Withdrawal, matured)
		if matured {
			r.PressureUnknown++
			r.Durations.Unknown++
		} else {
			r.Durations.Pending++
		}
		r.Slots = append(r.Slots, v)
	}
	r.Acceleration = jlm09Summarize(JLM09Acceleration, r.Slots)
	r.Cascade = jlm09Summarize(JLM09Cascade, r.Slots)
	return r
}

func JLM09Audit(p JLM09Plan, expectedPlanSHA string, rows []JLM09Receipt) (JLM09Report, error) {
	h, err := JLM09PlanSHA(p)
	if err != nil || h != expectedPlanSHA {
		return JLM09Report{}, fmt.Errorf("invalid or unbound JLM09 preregistration")
	}
	r := JLM09Report{PlanSHA256: h, ExpectedSlots: len(p.Slots), Status: "HOLD"}
	if len(rows) > JLM09MaxRows {
		return jlm09Fail(p, h, "ROW_LIMIT_EXCEEDED"), nil
	}
	spec := map[string]JLM09Definition{}
	for _, x := range p.Definitions {
		spec[x.Kind] = x
	}
	slots := map[string]JLM09Slot{}
	for _, s := range p.Slots {
		slots[s.ID] = s
	}
	by := map[string]map[string]JLM09Phase{}
	proxy := map[string]*JLM09Receipt{}
	badSlot := map[string]bool{}
	duplicatePrecursor := map[string]bool{}
	var priorUsable time.Time
	for _, x := range rows {
		if (jlm02UTC(x.Clocks.AvailableAt) && x.Clocks.AvailableAt.After(p.DecisionAt)) || (jlm02UTC(x.IssuedAt) && x.IssuedAt.After(p.DecisionAt)) {
			continue
		}
		s, ok := slots[x.SlotID]
		d, kindOK := spec[x.Kind]
		if !ok || !kindOK {
			return jlm09Fail(p, h, "INVALID_VISIBLE_IDENTITY"), nil
		}
		if by[s.ID] == nil {
			by[s.ID] = map[string]JLM09Phase{}
		}
		if _, dup := by[s.ID][x.Kind]; dup {
			badSlot[s.ID] = true
			by[s.ID][x.Kind] = jlm09UnknownPhase(x.Kind, "DUPLICATE_RECEIPT")
			if x.Kind == JLM09Precursor {
				duplicatePrecursor[s.ID] = true
				delete(proxy, s.ID)
			}
			continue
		}
		phase, valid := jlm09Phase(s, p, d, x)
		by[s.ID][x.Kind] = phase
		if !valid {
			badSlot[s.ID] = true
			continue
		}
		usable := jlm09EffectiveTime(x)
		if !priorUsable.IsZero() && usable.Before(priorUsable) {
			return jlm09Fail(p, h, "VISIBLE_RECEIPT_ROLLBACK"), nil
		}
		priorUsable = usable
		if x.Kind == JLM09Precursor {
			v := x
			proxy[s.ID] = &v
		}
	}
	for _, s := range p.Slots {
		ph := func(k string) JLM09Phase {
			if x, ok := by[s.ID][k]; ok {
				return x
			}
			return jlm09UnknownPhase(k, "MISSING_RECEIPT")
		}
		v := JLM09SlotResult{Slot: s, Warning: ph(JLM09Precursor), Pressure: ph(JLM09Pressure), Acceleration: ph(JLM09Acceleration), Cascade: ph(JLM09Cascade), Withdrawal: ph(JLM09Withdrawal)}
		var valid bool
		v.ProxyCoverage, v.RequiredCoverage, valid = jlm09ProxyCoverage(p, proxy[s.ID])
		if !valid {
			badSlot[s.ID] = true
		}
		if duplicatePrecursor[s.ID] {
			// None of the conflicting receipts may be selected as the source
			// of coverage or precursor clocks, even when one looks complete.
			v.Warning = jlm09UnknownPhase(JLM09Precursor, "DUPLICATE_RECEIPT")
			v.RequiredCoverage.Observed = 0
			for i, x := range v.ProxyCoverage {
				v.ProxyCoverage[i] = JLM09ProxyState{ID: x.ID, Status: "UNKNOWN"}
			}
		} else if v.RequiredCoverage.Expected != v.RequiredCoverage.Observed {
			v.Warning.Status = JLM09Unknown
			v.Warning.Reason = "REQUIRED_PROXY_COVERAGE_INCOMPLETE"
		}
		matured := !p.DecisionAt.Before(s.EndAt)
		w, a, c := v.Warning, v.Acceleration, v.Cascade
		if v.Withdrawal.Status == JLM09Present && ((w.Status == JLM09Absent) || (w.Status == JLM09Present && (v.Withdrawal.Clocks.EventTime.Before(w.Clocks.EventTime) || v.Withdrawal.UsableAt.Before(*w.UsableAt)))) {
			badSlot[s.ID] = true
		}
		if matured {
			if v.Pressure.Status == JLM09Unknown || badSlot[s.ID] {
				r.PressureUnknown++
			} else {
				r.PressureKnown++
			}
		}
		if badSlot[s.ID] {
			w = jlm09UnknownPhase(JLM09Precursor, "INVALID_SLOT")
			a = jlm09UnknownPhase(JLM09Acceleration, "INVALID_SLOT")
			c = jlm09UnknownPhase(JLM09Cascade, "INVALID_SLOT")
		}
		v.AccelerationResult = jlm09Classify(p, w, a, matured)
		v.CascadeResult = jlm09Classify(p, w, c, matured)
		v.Duration = jlm09Duration(s, w, v.Withdrawal, matured)
		r.Slots = append(r.Slots, v)
		switch v.Duration.Status {
		case "COMPLETE":
			r.Durations.Complete++
			r.Durations.Lengths = append(r.Durations.Lengths, *v.Duration.Elapsed)
		case "RIGHT_CENSORED":
			r.Durations.RightCensored++
		case "NOT_APPLICABLE":
			r.Durations.NotApplicable++
		case JLM09Pending:
			r.Durations.Pending++
		default:
			r.Durations.Unknown++
		}
	}
	r.Acceleration = jlm09Summarize(JLM09Acceleration, r.Slots)
	r.Cascade = jlm09Summarize(JLM09Cascade, r.Slots)
	sort.Slice(r.Durations.Lengths, func(i, j int) bool { return r.Durations.Lengths[i] < r.Durations.Lengths[j] })
	r.Reason = "INCOMPLETE_OR_PENDING_TARGETS"
	if r.Acceleration.Unknown+r.Cascade.Unknown+r.Acceleration.Pending+r.Cascade.Pending+r.PressureUnknown+r.Durations.Unknown == 0 {
		r.Status = "FIXTURE_ONLY"
		r.Reason = "COMPLETE_DESCRIPTIVE_TARGET_LEDGER"
	}
	return r, nil
}
