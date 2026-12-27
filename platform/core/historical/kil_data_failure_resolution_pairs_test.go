package historical

import "testing"

func TestKILDA21NewFailureRecordSuccess(t *testing.T) {
	rec, err := KILDA21NewFailureRecord(
		"id123",
		"HypothesisA",
		"v1.0",
		"Attempt1",
		"Receipt1",
		"Counterexample1",
		"Candidate1",
		"Result1",
		"Category1",
		true,
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.ID != "id123" || !rec.Fixed {
		t.Fatalf("record fields not set properly: %+v", rec)
	}
}

func TestKILDA21NewFailureRecordEmptyField(t *testing.T) {
	_, err := KILDA21NewFailureRecord("", "hyp", "v1", "attempt", "receipt", "counter", "cand", "res", "cat", true)
	if err == nil {
		t.Fatalf("expected error for empty ID")
	}
}

func TestKILDA21NewFailureRecordFalseFixed(t *testing.T) {
	_, err := KILDA21NewFailureRecord("id", "hyp", "v1", "attempt", "receipt", "counter", "cand", "res", "cat", false)
	if err == nil {
		t.Fatalf("expected error for fixed=false")
	}
}

func TestKILDA21RecordStoreAddGetList(t *testing.T) {
	store := NewKILDA21RecordStore()
	rec, _ := KILDA21NewFailureRecord("id1", "h", "v", "a", "r", "c", "cand", "res", "cat", true)
	if err := store.Add(rec); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	fetched, err := store.Get("id1")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if fetched.ID != rec.ID {
		t.Fatalf("expected ID %s, got %s", rec.ID, fetched.ID)
	}

	list := store.List()
	if len(list) != 1 {
		t.Fatalf("expected list length 1, got %d", len(list))
	}
	if list[0].ID != rec.ID {
		t.Fatalf("list record ID mismatch: %s", list[0].ID)
	}
}

func TestKILDA21RecordStoreDuplicate(t *testing.T) {
	store := NewKILDA21RecordStore()
	rec1, _ := KILDA21NewFailureRecord("dupID", "h", "v", "a", "r", "c", "cand", "res", "cat", true)
	if err := store.Add(rec1); err != nil {
		t.Fatalf("add rec1 failed: %v", err)
	}
	rec2 := rec1
	rec2.EvidenceCategory = "different"
	if err := store.Add(rec2); err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}
