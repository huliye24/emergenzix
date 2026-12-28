package strategy

import (
	"errors"
	"math"
)

const (
	KRAC102KRAClassicC102Trade      = "trade"
	KRAC102KRAClassicC102Deposit    = "deposit"
	KRAC102KRAClassicC102Withdrawal = "withdrawal"
	KRAC102KRAClassicC102Funding    = "funding"
	KRAC102KRAClassicC102Realized   = "realized_pnl"
	KRAC102KRAClassicC102Unrealized = "unrealized_pnl"
)

type KRAC102KRAClassicC102Record struct {
	ID       string
	Kind     string
	Amount   float64
	Verified bool
	Note     string
}

type KRAC102KRAClassicC102Result struct {
	TradePnL      float64
	Deposits      float64
	Withdrawals   float64
	Funding       float64
	RealizedPnL   float64
	UnrealizedPnL float64
	Unknown       int
	Status        string
	Reasons       []string
}

// KRAClassicC102Audit keeps verified accounting categories separate and never
// fabricates a value for an unverified record.
func KRAC102KRAClassicC102Audit(records []KRAC102KRAClassicC102Record) (KRAC102KRAClassicC102Result, error) {
	out := KRAC102KRAClassicC102Result{Status: "OK"}
	if len(records) > 100000 {
		return out, errors.New("too many records")
	}
	seen := map[string]bool{}
	for _, r := range records {
		if r.ID == "" || seen[r.ID] || math.IsNaN(r.Amount) || math.IsInf(r.Amount, 0) {
			return out, errors.New("invalid or duplicate record")
		}
		seen[r.ID] = true
		switch r.Kind {
		case KRAC102KRAClassicC102Trade, KRAC102KRAClassicC102Deposit, KRAC102KRAClassicC102Withdrawal,
			KRAC102KRAClassicC102Funding, KRAC102KRAClassicC102Realized, KRAC102KRAClassicC102Unrealized:
		default:
			return out, errors.New("unknown accounting kind")
		}
		if !r.Verified {
			out.Unknown++
			out.Reasons = append(out.Reasons, "UNKNOWN:"+r.ID)
			continue
		}
		switch r.Kind {
		case KRAC102KRAClassicC102Trade:
			out.TradePnL += r.Amount
		case KRAC102KRAClassicC102Deposit:
			out.Deposits += r.Amount
		case KRAC102KRAClassicC102Withdrawal:
			out.Withdrawals += r.Amount
		case KRAC102KRAClassicC102Funding:
			out.Funding += r.Amount
		case KRAC102KRAClassicC102Realized:
			out.RealizedPnL += r.Amount
		case KRAC102KRAClassicC102Unrealized:
			out.UnrealizedPnL += r.Amount
		}
	}
	if out.Unknown > 0 {
		out.Status = "UNKNOWN"
	}
	return out, nil
}
