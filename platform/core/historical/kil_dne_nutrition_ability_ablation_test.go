package historical

import (
	"testing"
	"time"
)

func KILDNEDN23kildEvent(category KILDNEDN23NutritionCategory, skill string, pos bool, dur time.Duration) KILDNEDN23NutritionEvent {
	return KILDNEDN23NutritionEvent{Category: category, Skill: skill, Positive: pos, Timestamp: time.Unix(int64(dur)*3600, 0)}
}

func TestKILDNEDN23NutritionEligibility(t *testing.T) {
	tests := []struct {
		name     string
		category KILDNEDN23NutritionCategory
		events   []KILDNEDN23NutritionEvent
		expected bool
	}{
		{
			name:     "true pair positive then any",
			category: KILDNEDN23NutritionFact,
			events: []KILDNEDN23NutritionEvent{
				KILDNEDN23kildEvent(KILDNEDN23NutritionFact, "skillX", true, 1),
				KILDNEDN23kildEvent(KILDNEDN23NutritionFact, "skillX", false, 2),
			},
			expected: true,
		},
		{
			name:     "false no pair",
			category: KILDNEDN23NutritionLogic,
			events: []KILDNEDN23NutritionEvent{
				KILDNEDN23kildEvent(KILDNEDN23NutritionLogic, "skillY", true, 1),
			},
			expected: false,
		},
		{
			name:     "false different skill",
			category: KILDNEDN23NutritionCausal,
			events: []KILDNEDN23NutritionEvent{
				KILDNEDN23kildEvent(KILDNEDN23NutritionCausal, "skillA", true, 1),
				KILDNEDN23kildEvent(KILDNEDN23NutritionCausal, "skillB", true, 2),
			},
			expected: false,
		},
		{
			name:     "false gap >4h",
			category: KILDNEDN23NutritionExperience,
			events: []KILDNEDN23NutritionEvent{
				KILDNEDN23kildEvent(KILDNEDN23NutritionExperience, "skillZ", true, 0),
				KILDNEDN23kildEvent(KILDNEDN23NutritionExperience, "skillZ", true, 5),
			},
			expected: false,
		},
		{
			name:     "false negative first",
			category: KILDNEDN23NutritionNegative,
			events: []KILDNEDN23NutritionEvent{
				KILDNEDN23kildEvent(KILDNEDN23NutritionNegative, "skillN", false, 1),
				KILDNEDN23kildEvent(KILDNEDN23NutritionNegative, "skillN", true, 2),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KILDNEDN23NutritionEligibility(tt.events, tt.category)
			if got != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}
