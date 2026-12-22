package strategy

import (
	"fmt"
	"testing"
)

// helper to generate vector
func vecFromIDs(ids []string, intents map[string]string) map[string]Action {
	v := make(map[string]Action, len(ids))
	for _, id := range ids {
		intent := intents[id]
		v[id] = Action{Intent: intent}
	}
	return v
}

func TestLeagueDiversity_MismatchAndUnion(t *testing.T) {
	// 100 WAIT entries + 1 mismatch
	ids := make([]string, 0, 101)
	intents := make(map[string]string, 101)
	for i := 0; i < 100; i++ {
		k := "wait" + fmt.Sprint(i)
		ids = append(ids, k)
		intents[k] = "WAIT"
	}
	// Add a non-wait entry with differing intents
	ids = append(ids, "id1")
	intents["id1"] = "BUY"

	vec1 := vecFromIDs(ids, intents)
	// create vec2 with same ids but different intent for id1
	intents2 := make(map[string]string, 101)
	for _, k := range ids {
		if k == "id1" {
			intents2[k] = "SELL"
		} else {
			intents2[k] = intents[k]
		}
	}
	vec2 := vecFromIDs(ids, intents2)

	mism, union, err := LeagueDiversity(vec1, vec2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mism != 1 || union != 1 {
		t.Fatalf("expected mism=1 union=1, got mism=%d union=%d", mism, union)
	}
}

func TestLeagueDiversity_IdenticalVectors(t *testing.T) {
	ids := []string{"a", "b", "c"}
	intents := map[string]string{"a": "BUY", "b": "SELL", "c": "WAIT"}
	vec1 := vecFromIDs(ids, intents)
	// same vector
	vec2 := vecFromIDs(ids, intents)
	mism, union, err := LeagueDiversity(vec1, vec2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mism != 0 {
		t.Fatalf("expected mism=0, got %d", mism)
	}
	if union != 2 { // BUY and SELL non-wait
		t.Fatalf("expected union=2, got %d", union)
	}
}

func TestLeagueDiversity_UnpairedKeys(t *testing.T) {
	vec1 := map[string]Action{"id1": {Intent: "BUY"}}
	vec2 := map[string]Action{}
	_, _, err := LeagueDiversity(vec1, vec2)
	if err == nil {
		t.Fatalf("expected error for missing key")
	}
}

func TestLeagueDiversity_ReversedOrder(t *testing.T) {
	// Use same data as mismatch test but swap vectors
	ids := make([]string, 0, 101)
	intents := make(map[string]string, 101)
	for i := 0; i < 100; i++ {
		k := "wait" + fmt.Sprint(i)
		ids = append(ids, k)
		intents[k] = "WAIT"
	}
	ids = append(ids, "id1")
	intents["id1"] = "BUY"

	vec1 := vecFromIDs(ids, intents)
	intents2 := make(map[string]string, 101)
	for _, k := range ids {
		if k == "id1" {
			intents2[k] = "SELL"
		} else {
			intents2[k] = intents[k]
		}
	}
	vec2 := vecFromIDs(ids, intents2)

	mism, union, err := LeagueDiversity(vec2, vec1) // reversed
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mism != 1 || union != 1 {
		t.Fatalf("expected mism=1 union=1, got mism=%d union=%d", mism, union)
	}
}
