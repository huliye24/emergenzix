package strategy

import (
	"errors"
	"math/big"
	"sort"
	"strings"
)

const C209Max = 2048

type C209Identity struct{ Scope, Dataset, Version, Underlying, Venue, Source, ContractType, PriceUnit, QuantityUnit, MoneyUnit, TimeUnit string }
type C209Case struct {
	ID, ContractID, Kind                                      string
	EntryAt, ReviewAt, ExpiryAt, Strike, Quantity, CostPerLot int64
}
type C209Plan struct {
	Identity                 C209Identity
	FrozenAt, Cutoff, DeepBP int64
	Cases                    []C209Case
}
type C209Receipt struct {
	Identity                             C209Identity
	CaseID, ContractID, Role             string
	At, AvailableAt, Underlying, Premium int64
	Known                                bool
	Kind                                 string
	Strike, ExpiryAt                     int64
}
type C209Row struct {
	ID, Status                                                           string
	EntryKnown, Deep, ReviewKnown, SettlementKnown, Worthless            bool
	EntryExtrinsic, ReviewExtrinsic, ExtrinsicLoss, Payoff, Net, NoTrade int64
}
type C209Report struct {
	Plan                                                                                                                  C209Plan
	Expected, Eligible, Ineligible, UnknownEntry, Settled, UnknownSettlement, Worthless, ExtrinsicKnown, Profitable, Loss int
	BestNet, WorstNet, NetSum, RightTailP95, LeftTailP05                                                                  int64
	WorthlessFraction, MeanNet                                                                                            string
	SummaryKnown                                                                                                          bool
	Rows                                                                                                                  []C209Row
	Status, Economics                                                                                                     string
	TradingPermitted, ActualVerified                                                                                      bool
}

func c209token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c209intrinsic(kind string, s, k int64) int64 {
	d := s - k
	if kind == "PUT" {
		d = -d
	}
	if d < 0 {
		return 0
	}
	return d
}

