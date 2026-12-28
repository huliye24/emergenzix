package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func kRASP04TestHash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kRASP04Fixture() (KRASP04Plan, KRASP04Contract, KRASP04Evidence) {
	h := kRASP04TestHash
	p := KRASP04Plan{"SYNTHETIC_PERPETUAL_SIMULATION", "BTC-PERP", "SIM", "v1", "RANK", "PERCENTILE_0_1", h("score"), "LONG_POSITIVE_SHORT_NEGATIVE", "FLAT", "ABSTAIN_FLAT_HOLD_OPEN", "EXIT_PRIORITY_ABSTAIN_ENTRY_TIE", h("entry"), h("exit"), h("abstain"), KRASP04Authority{"SIM_AUTHORITY", "v1", h("constraint"), h("hold"), h("position"), h("cost"), h("risk")}, 10, 20, 10, 40, 10}
	c, _ := KRASP04Build(p)
	e := KRASP04Evidence{c.KRASP04Digest(), p.Version, p.Instrument, p.Venue, p.ScoreSpecSHA, p.Authority, "FLAT", "LONG", "ENTRY_LONG", 20, 0, 15, 16, true, true, true, false, false, 13, 14}
	return p, c, e
}
func TestKRASP04DeclaredSidesAndConflict(t *testing.T) {
	_, c, e := kRASP04Fixture()
	g, err := KRASP04Audit(c, e)
	if err != nil || g.Status != "SYNTHETIC_DECLARATION_ONLY" || g.TradingPermitted || g.ActualVerified {
		t.Fatal(g, err)
	}
	e.EntryLong = false
	e.EntryShort = true
	e.To = "SHORT"
	e.Event = "ENTRY_SHORT"
	if _, err = KRASP04Audit(c, e); err != nil {
		t.Fatal(err)
	}
	e.EntryLong = true
	e.Exit = true
	if _, err = KRASP04Audit(c, e); err == nil {
		t.Fatal("ambiguous")
	}
	e.From = "SHORT"
	e.To = "FLAT"
	e.Event = "EXIT"
	e.EnteredAt = 20
	e.DecisionAt = 30
	e.ScoreAt = 25
	e.ScoreAvailableAt = 26
	if _, err = KRASP04Audit(c, e); err != nil {
		t.Fatal(err)
	}
}
func TestKRASP04UnknownTerminalAndClock(t *testing.T) {
	_, c, e := kRASP04Fixture()
	e.ScoreKnown = false
	e.ScoreAt = 0
	e.ScoreAvailableAt = 0
	e.EntryLong = false
	e.To = "FLAT"
	e.Event = "ABSTAIN_UNKNOWN"
	g, err := KRASP04Audit(c, e)
	if err != nil || g.Status != "UNKNOWN" {
		t.Fatal(g, err)
	}
	e.From = "LONG"
	e.To = "LONG"
	e.EnteredAt = 20
	e.DecisionAt = 30
	e.Event = "HOLD_UNKNOWN"
	if _, err = KRASP04Audit(c, e); err != nil {
		t.Fatal(err)
	}
	e.DecisionAt = 60
	e.Event = "CENSORED_TERMINAL"
	e.To = "TERMINAL"
	if _, err = KRASP04Audit(c, e); err != nil {
		t.Fatal(err)
	}
	e.From = "TERMINAL"
	e.EnteredAt = 0
	e.Event = "TERMINAL_HOLD"
	if _, err = KRASP04Audit(c, e); err != nil {
		t.Fatal(err)
	}
	e.Event = "ENTRY_LONG"
	e.To = "LONG"
	if _, err = KRASP04Audit(c, e); err == nil {
		t.Fatal("terminal re-entry")
	}
}
func TestKRASP04InvalidReferences(t *testing.T) {
	p, c, e := kRASP04Fixture()
	p.MissingPolicy = ""
	if q, err := KRASP04Build(p); err == nil || q.KRASP04Digest() != "" {
		t.Fatal(q, err)
	}
	for _, f := range []func(*KRASP04Evidence){func(e *KRASP04Evidence) { e.Version = "v2" }, func(e *KRASP04Evidence) { e.Authority.PositionSHA = kRASP04TestHash("other") }, func(e *KRASP04Evidence) { e.DecisionAt = 40 }, func(e *KRASP04Evidence) { e.DecisionAt = 21 }} {
		_, _, e = kRASP04Fixture()
		f(&e)
		q, err := KRASP04Audit(c, e)
		if err == nil || !reflect.DeepEqual(q, KRASP04Report{}) {
			t.Fatal(q, err)
		}
	}
}

func TestKRASP04ReviewerInitialState(t *testing.T) {
	_, c, e := kRASP04Fixture()
	e.From = "TERMINAL"
	e.To = "TERMINAL"
	e.Event = "TERMINAL_HOLD"
	e.EntryLong = false
	if q, err := KRASP04Audit(c, e); err == nil || !reflect.DeepEqual(q, KRASP04Report{}) {
		t.Errorf("terminal at initial flat clock admitted: %+v %v", q, err)
	}
}

func TestKRASP04ReviewerDataChronology(t *testing.T) {
	_, c, e := kRASP04Fixture()
	q, err := KRASP04Audit(c, e)
	if err != nil || !q.InitialStateChecked || q.LifecycleVerified {
		t.Fatal(q, err)
	}
	for _, d := range [][2]int64{{13, 21}, {14, 13}, {13, 16}, {0, 0}} {
		_, _, e = kRASP04Fixture()
		e.DataEventAt = d[0]
		e.DataAvailableAt = d[1]
		if q, err = KRASP04Audit(c, e); err == nil || !reflect.DeepEqual(q, KRASP04Report{}) {
			t.Errorf("bad data chronology accepted %v %+v %v", d, q, err)
		}
	}
	_, _, e = kRASP04Fixture()
	e.DecisionAt = 30
	e.ScoreAt = 25
	e.ScoreAvailableAt = 26
	e.DataEventAt = 22
	e.DataAvailableAt = 23
	if q, err = KRASP04Audit(c, e); err != nil || q.InitialStateChecked || q.LifecycleVerified {
		t.Fatal(q, err)
	}
}
