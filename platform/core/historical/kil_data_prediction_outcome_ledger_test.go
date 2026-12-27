package historical

import (
	"testing"
	"time"
)

func TestKILDA14IlkDataLedgerBasic(t *testing.T) {
	ledger := NewKILDA14Ledger()

	// Forecast 1
	f1 := &KILDA14Forecast{
		Freeze:    time.Now().Add(-time.Hour),
		Model:     "m1",
		Strategy:  "s1",
		Target:    "BTCUSD",
		Horizon:   30 * time.Minute,
		Score:     0.85,
		Direction: "up",
		Abstain:   false,
		Metric:    "Sharpe",
	}
	hash1, err := ledger.KILDA14AddForecast(f1)
	if err != nil {
		t.Fatalf("AddForecast failed: %v", err)
	}

	// Idempotent add
	if _, err := ledger.KILDA14AddForecast(f1); err != nil {
		t.Fatalf("Idempotent forecast add failed: %v", err)
	}

	// Duplicate different payload should fail
	diff := *f1
	diff.Score = 0.90
	if _, err := ledger.KILDA14AddForecast(&diff); err == nil {
		t.Fatalf("Expected error on duplicate forecast with different payload")
	}

	// Outcome for forecast
	o1 := &KILDA14Outcome{
		OutcomeID:    "outcome-123",
		Availability: time.Now(),
		Uncertainty:  0.02,
		Censoring:    false,
		Label:        "high",
	}
	if err := ledger.KILDA14AddOutcome(hash1, o1); err != nil {
		t.Fatalf("AddOutcome failed: %v", err)
	}

	// Retrieving outcome
	if got, ok := ledger.KILDA14OutcomeForForecast(hash1); !ok || got == nil {
		t.Fatalf("Expected to retrieve outcome for forecast %s", hash1)
	} else if got.Label != o1.Label {
		t.Fatalf("Outcome label mismatch: got %s expected %s", got.Label, o1.Label)
	}

	// Duplicate linking should fail
	if err := ledger.KILDA14AddOutcome(hash1, o1); err == nil {
		t.Fatalf("Expected error on re-linking the same forecast to outcome")
	}

	// Adding outcome with duplicate OutcomeID should fail
	f2 := &KILDA14Forecast{
		Freeze:    time.Now().Add(-2 * time.Hour),
		Model:     "m2",
		Strategy:  "s2",
		Target:    "ETHUSD",
		Horizon:   15 * time.Minute,
		Score:     0.40,
		Direction: "down",
		Abstain:   true,
		Metric:    "PAI",
	}
	_, err = ledger.KILDA14AddForecast(f2)
	if err != nil {
		t.Fatalf("AddForecast2 failed: %v", err)
	}

	out2 := &KILDA14Outcome{
		OutcomeID:    "outcome-123", // duplicate ID
		Availability: time.Now(),
		Uncertainty:  0.05,
		Censoring:    true,
		Label:        "low",
	}
	if err := ledger.KILDA14AddOutcome(f2.Hash, out2); err == nil {
		t.Fatalf("Expected error on duplicate outcome ID %s", out2.OutcomeID)
	}

	// Verify link exists only for first forecast.
	if _, ok := ledger.KILDA14OutcomeForForecast(f2.Hash); ok {
		t.Fatalf("Expected no outcome linked for second forecast yet")
	}

	// Link second forecast correctly.
	out3 := &KILDA14Outcome{
		OutcomeID:    "outcome-456",
		Availability: time.Now(),
		Uncertainty:  0.01,
		Censoring:    false,
		Label:        "mid",
	}
	if err := ledger.KILDA14AddOutcome(f2.Hash, out3); err != nil {
		t.Fatalf("AddOutcome for second forecast failed: %v", err)
	}

	if got, ok := ledger.KILDA14OutcomeForForecast(f2.Hash); !ok || got == nil {
		t.Fatalf("Expected outcome for second forecast")
	}
}

func TestKILDA14DuplicateOutcomeIDAcrossForecasts(t *testing.T) {
	ledger := NewKILDA14Ledger()

	f1 := &KILDA14Forecast{Freeze: time.Now(), Model: "m1", Strategy: "s1", Target: "BTCUSD", Horizon: 30 * time.Minute, Score: 0.8, Direction: "up", Abstain: false, Metric: "Sharpe"}
	hash1, err := ledger.KILDA14AddForecast(f1)
	if err != nil {
		t.Fatalf("AddForecast1 error: %v", err)
	}

	// outcome ID used here
	out1 := &KILDA14Outcome{OutcomeID: "dupID", Availability: time.Now(), Uncertainty: 0.02, Censoring: false, Label: "high"}
	if err := ledger.KILDA14AddOutcome(hash1, out1); err != nil {
		t.Fatalf("AddOutcome1 error: %v", err)
	}

	f2 := &KILDA14Forecast{Freeze: time.Now(), Model: "m2", Strategy: "s2", Target: "ETHUSD", Horizon: 15 * time.Minute, Score: 0.5, Direction: "down", Abstain: true, Metric: "PAI"}
	_, err = ledger.KILDA14AddForecast(f2)
	if err != nil {
		t.Fatalf("AddForecast2 error: %v", err)
	}

	// Attempt to reuse same outcome ID
	out2 := &KILDA14Outcome{OutcomeID: "dupID", Availability: time.Now(), Uncertainty: 0.03, Censoring: true, Label: "low"}
	if err := ledger.KILDA14AddOutcome(f2.Hash, out2); err == nil {
		t.Fatalf("Expected error on duplicate outcome ID reuse across forecasts")
	}
}
