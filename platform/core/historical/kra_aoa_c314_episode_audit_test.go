package historical

import "testing"

func TestKRAAOAC314SingleOpenTrade(t *testing.T) {
	events := []KRAAOAC314Event{{
		Instrument: "XBTUSD",
		Side:       KRAAOAC314SideBuy,
		Qty:        10,
		Price:      50000,
		Timestamp:  1,
		Type:       KRAAOAC314EventTrade,
	}}
	audit := NewKRAAOAC314Audit(events)
	epMap := audit.Process()
	eps := epMap["XBTUSD"]
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}
	ep := eps[0]
	if ep.Position != 10 {
		t.Fatalf("expected position 10, got %d", ep.Position)
	}
	if ep.EndTime != 0 {
		t.Fatalf("expected EndTime 0 for open trade, got %d", ep.EndTime)
	}
}

func TestKRAAOAC314LongCloseShort(t *testing.T) {
	events := []KRAAOAC314Event{{
		Instrument: "XBTUSD",
		Side:       KRAAOAC314SideBuy,
		Qty:        10,
		Price:      50000,
		Timestamp:  1,
		Type:       KRAAOAC314EventTrade,
	}, {
		Instrument: "XBTUSD",
		Side:       KRAAOAC314SideSell,
		Qty:        10,
		Price:      50500,
		Timestamp:  2,
		Type:       KRAAOAC314EventTrade,
	}}
	audit := NewKRAAOAC314Audit(events)
	epMap := audit.Process()
	eps := epMap["XBTUSD"]
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}
	ep := eps[0]
	if ep.EndTime != 2 {
		t.Fatalf("expected EndTime 2, got %d", ep.EndTime)
	}
}

func TestKRAAOAC314LongToShortReverse(t *testing.T) {
	events := []KRAAOAC314Event{{
		Instrument: "XBTUSD",
		Side:       KRAAOAC314SideBuy,
		Qty:        10,
		Price:      50000,
		Timestamp:  1,
		Type:       KRAAOAC314EventTrade,
	}, {
		Instrument: "XBTUSD",
		Side:       KRAAOAC314SideSell,
		Qty:        20,
		Price:      50500,
		Timestamp:  2,
		Type:       KRAAOAC314EventTrade,
	}}
	audit := NewKRAAOAC314Audit(events)
	epMap := audit.Process()
	eps := epMap["XBTUSD"]
	if len(eps) != 2 {
		t.Fatalf("expected 2 episodes, got %d", len(eps))
	}
	first := eps[0]
	if !first.Censored {
		t.Fatalf("first episode should be censored due to reverse direction")
	}
	second := eps[1]
	if second.Position != -20 {
		t.Fatalf("expected second position -20, got %d", second.Position)
	}
}
