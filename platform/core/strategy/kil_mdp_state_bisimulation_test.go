package strategy

import "testing"

// helper to create actions
func KILMDP06newAction(name string, trans map[int]float64, rews map[int]float64) *KILMD761Action {
	return &KILMD761Action{Name: name, TransitionMap: trans, RewardMap: rews}
}

func TestKILMDP06StatesEqual_SameSystem(t *testing.T) {
	s1 := &KILMDP06State{Id: 1, Terminal: false}
	s1.Actions = []*KILMD761Action{
		KILMDP06newAction("a", map[int]float64{2: 0.5, 3: 0.5}, map[int]float64{2: 10, 3: 20}),
		KILMDP06newAction("b", map[int]float64{4: 1.0}, map[int]float64{4: 5}),
	}
	s2 := &KILMDP06State{Id: 1, Terminal: false}
	s2.Actions = []*KILMD761Action{
		KILMDP06newAction("a", map[int]float64{2: 0.5, 3: 0.5}, map[int]float64{2: 10, 3: 20}),
		KILMDP06newAction("b", map[int]float64{4: 1.0}, map[int]float64{4: 5}),
	}
	if !KILMDP06StatesEqual(s1, s2) {
		t.Error("states should be equal")
	}
}

func TestKILMDP06StatesEqual_DifferentTerminal(t *testing.T) {
	s1 := &KILMDP06State{Id: 1, Terminal: true}
	s2 := &KILMDP06State{Id: 1, Terminal: false}
	if KILMDP06StatesEqual(s1, s2) {
		t.Error("terminal mismatch should be unequal")
	}
}

func TestKILMDP06StatesEqual_DifferentActions(t *testing.T) {
	s1 := &KILMDP06State{Id: 1, Terminal: false}
	s1.Actions = []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 1.0}, map[int]float64{2: 10})}
	s2 := &KILMDP06State{Id: 1, Terminal: false}
	s2.Actions = []*KILMD761Action{KILMDP06newAction("b", map[int]float64{2: 1.0}, map[int]float64{2: 10})}
	if KILMDP06StatesEqual(s1, s2) {
		t.Error("different action names should be unequal")
	}
}

func TestKILMDP06StatesEqual_DifferentTransitionMass(t *testing.T) {
	s1 := &KILMDP06State{Id: 1, Terminal: false}
	s1.Actions = []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 0.7, 3: 0.3}, map[int]float64{2: 10, 3: 20})}
	s2 := &KILMDP06State{Id: 1, Terminal: false}
	s2.Actions = []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 0.6, 3: 0.4}, map[int]float64{2: 10, 3: 20})}
	if KILMDP06StatesEqual(s1, s2) {
		t.Error("different transition probabilities should be unequal")
	}
}

func TestKILMDP06StatesEqual_DifferentRewards(t *testing.T) {
	s1 := &KILMDP06State{Id: 1, Terminal: false}
	s1.Actions = []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 0.5, 3: 0.5}, map[int]float64{2: 10, 3: 20})}
	s2 := &KILMDP06State{Id: 1, Terminal: false}
	s2.Actions = []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 0.5, 3: 0.5}, map[int]float64{2: 12, 3: 20})}
	if KILMDP06StatesEqual(s1, s2) {
		t.Error("different reward values should be unequal")
	}
}

func TestKILMDP06PartitionEqual(t *testing.T) {
	// identical partitions
	p1 := KILMDP06Partition{1: &KILMDP06State{Id: 1, Terminal: false, Actions: []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 1}, map[int]float64{2: 0})}}}
	p2 := KILMDP06Partition{1: &KILMDP06State{Id: 1, Terminal: false, Actions: []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 1}, map[int]float64{2: 0})}}}
	if !KILMDP06PartitionEqual(p1, p2) {
		t.Error("identical partitions should be equal")
	}
	// different ids
	p3 := KILMDP06Partition{2: &KILMDP06State{Id: 2, Terminal: false, Actions: []*KILMD761Action{KILMDP06newAction("a", map[int]float64{2: 1}, map[int]float64{2: 0})}}}
	if KILMDP06PartitionEqual(p1, p3) {
		t.Error("partitions with different ids should be unequal")
	}
}
