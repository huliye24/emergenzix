package domain

import "testing"

func TestSideAndModeValidation(t *testing.T) {
	if !Flat.IsFlat() || Long.IsFlat() || Short.IsFlat() {
		t.Fatal("side flat classification is wrong")
	}
	if Long.String() != "long" || Short.String() != "short" || Flat.String() != "flat" {
		t.Fatal("side string classification is wrong")
	}
	if Long.Sign() != 1 || Short.Sign() != -1 || Flat.Sign() != 0 {
		t.Fatal("side sign classification is wrong")
	}
	for _, m := range []Mode{ModeDemo, ModePaper, ModeTestnet, ModeLive} {
		if !m.Valid() {
			t.Fatalf("mode %q must be valid", m)
		}
	}
	if Mode("UNKNOWN").Valid() {
		t.Fatal("unknown mode must fail closed")
	}
	if !ModeLive.IsLive() || ModePaper.IsLive() {
		t.Fatal("live classification is wrong")
	}
}

func TestOrderStateValidityAndIdempotency(t *testing.T) {
	states := []OrderState{
		OrderCreated, OrderSubmitted, OrderAcknowledged, OrderPartiallyFilled,
		OrderFilled, OrderCancelPending, OrderCancelled, OrderRejected, OrderUnknown,
	}
	for _, state := range states {
		if !state.Valid() {
			t.Fatalf("state %q should be valid", state)
		}
	}
	if OrderState("future-state").Valid() {
		t.Fatal("unknown order state must be invalid")
	}
	if !CanTransition(OrderPartiallyFilled, OrderPartiallyFilled) {
		t.Fatal("additional partial fill must be idempotent")
	}
	for _, terminal := range []OrderState{OrderFilled, OrderCancelled, OrderRejected, OrderUnknown} {
		if CanTransition(terminal, OrderSubmitted) {
			t.Fatalf("terminal state %q must not transition", terminal)
		}
	}
}

func TestOrderStateTransitions(t *testing.T) {
	valid := [][2]OrderState{
		{OrderCreated, OrderSubmitted},
		{OrderCreated, OrderCancelled},
		{OrderCreated, OrderRejected},
		{OrderSubmitted, OrderAcknowledged},
		{OrderSubmitted, OrderPartiallyFilled},
		{OrderSubmitted, OrderFilled},
		{OrderSubmitted, OrderCancelPending},
		{OrderAcknowledged, OrderPartiallyFilled},
		{OrderAcknowledged, OrderCancelPending},
		{OrderPartiallyFilled, OrderPartiallyFilled},
		{OrderPartiallyFilled, OrderFilled},
		{OrderPartiallyFilled, OrderCancelPending},
		{OrderCancelPending, OrderCancelled},
		{OrderCancelPending, OrderFilled},
	}
	for _, tc := range valid {
		if !CanTransition(tc[0], tc[1]) {
			t.Fatalf("expected transition %s -> %s", tc[0], tc[1])
		}
	}
	invalid := [][2]OrderState{
		{OrderCreated, OrderFilled},
		{OrderFilled, OrderCancelled},
		{OrderCancelled, OrderSubmitted},
		{OrderRejected, OrderAcknowledged},
		{OrderUnknown, OrderFilled},
		{OrderUnknown, OrderCancelled},
		{OrderState(""), OrderSubmitted},
		{OrderCreated, OrderState("bogus")},
	}
	for _, tc := range invalid {
		if CanTransition(tc[0], tc[1]) {
			t.Fatalf("unexpected transition %s -> %s", tc[0], tc[1])
		}
	}
}
