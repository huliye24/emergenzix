package paper

import (
	"strings"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kslConsumerBase() domain.KSLClosedObservation {
	return domain.KSLClosedObservation{
		Instrument:      "BTCUSDT",
		AsOfMs:          200,
		CloseMs:         150,
		State:           0,
		Label:           "000000",
		Side:            domain.Flat,
		Trend1D:         "range",
		Trend4H:         "range",
		Source:          "synthetic",
		DataHash:        strings.Repeat("b", 64),
		ContractVersion: domain.ContractVersionKslClosedObservation,
	}
}

func TestProcessKSLClosedObservationDirections(t *testing.T) {
	long := kslConsumerBase()
	long.State = 48
	long.Label = "110000"
	long.Trend1D = "up"
	long.Trend4H = "up"
	long.Side = domain.Long
	got := ProcessKSLClosedObservation(long)
	if got.Type != "DECISION" || got.Info != "long" || got.Instrument != "BTCUSDT" || got.Timestamp != 150 {
		t.Fatalf("long decision wrong: %+v", got)
	}

	short := kslConsumerBase()
	short.Trend1D = "down"
	short.Trend4H = "down"
	short.Side = domain.Short
	// Legitimate state 0 with both trends down must map by Side, not raw State.
	got = ProcessKSLClosedObservation(short)
	if got.Type != "DECISION" || got.Info != "short" {
		t.Fatalf("state-zero short decision wrong: %+v", got)
	}

	hold := kslConsumerBase()
	got = ProcessKSLClosedObservation(hold)
	if got.Type != "DECISION" || got.Info != "hold" {
		t.Fatalf("flat state-zero decision wrong: %+v", got)
	}

	arbitrary := kslConsumerBase()
	arbitrary.State = 42
	arbitrary.Label = "101010"
	arbitrary.Trend1D = "up"
	arbitrary.Trend4H = "range"
	arbitrary.Side = domain.Flat
	got = ProcessKSLClosedObservation(arbitrary)
	if got.Type != "DECISION" || got.Info != "hold" {
		t.Fatalf("arbitrary 6-bit state should not be interpreted as legacy direction: %+v", got)
	}
}

func TestProcessKSLClosedObservationSourcesAreMetadata(t *testing.T) {
	for _, source := range []string{"synthetic", "historical", "paper"} {
		obs := kslConsumerBase()
		obs.Source = source
		got := ProcessKSLClosedObservation(obs)
		if got.Type != "DECISION" || got.Info != "hold" {
			t.Fatalf("source %s should remain valid metadata: %+v", source, got)
		}
	}
}

func TestProcessKSLClosedObservationFailuresAreSafe(t *testing.T) {
	cases := []struct {
		name string
		edit func(*domain.KSLClosedObservation)
	}{
		{"malformed hash", func(o *domain.KSLClosedObservation) { o.DataHash = "abc" }},
		{"future cutoff", func(o *domain.KSLClosedObservation) { o.CloseMs = 201 }},
		{"unknown source", func(o *domain.KSLClosedObservation) { o.Source = "live" }},
		{"bad label", func(o *domain.KSLClosedObservation) { o.Label = "000001" }},
		{"mismatched trend", func(o *domain.KSLClosedObservation) { o.Trend1D = "up" }},
		{"invalid direction", func(o *domain.KSLClosedObservation) { o.Side = domain.Long }},
		{"empty instrument", func(o *domain.KSLClosedObservation) { o.Instrument = "" }},
	}
	for _, tc := range cases {
		obs := kslConsumerBase()
		tc.edit(&obs)
		got := ProcessKSLClosedObservation(obs)
		if got.Type != "FAILURE" || got.Info != "invalid closed observation" {
			t.Fatalf("%s: expected safe failure, got %+v", tc.name, got)
		}
	}
}

func TestProcessKSLClosedObservationLedgerIdempotency(t *testing.T) {
	ledger := NewDecisionLedger()
	btc := kslConsumerBase()
	eth := kslConsumerBase()
	eth.Instrument = "ETHUSDT"
	ledger.Append(ProcessKSLClosedObservation(btc))
	ledger.Append(ProcessKSLClosedObservation(eth))
	ledger.Append(ProcessKSLClosedObservation(btc))
	entries := ledger.Entries()
	if len(entries) != 2 || entries[0].Instrument != "BTCUSDT" || entries[1].Instrument != "ETHUSDT" {
		t.Fatalf("symbol/timestamp idempotency changed: %+v", entries)
	}
}
