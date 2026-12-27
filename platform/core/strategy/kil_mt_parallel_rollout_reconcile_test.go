package strategy

import "testing"

func TestKILMT11DuplicateReservationID(t *testing.T) {
	m := NewKILMT11Manager()
	r1 := &KILMT11Reservation{ID: "r1", Deadline: 10}
	if err := m.Add(r1); err != nil {
		t.Fatalf("Add first reservation failed: %v", err)
	}
	// duplicate
	if err := m.Add(r1); err != KILMT11ErrDuplicateID {
		t.Fatalf("expected KILMT11ErrDuplicateID, got %v", err)
	}
}

func TestKILMT11ReceiveResultDeadlineExpired(t *testing.T) {
	m := NewKILMT11Manager()
	id := "rid1"
	r := &KILMT11Reservation{ID: id, Deadline: 10}
	m.Add(r)
	// step smaller than deadline -> expired
	if err := m.ReceiveResult(id, true, 5); err != KILMT11ErrExpiredReservation {
		t.Fatalf("expected KILMT11ErrExpiredReservation, got %v", err)
	}
	// reservation should be deleted
	if _, err := m.ReservationInfo(id); err != KILMT11ErrReservationNotFound {
		t.Fatalf("expected reservation deleted, got %v", err)
	}
}

func TestKILMT11ReceiveResultSuccessAndDuplicate(t *testing.T) {
	m := NewKILMT11Manager()
	id := "rid2"
	r := &KILMT11Reservation{ID: id, Deadline: 5}
	m.Add(r)
	if err := m.ReceiveResult(id, true, 10); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if r.done == false {
		t.Fatalf("reservation should be marked done")
	}
	// duplicate result
	if err := m.ReceiveResult(id, false, 12); err != KILMT11ErrDuplicateResult {
		t.Fatalf("expected KILMT11ErrDuplicateResult, got %v", err)
	}
}

func TestKILMT11RollbackReservation(t *testing.T) {
	m := NewKILMT11Manager()
	id := "rid3"
	m.Add(&KILMT11Reservation{ID: id, Deadline: 5})
	if err := m.Rollback(id); err != nil {
		t.Fatalf("rollback failed: %v", err)
	}
	if _, err := m.ReservationInfo(id); err != KILMT11ErrReservationNotFound {
		t.Fatalf("expected reservation not found after rollback, got %v", err)
	}
}

func TestKILMT11OutstandingCountAndBoundedSum(t *testing.T) {
	m := NewKILMT11Manager()
	m.Add(&KILMT11Reservation{ID: "a", Deadline: 5, Bounded: 2})
	m.Add(&KILMT11Reservation{ID: "b", Deadline: 6, Bounded: 3})
	if c := m.OutstandingCount(); c != 2 {
		t.Fatalf("expected 2 outstanding, got %d", c)
	}
	// process one
	m.ReceiveResult("a", true, 10)
	if c := m.OutstandingCount(); c != 1 {
		t.Fatalf("expected 1 outstanding, got %d", c)
	}
	if sum := m.BoundedSum(); sum != 5 {
		t.Fatalf("expected sum 5, got %d", sum)
	}
}

func TestKILMT11AllResults(t *testing.T) {
	m := NewKILMT11Manager()
	m.Add(&KILMT11Reservation{ID: "a", Deadline: 5})
	m.Add(&KILMT11Reservation{ID: "b", Deadline: 6})
	m.ReceiveResult("a", true, 10)
	res := m.AllResults()
	if l := len(res); l != 2 {
		t.Fatalf("expected 2 results (including nil), got %d", l)
	}
	if res[0] == nil || res[1] == nil {
		t.Fatalf("expected one nil, one non-nil result")
	}
}
