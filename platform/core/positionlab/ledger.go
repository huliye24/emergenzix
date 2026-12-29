package positionlab

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const quantityEpsilon = 1e-10

type Ledger struct {
	InitialEquity float64  `json:"initial_equity"`
	Cash          float64  `json:"cash"`
	RealizedPnL   float64  `json:"realized_pnl"`
	Position      Position `json:"position"`
	Events        []Event  `json:"events"`
	lastTimestamp int64
	seenIDs       map[string]struct{}
}

func NewLedger(initialEquity float64) (*Ledger, error) {
	if !finite(initialEquity) || initialEquity <= 0 {
		return nil, errors.New("initial equity must be finite and positive")
	}
	return &Ledger{
		InitialEquity: initialEquity,
		Cash: initialEquity,
		Position: Position{Side: domain.Flat},
		seenIDs: make(map[string]struct{}),
	}, nil
}

// Apply appends one event only after all validations pass. Closing fills use
// FIFO tranche accounting; each tranche retains its own entry and stop.
// This is an offline accounting primitive, not an exchange execution engine.
func (l *Ledger) Apply(e Event) (EventResult, error) {
	if l == nil {
		return EventResult{}, errors.New("nil ledger")
	}
	if e.ID == "" || e.Reason == "" || e.TimestampMS <= 0 || e.DataCutoffMS <= 0 {
		return EventResult{}, errors.New("event identity, reason and timestamps are required")
	}
	if e.DataCutoffMS > e.TimestampMS {
		return EventResult{}, errors.New("data cutoff cannot be later than decision timestamp")
	}
	if e.TimestampMS <= l.lastTimestamp {
		return EventResult{}, errors.New("event timestamps must be strictly increasing")
	}
	if _, ok := l.seenIDs[e.ID]; ok {
		return EventResult{}, fmt.Errorf("duplicate event ID %q", e.ID)
	}
	if e.Instrument == "" || !finite(e.Fee) || e.Fee < 0 {
		return EventResult{}, errors.New("invalid instrument or fee")
	}

	next := l.Position
	next.Tranches = append([]Tranche(nil), l.Position.Tranches...)
	realized := 0.0

	switch e.Kind {
	case EventEntry, EventAdd:
		if !finite(e.Quantity) || e.Quantity <= 0 || !finite(e.Price) || e.Price <= 0 ||
			!finite(e.StopPrice) || e.StopPrice <= 0 || e.TrancheID == "" {
			return EventResult{}, errors.New("entry/add requires positive quantity, price, stop and tranche ID")
		}
		if e.Side != domain.Long && e.Side != domain.Short {
			return EventResult{}, errors.New("entry/add side must be long or short")
		}
		if e.Side == domain.Long && e.StopPrice >= e.Price {
			return EventResult{}, errors.New("long stop must be below entry price")
		}
		if e.Side == domain.Short && e.StopPrice <= e.Price {
			return EventResult{}, errors.New("short stop must be above entry price")
		}
		if e.Kind == EventEntry && len(next.Tranches) != 0 {
			return EventResult{}, errors.New("ENTRY requires a flat position; use ADD for an existing position")
		}
		if e.Kind == EventAdd && (len(next.Tranches) == 0 || next.Instrument != e.Instrument || next.Side != e.Side) {
			return EventResult{}, errors.New("ADD requires an existing position in the same instrument and direction")
		}
		for _, t := range next.Tranches {
			if t.ID == e.TrancheID {
				return EventResult{}, fmt.Errorf("duplicate tranche ID %q", e.TrancheID)
			}
		}
		next.Instrument = e.Instrument
		next.Side = e.Side
		next.Tranches = append(next.Tranches, Tranche{
			ID: e.TrancheID, Side: e.Side, Quantity: e.Quantity,
			EntryPrice: e.Price, StopPrice: e.StopPrice,
		})
		l.Cash -= e.Fee

	case EventReduce, EventTakeProfit, EventExit:
		if len(next.Tranches) == 0 || next.Instrument != e.Instrument {
			return EventResult{}, errors.New("close event requires an open position in the same instrument")
		}
		if !finite(e.Quantity) || e.Quantity <= 0 || !finite(e.Price) || e.Price <= 0 {
			return EventResult{}, errors.New("close event requires positive quantity and price")
		}
		total := next.Quantity()
		if e.Quantity-total > quantityEpsilon {
			return EventResult{}, errors.New("close quantity exceeds open position")
		}
		if e.Kind == EventExit && math.Abs(e.Quantity-total) > quantityEpsilon {
			return EventResult{}, errors.New("EXIT must close the entire remaining position")
		}
		remaining := e.Quantity
		kept := make([]Tranche, 0, len(next.Tranches))
		for _, t := range next.Tranches {
			closeQty := math.Min(remaining, t.Quantity)
			if closeQty > 0 {
				realized += float64(t.Side.Sign()) * (e.Price-t.EntryPrice) * closeQty
				t.Quantity -= closeQty
				remaining -= closeQty
			}
			if t.Quantity > quantityEpsilon {
				kept = append(kept, t)
			}
			if remaining <= quantityEpsilon {
				// Keep all remaining tranches unchanged.
				for _, rest := range next.Tranches[len(kept):] {
					if rest.ID == t.ID {
						continue
					}
				}
			}
		}
		if remaining > quantityEpsilon {
			return EventResult{}, errors.New("close quantity could not be allocated")
		}
		next.Tranches = kept
		if len(kept) == 0 {
			next = Position{Side: domain.Flat}
		}
		l.Cash += realized - e.Fee
		l.RealizedPnL += realized

	case EventStopUpdate:
		if len(next.Tranches) == 0 || next.Instrument != e.Instrument ||
			e.TrancheID == "" || !finite(e.Price) || e.Price <= 0 ||
			!finite(e.StopPrice) || e.StopPrice <= 0 {
			return EventResult{}, errors.New("stop update requires an open tranche, reference price and new stop")
		}
		found := false
		for i := range next.Tranches {
			t := &next.Tranches[i]
			if t.ID != e.TrancheID {
				continue
			}
			found = true
			if next.Side == domain.Long {
				if e.StopPrice < t.StopPrice || e.StopPrice >= e.Price {
					return EventResult{}, errors.New("long stop may only move upward and remain below reference price")
				}
			} else if e.StopPrice > t.StopPrice || e.StopPrice <= e.Price {
				return EventResult{}, errors.New("short stop may only move downward and remain above reference price")
			}
			t.StopPrice = e.StopPrice
			break
		}
		if !found {
			return EventResult{}, fmt.Errorf("unknown tranche ID %q", e.TrancheID)
		}
		l.Cash -= e.Fee

	default:
		return EventResult{}, fmt.Errorf("unsupported event kind %q", e.Kind)
	}

	if err := next.Validate(); err != nil {
		return EventResult{}, err
	}
	if !finite(l.Cash) || !finite(l.RealizedPnL+realized) {
		return EventResult{}, errors.New("ledger arithmetic became non-finite")
	}
	l.Position = next
	l.lastTimestamp = e.TimestampMS
	l.seenIDs[e.ID] = struct{}{}
	l.Events = append(l.Events, e)
	return EventResult{
		RealizedPnL: realized, Fee: e.Fee, Cash: l.Cash,
		PositionQty: l.Position.Quantity(), OpenRisk: l.Position.OpenRisk(),
	}, nil
}

func (l *Ledger) MarkToMarket(markPrice float64) (float64, error) {
	if l == nil || !finite(markPrice) || markPrice <= 0 {
		return 0, errors.New("ledger and positive finite mark price are required")
	}
	unrealized := 0.0
	for _, t := range l.Position.Tranches {
		unrealized += float64(t.Side.Sign()) * (markPrice-t.EntryPrice) * t.Quantity
	}
	equity := l.Cash + unrealized
	if !finite(equity) {
		return 0, errors.New("mark-to-market equity is non-finite")
	}
	return equity, nil
}

func (l *Ledger) Digest() (string, error) {
	if l == nil {
		return "", errors.New("nil ledger")
	}
	// Serialize only stable business state; internal maps and cache fields are excluded.
	payload := struct {
		InitialEquity float64  `json:"initial_equity"`
		Cash          float64  `json:"cash"`
		RealizedPnL   float64  `json:"realized_pnl"`
		Position      Position `json:"position"`
		Events        []Event  `json:"events"`
	}{l.InitialEquity, l.Cash, l.RealizedPnL, l.Position, l.Events}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
