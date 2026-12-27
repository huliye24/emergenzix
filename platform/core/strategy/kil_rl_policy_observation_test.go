package strategy

import (
	"reflect"
	"testing"
)

func TestKILRL11ObservationCreation(t *testing.T) {
	vocab := []string{"one", "two", "three", "four"}
	maxPrefix, maxStack, maxPool := 4, 3, 2
	tokens := []string{"one", "three"}
	stack := []int{5, 6}
	pool := []int{7}

	ob, err := KILRL11NewObservation(tokens, stack, pool, vocab, maxPrefix, maxStack, maxPool)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := ob.Validate(); err != nil {
		t.Fatalf("validate failed: %v", err)
	}

	// Prefix IDs: expect [0,2,-1,-1]
	expectedPrefix := []int{0, 2, KILRL11PAD, KILRL11PAD}
	if !reflect.DeepEqual(ob.PrefixIDs(), expectedPrefix) {
		t.Errorf("prefix IDs %v, want %v", ob.PrefixIDs(), expectedPrefix)
	}
	// Mask: [1,1,0,0]
	expectedMask := []int{1, 1, 0, 0}
	if !reflect.DeepEqual(ob.Mask(), expectedMask) {
		t.Errorf("mask %v, want %v", ob.Mask(), expectedMask)
	}
	// Stack unchanged
	if !reflect.DeepEqual(ob.Stack(), stack) {
		t.Errorf("stack %v, want %v", ob.Stack(), stack)
	}
	// Pool unchanged
	if !reflect.DeepEqual(ob.Pool(), pool) {
		t.Errorf("pool %v, want %v", ob.Pool(), pool)
	}
	if ob.SchemaHash() == "" {
		t.Error("schema hash empty")
	}
	if ob.ContextKey() == "" {
		t.Error("context key empty")
	}
}

func TestKILRL11InvalidToken(t *testing.T) {
	vocab := []string{"one", "two"}
	if _, err := KILRL11NewObservation([]string{"one", "three"}, nil, nil, vocab, 2, 0, 0); err == nil {
		t.Error("expected error for unknown token")
	}
}

func TestKILRL11MaxLengths(t *testing.T) {
	vocab := []string{"a", "b"}
	// Prefix too long
	if _, err := KILRL11NewObservation([]string{"a", "b", "a"}, nil, nil, vocab, 2, 0, 0); err == nil {
		t.Error("expected error for prefix exceeding maxPrefix")
	}
	// Stack too long
	if _, err := KILRL11NewObservation([]string{"a"}, []int{1, 2, 3}, nil, vocab, 2, 2, 0); err == nil {
		t.Error("expected error for stack exceeding maxStack")
	}
	// Pool too long
	if _, err := KILRL11NewObservation([]string{"a"}, nil, []int{1, 2, 3}, vocab, 2, 0, 2); err == nil {
		t.Error("expected error for pool exceeding maxPool")
	}
}

func TestKILRL11FreezeEquality(t *testing.T) {
	vocab := []string{"one", "two"}
	ob1, err := KILRL11NewObservation([]string{"one"}, []int{5}, []int{6}, vocab, 1, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ob2, err := KILRL11NewObservation([]string{"one"}, []int{5}, []int{6}, vocab, 1, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f1 := ob1.Freeze()
	f2 := ob2.Freeze()
	if !f1.Equal(f2) {
		t.Error("freeze snapshots unequal for identical inputs")
	}
}

func TestKILRL11Immutability(t *testing.T) {
	vocab := []string{"one", "two"}
	ob, err := KILRL11NewObservation([]string{"one"}, []int{5}, []int{6}, vocab, 1, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p := ob.PrefixIDs()
	p[0] = 42
	if ob.PrefixIDs()[0] == 42 {
		t.Error("internal state mutated via returned slice")
	}
}
