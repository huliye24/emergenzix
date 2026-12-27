package strategy

import (
	"reflect"
	"strconv"
)

// C125TrainWorld represents the static snapshot of a simulation environment
// used by the KRA C125 breakout research.
// Each field purposefully approximates a dimension of market state and
// configuration that can vary in a controlled simulation.
// The struct is deliberately flat to simplify comparison in tests.
//
// Fields:
//   MarketPath        – string identifying the market path
//   OpponentState     – string describing opponent configuration
//   SeatBudget        – integer seat budget
//   Candidate         – candidate identifier
//   RandomStream      – deterministic random stream tag
//   Cost              – simulated cost numeric value
//   Engine            – engine name
//   ObservationPeriod – integer period
//   PublicAlias       – public alias string
//   MatchingPriority  – matching priority string

type KRAC125C125TrainWorld struct {
	MarketPath        string
	OpponentState     string
	SeatBudget        int
	Candidate         string
	RandomStream      string
	Cost              float64
	Engine            string
	ObservationPeriod int
	PublicAlias       string
	MatchingPriority  string
}

// C125TransformPlan creates an array of C125TrainWorld variants. The first
// element is the original universe, followed by 10 variants that differ
// by exactly one field. The variants are deterministic for repeatable
// tests.
func KRAC125C125TransformPlan(orig KRAC125C125TrainWorld) []KRAC125C125TrainWorld {
	variants := []KRAC125C125TrainWorld{orig}
	fieldIdx := 0
	// We create a new variant for each field until we reach 10.
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.MarketPath += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.OpponentState += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.SeatBudget += fieldIdx + 1
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.Candidate += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.RandomStream += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.Cost += float64(fieldIdx + 1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.Engine += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.ObservationPeriod += fieldIdx + 1
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.PublicAlias += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	if fieldIdx < 10 {
		newWorld := orig
		newWorld.MatchingPriority += "_v" + strconv.Itoa(fieldIdx+1)
		variants = append(variants, newWorld)
		fieldIdx++
	}
	return variants
}

// C125VariantGroupType enumerates relationships between two worlds.
// C125Equivalent  – worlds are identical.
// C125Priority    – worlds differ only in Candidate.
// C125Mechanism   – worlds differ in any other field.

type KRAC125C125VariantGroupType string

const (
	KRAC125C125Equivalent KRAC125C125VariantGroupType = "C125Equivalent"
	KRAC125C125Priority   KRAC125C125VariantGroupType = "C125Priority"
	KRAC125C125Mechanism  KRAC125C125VariantGroupType = "C125Mechanism"
)

// C125VariantGroup classifies the relationship between two worlds.
func KRAC125C125VariantGroup(a, b KRAC125C125TrainWorld) KRAC125C125VariantGroupType {
	if reflect.DeepEqual(a, b) {
		return KRAC125C125Equivalent
	}
	if a.Candidate != b.Candidate {
		a2, b2 := a, b
		a2.Candidate = b.Candidate
		if reflect.DeepEqual(a2, b2) {
			return KRAC125C125Priority
		}
	}
	return KRAC125C125Mechanism
}

// C125OneControlledSeat reports whether a single seat budget change occurs
// between the two worlds.
func KRAC125C125OneControlledSeat(a, b KRAC125C125TrainWorld) bool {
	return a.SeatBudget != b.SeatBudget
}
