package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestC266BreakoutWithVolumeResonance(t *testing.T) {
	s := NewKraClassicC266()
	instrument := "BTC-USDT"

	// Create a series of bars where a breakout occurs with high volume.
	bars := []domain.Bar{
		{Instrument: instrument, High: 100, Volume: 100}, // baseline
		{Instrument: instrument, High: 110, Volume: 200}, // new high & high volume
		{Instrument: instrument, High: 115, Volume: 90},  // next bars without new high
	}

	// First bar should not produce a decision because it's the baseline.
	decisions := s.OnBar(bars[0])
	if len(decisions) != 0 {
		t.Fatalf("expected no decisions on baseline bar, got %v", decisions)
	}

	// Second bar: new high and volume > 1.5*avgVolume (avg=100). Expect enter.
	decisions = s.OnBar(bars[1])
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision on breakout bar, got %v", decisions)
	}
	d := decisions[0]
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long {
		t.Fatalf("expected DecisionEnter long, got %v side %v", d.Kind, d.Side)
	}
	if d.Instrument != instrument {
		t.Fatalf("expected instrument %s, got %s", instrument, d.Instrument)
	}

	// Third bar should produce no decisions because no new high.
	decisions = s.OnBar(bars[2])
	if len(decisions) != 0 {
		t.Fatalf("expected no decisions when no breakout, got %v", decisions)
	}
}

func TestC266BreakoutWithoutVolumeResonance(t *testing.T) {
	s := NewKraClassicC266()
	instrument := "BTC-USDT"

	// Create a breakout bar with low volume (below 1.5*avg).
	bars := []domain.Bar{
		{Instrument: instrument, High: 100, Volume: 100}, // baseline
		{Instrument: instrument, High: 110, Volume: 110}, // new high but low volume
	}

	// First bar baseline.
	s.OnBar(bars[0])
	// Second bar: should produce a Wait decision.
	decisions := s.OnBar(bars[1])
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision on breakout bar with low volume, got %v", decisions)
	}
	d := decisions[0]
	if d.Kind != domain.DecisionWait {
		t.Fatalf("expected DecisionWait due to insufficient volume resonance, got %v", d.Kind)
	}
}
