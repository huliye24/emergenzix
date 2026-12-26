package ledger

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

var (
	ErrInvalidFill   = errors.New("invalid fill")
	ErrDuplicateFill = errors.New("duplicate fill order id")
	ErrMissingPrice  = errors.New("missing mark price for open position")
)

type Position struct {
	Instrument string
	Qty        float64 // signed: long positive, short negative
	AvgEntry   float64
}

type Book struct {
	InitialCapital float64
	Cash           float64
	RealizedPnL    float64
	Fees           float64
	Positions      map[string]Position
	Fills          []domain.Fill
	seenOrderIDs   map[string]bool
}

func ledgerFinite(xs ...float64) bool {
	for _, v := range xs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}
func NewBook(initialCapital float64) (*Book, error) {
	if !ledgerFinite(initialCapital) || initialCapital <= 0 {
		return nil, fmt.Errorf("initial capital must be > 0")
	}
	return &Book{
		InitialCapital: initialCapital,
		Cash:           initialCapital,
		Positions:      map[string]Position{},
		seenOrderIDs:   map[string]bool{},
	}, nil
}

// ApplyFill applies a signed-side fill with fees. It is the only mutation
// method for positions/cash and is idempotent by fill.OrderID when provided.
func (b *Book) ApplyFill(f domain.Fill) error {
	if b == nil {
		return fmt.Errorf("nil ledger")
	}
	if f.Instrument == "" || f.Qty <= 0 || f.Price <= 0 || f.Fee < 0 {
		return ErrInvalidFill
	}
	if (f.Side != domain.Long && f.Side != domain.Short) || !ledgerFinite(f.Qty, f.Price, f.Fee) {
		return ErrInvalidFill
	}
	if f.OrderID != "" && b.seenOrderIDs[f.OrderID] {
		return ErrDuplicateFill
	}
	signed := f.Qty * float64(f.Side)
	pos := b.Positions[f.Instrument]
	if b.Positions == nil || b.seenOrderIDs == nil || !ledgerFinite(b.InitialCapital, b.Cash, b.RealizedPnL, b.Fees, pos.Qty, pos.AvgEntry) || b.InitialCapital <= 0 || b.Fees < 0 || (pos.Qty != 0 && (pos.Instrument != f.Instrument || pos.AvgEntry <= 0)) {
		return ErrInvalidFill
	}
	realized := 0.0
	if pos.Qty != 0 && (pos.Qty > 0) != (signed > 0) {
		closed := math.Min(math.Abs(pos.Qty), math.Abs(signed))
		realized = closed * (f.Price - pos.AvgEntry) * float64(sign(pos.Qty))
	}
	newQty := pos.Qty + signed
	newAvg := pos.AvgEntry
	switch {
	case newQty == 0:
		newAvg = 0
	case pos.Qty == 0:
		newAvg = f.Price
	case (pos.Qty > 0) == (newQty > 0):
		// Same direction: reduce keeps the old average; add re-weights it.
		if math.Abs(newQty) > math.Abs(pos.Qty)+1e-12 {
			newAvg = (pos.Qty*pos.AvgEntry + signed*f.Price) / newQty
		}
	default:
		// Position flipped: remaining quantity is opened at the fill price.
		newAvg = f.Price
	}
	cash, pnl, fees := b.Cash-(signed*f.Price+f.Fee), b.RealizedPnL+realized, b.Fees+f.Fee
	if !ledgerFinite(signed, newQty, newAvg, realized, cash, pnl, fees) || (newQty != 0 && newAvg <= 0) {
		return ErrInvalidFill
	}
	b.Cash, b.RealizedPnL, b.Fees = cash, pnl, fees
	if newQty == 0 {
		delete(b.Positions, f.Instrument)
	} else {
		b.Positions[f.Instrument] = Position{Instrument: f.Instrument, Qty: newQty, AvgEntry: newAvg}
	}
	if f.OrderID != "" {
		b.seenOrderIDs[f.OrderID] = true
	}
	b.Fills = append(b.Fills, f)
	return nil
}

func sign(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

// Equity marks all open positions. Missing prices fail closed rather than
// silently use cost.
func (b *Book) Equity(prices map[string]float64) (float64, error) {
	if b == nil {
		return 0, fmt.Errorf("nil ledger")
	}
	equity := b.Cash
	if !ledgerFinite(equity) {
		return 0, ErrInvalidFill
	}
	for sym, p := range b.Positions {
		mark, ok := prices[sym]
		if !ok || !ledgerFinite(mark) || mark <= 0 {
			return 0, fmt.Errorf("%w: %s", ErrMissingPrice, sym)
		}
		equity += p.Qty * mark
		if !ledgerFinite(equity) {
			return 0, ErrInvalidFill
		}
	}
	return equity, nil
}

type TrancheBook struct {
	items map[string]domain.Tranche
}

func NewTrancheBook() *TrancheBook {
	return &TrancheBook{items: map[string]domain.Tranche{}}
}

func validateTranche(t domain.Tranche) error {
	if t.ID == "" || t.Instrument == "" {
		return fmt.Errorf("tranche id and instrument are required")
	}
	if t.Side == domain.Flat || t.Qty == 0 {
		return fmt.Errorf("tranche side and qty are required")
	}
	if (t.Side == domain.Long && t.Qty < 0) || (t.Side == domain.Short && t.Qty > 0) {
		return fmt.Errorf("tranche qty sign does not match side")
	}
	if t.Entry <= 0 || t.Stop <= 0 {
		return fmt.Errorf("tranche entry/stop must be > 0")
	}
	if t.Side == domain.Long && t.Stop >= t.Entry {
		return fmt.Errorf("long stop must be below entry")
	}
	if t.Side == domain.Short && t.Stop <= t.Entry {
		return fmt.Errorf("short stop must be above entry")
	}
	if math.Abs(t.Qty)*math.Abs(t.Entry-t.Stop) <= 0 {
		return fmt.Errorf("tranche risk must be > 0")
	}
	return nil
}

func (b *TrancheBook) Add(t domain.Tranche) error {
	if b == nil {
		return fmt.Errorf("nil tranche book")
	}
	if err := validateTranche(t); err != nil {
		return err
	}
	if _, exists := b.items[t.ID]; exists {
		return fmt.Errorf("duplicate tranche id %q", t.ID)
	}
	b.items[t.ID] = t
	return nil
}

func (b *TrancheBook) Remove(id string) (domain.Tranche, error) {
	if b == nil {
		return domain.Tranche{}, fmt.Errorf("nil tranche book")
	}
	t, ok := b.items[id]
	if !ok {
		return domain.Tranche{}, fmt.Errorf("tranche %q not found", id)
	}
	delete(b.items, id)
	return t, nil
}

func (b *TrancheBook) Get(id string) (domain.Tranche, bool) {
	if b == nil {
		return domain.Tranche{}, false
	}
	t, ok := b.items[id]
	return t, ok
}

func (b *TrancheBook) OpenRisk() float64 {
	if b == nil {
		return 0
	}
	total := 0.0
	for _, t := range b.items {
		total += math.Abs(t.Qty) * math.Abs(t.Entry-t.Stop)
	}
	return total
}

func (b *TrancheBook) List() []domain.Tranche {
	if b == nil {
		return nil
	}
	out := make([]domain.Tranche, 0, len(b.items))
	for _, t := range b.items {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
