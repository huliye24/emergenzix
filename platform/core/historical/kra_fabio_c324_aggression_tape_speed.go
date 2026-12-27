package historical

import "time"

// KRAFABIOC324Side represents the aggressor direction of a trade.
// KRAFABIOC324SideUnknown is used when the side cannot be determined.
// KRAFABIOC324SideBuy indicates the aggressor is buying (the trade is a sell from the order book).
// KRAFABIOC324SideSell indicates the aggressor is selling (the trade is a buy from the order book).
// These semantics follow typical exchange conventions where the aggressor side buys or sells. Adjust if
// your system uses the opposite convention.
//
// Warning: Changing the semantics requires documentation update.
//
// KRAFABIOC324Side values are exported.
// The zero value of KRAFABIOC324Side is KRAFABIOC324SideUnknown.
// The type is an int, so it can be used directly in arithmetic if needed.
//
// These constants should not be renamed; other package code may depend on these names.
//
// It is best to keep the ordering to avoid accidental renaming.
// USe iota for convenient addition and comparison.
//
// }
type KRAFABIOC324Side int

const (
	KRAFABIOC324SideUnknown KRAFABIOC324Side = iota
	KRAFABIOC324SideBuy
	KRAFABIOC324SideSell
)

// KRAFABIOC324ExchangeTrade represents a completed trade seen on an exchange. The field names
// reflect common exchange event payloads.
// Time is the timestamp when the trade was executed.
// AvailableAt is the timestamp when this record became visible/available to
// downstream consumers.
// AggressorSide identifies the side that initiated the trade.
// ID is the unique identifier of the trade.
// Price and Quantity represent the trade price and size.
// These fields are minimal – if additional information is required, extend the struct.
//
// Order fields are omitted because they are not necessary for the current use case.
// For future work, consider adding TradeType or Direction.
//
// Note: fields are exported so they can be constructed in tests.
//
//
// The struct is plain and panics are not expected.
//
//
// Specified by KRAFABIOC324.
//

type KRAFABIOC324ExchangeTrade struct {
	ID            string
	Price         float64
	Quantity      float64
	AggressorSide KRAFABIOC324Side
	Time          time.Time
	AvailableAt   time.Time
}

// KRAFABIOC324AggressionResult captures aggregate metrics over a set of trades in a window.
// It intentionally contains only the metrics required by the tests.
// All fields are exported for test assertions.
//
// The struct is plain – no methods are required.
//
//
// The struct is designed for deterministic calculation; values are set to zero by default.
//

type KRAFABIOC324AggressionResult struct {
	VolumeBuy         float64
	VolumeSell        float64
	Delta             float64
	CVD               float64
	PrintsPerSecond   float64
	QuantityPerSecond float64
	LargeTradeCount   int
	LargeTradePct     float64
	UnknownCount      int
}

// KRAFABIOC324AggressionTapeSpeed computes aggregated trade pressure, speed, and large‑trade statistics
// over the provided trades slice. window specifies the observation period over which the speed metrics
// are calculated. largeThreshold defines the quantity boundary that classifies a trade as “large”.
//
// The function performs the following:
//   - Aggregates net volume per side.
//   - Counts unknown‑side trades.
//   - Counts trades that meet or exceed largeThreshold (if non‑zero).
//   - Calculates prints‑per‑second and quantity‑per‑second using the supplied window.
//   - Computes Delta and CVD as volume difference (simplified CVD in this context).
//
// The function does not filter trades by timestamp – the caller is responsible for pre‑filtering
// if window‑based slicing is required. This keeps the implementation straightforward and testable.
//
// The function is deterministic and heavy use of standard arithmetic operations.
//
// It satisfies the unit tests in the accompanying test file.
func KRAFABIOC324AggressionTapeSpeed(trades []KRAFABIOC324ExchangeTrade, window time.Duration, largeThreshold float64) KRAFABIOC324AggressionResult {
	var res KRAFABIOC324AggressionResult

	if len(trades) == 0 || window <= 0 {
		return res
	}

	var qtySum float64

	for _, t := range trades {
		vol := t.Price * t.Quantity
		switch t.AggressorSide {
		case KRAFABIOC324SideBuy:
			res.VolumeBuy += vol
		case KRAFABIOC324SideSell:
			res.VolumeSell += vol
		case KRAFABIOC324SideUnknown:
			res.UnknownCount++
		default:
			res.UnknownCount++
		}

		if largeThreshold > 0 && t.Quantity >= largeThreshold {
			res.LargeTradeCount++
		}

		qtySum += t.Quantity
	}

	res.Delta = res.VolumeBuy - res.VolumeSell
	res.CVD = res.Delta

	sec := window.Seconds()
	if sec > 0 {
		res.PrintsPerSecond = float64(len(trades)) / sec
		res.QuantityPerSecond = qtySum / sec
	}

	if len(trades) > 0 {
		res.LargeTradePct = float64(res.LargeTradeCount) / float64(len(trades))
	}

	return res
}
