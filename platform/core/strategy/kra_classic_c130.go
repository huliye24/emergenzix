package strategy

import "time"

// PricePoint represents a market observation at a specific time.
type KRAC130PricePoint struct {
	Time  time.Time
	Price float64
}

// ExitEvent describes a partial exit from the position.
// ExitSize is the fraction of the current position that was exited.
// RemainingSize is the position remaining after the exit.
// The event occurs at ExitTime with market price ExitPrice.
type KRAC130ExitEvent struct {
	ExitTime      time.Time
	ExitPrice     float64
	ExitSize      float64
	RemainingSize float64
}

// SimulateC130 applies a segmentation profit‑taking strategy to a series
// of price points.
//
// The strategy tracks the maximum price reached since entry and, each time
// the relative drop from the maximum exceeds threshold, it exits a fixed
// percentage of the current position.
//
// Parameters:
//
//	points     – price data, assumed sorted by Time ascending.
//	threshold  – relative drop (0 < threshold <= 1) that triggers an exit.
//	exitPct    – fraction (0 < exitPct <= 1) to exit when a trigger occurs.
//
// It returns all ExitEvent records in the chronological order they occur.
func KRAC130SimulateC130(points []KRAC130PricePoint, threshold, exitPct float64) []KRAC130ExitEvent {
	if len(points) == 0 {
		return nil
	}

	var events []KRAC130ExitEvent
	curPos := 1.0
	peak := points[0].Price

	for _, p := range points {
		if p.Price > peak {
			peak = p.Price
		}
		if peak == 0 {
			// avoid division by zero, skip computing drop
			continue
		}
		dropRel := (peak - p.Price) / peak
		if dropRel >= threshold && curPos > 0 {
			exitSize := curPos * exitPct
			remaining := curPos - exitSize
			events = append(events, KRAC130ExitEvent{ExitTime: p.Time, ExitPrice: p.Price, ExitSize: exitSize, RemainingSize: remaining})
			curPos = remaining
			if curPos <= 0 {
				break
			}
		}
	}

	return events
}

// RemainingPosition returns the position size that would still be held after
// all triggers have been processed. It can be used for quick aggregation
// without inspecting all events.
func KRAC130RemainingPosition(events []KRAC130ExitEvent) float64 {
	if len(events) == 0 {
		return 1.0
	}
	return events[len(events)-1].RemainingSize
}

// MaxDrop calculates the maximum relative drop that occurred during the
// simulation. It is useful for diagnostics or for composing higher‑level
// metrics.
func KRAC130MaxDrop(points []KRAC130PricePoint, threshold, exitPct float64) float64 {
	if len(points) == 0 {
		return 0
	}
	peak := points[0].Price
	maxDrop := 0.0
	for _, p := range points {
		if p.Price > peak {
			peak = p.Price
		}
		if peak == 0 {
			continue
		}
		dropRel := (peak - p.Price) / peak
		if dropRel > maxDrop {
			maxDrop = dropRel
		}
	}
	return maxDrop
}
