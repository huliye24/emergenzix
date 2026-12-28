package strategy

import "testing"

func TestKRAC099KraClassicC099_WorstCaseScenarios(t *testing.T) {
	s := KRAC099NewKraClassicC099()

	tests := []struct {
		name     string
		events   []KRAC099PriceEvent
		expected []string
	}{
		{
			name:     "up then big drop",
			events:   []KRAC099PriceEvent{{Price: 100}, {Price: 110}, {Price: 90}},
			expected: []string{"HOLD", "HOLD", "CLOSE"},
		},
		{
			name:     "down then big rise",
			events:   []KRAC099PriceEvent{{Price: 110}, {Price: 100}, {Price: 120}},
			expected: []string{"HOLD", "HOLD", "CLOSE"},
		},
		{
			name:     "consecutive rises",
			events:   []KRAC099PriceEvent{{Price: 100}, {Price: 105}, {Price: 110}, {Price: 115}},
			expected: []string{"HOLD", "HOLD", "HOLD", "CLOSE"},
		},
		{
			name:     "abnormal funding",
			events:   []KRAC099PriceEvent{{Price: 100, Funding: 2.0}},
			expected: []string{"CLOSE"},
		},
		{
			name:     "depth empty",
			events:   []KRAC099PriceEvent{{Price: 100, DepthEmpty: true}},
			expected: []string{"CLOSE"},
		},
		{
			name:     "normal small moves",
			events:   []KRAC099PriceEvent{{Price: 100}, {Price: 101}, {Price: 100.5}},
			expected: []string{"HOLD", "HOLD", "HOLD"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := s.Evaluate(tt.events)
			if len(got) != len(tt.expected) {
				t.Fatalf("expected %d decisions, got %d", len(tt.expected), len(got))
			}
			for i, exp := range tt.expected {
				if got[i] != exp {
					t.Errorf("decision %d: expected %s, got %s", i, exp, got[i])
				}
			}
		})
	}
}
