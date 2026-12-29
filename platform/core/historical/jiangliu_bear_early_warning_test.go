package historical

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func jlm09Fixture(n int) JLM09Plan {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := JLM09Plan{Schema: JLM09Schema, ID: "synthetic", Symbol: "SYNTH", DataID: "fixture-v1", FrozenAt: start.Add(-time.Minute), DecisionAt: start.Add(time.Duration(n*10+2) * time.Minute), MinLead: 2 * time.Minute, MaxLead: 5 * time.Minute,
		Proxies: []JLM09Proxy{{"sell_pressure", "sell-source", "v1", true, time.Hour}, {"buy_depth", "depth-source", "v1", true, time.Hour}, {"spread", "spread-source", "v1", false, time.Hour}, {"volatility", "vol-source", "v1", false, time.Hour}, {"oi", "oi-source", "v1", false, time.Hour}, {"liquidation", "liq-source", "v1", false, time.Hour}}}
	for _, k := range jlm09Kinds() {
		p.Definitions = append(p.Definitions, JLM09Definition{Kind: k, SourceID: "source-" + k, SourceVersion: "v1", DefinitionSHA256: strings.Repeat("a", 64), ThresholdSHA256: strings.Repeat("b", 64), MaxDeliveryDelay: time.Hour})
	}
	for i := 0; i < n; i++ {
		a := start.Add(time.Duration(i*10) * time.Minute)
		p.Slots = append(p.Slots, JLM09Slot{fmt.Sprintf("slot-%d", i), a, a.Add(10 * time.Minute)})
	}
	return p
}
func jlm09Row(p JLM09Plan, i int, k, status string, event, available, issued int) JLM09Receipt {
	var d JLM09Definition
	for _, v := range p.Definitions {
		if v.Kind == k {
			d = v
			break
		}
	}
	s := p.Slots[i]
	at := func(x int) time.Time { return s.StartAt.Add(time.Duration(x) * time.Minute) }
	x := JLM09Receipt{SlotID: s.ID, Symbol: p.Symbol, DataID: p.DataID, Kind: k, SourceID: d.SourceID, SourceVersion: d.SourceVersion, DefinitionSHA256: d.DefinitionSHA256, ThresholdSHA256: d.ThresholdSHA256, EvidenceSHA256: strings.Repeat("c", 64), Status: status, Clocks: JLM07Clocks{Unit: JLM07UTCInstant, EventTime: at(event), ObservedAt: at(event), AvailableAt: at(available), DecisionAt: p.DecisionAt}, IssuedAt: at(issued)}
	if status == JLM09Unknown {
		x.Reason = "DECLARED_UNKNOWN"
	}
	if k == JLM09Precursor {
		for _, spec := range p.Proxies[:2] {
			c := JLM07Clocks{Unit: JLM07UTCInstant, EventTime: at(event), ObservedAt: at(event), AvailableAt: at(event), DecisionAt: at(issued)}
			x.Proxies = append(x.Proxies, JLM09ProxyState{ID: spec.ID, Status: "KNOWN", SourceID: spec.SourceID, SourceVersion: spec.SourceVersion, EvidenceSHA256: strings.Repeat("d", 64), Clocks: &c})
		}
		x.Proxies = append(x.Proxies, JLM09ProxyState{ID: "oi", Status: "MISSING"}, JLM09ProxyState{ID: "liquidation", Status: "UNKNOWN"})
	}
	return x
}
func jlm09Absent(p JLM09Plan, i int, k string) JLM09Receipt {
	return jlm09Row(p, i, k, JLM09Absent, 10, 10, 10)
}
func jlm09Sort(rows []JLM09Receipt) []JLM09Receipt {
	sort.SliceStable(rows, func(i, j int) bool { return jlm09EffectiveTime(rows[i]).Before(jlm09EffectiveTime(rows[j])) })
	return rows
}
func jlm09Run(t *testing.T, p JLM09Plan, rows []JLM09Receipt) JLM09Report {
	t.Helper()
	h, e := JLM09PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	r, e := JLM09Audit(p, h, rows)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestJLM09CompleteDenominatorsAndUsableLead(t *testing.T) {
	p := jlm09Fixture(8)
	var rows []JLM09Receipt
	for i := range p.Slots {
		rows = append(rows, jlm09Absent(p, i, JLM09Pressure), jlm09Absent(p, i, JLM09Withdrawal))
	}
	rows = append(rows,
		jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 2, 3), jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 6, 7, 7), jlm09Row(p, 0, JLM09Cascade, JLM09Present, 8, 8, 8),
		jlm09Row(p, 1, JLM09Precursor, JLM09Present, 1, 5, 5), jlm09Row(p, 1, JLM09Acceleration, JLM09Present, 5, 6, 6), jlm09Absent(p, 1, JLM09Cascade),
		jlm09Row(p, 2, JLM09Precursor, JLM09Present, 1, 2, 7), jlm09Row(p, 2, JLM09Acceleration, JLM09Present, 4, 4, 4), jlm09Row(p, 2, JLM09Cascade, JLM09Present, 7, 7, 7),
		jlm09Absent(p, 3, JLM09Precursor), jlm09Row(p, 3, JLM09Acceleration, JLM09Present, 6, 6, 6), jlm09Absent(p, 3, JLM09Cascade),
		jlm09Row(p, 4, JLM09Precursor, JLM09Present, 1, 1, 1), jlm09Absent(p, 4, JLM09Acceleration), jlm09Absent(p, 4, JLM09Cascade),
		jlm09Row(p, 5, JLM09Acceleration, JLM09Present, 6, 6, 6), jlm09Row(p, 5, JLM09Cascade, JLM09Present, 7, 7, 7),
		jlm09Absent(p, 6, JLM09Precursor), jlm09Absent(p, 6, JLM09Acceleration), jlm09Absent(p, 6, JLM09Cascade),
		jlm09Row(p, 7, JLM09Precursor, JLM09Present, 1, 2, 2), jlm09Row(p, 7, JLM09Cascade, JLM09Present, 5, 5, 5))
	// Replace slot zero's withdrawal with witnessed release, not an inferred end.
	rows[1] = jlm09Row(p, 0, JLM09Withdrawal, JLM09Present, 9, 9, 9)
	rows = jlm09Sort(rows)
	got := jlm09Run(t, p, rows)
	a, c := got.Acceleration, got.Cascade
	if a.Expected != 8 || a.Matured != 8 || a.TP != 1 || a.FP != 1 || a.FN != 3 || a.TN != 1 || a.Unknown != 2 || a.Pending != 0 {
		t.Fatalf("acceleration %+v", a)
	}
	if c.Expected != 8 || c.Matured != 8 || c.TP != 2 || c.FP != 2 || c.FN != 1 || c.TN != 2 || c.Unknown != 1 {
		t.Fatalf("cascade %+v", c)
	}
	// Independently recompute exact confusion denominators and signed leads.
	if a.HitRate.Denominator != 4 || *a.HitRate.Value != 0.25 || a.FalseAlarmRate.Denominator != 2 || *a.FalseAlarmRate.Value != 0.5 ||
		*a.MissRate.Value != 0.75 || *a.UnknownFraction.Value != 0.25 || *a.Coverage.Value != 0.75 {
		t.Fatalf("rates %+v", a)
	}
	if !reflect.DeepEqual(a.ObservedLead, []time.Duration{-3 * time.Minute, 0, 3 * time.Minute}) || !reflect.DeepEqual(a.MatchedLead, []time.Duration{3 * time.Minute}) {
		t.Fatalf("lead %+v", a)
	}
	if got.Slots[2].AccelerationResult.Reason != "AT_OR_AFTER_ONSET" || got.Slots[1].AccelerationResult.Reason != "AT_OR_AFTER_ONSET" {
		t.Fatal("post/simultaneous alert counted")
	}
	d := got.Slots[0].Duration
	if d.Status != "COMPLETE" || d.Elapsed == nil || *d.Elapsed != 6*time.Minute {
		t.Fatalf("duration %+v", d)
	}
	if got.Slots[1].Duration.Status != "RIGHT_CENSORED" || got.Slots[1].Duration.End != nil || got.Slots[1].Duration.Elapsed != nil {
		t.Fatalf("censor %+v", got.Slots[1].Duration)
	}
	if got.Slots[0].ProxyCoverage[4].Status != "MISSING" || got.Slots[0].ProxyCoverage[5].Status != "UNKNOWN" {
		t.Fatal("optional missingness erased")
	}
	if !reflect.DeepEqual(got, jlm09Run(t, p, rows)) {
		t.Fatal("nondeterministic")
	}
}
func TestJLM09LeadBoundaryAndOutOfRange(t *testing.T) {
	p := jlm09Fixture(3)
	var rows []JLM09Receipt
	for i, d := range []int{2, 5, 6} {
		rows = append(rows, jlm09Row(p, i, JLM09Precursor, JLM09Present, 1, 1, 1), jlm09Row(p, i, JLM09Acceleration, JLM09Present, 1+d, 1+d, 1+d), jlm09Absent(p, i, JLM09Cascade), jlm09Absent(p, i, JLM09Pressure), jlm09Absent(p, i, JLM09Withdrawal))
	}
	r := jlm09Run(t, p, jlm09Sort(rows))
	if r.Acceleration.TP != 2 || r.Acceleration.FN != 1 || !reflect.DeepEqual(r.Acceleration.MatchedLead, []time.Duration{2 * time.Minute, 5 * time.Minute}) || r.Slots[2].AccelerationResult.Reason != "OUTSIDE_FROZEN_LEAD_RANGE" {
		t.Fatalf("%+v", r.Acceleration)
	}
}
func TestJLM09MissingRequiredAndLateAvailability(t *testing.T) {
	p := jlm09Fixture(3)
	var rows []JLM09Receipt
	a := jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 1, 1)
	a.Proxies = a.Proxies[1:]
	rows = append(rows, a, jlm09Row(p, 1, JLM09Precursor, JLM09Present, 1, 10, 10), jlm09Row(p, 2, JLM09Precursor, JLM09Present, 1, 4, 4))
	p.Definitions[0].MaxDeliveryDelay = 2 * time.Minute
	for i := range p.Slots {
		rows = append(rows, jlm09Row(p, i, JLM09Acceleration, JLM09Present, 6, 6, 6), jlm09Absent(p, i, JLM09Cascade), jlm09Absent(p, i, JLM09Pressure), jlm09Absent(p, i, JLM09Withdrawal))
	}
	r := jlm09Run(t, p, jlm09Sort(rows))
	if r.Acceleration.Unknown != 3 || r.Cascade.Unknown != 3 || r.Slots[0].Warning.Reason != "REQUIRED_PROXY_COVERAGE_INCOMPLETE" ||
		r.Slots[1].Warning.Reason != "WARNING_UNAVAILABLE_IN_WINDOW" || r.Slots[2].Warning.Reason != "DELIVERY_DELAY_EXCEEDED" {
		t.Fatalf("late/missing %+v", r)
	}
	if r.Acceleration.HitRate.Value != nil || r.Acceleration.FalseAlarmRate.Value != nil {
		t.Fatal("unknown denominator became zero")
	}
}
func TestJLM09PITPendingAndFutureProjection(t *testing.T) {
	p := jlm09Fixture(2)
	p.DecisionAt = p.Slots[0].EndAt
	rows := []JLM09Receipt{jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 1, 1), jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 4, 4, 4), jlm09Absent(p, 0, JLM09Cascade), jlm09Absent(p, 0, JLM09Pressure), jlm09Absent(p, 0, JLM09Withdrawal)}
	rows = jlm09Sort(rows)
	want := jlm09Run(t, p, rows)
	if want.Acceleration.TP != 1 || want.Acceleration.Pending != 1 || want.Acceleration.Matured != 1 {
		t.Fatalf("pending %+v", want.Acceleration)
	}
	future := rows[0]
	future.IssuedAt = p.DecisionAt.Add(time.Nanosecond)
	future.SlotID = "bad"
	future.Kind = "invalid"
	if got := jlm09Run(t, p, append(rows, future)); !reflect.DeepEqual(got, want) {
		t.Fatalf("post cutoff altered %+v", got)
	}
	future = rows[0]
	future.Clocks.AvailableAt = p.DecisionAt.Add(time.Nanosecond)
	future.SlotID = "bad"
	if got := jlm09Run(t, p, append(rows, future)); !reflect.DeepEqual(got, want) {
		t.Fatal("later availability altered")
	}
	many := append([]JLM09Receipt{}, rows...)
	for len(many) < JLM09MaxRows {
		many = append(many, future)
	}
	if got := jlm09Run(t, p, many); !reflect.DeepEqual(got, want) {
		t.Fatal("bounded future invariance")
	}
	if got := jlm09Run(t, p, append(many, future)); got.Reason != "ROW_LIMIT_EXCEEDED" || got.Acceleration.Unknown != 1 || got.Acceleration.Pending != 1 {
		t.Fatalf("raw bound %+v", got)
	}
}
func TestJLM09NegativeMaturityAndEventBoundary(t *testing.T) {
	p := jlm09Fixture(1)
	w := jlm09Absent(p, 0, JLM09Precursor)
	badNegative := jlm09Row(p, 0, JLM09Acceleration, JLM09Absent, 9, 9, 9)
	badBoundary := jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 10, 10, 10)
	for _, x := range []JLM09Receipt{badNegative, badBoundary} {
		r := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, x, jlm09Absent(p, 0, JLM09Cascade)}))
		if r.Acceleration.Unknown != 1 || r.Cascade.Unknown != 1 {
			t.Fatalf("invalid positive/negative boundary %+v", r)
		}
	}
	lateLabel := jlm09Absent(p, 0, JLM09Acceleration)
	lateLabel.IssuedAt = p.DecisionAt.Add(time.Nanosecond)
	r := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, lateLabel, jlm09Absent(p, 0, JLM09Cascade), jlm09Absent(p, 0, JLM09Pressure)}))
	if r.Acceleration.Unknown != 1 || r.Cascade.TN != 1 {
		t.Fatalf("future label falsely mature %+v", r)
	}
}
func TestJLM09DuplicateRollbackAndWithdrawal(t *testing.T) {
	p := jlm09Fixture(1)
	w := jlm09Row(p, 0, JLM09Precursor, JLM09Present, 2, 3, 3)
	a := jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 6, 6, 6)
	c := jlm09Absent(p, 0, JLM09Cascade)
	if got := jlm09Run(t, p, []JLM09Receipt{w, w, a, c}); got.Acceleration.Unknown != 1 || got.Cascade.Unknown != 1 {
		t.Fatalf("duplicate %+v", got)
	}
	if got := jlm09Run(t, p, []JLM09Receipt{a, w, c}); got.Reason != "VISIBLE_RECEIPT_ROLLBACK" || got.Acceleration.Unknown != 1 {
		t.Fatalf("rollback %+v", got)
	}
	e := jlm09Row(p, 0, JLM09Withdrawal, JLM09Present, 1, 1, 1)
	if got := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, e, a, c})); got.Acceleration.Unknown != 1 || got.Durations.Unknown != 1 {
		t.Fatalf("contradictory withdrawal %+v", got)
	}
	got := jlm09Run(t, p, []JLM09Receipt{w, a, c})
	if got.Acceleration.TP != 1 || got.Durations.Unknown != 1 || got.Slots[0].Duration.Elapsed != nil {
		t.Fatalf("unknown duration %+v", got)
	}
}
func TestJLM09FrozenDisjointRoster(t *testing.T) {
	p := jlm09Fixture(2)
	h, e := JLM09PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	p.MinLead++
	if _, e := JLM09Audit(p, h, nil); e == nil {
		t.Fatal("changed plan passed")
	}
	p = jlm09Fixture(2)
	p.Slots[1].StartAt = p.Slots[1].StartAt.Add(-time.Nanosecond)
	if _, e := JLM09PlanSHA(p); e == nil {
		t.Fatal("overlap passed")
	}
}

