package historical

import (
	"testing"
)

// Signal represents a synthetic market observed event.
type Signal struct {
	Price int
	Vol   int
}

// PlayerRule defines the entry logic for a player.
type PlayerRule func([]Signal) (int, bool)

// waitHighPrice returns a rule that enters on the first price above 100.
func waitHighPrice() PlayerRule {
	return func(events []Signal) (int, bool) {
		for i, e := range events {
			if e.Price > 100 {
				return i, true
			}
		}
		return -1, false
	}
}

// waitHighVol returns a rule that enters on the first volume above 200.
func waitHighVol() PlayerRule {
	return func(events []Signal) (int, bool) {
		for i, e := range events {
			if e.Vol > 200 {
				return i, true
			}
		}
		return -1, false
	}
}

// waitOddPrice returns a rule that enters on the first odd price.
func waitOddPrice() PlayerRule {
	return func(events []Signal) (int, bool) {
		for i, e := range events {
			if e.Price%2 == 1 {
				return i, true
			}
		}
		return -1, false
	}
}

// runPlayer executes a rule on the given events and returns the chosen
// entry index and the associated net (tick cost).
func runPlayer(rule PlayerRule, events []Signal) (int, int) {
	idx, ok := rule(events)
	if !ok {
		return -1, 0
	}
	// Charge one tick per entry
	return idx, -1
}

// helper to determine if a single event satisfies a rule.
func ruleProvider(r PlayerRule, e Signal) bool {
	idx, ok := r([]Signal{e})
	return ok && idx == 0
}

// bestParentIndex finds the highest‑price eligible event according to a rule.
func bestParentIndex(events []Signal, rule PlayerRule) int {
	bestIdx := -1
	bestPrice := -1
	for i, e := range events {
		if ruleProvider(rule, e) {
			if e.Price > bestPrice {
				bestPrice = e.Price
				bestIdx = i
			}
		}
	}
	return bestIdx
}

func TestBTCMicroSeason(t *testing.T) {
	tape := []Signal{
		{Price: 51, Vol: 100},
		{Price: 120, Vol: 150},
		{Price: 80, Vol: 250},
		{Price: 110, Vol: 100},
		{Price: 90, Vol: 300},
	}

	// Table tests for the three rules.
	ruleTests := []struct {
		name          string
		rule          PlayerRule
		expectedIndex int
		expectedNet   int
	}{
		{"HighPrice", waitHighPrice(), 1, -1},
		{"HighVol", waitHighVol(), 2, -1},
		{"OddPrice", waitOddPrice(), 0, -1},
	}

	for _, rt := range ruleTests {
		idx, net := runPlayer(rt.rule, tape)
		if idx != rt.expectedIndex {
			t.Errorf("%s: expected index %d, got %d", rt.name, rt.expectedIndex, idx)
		}
		if net != rt.expectedNet {
			t.Errorf("%s: expected net %d, got %d", rt.name, rt.expectedNet, net)
		}
		t.Logf("%s entered at %d with net %d", rt.name, idx, net)
	}

	// Test deterministic best parent selection.
	parentIdx := bestParentIndex(tape, waitHighPrice())
	expectedParent := 1 // price 120 at index 1 is highest for the rule.
	if parentIdx != expectedParent {
		t.Errorf("best parent index expected %d, got %d", expectedParent, parentIdx)
	}

	// Mutate the parent (increment price) and replay.
	mutatedTape := make([]Signal, len(tape))
	copy(mutatedTape, tape)
	if parentIdx >= 0 {
		mutatedTape[parentIdx].Price++
	}
	idxAfterMut, _ := runPlayer(waitHighPrice(), mutatedTape)
	t.Logf("After mutation, entered at %d", idxAfterMut)
	if idxAfterMut != parentIdx {
		t.Errorf("After mutation, expected entry index %d, got %d", parentIdx, idxAfterMut)
	}

	// Test identical A/A runs produce the same net totals.
	res1 := map[string]int{}
	for _, rt := range ruleTests {
		_, net := runPlayer(rt.rule, tape)
		res1[rt.name] = net
	}
	res2 := map[string]int{}
	for _, rt := range ruleTests {
		_, net := runPlayer(rt.rule, tape)
		res2[rt.name] = net
	}
	for k, v := range res1 {
		if res2[k] != v {
			t.Errorf("A/A test: %s differs (%d vs %d)", k, v, res2[k])
		}
	}

	// Test that reordering the contestants does not affect outcomes.
	perms := []struct {
		players []struct {
			name string
			rule PlayerRule
		}
	}{
		{players: []struct {
			name string
			rule PlayerRule
		}{
			{"HighPrice", waitHighPrice()},
			{"HighVol", waitHighVol()},
			{"OddPrice", waitOddPrice()},
		}},
		{players: []struct {
			name string
			rule PlayerRule
		}{
			{"HighVol", waitHighVol()},
			{"OddPrice", waitOddPrice()},
			{"HighPrice", waitHighPrice()},
		}},
	}

	ref := map[string]int{}
	for _, p := range perms[0].players {
		_, net := runPlayer(p.rule, tape)
		ref[p.name] = net
	}
	for _, perm := range perms[1:] {
		curr := map[string]int{}
		for _, p := range perm.players {
			_, net := runPlayer(p.rule, tape)
			curr[p.name] = net
		}
		for k, v := range curr {
			if ref[k] != v {
				t.Errorf("Reordered contestant test: %s differs (%d vs %d)", k, ref[k], v)
			}
		}
	}
}
