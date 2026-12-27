package historical

import (
	"testing"
	"time"
)

// helper function to create an entry.
func kilkhapkh01NewEntry(id, ver string, data []byte) *KILKHAPKH01ArchiveEntry {
	e := &KILKHAPKH01ArchiveEntry{ID: id, Version: ver, Data: data}
	KILKHAPKH01ComputeHash(e)
	return e
}

func TestKILKHAPKH01ComputeDelta(t *testing.T) {
	oldEp := &KILKHAPKH01Epoch{ID: "epoch1", Timestamp: time.Now(), Entries: map[string]*KILKHAPKH01ArchiveEntry{
		"e1": kilkhapkh01NewEntry("e1", "v1", []byte("foo")),
		"e2": kilkhapkh01NewEntry("e2", "v1", []byte("bar")),
		"e4": kilkhapkh01NewEntry("e4", "v1", []byte("delta")),
	}}

	newEp := &KILKHAPKH01Epoch{ID: "epoch2", Timestamp: time.Now().Add(10 * time.Second), Entries: map[string]*KILKHAPKH01ArchiveEntry{
		"e1": kilkhapkh01NewEntry("e1", "v1", []byte("foo")), // unchanged
		"e2": kilkhapkh01NewEntry("e2", "v2", []byte("baz")), // changed
		"e3": kilkhapkh01NewEntry("e3", "v1", []byte("qux")), // new
	}}

	delta := KILKHAPKH01ComputeDelta(oldEp, newEp)

	if len(delta.New) != 1 {
		t.Fatalf("expected 1 new entry, got %d", len(delta.New))
	}
	if _, ok := delta.New["e3"]; !ok {
		t.Fatalf("expected new entry e3")
	}

	if len(delta.Changed) != 1 {
		t.Fatalf("expected 1 changed entry, got %d", len(delta.Changed))
	}
	if e, ok := delta.Changed["e2"]; ok {
		if e.Version != "v2" {
			t.Fatalf("expected e2 version v2, got %s", e.Version)
		}
		if e.Hash == oldEp.Entries["e2"].Hash {
			t.Fatalf("changed entry e2 hash should differ from old")
		}
	} else {
		t.Fatalf("missing changed entry e2")
	}

	if len(delta.Unchanged) != 1 {
		t.Fatalf("expected 1 unchanged entry, got %d", len(delta.Unchanged))
	}
	if _, ok := delta.Unchanged["e1"]; !ok {
		t.Fatalf("expected unchanged entry e1")
	}

	if len(delta.Withdrawn) != 1 {
		t.Fatalf("expected 1 withdrawn entry, got %d", len(delta.Withdrawn))
	}
	if _, ok := delta.Withdrawn["e4"]; !ok {
		t.Fatalf("expected withdrawn entry e4")
	}
}
