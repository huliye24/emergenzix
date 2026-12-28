package historical

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// helper for test time stamps based on epoch seconds
func KILDA04Ts(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

func TestKILDA04RevisionCensusValidChain(t *testing.T) {
	// Construct a simple valid series of revisions
	eventStart := KILDA04Ts(1000)
	eventEnd := KILDA04Ts(2000)

	rev1 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1100), KILDA04Ts(1200), "id1", "", "initial")
	rev2 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1300), KILDA04Ts(1400), "id2", "id1", "correction")
	rev3 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1500), KILDA04Ts(1600), "id3", "id2", "correction")

	census, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2, rev3})
	if err != nil {
		t.Fatalf("unexpected error building census: %v", err)
	}

	// Test eligibility at various cutoffs
	if _, err := census.EligibleVersionProof(KILDA04Ts(1150)); err == nil {
		t.Error("expected no revision before available time of first record")
	}

	res, err := census.EligibleVersionProof(KILDA04Ts(1250))
	if err != nil || res.ContentID != "id1" {
		t.Fatalf("expected id1 for cutoff 1250, got %v, err %v", res, err)
	}

	res, err = census.EligibleVersionProof(KILDA04Ts(1450))
	if err != nil || res.ContentID != "id2" {
		t.Fatalf("expected id2 for cutoff 1450, got %v, err %v", res, err)
	}

	res, err = census.EligibleVersionProof(KILDA04Ts(1700))
	if err != nil || res.ContentID != "id3" {
		t.Fatalf("expected id3 for cutoff 1700, got %v, err %v", res, err)
	}
}

func TestKILDA04RevisionCensusDuplicateContentID(t *testing.T) {
	eventStart, eventEnd := KILDA04Ts(1000), KILDA04Ts(2000)
	rev1 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1100), KILDA04Ts(1200), "dup", "", "init")
	rev2 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1300), KILDA04Ts(1400), "dup", "dup", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for duplicate content ID")
	}
}

func TestKILDA04RevisionCensusOutOfOrderObserved(t *testing.T) {
	eventStart, eventEnd := KILDA04Ts(1000), KILDA04Ts(2000)
	rev1 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1300), KILDA04Ts(1400), "id1", "", "init")
	rev2 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1100), KILDA04Ts(1200), "id2", "id1", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for out of order observed time")
	}
}

func TestKILDA04RevisionCensusMissingPredecessor(t *testing.T) {
	eventStart, eventEnd := KILDA04Ts(1000), KILDA04Ts(2000)
	rev1 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1100), KILDA04Ts(1200), "id1", "", "init")
	rev2 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1300), KILDA04Ts(1400), "id2", "nonexist", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for missing predecessor")
	}
}

func TestKILDA04RevisionCensusSameAvailableTimestamp(t *testing.T) {
	eventStart, eventEnd := KILDA04Ts(1000), KILDA04Ts(2000)
	rev1 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1100), KILDA04Ts(1200), "id1", "", "init")
	rev2 := KILDA04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, KILDA04Ts(1300), KILDA04Ts(1200), "id2", "id1", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err != nil {
		// creation passes because available timestamps are equal; the conflict is detected on query
		return
	}
	census, _ := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	_, err = census.EligibleVersionProof(KILDA04Ts(1300))
	if err == nil {
		t.Error("expected conflict error due to same available timestamp")
	}
}

func TestKILDA04UnsafeGlobalRevisionRegression(t *testing.T) {
	a := KILDA04NewRevision("ex", "BTC", "price", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(3), KILDA04Ts(4), "a", "", "initial")
	b := KILDA04NewRevision("ex", "BTC", "volume", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(4), KILDA04Ts(5), "b", "", "initial")
	c, e := NewKILDA04RevisionCensus([]KILDA04Revision{a, b})
	if e != nil {
		t.Fatal(e)
	}
	if r, e := c.EligibleVersionProof(KILDA04Ts(6)); e == nil {
		t.Errorf("ambiguous global query selected %+v", r)
	}
	a.Source = ""
	a.ContentID = ""
	a.Reason = ""
	if _, e := NewKILDA04RevisionCensus([]KILDA04Revision{a}); e == nil {
		t.Error("missing key, identity and reason accepted")
	}
}

