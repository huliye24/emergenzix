package historical

import "time"

// KILDNEDN23NutritionCategory represents the data nutrition type.
type KILDNEDN23NutritionCategory string

// Supported categories.
const (
	KILDNEDN23NutritionFact          KILDNEDN23NutritionCategory = "FACT"
	KILDNEDN23NutritionLogic         KILDNEDN23NutritionCategory = "LOGIC"
	KILDNEDN23NutritionCausal        KILDNEDN23NutritionCategory = "CAUSAL"
	KILDNEDN23NutritionExperience    KILDNEDN23NutritionCategory = "EXPERIENCE"
	KILDNEDN23NutritionNegative      KILDNEDN23NutritionCategory = "NEGATIVE"
	KILDNEDN23NutritionEngineering   KILDNEDN23NutritionCategory = "ENGINEERING"
	KILDNEDN23NutritionMetacognition KILDNEDN23NutritionCategory = "METACOGNITION"
)

// KILDNEDN23NutritionEvent represents a single observational event related to a nutrition category.
// Only events with Category matching one of the constants above and Skill drawn from a predefined set
// are considered for eligibility evaluation.
//
// The event type is deliberately simple and deterministic.
type KILDNEDN23NutritionEvent struct {
	Category  KILDNEDN23NutritionCategory
	Skill     string // illustrative skill identifier
	Positive  bool   // true if positive reinforcement, false if negative
	Timestamp time.Time
}

// KILDNEDN23NutritionEligibility determines whether a category has achieved the intended
// capability under a controlled training comparison based on the events.
//
// Eligibility criteria:
// 1. At least one pair of consecutive reinforcement events for the same skill and category.
// 2. The two events must be within 4 hours of each other.
// 3. The first event must be a positive reinforcement; the second may be positive or negative.
// 4. Only events where Category is one of the supported categories are considered.
func KILDNEDN23NutritionEligibility(events []KILDNEDN23NutritionEvent, category KILDNEDN23NutritionCategory) bool {
	if len(events) < 2 {
		return false
	}

	// Filter relevant events.
	filtered := make([]KILDNEDN23NutritionEvent, 0, len(events))
	for _, e := range events {
		if e.Category != category {
			continue
		}
		// Only consider events with Skill non-empty.
		if e.Skill == "" {
			continue
		}
		filtered = append(filtered, e)
	}

	if len(filtered) < 2 {
		return false
	}

	// Sort chronologically to detect consecutive events.
	sorted := make([]KILDNEDN23NutritionEvent, len(filtered))
	copy(sorted, filtered)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j-1].Timestamp.After(sorted[j].Timestamp); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}

	// Scan for eligible pair.
	for i := 0; i < len(sorted)-1; i++ {
		cur := sorted[i]
		next := sorted[i+1]
		if cur.Skill != next.Skill {
			continue
		}
		if !cur.Positive {
			continue
		}
		// time gap constraint
		if next.Timestamp.Sub(cur.Timestamp) > 4*time.Hour {
			continue
		}
		return true
	}

	return false
}
