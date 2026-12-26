package historical

import (
	"errors"
	"math"
)

// Lab222C5 is a long-only, average-cost cash ledger. Funding is a signed
// amount per unit per period, not a percentage of an assumed mark price.
type Lab222C5 struct {
	cash, position, fundingRate, average, funding float64
	entry                                         Lab222C5Costs
}

// Lab222C5Costs are total amounts for one execution. Embedded refers to
// execution friction already in the fill price. Fees remain explicit.
type Lab222C5Costs struct {
	Fee, Spread, Slippage, Impact float64
	Embedded                      bool
}

func (c Lab222C5Costs) explicit() Lab222C5Costs {
	if c.Embedded {
		return Lab222C5Costs{Fee: c.Fee}
	}
	return c
}
func (c Lab222C5Costs) total() float64 { return c.Fee + c.Spread + c.Slippage + c.Impact }
func (c Lab222C5Costs) scaled(f float64) Lab222C5Costs {
	return Lab222C5Costs{Fee: c.Fee * f, Spread: c.Spread * f, Slippage: c.Slippage * f, Impact: c.Impact * f}
}
func (c Lab222C5Costs) plus(d Lab222C5Costs) Lab222C5Costs {
	return Lab222C5Costs{Fee: c.Fee + d.Fee, Spread: c.Spread + d.Spread, Slippage: c.Slippage + d.Slippage, Impact: c.Impact + d.Impact}
}

type Lab222C5TradeResult struct {
	EntryPrice, ExitPrice, Qty                                        float64
	EntryFee, ExitFee, Slippage, Impact, Spread, Funding, RealizedPNL float64
}

func NewLab222C5(cash, fundingRate float64) *Lab222C5 {
	return &Lab222C5{cash: cash, fundingRate: fundingRate}
}

func Lab222C5Finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func (c Lab222C5Costs) valid(price, qty float64) bool {
	return price > 0 && qty > 0 && c.Fee >= 0 && c.Spread >= 0 && c.Slippage >= 0 && c.Impact >= 0 &&
		Lab222C5Finite(price, qty, price*qty, c.total())
}

func (l *Lab222C5) Buy(price, qty, fee, slippage, impact float64) error {
	return l.BuyFill(price, qty, Lab222C5Costs{Fee: fee, Slippage: slippage, Impact: impact})
}
func (l *Lab222C5) BuyFill(price, qty float64, c Lab222C5Costs) error {
	if !c.valid(price, qty) {
		return errors.New("invalid purchase")
	}
	c = c.explicit()
	cash := l.cash - price*qty - c.total()
	pos := l.position + qty
	avg := (l.average*l.position + price*qty) / pos
	if cash < 0 || !Lab222C5Finite(cash, pos, avg, l.fundingRate) {
		return errors.New("invalid balance or insufficient cash")
	}
	l.cash, l.position, l.average, l.entry = cash, pos, avg, l.entry.plus(c)
	return nil
}

func (l *Lab222C5) Sell(price, qty, fee, slippage, impact float64) (*Lab222C5TradeResult, error) {
	return l.SellFill(price, qty, Lab222C5Costs{Fee: fee, Slippage: slippage, Impact: impact})
}

func (l *Lab222C5) SellFill(price, qty float64, c Lab222C5Costs) (*Lab222C5TradeResult, error) {
	if !c.valid(price, qty) || qty > l.position {
		return nil, errors.New("invalid sale")
	}
	c = c.explicit()
	fraction := qty / l.position
	entry := l.entry.scaled(fraction)
	funding := l.funding * fraction
	cash := l.cash + price*qty - c.total()
	pnl := (price-l.average)*qty - entry.total() - c.total() - funding
	if !Lab222C5Finite(cash, pnl) {
		return nil, errors.New("nonfinite sale")
	}
	tr := &Lab222C5TradeResult{EntryPrice: l.average, ExitPrice: price, Qty: qty, EntryFee: entry.Fee, ExitFee: c.Fee,
		Slippage: entry.Slippage + c.Slippage, Impact: entry.Impact + c.Impact, Spread: entry.Spread + c.Spread, Funding: funding, RealizedPNL: pnl}
	l.cash, l.position, l.entry, l.funding = cash, l.position-qty, l.entry.scaled(1-fraction), l.funding-funding
	if l.position == 0 {
		l.average = 0
	}
	return tr, nil
}

func (l *Lab222C5) ApplyFunding(periods int) (float64, error) {
	cost := l.fundingRate * float64(periods) * l.position
	if periods < 0 || !Lab222C5Finite(cost, l.cash-cost, l.funding+cost) {
		return 0, errors.New("invalid funding")
	}
	l.cash -= cost
	l.funding += cost
	return cost, nil
}
func (l *Lab222C5) Equity(mark float64) (float64, error) {
	value := l.cash + mark*l.position
	if mark <= 0 || !Lab222C5Finite(value) {
		return 0, errors.New("invalid mark")
	}
	return value, nil
}
func (l *Lab222C5) CurrentCash() float64     { return l.cash }
func (l *Lab222C5) CurrentPosition() float64 { return l.position }
