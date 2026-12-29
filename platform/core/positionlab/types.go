// Package positionlab provides offline, deterministic research primitives for
// Jiangliu position-management experiments. It has no exchange or order adapter.
package positionlab

import (
	"errors"
	"fmt"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type EventKind string

const (
	EventEntry      EventKind = "ENTRY"
	EventAdd        EventKind = "ADD"
	EventReduce     EventKind = "REDUCE"
	EventStopUpdate EventKind = "STOP_UPDATE"
	EventTakeProfit EventKind = "TAKE_PROFIT"
	EventExit       EventKind = "EXIT"
)

type Tranche struct {
	ID         string     `json:"id"`
	Side       domain.Side `json:"side"`
	Quantity   float64    `json:"quantity"`
	EntryPrice float64    `json:"entry_price"`
	StopPrice  float64    `json:"stop_price"`
}

type Position struct {
	Instrument string    `json:"instrument,omitempty"`
	Side       domain.Side `json:"side"`
	Tranches   []Tranche `json:"tranches,omitempty"`
}

func (p Position) Quantity() float64 {
	var total float64
	for _, t := range p.Tranches {
		total += t.Quantity
	}
	return total
}

func (p Position) AverageEntry() float64 {
	var qty, value float64
	for _, t := range p.Tranches {
		qty += t.Quantity
		value += t.Quantity * t.EntryPrice
	}
	if qty == 0 {
		return 0
	}
	return value / qty
}

// OpenRisk is the gross loss from each tranche's entry to its own stop.
// Fees, slippage, gaps and market impact are intentionally reported separately.
func (p Position) OpenRisk() float64 {
	var risk float64
	for _, t := range p.Tranches {
		risk += t.Quantity * math.Abs(t.EntryPrice-t.StopPrice)
	}
	return risk
}

func (p Position) Validate() error {
	if len(p.Tranches) == 0 {
		if p.Side != domain.Flat || p.Instrument != "" {
			return errors.New("flat position must not retain side or instrument")
		}
		return nil
	}
	if p.Instrument == "" || (p.Side != domain.Long && p.Side != domain.Short) {
		return errors.New("open position requires instrument and long/short side")
	}
	seen := make(map[string]struct{}, len(p.Tranches))
	for _, t := range p.Tranches {
		if t.ID == "" || t.Quantity <= 0 || !finite(t.Quantity) ||
			t.EntryPrice <= 0 || !finite(t.EntryPrice) ||
			t.StopPrice <= 0 || !finite(t.StopPrice) {
			return fmt.Errorf("invalid tranche %q", t.ID)
		}
		if _, ok := seen[t.ID]; ok {
			return fmt.Errorf("duplicate tranche ID %q", t.ID)
		}
		seen[t.ID] = struct{}{}
		if t.Side != p.Side {
			return errors.New("mixed sides in a single-instrument position")
		}
		if t.Side == domain.Long && t.StopPrice >= t.EntryPrice {
			return fmt.Errorf("long tranche %q stop must be below entry", t.ID)
		}
		if t.Side == domain.Short && t.StopPrice <= t.EntryPrice {
			return fmt.Errorf("short tranche %q stop must be above entry", t.ID)
		}
	}
	return nil
}

type Event struct {
	ID          string       `json:"id"`
	Kind        EventKind    `json:"kind"`
	TimestampMS int64        `json:"timestamp_ms"`
	DataCutoffMS int64       `json:"data_cutoff_ms"`
	Instrument  string       `json:"instrument"`
	Side        domain.Side  `json:"side,omitempty"`
	TrancheID   string       `json:"tranche_id,omitempty"`
	Quantity    float64      `json:"quantity,omitempty"`
	Price       float64      `json:"price,omitempty"`
	StopPrice   float64      `json:"stop_price,omitempty"`
	Fee         float64      `json:"fee,omitempty"`
	Reason      string       `json:"reason"`
}

type EventResult struct {
	RealizedPnL  float64 `json:"realized_pnl"`
	Fee         float64 `json:"fee"`
	Cash        float64 `json:"cash"`
	PositionQty float64 `json:"position_quantity"`
	OpenRisk    float64 `json:"open_risk"`
}

type EquityPoint struct {
	TimestampMS int64   `json:"timestamp_ms"`
	Equity      float64 `json:"equity"`
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
