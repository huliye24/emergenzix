package strategy

import (
	"fmt"
	"math"
)

const (
	KRAC129maxStopDeltaPct    = 0.5
	KRAC129minProfitLossRatio = 5.0
)

// KRAClassicC129 evaluates a trade that features a narrow stop loss relative to
// the entry price and a high realised profit‑to‑loss ratio.
// The type is intentionally tiny and purely deterministic to support
// unit‑testing and offline research.

type KRAC129KRAClassicC129 struct {
	ClosePrice      float64
	EntryPrice      float64
	StopPrice       float64
	RejectionReason string
	Complete        bool
}

// NewKRAClassicC129 creates a brand‑new, mutable instance.
func KRAC129NewKRAClassicC129() *KRAC129KRAClassicC129 {
	return &KRAC129KRAClassicC129{}
}

func (k *KRAC129KRAClassicC129) SetClose(price float64) error {
	if k.Complete {
		return fmt.Errorf("cannot modify after completion")
	}
	k.ClosePrice = price
	return nil
}

func (k *KRAC129KRAClassicC129) SetEntry(price float64) error {
	if k.Complete {
		return fmt.Errorf("cannot modify after completion")
	}
	k.EntryPrice = price
	return nil
}

func (k *KRAC129KRAClassicC129) SetStop(price float64) error {
	if k.Complete {
		return fmt.Errorf("cannot modify after completion")
	}
	k.StopPrice = price
	return nil
}

// stopDistance computes the absolute distance between the close price and the stop price.
func (k *KRAC129KRAClassicC129) stopDistance() float64 {
	return k.ClosePrice - k.StopPrice
}

// plRatio returns the realised profit‑to‑loss ratio, i.e. the absolute profit
// magnitude divided by the stop‑loss distance.
func (k *KRAC129KRAClassicC129) plRatio() float64 {
	dist := k.stopDistance()
	if dist == 0 {
		return 0
	}
	return math.Abs(k.EntryPrice-k.ClosePrice) / dist
}

// Validate applies the narrow‑stop‑loss and high‑PL‑ratio checks.  Once called
// the instance becomes immutable.
func (k *KRAC129KRAClassicC129) Validate() {
	k.Complete = true
	if k.ClosePrice == 0 || k.EntryPrice == 0 || k.StopPrice == 0 {
		k.RejectionReason = "missing price"
		return
	}
	deltaPct := math.Abs((k.ClosePrice - k.StopPrice) / k.ClosePrice * 100)
	if deltaPct > KRAC129maxStopDeltaPct {
		k.RejectionReason = fmt.Sprintf("stop distance %.2f%% exceeds %.2f%%", deltaPct, KRAC129maxStopDeltaPct)
		return
	}
	ratio := k.plRatio()
	if ratio < KRAC129minProfitLossRatio {
		k.RejectionReason = fmt.Sprintf("PL ratio %.2f below threshold %.2f", ratio, KRAC129minProfitLossRatio)
		return
	}
}

// Accepted reports whether the trade configuration passed the checks.
func (k *KRAC129KRAClassicC129) Accepted() bool {
	return k.Complete && k.RejectionReason == ""
}

// RejectedReason returns the reason for rejection, if any.
func (k *KRAC129KRAClassicC129) RejectedReason() string {
	return k.RejectionReason
}

// Key provides a concise description useful in tests or debugging.
func (k *KRAC129KRAClassicC129) Key() string {
	return fmt.Sprintf("close%.2f-entry%.2f-stop%.2f", k.ClosePrice, k.EntryPrice, k.StopPrice)
}
