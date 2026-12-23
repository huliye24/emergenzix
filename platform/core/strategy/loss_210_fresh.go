package strategy

import (
	"fmt"
	"math"
)

// Loss210C4Fresh implements a minimal separation logic between the observed closing price and
// the price that was visible at order time.
// The struct is intentionally simple, mirroring the style used by Loss210C2.
// It is divested from any external dependencies besides the standard library.

const (
	// thresholdPct is the maximum allowed percentage deviation between the closing price and
	// the tradable quote. Values above this threshold will cause the signal to be rejected.
	thresholdPct = 1.0
)

// Loss210C4Fresh tracks a single bar’s close observation and the price that was
// visible at order time. Once validated the state becomes immutable.
// It also records an optional rejection reason.
//
//   ClosePrice – the observed close price of the bar.
//   TradablePrice – the price that the order saw as tradable.
//   RejectionReason – populated if validation fails.
//   Complete – true after validation, immutable thereafter.
//
// The design is intentionally self‑contained.

type Loss210C4Fresh struct {
	ClosePrice      float64
	TradablePrice   float64
	RejectionReason string
	Complete        bool
}

// NewLoss210C4Fresh creates an empty instance ready for data population.
func NewLoss210C4Fresh() *Loss210C4Fresh {
	return &Loss210C4Fresh{}
}

// SetClose sets the observed bar close price.
func (f *Loss210C4Fresh) SetClose(price float64) error {
	if f.Complete {
		return fmt.Errorf("cannot modify after completion")
	}
	f.ClosePrice = price
	return nil
}

// SetTradable sets the price seen at order time.
func (f *Loss210C4Fresh) SetTradable(price float64) error {
	if f.Complete {
		return fmt.Errorf("cannot modify after completion")
	}
	f.TradablePrice = price
	return nil
}

// Validate performs the separation check. It will mark the instance as complete.
// If the price deviation exceeds thresholdPct or required data is missing, the
// instance is marked as rejected with a descriptive reason.
func (f *Loss210C4Fresh) Validate() {
	f.Complete = true
	if f.ClosePrice == 0 || f.TradablePrice == 0 {
		f.RejectionReason = "missing price"
		return
	}
	deviation := math.Abs((f.ClosePrice - f.TradablePrice) / f.TradablePrice * 100)
	if deviation > thresholdPct {
		f.RejectionReason = fmt.Sprintf("price deviation %.2f%% exceeds %v%%", deviation, thresholdPct)
	}
}

// Accepted reports whether the instance has passed validation.
func (f *Loss210C4Fresh) Accepted() bool {
	return f.Complete && f.RejectionReason == ""
}

// RejectedReason returns the rejection reason if any.
func (f *Loss210C4Fresh) RejectedReason() string {
	return f.RejectionReason
}

// Key aids debugging by summarising the state.
func (f *Loss210C4Fresh) Key() string {
	return fmt.Sprintf("close%.2f-tradable%.2f", f.ClosePrice, f.TradablePrice)
}