// Synthetic dated European cash-settled long contract, one unit per lot and
// no exercise before expiry; declared premium >= intrinsic (abstract no-carry
// fixture convention). Extrinsic change is descriptive, NOT isolated theta.
// Zero-payoff fraction is a sample count, not a market ruin probability.
// No option pricing model, perpetual proxy, account, order or realized return.
func C209Audit(p C209Plan, receipts []C209Receipt) (C209Report, error) {
	bad := func() (C209Report, error) {
		return C209Report{}, errors.New("invalid C209 synthetic dated option evidence")
	}
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.ContractType != "EUROPEAN_CASH_SETTLED_OPTION" || id.PriceUnit != "QUOTE_ATOMS_PER_LOT" || id.QuantityUnit != "LOTS" || id.MoneyUnit != "QUOTE_ATOMS" || id.TimeUnit != "UTC-ms" || !c209token(id.Dataset) || !c209token(id.Version) || !c209token(id.Underlying) || !c209token(id.Venue) || !c209token(id.Source) || p.FrozenAt < 0 || p.Cutoff < p.FrozenAt || p.DeepBP < 1 || p.DeepBP >= 10000 || len(p.Cases) < 1 || len(p.Cases) > C209Max || len(receipts) > 6*C209Max {
		return bad()
	}
	expected := map[string]C209Case{}
	contracts := map[string]bool{}
	for _, c := range p.Cases {
		if !c209token(c.ID) || !c209token(c.ContractID) || contracts[c.ContractID] || (c.Kind != "CALL" && c.Kind != "PUT") || c.EntryAt <= p.FrozenAt || c.ReviewAt <= c.EntryAt || c.ExpiryAt <= c.ReviewAt || c.Strike < 1 || c.Strike > 1000000000 || c.Quantity < 1 || c.Quantity > 1000000 || c.CostPerLot < 0 || c.CostPerLot > 1000000000 {
			return bad()
		}
		if _, ok := expected[c.ID]; ok {
			return bad()
		}
		expected[c.ID] = c
		contracts[c.ContractID] = true
	}
	type key struct{ ID, Role string }
	by := map[key]C209Receipt{}
	type shared struct{ Underlying int64 }
	world := map[int64]shared{}
	for _, v := range receipts {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if (v.Role == "ENTRY" || v.Role == "REVIEW") && v.AvailableAt > v.At {
			continue
		}
		if !c209token(v.CaseID) {
			return bad()
		}
		c, ok := expected[v.CaseID]
		if !ok {
			return bad()
		}
		at := c.EntryAt
		switch v.Role {
		case "ENTRY":
		case "REVIEW":
			at = c.ReviewAt
		case "SETTLEMENT":
			at = c.ExpiryAt
		default:
			return bad()
		}
		if v.Role != "SETTLEMENT" && v.AvailableAt > at {
			continue
		}
		if v.Identity != id || v.ContractID != c.ContractID || v.Kind != c.Kind || v.Strike != c.Strike || v.ExpiryAt != c.ExpiryAt || v.At != at {
			return bad()
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.Underlying != 0 || v.Premium != 0 {
				return bad()
			}
			continue
		}
		if v.AvailableAt < at || v.Underlying < 0 || v.Underlying > 1000000000 || v.Premium < 0 || v.Premium > 1000000000 {
			return bad()
		}
		if v.Role == "SETTLEMENT" {
			if v.Premium != 0 {
				return bad()
			}
		} else if v.Underlying == 0 || v.Premium < c209intrinsic(c.Kind, v.Underlying, c.Strike) || (v.Role == "ENTRY" && v.Premium == 0) {
			return bad()
		}
		k := key{v.CaseID, v.Role}
		if _, ok := by[k]; ok {
			return bad()
		}
		if old, ok := world[at]; ok && old.Underlying != v.Underlying {
			return bad()
		}
		world[at] = shared{v.Underlying}
		by[k] = v
	}
	r := C209Report{Plan: p, Expected: len(p.Cases), Status: "SYNTHETIC_SAMPLE_ONLY", Economics: "UNKNOWN_ACTUAL_EXECUTION_OUTCOME_PROBABILITY"}
	r.Plan.Cases = append([]C209Case(nil), p.Cases...)
	nets := make([]int64, 0, len(p.Cases))
	for _, c := range p.Cases {
		q := C209Row{ID: c.ID, Status: "UNKNOWN_ENTRY"}
		e, ok := by[key{c.ID, "ENTRY"}]
		if !ok {
			r.UnknownEntry++
			r.Rows = append(r.Rows, q)
			continue
		}
		q.EntryKnown = true
		distance := c.Strike - e.Underlying
		if c.Kind == "PUT" {
			distance = -distance
		}
		if distance*10000 < e.Underlying*p.DeepBP {
			q.Status = "NOT_DEEP_OTM"
			r.Ineligible++
			r.Rows = append(r.Rows, q)
			continue
		}
		q.Deep = true
		r.Eligible++
		q.EntryExtrinsic = e.Premium - c209intrinsic(c.Kind, e.Underlying, c.Strike)
		if v, ok := by[key{c.ID, "REVIEW"}]; ok {
			q.ReviewKnown = true
			q.ReviewExtrinsic = v.Premium - c209intrinsic(c.Kind, v.Underlying, c.Strike)
			q.ExtrinsicLoss = q.EntryExtrinsic - q.ReviewExtrinsic
			r.ExtrinsicKnown++
		}
		v, ok := by[key{c.ID, "SETTLEMENT"}]
		if !ok {
			q.Status = "UNKNOWN_SETTLEMENT"
			r.UnknownSettlement++
			r.Rows = append(r.Rows, q)
			continue
		}
		q.SettlementKnown = true
		q.Status = "SYNTHETIC_SETTLED"
		q.Payoff = c209intrinsic(c.Kind, v.Underlying, c.Strike) * c.Quantity
		q.Worthless = q.Payoff == 0
		if q.Worthless {
			r.Worthless++
		}
		q.Net = q.Payoff - (e.Premium+c.CostPerLot)*c.Quantity
		r.Settled++
		if q.Net > 0 {
			r.Profitable++
		}
		if q.Net < 0 {
			r.Loss++
		}
		if r.Settled == 1 || q.Net > r.BestNet {
			r.BestNet = q.Net
		}
		if r.Settled == 1 || q.Net < r.WorstNet {
			r.WorstNet = q.Net
		}
		r.NetSum += q.Net
		nets = append(nets, q.Net)
		r.Rows = append(r.Rows, q)
	}
	if len(nets) > 0 {
		sort.Slice(nets, func(i, j int) bool { return nets[i] < nets[j] })
		n := len(nets)
		r.RightTailP95 = nets[(n*95+99)/100-1]
		r.LeftTailP05 = nets[(n*5+99)/100-1]
		r.WorthlessFraction = big.NewRat(int64(r.Worthless), int64(n)).RatString()
		r.MeanNet = big.NewRat(r.NetSum, int64(n)).RatString()
	}
	r.SummaryKnown = r.Eligible > 0 && r.UnknownEntry == 0 && r.UnknownSettlement == 0
	return r, nil
}
