package domain

// Mode is the execution mode. Unknown modes are never valid.
type Mode string

const (
	ModeDemo    Mode = "DEMO"
	ModePaper   Mode = "PAPER"
	ModeTestnet Mode = "TESTNET"
	ModeLive    Mode = "LIVE"
)

func (m Mode) Valid() bool {
	switch m {
	case ModeDemo, ModePaper, ModeTestnet, ModeLive:
		return true
	default:
		return false
	}
}

// IsLive is a read-only classification. It grants no execution authority.
func (m Mode) IsLive() bool {
	return m == ModeLive
}

// OrderState is the order lifecycle used by the Go runtime.
type OrderState string

const (
	OrderCreated         OrderState = "created"
	OrderSubmitted       OrderState = "submitted"
	OrderAcknowledged    OrderState = "acknowledged"
	OrderPartiallyFilled OrderState = "partially_filled"
	OrderFilled          OrderState = "filled"
	OrderCancelPending   OrderState = "cancel_pending"
	OrderCancelled       OrderState = "cancelled"
	OrderRejected        OrderState = "rejected"
	OrderUnknown         OrderState = "unknown"
)

func (s OrderState) Valid() bool {
	switch s {
	case OrderCreated, OrderSubmitted, OrderAcknowledged, OrderPartiallyFilled,
		OrderFilled, OrderCancelPending, OrderCancelled, OrderRejected, OrderUnknown:
		return true
	default:
		return false
	}
}

// CanTransition is deliberately fail-closed: unknown states and terminal
// states have no outgoing transition. It is not permission to place orders.
func CanTransition(from, to OrderState) bool {
	if !from.Valid() || !to.Valid() {
		return false
	}
	switch from {
	case OrderCreated:
		return to == OrderSubmitted || to == OrderCancelled || to == OrderRejected || to == OrderUnknown
	case OrderSubmitted:
		return to == OrderAcknowledged || to == OrderPartiallyFilled || to == OrderFilled ||
			to == OrderCancelPending || to == OrderCancelled || to == OrderRejected || to == OrderUnknown
	case OrderAcknowledged:
		return to == OrderPartiallyFilled || to == OrderFilled || to == OrderCancelPending ||
			to == OrderCancelled || to == OrderRejected || to == OrderUnknown
	case OrderPartiallyFilled:
		return to == OrderPartiallyFilled || to == OrderFilled || to == OrderCancelPending ||
			to == OrderCancelled || to == OrderUnknown
	case OrderCancelPending:
		return to == OrderCancelled || to == OrderFilled || to == OrderUnknown
	default:
		// filled, cancelled, rejected and unknown are terminal/fail-closed.
		return false
	}
}