func TestKILDA04ExactSeriesAndLateCorrection(t *testing.T) {
	a := KILDA04NewRevision("ex", "BTC", "price", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(3), KILDA04Ts(4), "a", "", "initial")
	b := KILDA04NewRevision("ex", "BTC", "volume", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(3), KILDA04Ts(4), "b", "", "initial")
	correction := a
	correction.ContentID = "c"
	correction.Predecessor = "a"
	correction.ObservedAt = KILDA04Ts(6)
	correction.AvailableAt = KILDA04Ts(7)
	correction.Reason = "correct"
	// Unordered input still validates by frozen predecessor and observed order.
	rows := []KILDA04Revision{correction, b, a}
	copyRows := append([]KILDA04Revision(nil), rows...)
	c, e := NewKILDA04RevisionCensus(rows)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct {
		key  KILDA04SeriesKey
		cut  int64
		want string
	}{{KILDA04Key(a), 4, "a"}, {KILDA04Key(a), 6, "a"}, {KILDA04Key(a), 7, "c"}, {KILDA04Key(b), 7, "b"}} {
		got, e := c.KILDA04EligibleVersionProofFor(v.key, KILDA04Ts(v.cut))
		if e != nil || got.ContentID != v.want {
			t.Fatal(got, e)
		}
	}
	if !reflect.DeepEqual(rows, copyRows) {
		t.Fatal("input mutation")
	}
	timeline := c.Timeline()
	if timeline[0].ContentID != "a" || timeline[1].ContentID != "b" {
		t.Fatal(timeline)
	}
	rows[0].ContentID = "bad"
	timeline[0].ContentID = "bad"
	out := c.Series(KILDA04SeriesID(KILDA04Key(a)))
	out[0].ContentID = "bad"
	got, e := c.KILDA04EligibleVersionProofFor(KILDA04Key(a), KILDA04Ts(4))
	if e != nil || got.ContentID != "a" {
		t.Fatal(got, e)
	}
}
func TestKILDA04SameLatestTieAndLaterResolution(t *testing.T) {
	a := KILDA04NewRevision("ex", "BTC", "price", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(3), KILDA04Ts(5), "a", "", "initial")
	b := a
	b.ContentID = "b"
	b.Predecessor = "a"
	b.ObservedAt = KILDA04Ts(4)
	b.Reason = "correct"
	d := b
	d.ContentID = "d"
	d.Predecessor = "b"
	d.ObservedAt = KILDA04Ts(6)
	d.AvailableAt = KILDA04Ts(7)
	c, e := NewKILDA04RevisionCensus([]KILDA04Revision{a, b, d})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := c.KILDA04EligibleVersionProofFor(KILDA04Key(a), KILDA04Ts(5)); e == nil {
		t.Fatal("same available tie returned winner")
	}
	got, e := c.KILDA04EligibleVersionProofFor(KILDA04Key(a), KILDA04Ts(7))
	if e != nil || got.ContentID != "d" {
		t.Fatal(got, e)
	}
}
func TestKILDA04TypedKeyDelimitersAndBudget(t *testing.T) {
	a := KILDA04NewRevision("a|b", "c", "field", KILDA04Ts(1), KILDA04Ts(2), KILDA04Ts(3), KILDA04Ts(4), "a", "", "initial")
	b := a
	b.Source = "a"
	b.Instrument = "b|c"
	b.ContentID = "b"
	c, e := NewKILDA04RevisionCensus([]KILDA04Revision{a, b})
	if e != nil {
		t.Fatal(e)
	}
	if KILDA04SeriesID(KILDA04Key(a)) == KILDA04SeriesID(KILDA04Key(b)) {
		t.Fatal("ambiguous key hash")
	}
	for _, r := range []KILDA04Revision{a, b} {
		got, e := c.KILDA04EligibleVersionProofFor(KILDA04Key(r), KILDA04Ts(4))
		if e != nil || got.ContentID != r.ContentID {
			t.Fatal(got, e)
		}
	}
	rows := make([]KILDA04Revision, KILDA04MaxRevisions+1)
	for i := range rows {
		rows[i] = a
		rows[i].ContentID = fmt.Sprint(i)
	}
	if c, e := NewKILDA04RevisionCensus(rows); e == nil || c != nil {
		t.Fatal("budget")
	}
}
