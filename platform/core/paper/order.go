package paper

// Side of an order.
type Side int

const (
    SideBuy Side = iota
    SideSell
)

// Order represents a trade order.
type Order struct {
    ID        string
    Instrument string
    Side      Side
    Quantity  float64
    Price     float64
}
