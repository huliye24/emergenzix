package language

import (
	"encoding/json"
	"testing"
	"time"
)

func TestValidEvent(t *testing.T) {
	t.Run("valid event should pass validation", func(t *testing.T) {
		term := MarketLanguageTerm{
			Symbol:       "BTCUSD",
			Direction:    DirBuy,
			Cycle:        "daily",
			BarClose:     time.Now(),
			AvailableAt:  time.Now().Add(time.Minute * 5),
			Reference:    "ref123",
			EvidenceHash: "abc123hash",
			Status:       StatPending,
		}
		event := MarketLanguageEvent{
			Version: 1,
			Terms:   []MarketLanguageTerm{term, term},
		}
		if err := event.Validate(); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("unknown version should fail", func(t *testing.T) {
		event := MarketLanguageEvent{Version: 99, Terms: []MarketLanguageTerm{{Symbol: "BTCUSD"}}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for unknown version")
		}
	})

	t.Run("missing bar_close should fail", func(t *testing.T) {
		term := MarketLanguageTerm{Symbol: "BTCUSD", Direction: DirBuy, Cycle: "daily", BarClose: time.Time{}, AvailableAt: time.Now(), Reference: "ref", EvidenceHash: "hash", Status: StatPending}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for missing bar_close")
		}
	})

	t.Run("missing available_at should fail", func(t *testing.T) {
		term := MarketLanguageTerm{Symbol: "BTCUSD", Direction: DirBuy, Cycle: "daily", BarClose: time.Now(), AvailableAt: time.Time{}, Reference: "ref", EvidenceHash: "hash", Status: StatPending}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for missing available_at")
		}
	})

	t.Run("mixed symbols should fail", func(t *testing.T) {
		term1 := MarketLanguageTerm{Symbol: "BTCUSD", Direction: DirBuy, Cycle: "daily", BarClose: time.Now(), AvailableAt: time.Now(), Reference: "ref1", EvidenceHash: "hash1", Status: StatPending}
		term2 := MarketLanguageTerm{Symbol: "ETHUSD", Direction: DirSell, Cycle: "daily", BarClose: time.Now(), AvailableAt: time.Now(), Reference: "ref2", EvidenceHash: "hash2", Status: StatApproved}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term1, term2}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for mixed symbols")
		}
	})

	t.Run("invalid direction should fail", func(t *testing.T) {
		term := MarketLanguageTerm{Symbol: "BTCUSD", Direction: Direction("invalid"), Cycle: "daily", BarClose: time.Now(), AvailableAt: time.Now(), Reference: "ref", EvidenceHash: "hash", Status: StatPending}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for invalid direction")
		}
	})

	t.Run("unknown status should fail", func(t *testing.T) {
		term := MarketLanguageTerm{Symbol: "BTCUSD", Direction: DirBuy, Cycle: "daily", BarClose: time.Now(), AvailableAt: time.Now(), Reference: "ref", EvidenceHash: "hash", Status: Status("unknown")}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term}}
		if err := event.Validate(); err == nil {
			t.Errorf("expected error for unknown status")
		}
	})

	t.Run("JSON encode/decode should preserve", func(t *testing.T) {
		term := MarketLanguageTerm{Symbol: "BTCUSD", Direction: DirSell, Cycle: "monthly", BarClose: time.Now(), AvailableAt: time.Now(), Reference: "ref", EvidenceHash: "hash", Status: StatApproved}
		event := MarketLanguageEvent{Version: 1, Terms: []MarketLanguageTerm{term}}
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("marshal error: %v", err)
		}
		var decoded MarketLanguageEvent
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if err := decoded.Validate(); err != nil {
			t.Fatalf("decoded event invalid: %v", err)
		}
	})
}