func TestJLM09ProxyPITAndNegativeCompleteness(t *testing.T) {
	p := jlm09Fixture(1)
	w := jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 2, 3)
	a := jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 6, 6, 6)
	c := jlm09Absent(p, 0, JLM09Cascade)
	// Receipt is visible at audit, but one input was unavailable at the actual
	// precursor issuance. It cannot be made historical by a later cutoff.
	w.Proxies[0].Clocks.AvailableAt = w.IssuedAt.Add(time.Nanosecond)
	if got := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, a, c})); got.Acceleration.Unknown != 1 || got.Cascade.Unknown != 1 {
		t.Fatalf("late input %+v", got)
	}
	w = jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 2, 3)
	p.Proxies[0].MaxAge = time.Minute
	if got := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, a, c})); got.Acceleration.Unknown != 1 || got.Slots[0].ProxyCoverage[0].Status != "STALE" {
		t.Fatalf("stale input %+v", got)
	}
	p = jlm09Fixture(1)
	w = jlm09Absent(p, 0, JLM09Precursor)
	w.Proxies[0].Clocks.EventTime = w.Proxies[0].Clocks.EventTime.Add(-time.Minute)
	if got := jlm09Run(t, p, jlm09Sort([]JLM09Receipt{w, a, c})); got.Acceleration.Unknown != 1 || got.Cascade.Unknown != 1 {
		t.Fatalf("negative incomplete window %+v", got)
	}
}

