package strategy

import (
	"strings"
	"testing"
	"time"
)

func TestNewKSLCampaignValid(t *testing.T) {
	id := "campaign-001"
	cands := map[string][]string{"BTC": {"c1", "c2"}, "ETH": {"e1"}}
	horizon := map[string]string{"BTC": "short", "ETH": "long"}
	winT := 24 * time.Hour
	winV := 12 * time.Hour
	camp, err := NewKSLCampaign(id, cands, horizon, winT, winV, 100, 2000, []string{"false1"}, []string{"neg1"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if camp.ID != id {
		t.Errorf("ID mismatch: got %s want %s", camp.ID, id)
	}
}

func TestNewKSLCampaignErrors(t *testing.T) {
	tests := []struct {
		name string
		id   string
		c    map[string][]string
		e    string
	}{
		{"empty id", "", map[string][]string{"BTC": {"c1"}}, "campaign id is empty"},
		{"prohibited substring", "LiveCampaign", map[string][]string{"BTC": {"c1"}}, "campaign id contains prohibited substring"},
		{"duplicate candidate", "campaign-dup", map[string][]string{"BTC": {"c1", "c2"}, "ETH": {"c1"}}, "duplicate candidate id"},
		{"empty candidates map", "campaign-empty", map[string][]string{}, "no candidates provided"},
		{"empty symbol key", "campaign-sym", map[string][]string{"": {"c1"}}, "symbol key is empty"},
		{"empty candidate id", "campaign-emptyc", map[string][]string{"BTC": {""}}, `symbol "BTC" contains empty candidate id`},
	}

	for _, tt := range tests {
		_, err := NewKSLCampaign(tt.id, tt.c, nil, time.Hour, time.Hour, 1, 1, nil, nil)
		if err == nil || !containsSubstring(err.Error(), tt.e) {
			t.Errorf("%s: expected error containing %q, got %v", tt.name, tt.e, err)
		}
	}
}

func TestNewKSLCampaignImmutability(t *testing.T) {
	cands := map[string][]string{"BTC": {"c1", "c2"}}
	camp, err := NewKSLCampaign("immut-001", cands, nil, time.Hour, time.Hour, 1, 1, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// mutate original
	cands["BTC"] = append(cands["BTC"], "c3")
	if len(camp.Candidates["BTC"]) != 2 {
		t.Errorf("campaign candidates mutated to %d", len(camp.Candidates["BTC"]))
	}
}

// contains is a simple substring checker.
func containsSubstring(s, substr string) bool {
	return strings.Contains(s, substr)
}
