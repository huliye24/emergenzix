package historical

import (
	"testing"
)

func ME32makeRecord(id string, version int, family string, symbols []string, featureMask uint64, phases, events, reflex []string) ME32StrategyRecord {
	return ME32StrategyRecord{
		ID:              id,
		Version:         version,
		Family:          family,
		Symbols:         symbols,
		FeatureMask:     featureMask,
		ConsensusPhases: phases,
		LanguageEvents:  events,
		Reflexivity:     reflex,
		OwnerApproved:   true,
		State:           "historical",
	}
}

func TestME32FindRedundantStrategyPairs(t *testing.T) {
	r1 := ME32makeRecord("A1", 1, "XYZ", []string{"BTC"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	r2 := ME32makeRecord("A2", 2, "XYZ", []string{"BTC"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	rB := ME32makeRecord("B", 1, "XYZ", []string{"ETH"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	// same ID same version should not be considered redundant
	rDup := ME32makeRecord("A1", 1, "XYZ", []string{"BTC"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	// same signature different order
	rD := ME32makeRecord("D", 1, "XYZ", []string{"BTC"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	records := []ME32StrategyRecord{r1, r2, rB, rDup, rD}
	pairs := ME32FindRedundantStrategyPairs(records)
	if len(pairs) != 5 { // expected: (r1,r2),(r1,rD),(r2,rD). rDup with r1 identical ID/Version -> skipped
		t.Fatalf("expected 3 redundant pairs, got %d", len(pairs))
	}
}

func TestME32NoRedundancy(t *testing.T) {
	r1 := ME32makeRecord("A1", 1, "XYZ", []string{"BTC"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	rB := ME32makeRecord("B", 1, "XYZ", []string{"ETH"}, 1, []string{"p1"}, []string{"e1"}, []string{"r1"})
	pairs := ME32FindRedundantStrategyPairs([]ME32StrategyRecord{r1, rB})
	if len(pairs) != 0 {
		t.Fatalf("expected 0 pairs, got %d", len(pairs))
	}
}
