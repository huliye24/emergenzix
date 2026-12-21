package paper

import (
    "fmt"
    "sync"
)

// Account represents a paper trading account.
// Cash is available cash.
// Equity equals Cash + RealizedPnL in this minimal model.
// RealizedPnL accumulates realized PnL.
// Positions holds open positions keyed by instrument.
// ledger holds events for fills, rejects, halts.
// halted indicates the account cannot accept orders.
// orderIDs records seen order identifiers to reject duplicates.
// knownInstruments is the set of instruments the account accepts.
// mu protects concurrent access.

type Account struct {
    Cash            float64
    Equity          float64
    RealizedPnL     float64
    Positions       map[string]*Position
    knownInstruments map[string]struct{}
    ledger          []LedgerEntry
    halted          bool
    orderIDs        map[string]struct{}
    mu              sync.Mutex
}

// NewAccount creates an account with the given cash balance.
func NewAccount(cash float64) *Account {
    return &Account{
        Cash:            cash,
        Equity:          cash,
        RealizedPnL:     0,
        Positions:       make(map[string]*Position),
        knownInstruments: make(map[string]struct{}),
        ledger:          []LedgerEntry{},
        halted:          false,
        orderIDs:        make(map[string]struct{}),
    }
}

// AddInstrument registers an instrument as known.
func (a *Account) AddInstrument(instr string) {
    a.mu.Lock()
    defer a.mu.Unlock()
    a.knownInstruments[instr] = struct{}{}
}

func (a *Account) known(instr string) bool {
    a.mu.Lock()
    defer a.mu.Unlock()
    _, ok := a.knownInstruments[instr]
    return ok
}

// Halt freezes the account, rejecting all further orders.
func (a *Account) Halt() {
    a.mu.Lock()
    defer a.mu.Unlock()
    a.halted = true
    a.ledger = append(a.ledger, LedgerEntry{Type: "HALT", Info: "Account halted"})
}

// ApplyOrder applies an order deterministically.
func (a *Account) ApplyOrder(o Order) error {
    a.mu.Lock()
    defer a.mu.Unlock()

    if a.halted {
        a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: account halted", o.ID)})
        return fmt.Errorf("account halted")
    }

    if o.Quantity <= 0 {
        a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: quantity %f", o.ID, o.Quantity)})
        return fmt.Errorf("invalid quantity")
    }

    if _, ok := a.knownInstruments[o.Instrument]; !ok {
        a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: unknown instrument %s", o.ID, o.Instrument)})
        return fmt.Errorf("unknown instrument")
    }

    if _, dup := a.orderIDs[o.ID]; dup {
        a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: duplicate ID", o.ID)})
        return fmt.Errorf("duplicate order id")
    }
    a.orderIDs[o.ID] = struct{}{}

    pos, ok := a.Positions[o.Instrument]
    if !ok {
        pos = &Position{Quantity: 0, AvgPrice: 0}
        a.Positions[o.Instrument] = pos
    }

    switch o.Side {
    case SideBuy:
        cost := o.Quantity * o.Price
        if a.Cash-cost < 0 {
            a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: insufficient cash", o.ID)})
            return fmt.Errorf("insufficient cash")
        }
        a.Cash -= cost
        totalCost := pos.AvgPrice*pos.Quantity + cost
        pos.Quantity += o.Quantity
        pos.AvgPrice = totalCost / pos.Quantity
    case SideSell:
        if pos.Quantity < o.Quantity {
            a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: insufficient quantity", o.ID)})
            return fmt.Errorf("insufficient quantity")
        }
        proceeds := o.Quantity * o.Price
        a.Cash += proceeds
        pnl := (o.Price - pos.AvgPrice) * o.Quantity
        a.RealizedPnL += pnl
        pos.Quantity -= o.Quantity
        if pos.Quantity == 0 {
            pos.AvgPrice = 0
        }
    default:
        a.ledger = append(a.ledger, LedgerEntry{Type: "REJECT", Info: fmt.Sprintf("Order %s rejected: unknown side", o.ID)})
        return fmt.Errorf("unknown side")
    }
    a.Equity = a.Cash
    for _, p := range a.Positions {
        a.Equity += p.AvgPrice * p.Quantity
    }
    a.ledger = append(a.ledger, LedgerEntry{Type: "FILL", Info: fmt.Sprintf("Order %s filled", o.ID)})
    return nil
}

// Ledger returns a copy of ledger entries.
func (a *Account) Ledger() []LedgerEntry {
    a.mu.Lock()
    defer a.mu.Unlock()
    out := make([]LedgerEntry, len(a.ledger))
    copy(out, a.ledger)
    return out
}
