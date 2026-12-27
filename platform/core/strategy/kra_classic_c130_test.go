package strategy

import (
	"testing"
	"time"
)

func KRAC130newTimes(values ...int64) []time.Time {
	res := make([]time.Time, len(values))
	for i, ts := range values {
		res[i] = time.Unix(ts, 0)
	}
	return res
}

func TestKRAC130SimulateC130_NoTriggers(t *testing.T) {
	times := KRAC130newTimes(1, 2, 3, 4)
	prices := []float64{10, 11, 12, 11}
	points := make([]KRAC130PricePoint, len(times))
	for i := range points {
		points[i] = KRAC130PricePoint{Time: times[i], Price: prices[i]}
	}
	events := KRAC130SimulateC130(points, 0.5, 0.5)
	if len(events) != 0 {
		t.Fatalf("expected no events, got %d", len(events))
	}
}

func TestKRAC130SimulateC130_SingleTrigger(t *testing.T) {
	times := KRAC130newTimes(1, 2, 3, 4, 5)
	prices := []float64{10, 12, 11, 13, 8}
	points := make([]KRAC130PricePoint, len(times))
	for i := range points {
		points[i] = KRAC130PricePoint{Time: times[i], Price: prices[i]}
	}
	events := KRAC130SimulateC130(points, 0.2, 0.5)
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.ExitPrice != 8 || e.ExitSize != 0.5 || e.RemainingSize != 0.5 {
		t.Fatalf("unexpected event %+v", e)
	}
}

func TestKRAC130SimulateC130_MultipleTriggers(t *testing.T) {
	times := KRAC130newTimes(1, 2, 3, 4, 5)
	prices := []float64{10, 12, 11, 12, 10}
	points := make([]KRAC130PricePoint, len(times))
	for i := range points {
		points[i] = KRAC130PricePoint{Time: times[i], Price: prices[i]}
	}
	events := KRAC130SimulateC130(points, 0.1, 0.5)
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.ExitPrice != 10 || e.ExitSize != 0.5 || e.RemainingSize != 0.5 {
		t.Fatalf("unexpected event %+v", e)
	}
}

func TestKRAC130MaxDrop(t *testing.T) {
	times := KRAC130newTimes(1, 2, 3)
	prices := []float64{10, 12, 8}
	points := make([]KRAC130PricePoint, len(times))
	for i := range points {
		points[i] = KRAC130PricePoint{Time: times[i], Price: prices[i]}
	}
	md := KRAC130MaxDrop(points, 0.2, 0.5)
	expected := (12.0 - 8.0) / 12.0
	if md != expected {
		t.Fatalf("expected %f got %f", expected, md)
	}
}
