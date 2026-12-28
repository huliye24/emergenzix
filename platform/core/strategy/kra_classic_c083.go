package strategy

// KRAClassicC083 implements a simple rule: positions may only be expanded
// when the strategy has a positive net profit and it is not currently frozen.
// The struct is deliberately lightweight and depends solely on the Go
// standard library.

type KRAC083KRAClassicC083 struct {
	// NetProfit represents the accumulated profit that will be inspected
	// before deciding whether an expansion is allowed.
	NetProfit float64
	// Frozen indicates that a prior freeze event has occurred.  In a frozen
	// state no further expansions are permitted, regardless of profit.
	Frozen bool
}

// NewKRAClassicC083 creates a new, unfrozen instance.
func KRAC083NewKRAClassicC083() *KRAC083KRAClassicC083 { return &KRAC083KRAClassicC083{} }

// SetNetProfit updates the internal profit value.
func (k *KRAC083KRAClassicC083) SetNetProfit(p float64) { k.NetProfit = p }

// Freeze marks the strategy as frozen; subsequent expansions are blocked.
func (k *KRAC083KRAClassicC083) Freeze() { k.Frozen = true }

// CanExpand reports whether a position expansion is currently allowed.
func (k *KRAC083KRAClassicC083) CanExpand() bool {
	if k.Frozen {
		return false
	}
	return k.NetProfit > 0
}

// Expand attempts to perform a position expansion.  It returns an error
// when the expansion is disallowed by the underlying KRA rules.
func (k *KRAC083KRAClassicC083) Expand() error {
	if !k.CanExpand() {
		return KRAC083errExpansionForbidden
	}
	// The actual expansion logic would be implemented elsewhere; this
	// placeholder simply records that an expansion would have occurred.
	return nil
}

var KRAC083errExpansionForbidden = &KRAC083ExpansionError{msg: "expansion forbidden by KRA"}

// ExpansionError is returned when an attempt to expand a position would
// violate the KRA rules.
type KRAC083ExpansionError struct{ msg string }

func (e *KRAC083ExpansionError) Error() string { return e.msg }