func TestJLM09DuplicatePrecursorQuarantinesCoverage(t *testing.T) {
	p := jlm09Fixture(2)
	w := jlm09Row(p, 0, JLM09Precursor, JLM09Present, 1, 1, 1)
	v := w
	v.Proxies = append([]JLM09ProxyState{}, w.Proxies[1:]...)
	common := []JLM09Receipt{jlm09Row(p, 0, JLM09Acceleration, JLM09Present, 4, 4, 4), jlm09Absent(p, 0, JLM09Cascade), jlm09Absent(p, 0, JLM09Pressure), jlm09Absent(p, 0, JLM09Withdrawal),
		jlm09Row(p, 1, JLM09Precursor, JLM09Present, 1, 1, 1), jlm09Row(p, 1, JLM09Acceleration, JLM09Present, 4, 4, 4), jlm09Absent(p, 1, JLM09Cascade), jlm09Absent(p, 1, JLM09Pressure), jlm09Absent(p, 1, JLM09Withdrawal)}
	a := jlm09Run(t, p, jlm09Sort(append([]JLM09Receipt{w, v}, common...)))
	b := jlm09Run(t, p, jlm09Sort(append([]JLM09Receipt{v, w}, common...)))
	if !reflect.DeepEqual(a, b) {
		t.Fatal("duplicate coverage selected first receipt")
	}
	s := a.Slots[0]
	if s.Warning.Reason != "DUPLICATE_RECEIPT" || s.Warning.Clocks != nil || s.Warning.UsableAt != nil || s.Warning.IssuedAt != nil || s.Warning.EvidenceSHA256 != "" ||
		s.RequiredCoverage.Expected != 2 || s.RequiredCoverage.Observed != 0 || s.AccelerationResult.Outcome != JLM09Unknown || s.CascadeResult.Outcome != JLM09Unknown {
		t.Fatalf("duplicate retained arbitrary receipt %+v", s)
	}
	for _, x := range s.ProxyCoverage {
		if x.Status != "UNKNOWN" || x.Clocks != nil || x.EvidenceSHA256 != "" || x.SourceID != "" || x.SourceVersion != "" {
			t.Fatalf("duplicate proxy %+v", x)
		}
	}
	if a.Slots[1].AccelerationResult.Outcome != "TP" || a.Slots[1].CascadeResult.Outcome != "FP" {
		t.Fatal("unrelated slot suppressed")
	}
}
