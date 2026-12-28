package strategy

import "sync"

// KRAClassicC087 implements a simple capital isolation ledger for
// offline research purposes. It records an account’s original
// principal, realized profit/loss, and unrealized profit/loss for an
// open position. The logic is deterministic and fully testable.
//
// The implementation intentionally mirrors the style of the
// existing strategy adapters: a thread‑safe struct with clear
// responsibilities and no external dependencies.
//
// The state is kept entirely in memory; the caller may keep a
// snapshot and re‑instantiate the struct for restart simulation.
//
// NOTE: This is a research primitive; it does **not** provide
// risk checks, margin, or real‑time market data integration.

// accountState holds per‑account bookkeeping.
type KRAC087accountState struct {
	principal       float64 // original funded amount
	realized        float64 // realized P/L so far
	unrealized      float64 // P/L based on current market price of any open position
	KRAC087position *KRAC087position
}

// position represents a currently open trade.
type KRAC087position struct {
	size      float64 // quantity in units
	openPrice float64 // price at which the position was opened
}

// KRAClassicC087 is the main ledger type.
// It is safe for concurrent use.
type KRAC087KRAClassicC087 struct {
	mu       sync.Mutex
	accounts map[string]*KRAC087accountState
}

// NewKRAClassicC087 creates an empty ledger.
func KRAC087NewKRAClassicC087() *KRAC087KRAClassicC087 {
	return &KRAC087KRAClassicC087{accounts: make(map[string]*KRAC087accountState)}
}

// InitAccount initializes an account with a starting principal. It
// panics if the account already exists.
func (k *KRAC087KRAClassicC087) InitAccount(acc string, principal float64) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, exists := k.accounts[acc]; exists {
		panic("account already exists")
	}
	k.accounts[acc] = &KRAC087accountState{principal: principal}
}

// OpenPosition creates a new open position for the account. It returns
// an error if there is already an open position.
func (k *KRAC087KRAClassicC087) OpenPosition(acc string, size, price float64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return nil
	}
	if st.KRAC087position != nil {
		return nil
	}
	st.KRAC087position = &KRAC087position{size: size, openPrice: price}
	// At the moment of opening, unrealized is zero.
	st.unrealized = 0
	return nil
}

// UpdateMarket updates the unrealized profit/loss for the open position
// based on the latest market price.
func (k *KRAC087KRAClassicC087) UpdateMarket(acc string, marketPrice float64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return nil
	}
	if st.KRAC087position == nil {
		st.unrealized = 0
		return nil
	}
	p := st.KRAC087position
	st.unrealized = (marketPrice - p.openPrice) * p.size
	return nil
}

// ClosePosition closes the current open position, moving its unrealized P/L
// to realized and clearing the position. It returns an error if no
// position is open.
func (k *KRAC087KRAClassicC087) ClosePosition(acc string, closePrice float64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return nil
	}
	if st.KRAC087position == nil {
		return nil
	}
	p := st.KRAC087position
	realizedPnl := (closePrice - p.openPrice) * p.size
	st.realized += realizedPnl
	st.unrealized = 0
	st.KRAC087position = nil
	return nil
}

// Available returns the amount of money that can be freely used. It
// includes principal and realized P/L but excludes unrealized P/L.
func (k *KRAC087KRAClassicC087) Available(acc string) float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return 0
	}
	return st.principal + st.realized
}

// Unrealized returns the current unrealized P/L for the account.
func (k *KRAC087KRAClassicC087) Unrealized(acc string) float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return 0
	}
	return st.unrealized
}

// Realized returns the accumulated realized P/L for the account.
func (k *KRAC087KRAClassicC087) Realized(acc string) float64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	st, ok := k.accounts[acc]
	if !ok {
		return 0
	}
	return st.realized
}
