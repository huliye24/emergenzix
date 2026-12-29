package positionlab

import (
	"errors"
	"fmt"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type ReplayStep struct {
	TimestampMS int64  `json:"timestamp_ms"`
	MarkPrice   float64 `json:"mark_price,omitempty"`
	Event       *Event  `json:"event,omitempty"`
}

type ReplaySnapshot struct {
	TimestampMS int64   `json:"timestamp_ms"`
	MarkPrice   float64 `json:"mark_price"`
	Cash        float64 `json:"cash"`
	Equity      float64 `json:"equity"`
	RealizedPnL float64 `json:"realized_pnl"`
	UnrealizedPnL float64 `json:"unrealized_pnl"`
	PositionSide domain.Side `json:"position_side"`
	PositionQty float64 `json:"position_quantity"`
	OpenRisk    float64 `json:"open_risk"`
}

type ReplayResult struct {
	Snapshots    []ReplaySnapshot `json:"snapshots"`
	Metrics      PerformanceMetrics `json:"metrics"`
	LedgerDigest string `json:"ledger_digest"`
}

// Replay applies a frozen, time-ordered sequence of accounting events and
// mark observations. It is deterministic and offline; it does not infer
// fills, trigger stops from OHLC bars, or submit orders.
func Replay(initialEquity float64, steps []ReplayStep) (ReplayResult, error) {
	out := ReplayResult{Snapshots: make([]ReplaySnapshot, 0, len(steps))}
	if len(steps) == 0 {
		return out, errors.New("replay requires at least one step")
	}
	ledger, err := NewLedger(initialEquity)
	if err != nil {
		return out, err
	}
	points := make([]EquityPoint, 0, len(steps))
	var previousTimestamp int64
	for i, step := range steps {
		if step.TimestampMS <= 0 || (i > 0 && step.TimestampMS <= previousTimestamp) {
			return ReplayResult{}, fmt.Errorf("replay timestamps must be positive and strictly increasing at step %d", i)
		}
		mark := step.MarkPrice
		if step.Event != nil {
			if step.Event.TimestampMS != step.TimestampMS {
				return ReplayResult{}, fmt.Errorf("event timestamp mismatch at step %d", i)
			}
			if _, err := ledger.Apply(*step.Event); err != nil {
				return ReplayResult{}, fmt.Errorf("event %q: %w", step.Event.ID, err)
			}
			if mark == 0 {
				mark = step.Event.Price
			}
		}
		if !finite(mark) || mark <= 0 {
			return ReplayResult{}, fmt.Errorf("positive finite mark price required at step %d", i)
		}
		equity, err := ledger.MarkToMarket(mark)
		if err != nil {
			return ReplayResult{}, err
		}
		unrealized := equity - ledger.Cash
		snapshot := ReplaySnapshot{
			TimestampMS: step.TimestampMS, MarkPrice: mark, Cash: ledger.Cash,
			Equity: equity, RealizedPnL: ledger.RealizedPnL,
			UnrealizedPnL: unrealized, PositionSide: ledger.Position.Side,
			PositionQty: ledger.Position.Quantity(), OpenRisk: ledger.Position.OpenRisk(),
		}
		out.Snapshots = append(out.Snapshots, snapshot)
		points = append(points, EquityPoint{TimestampMS: step.TimestampMS, Equity: equity})
		previousTimestamp = step.TimestampMS
	}
	out.Metrics, err = CalculateMetrics(initialEquity, points)
	if err != nil {
		return ReplayResult{}, err
	}
	out.LedgerDigest, err = ledger.Digest()
	if err != nil {
		return ReplayResult{}, err
	}
	return out, nil
}
