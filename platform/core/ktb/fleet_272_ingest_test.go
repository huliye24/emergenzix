package ktb

import (
	"encoding/json"
	"testing"
	"time"
)

func Fleet272C1Finding(src, id string) KILFindingRecord {
	return KILFindingRecord{Source: src, ID: id, System: "offline", Module: "worker", Version: "v1", SymptomCode: "gap", Window: "1h", Expected: "ok", Actual: "missing", EvidenceSummary: "gap", Visibility: "internal", ReceiptTime: time.Unix(100, 0).UTC()}
}

func TestFleet272C1Restart(t *testing.T) {
	for _, src := range []string{"kra", "khs", "ktb"} {
		c := Fleet272C1Cursor{Source: src}
		one, two, three := Fleet272C1Finding(src, "one"), Fleet272C1Finding(src, "two"), Fleet272C1Finding(src, "three")
		if out, why, err := c.Ingest(1, 2, two); err != nil || why != "gap" || len(out) != 0 || c.Through != 0 {
			t.Fatal(c, why, err)
		}
		if _, why, err := c.Ingest(2, 1, one); err == nil || why != "gap" {
			t.Fatal("lost prior generation")
		}
		if _, why, err := c.Ingest(1, 2, three); err == nil || why != "conflict" {
			t.Fatal("overwrote buffered evidence")
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Fleet272C1Restore(src, data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Fleet272C1Restore("other", data); err == nil {
			t.Fatal("source substitution")
		}
		out, why, err := r.Ingest(1, 1, one)
		if err != nil || why != "accepted" || len(out) != 2 || out[0] != one || out[1] != two || r.Through != 2 || r.Product != two || r.Observation != one || len(r.Late) != 1 || r.Late[0] != 1 {
			t.Fatal(r, err)
		}
		if out, why, err := r.Ingest(1, 2, two); err != nil || why != "redelivered" || len(out) != 0 || len(r.Late) != 1 {
			t.Fatal("duplicate")
		}
		if _, _, err := r.Ingest(1, 3, three); err != nil || r.Through != 3 || r.Product != three {
			t.Fatal("did not advance")
		}
		if _, _, err := r.Ingest(2, 1, one); err != nil || r.Generation != 2 || r.Through != 1 {
			t.Fatal("new generation")
		}
		if _, why, err := r.Ingest(1, 3, three); err != nil || why != "old_generation" || r.Product != one || r.Observation != one {
			t.Fatal("stale update")
		}
	}
}

func TestFleet272C1NewGenerationGapPreservesProduct(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	one, two := Fleet272C1Finding("khs", "one"), Fleet272C1Finding("khs", "two")
	g1, g2 := Fleet272C1Finding("khs", "g2-one"), Fleet272C1Finding("khs", "g2-two")
	if _, _, err := c.Ingest(1, 1, one); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Ingest(1, 2, two); err != nil || c.Product != two || c.Through != 2 {
		t.Fatal("first generation", err, c)
	}
	out, why, err := c.Ingest(2, 2, g2)
	if err != nil || why != "gap" || len(out) != 0 || c.Generation != 2 || c.Through != 0 || c.Product != two {
		t.Fatal("new generation gap must preserve prior product", c, why, err)
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Fleet272C1Restore("khs", data)
	if err != nil || r.Product != two || r.Through != 0 || r.Pending[2] != g2 {
		t.Fatal("restore lost prior product or buffered gap", r, err)
	}
	out, why, err = r.Ingest(2, 1, g1)
	if err != nil || why != "accepted" || len(out) != 2 || out[0] != g1 || out[1] != g2 || r.Product != g2 || r.Through != 2 {
		t.Fatal("contiguous new generation did not drain", r, why, err)
	}
}

func TestFleet272C1CommittedConflict(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	one, two := Fleet272C1Finding("khs", "one"), Fleet272C1Finding("khs", "two")
	bad := Fleet272C1Finding("khs", "two-different")
	if _, _, err := c.Ingest(1, 1, one); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Ingest(1, 2, two); err != nil || c.Product != two || c.Through != 2 {
		t.Fatal("seed committed records", err, c)
	}
	if out, why, err := c.Ingest(1, 2, bad); err == nil || why != "conflict" || len(out) != 0 || c.Product != two || c.Through != 2 {
		t.Fatal("committed sequence accepted different content", c, why, err)
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Fleet272C1Restore("khs", data)
	if err != nil {
		t.Fatal(err)
	}
	if _, why, err := r.Ingest(1, 2, bad); err == nil || why != "conflict" {
		t.Fatal("restored committed conflict not detected", why, err)
	}
	if out, why, err := r.Ingest(1, 2, two); err != nil || why != "redelivered" || len(out) != 0 {
		t.Fatal("exact redelivery should be idempotent", why, err)
	}
}

func TestFleet272C1RestoreRequiresCommitted(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	one, two := Fleet272C1Finding("khs", "one"), Fleet272C1Finding("khs", "two")
	if _, _, err := c.Ingest(1, 1, one); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Ingest(1, 2, two); err != nil || c.Through != 2 || len(c.Committed) != 2 {
		t.Fatal("seed committed records", err, c)
	}
	clone := func() Fleet272C1Cursor {
		x := c
		x.Committed = make(map[uint64]KILFindingRecord, len(c.Committed))
		for k, v := range c.Committed {
			x.Committed[k] = v
		}
		return x
	}
	broken := clone()
	broken.Committed = nil
	if data, err := json.Marshal(broken); err != nil {
		t.Fatal(err)
	} else if _, err := Fleet272C1Restore("khs", data); err == nil {
		t.Fatal("restore accepted Through=2 with no committed evidence")
	}
	missing := clone()
	delete(missing.Committed, 1)
	if data, err := json.Marshal(missing); err != nil {
		t.Fatal(err)
	} else if _, err := Fleet272C1Restore("khs", data); err == nil {
		t.Fatal("restore accepted a missing committed sequence")
	}
	mismatch := clone()
	mismatch.Product = Fleet272C1Finding("khs", "other")
	if data, err := json.Marshal(mismatch); err != nil {
		t.Fatal(err)
	} else if _, err := Fleet272C1Restore("khs", data); err == nil {
		t.Fatal("restore accepted Product not equal to committed Through")
	}
}

func TestFleet272C1Boundaries(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	for _, seq := range []uint64{0, Fleet272C1Window + 1} {
		if _, _, err := c.Ingest(1, seq, Fleet272C1Finding("khs", "x")); err == nil || c.Generation != 0 {
			t.Fatal("invalid seq")
		}
	}
	for _, rec := range []KILFindingRecord{{}, Fleet272C1Finding("kra", "x"), Fleet272C1Finding("khs", "")} {
		if _, _, err := c.Ingest(1, 1, rec); err == nil || c.Generation != 0 {
			t.Fatal("bad evidence")
		}
	}
	if Fleet272C1Idle(true, false) != "empty" || Fleet272C1Idle(false, false) != "no_heartbeat" || Fleet272C1Idle(true, true) != "quota_paused" {
		t.Fatal("idle classification")
	}
	if _, err := Fleet272C1Restore("khs", []byte("{}")); err == nil {
		t.Fatal("bad checkpoint")
	}
}

func TestFleet272C1RestoreRejectsForgedRetainedObservation(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	one, two := Fleet272C1Finding("khs", "one"), Fleet272C1Finding("khs", "two")
	for i, rec := range []KILFindingRecord{one, two} {
		if _, _, err := c.Ingest(1, uint64(i+1), rec); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := c.Ingest(1, 1, one); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Fleet272C1Restore("khs", data); err != nil {
		t.Fatal("valid retained redelivery rejected", err)
	}
	c.Observation = Fleet272C1Finding("khs", "forged")
	data, err = json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Fleet272C1Restore("khs", data); err == nil {
		t.Fatal("retained sequence accepted mismatched observation")
	}
}

func TestFleet272C1MaxSequenceCheckpointRoundTrip(t *testing.T) {
	max := ^uint64(0)
	r := Fleet272C1Finding("khs", "prior")
	c := Fleet272C1Cursor{Source: "khs", Generation: 1, Through: max - 1, LastSeen: max - 1, Observation: r, Product: r, Committed: map[uint64]KILFindingRecord{}}
	for k := uint64(0); k < Fleet272C1Window; k++ {
		c.Committed[c.Through-k] = r
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	c, err = Fleet272C1Restore("khs", b)
	if err != nil {
		t.Fatal("prior valid checkpoint", err)
	}
	last := Fleet272C1Finding("khs", "last")
	if out, why, err := c.Ingest(1, max, last); err != nil || why != "accepted" || len(out) != 1 || c.Through != max {
		t.Fatal("max ingest", why, err)
	}
	b, err = json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	c, err = Fleet272C1Restore("khs", b)
	if err != nil {
		t.Fatal("max checkpoint cannot round trip", err)
	}
	if out, why, err := c.Ingest(1, max, last); err != nil || why != "redelivered" || len(out) != 0 {
		t.Fatal("max redelivery", why, err)
	}
	if out, why, err := c.Ingest(2, 1, r); err != nil || why != "accepted" || len(out) != 1 || c.Generation != 2 || c.Through != 1 {
		t.Fatal("new generation rollover", why, err)
	}
}
