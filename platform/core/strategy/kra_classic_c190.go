package strategy

import (
	"errors"
	"strings"
)

const c190MaxPaths = 256
const c190MaxMarks = 128
const c190MaxUnit int64 = 1000000000
const c190MaxQty int64 = 1000
const (
	C190Filled  = "SYNTHETIC_FILL"
	C190NoFill  = "NO_FILL"
	C190Unknown = "UNKNOWN"
	C190Closed  = "CLOSED_SYNTHETIC"
	C190Open    = "OPEN_UNCLOSED"
)

type C190Identity struct{ DatasetVersion, Partition, Instrument, Venue, MarkSource, ExecutionModel, MoneyUnit string }

// All price ticks are quote-money atoms per one synthetic quantity unit;
// contract multiplier fixed to one, no leverage, no actual exchange sizing.
type C190Path struct {
	ID                                                         string
	Side                                                       int
	EntryAt, EntryPrice, EntryFeePerUnit, EntrySlippagePerUnit int64
	ExpectedAt                                                 []int64
}
type C190Plan struct {
	Identity                                                                         C190Identity
	FrozenAt, Cutoff, Quantity, PartialQuantity, TakeProfitTicks, TrailDistanceTicks int64
	Paths                                                                            []C190Path
}
type C190Mark struct {
	Identity                               C190Identity
	PathID                                 string
	At, AvailableAt, PriceTicks            int64
	Known                                  bool
	FundingKnown                           bool
	FundingPerUnit                         int64  // interval since previous expected observation/entry; signed cost
	ExecutionStatus                        string // explicit synthetic receipt for this mark
	FillPrice, FeePerUnit, SlippagePerUnit int64
}
type C190PathResult struct {
	PathID, Variant, Status                           string
	Expected, Inspected, Unexamined, Missing, NoFills int
	ClosedQty, OpenQty                                int64
	Gross, Fees, Slippage, Funding, KnownCashNet      int64
	TerminalAt, TerminalKnownAt                       int64 // retrospective end/exit and actual known time; OPEN end is not an exit
	TotalKnown                                        bool
	Net, MarkToMarketDrawdown                         int64 // only when fully closed with complete causal prefix
}
type C190Distribution struct {
	Variant                                   string
	Expected, Closed, Unknown, Open, Negative int
	KnownNetSum, WorstKnownNet                int64
	Complete                                  bool
}
type C190Pair struct {
	Variant                      string
	Expected, Matched, Unmatched int
	MatchedNetDelta              int64
	Complete                     bool
}
type C190Report struct {
	Identity                                                                         C190Identity
	Scope                                                                            string
	FrozenAt, Cutoff, Quantity, PartialQuantity, TakeProfitTicks, TrailDistanceTicks int64
	ExpectedPaths                                                                    int
	Results                                                                          []C190PathResult
	Distributions                                                                    []C190Distribution
	Pairs                                                                            []C190Pair
}

func c190ID(s string) bool         { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c190Nonnegative(v int64) bool { return v >= 0 && v <= c190MaxUnit }

type c190Key struct {
	ID string
	At int64
}

// C190CompareExits compares three explicit synthetic execution hypotheses:
// full take-profit, partial take-profit with remainder held to fixed terminal,
// and activated trailing exit. Trigger observations can only act at the next
// scheduled receipt, never the same close. A no-fill retries pending quantity
// at the next frozen receipt; terminal no-fill stays open, never realized PnL.
// Complete fixed terminal close uses its explicit predeclared receipt even
// without an earlier trigger. No market order or live risk-setting output.
func C190CompareExits(p C190Plan, marks []C190Mark) (C190Report, error) {
	fail := func() (C190Report, error) { return C190Report{}, errors.New("invalid frozen C190 exit comparison") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.MarkSource, id.ExecutionModel, id.MoneyUnit} {
		if !c190ID(s) {
			return fail()
		}
	}
	if (id.Partition != "SYNTHETIC" && id.Partition != "OFFLINE_DEVELOPMENT") || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Quantity <= 1 || p.Quantity > c190MaxQty || p.PartialQuantity <= 0 || p.PartialQuantity >= p.Quantity || p.TakeProfitTicks <= 0 || p.TakeProfitTicks > c190MaxUnit || p.TrailDistanceTicks <= 0 || p.TrailDistanceTicks > c190MaxUnit || len(p.Paths) == 0 || len(p.Paths) > c190MaxPaths || len(marks) > len(p.Paths)*c190MaxMarks {
		return fail()
	}
	paths := map[string]C190Path{}
	expected := map[c190Key]bool{}
	for _, v := range p.Paths {
		if !c190ID(v.ID) || v.EntryAt < p.FrozenAt || v.EntryPrice <= 0 || v.EntryPrice > c190MaxUnit || !c190Nonnegative(v.EntryFeePerUnit) || !c190Nonnegative(v.EntrySlippagePerUnit) || (v.Side != 1 && v.Side != -1) || len(v.ExpectedAt) == 0 || len(v.ExpectedAt) > c190MaxMarks {
			return fail()
		}
		if _, ok := paths[v.ID]; ok {
			return fail()
		}
		paths[v.ID] = v
		prev := v.EntryAt
		for _, at := range v.ExpectedAt {
			if at <= prev {
				return fail()
			}
			prev = at
			expected[c190Key{v.ID, at}] = true
		}
	}
	by := map[c190Key]C190Mark{}
	for _, m := range marks {
		k := c190Key{m.PathID, m.At}
		if m.Identity != id || !expected[k] {
			return fail()
		}
		if _, ok := by[k]; ok {
			return fail()
		}
		if m.Known {
			if m.AvailableAt < m.At || m.PriceTicks <= 0 || m.PriceTicks > c190MaxUnit {
				return fail()
			}
		} else if m.AvailableAt != 0 || m.PriceTicks != 0 || m.FundingKnown || m.ExecutionStatus != C190Unknown {
			return fail()
		}
		if m.FundingPerUnit < -c190MaxUnit || m.FundingPerUnit > c190MaxUnit || (!m.FundingKnown && m.FundingPerUnit != 0) || !c190Nonnegative(m.FeePerUnit) || !c190Nonnegative(m.SlippagePerUnit) {
			return fail()
		}
		switch m.ExecutionStatus {
		case C190Filled:
			if m.FillPrice <= 0 || m.FillPrice > c190MaxUnit {
				return fail()
			}
		case C190NoFill, C190Unknown:
			if m.FillPrice != 0 || m.FeePerUnit != 0 || m.SlippagePerUnit != 0 {
				return fail()
			}
		default:
			return fail()
		}
		by[k] = m
	}
	names := []string{"FULL", "PARTIAL_HOLD", "TRAILING"}
	out := C190Report{Identity: id, Scope: "SYNTHETIC_NEXT_RECEIPT_EXECUTION_NOT_REALIZED_MARKET_RETURN", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Quantity: p.Quantity, PartialQuantity: p.PartialQuantity, TakeProfitTicks: p.TakeProfitTicks, TrailDistanceTicks: p.TrailDistanceTicks, ExpectedPaths: len(p.Paths)}
	for i, n := range names {
		out.Distributions = append(out.Distributions, C190Distribution{Variant: n, Expected: len(p.Paths)})
		if i > 0 {
			out.Pairs = append(out.Pairs, C190Pair{Variant: n, Expected: len(p.Paths)})
		}
	}
	evaluate := func(path C190Path, variant int) C190PathResult {
		r := C190PathResult{PathID: path.ID, Variant: names[variant], Status: C190Unknown, Expected: len(path.ExpectedAt), Unexamined: len(path.ExpectedAt), OpenQty: p.Quantity}
		if path.EntryAt > p.Cutoff {
			return r
		}
		r.Fees = path.EntryFeePerUnit * p.Quantity
		r.Slippage = path.EntrySlippagePerUnit * p.Quantity
		r.KnownCashNet = -r.Fees - r.Slippage
		var pending, peakMove, peakEquity, dd int64
		dd = -r.KnownCashNet
		armed, partialTriggered := false, false
		knownAt := path.EntryAt
		for i, at := range path.ExpectedAt {
			r.Inspected++
			r.Unexamined = r.Expected - r.Inspected
			m, ok := by[c190Key{path.ID, at}]
			final := i == len(path.ExpectedAt)-1
			if !ok || !m.Known || !m.FundingKnown || m.AvailableAt > p.Cutoff || (!final && m.AvailableAt >= path.ExpectedAt[i+1]) {
				r.Missing++
				return r
			}
			if m.AvailableAt > knownAt {
				knownAt = m.AvailableAt
			}
			r.Funding += m.FundingPerUnit * r.OpenQty
			qty := pending
			if final {
				qty = r.OpenQty
			}
			if qty > 0 {
				if m.ExecutionStatus == C190Unknown {
					r.Missing++
					r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
					return r
				}
				if m.ExecutionStatus == C190NoFill {
					r.NoFills++
				} else {
					r.Gross += int64(path.Side) * (m.FillPrice - path.EntryPrice) * qty
					r.Fees += m.FeePerUnit * qty
					r.Slippage += m.SlippagePerUnit * qty
					r.OpenQty -= qty
					r.ClosedQty += qty
					pending = 0
				}
			}
			r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
			equity := r.KnownCashNet + int64(path.Side)*(m.PriceTicks-path.EntryPrice)*r.OpenQty
			if equity > peakEquity {
				peakEquity = equity
			}
			if peakEquity-equity > dd {
				dd = peakEquity - equity
			}
			if r.OpenQty == 0 {
				r.Status = C190Closed
				r.TotalKnown = true
				r.Net = r.KnownCashNet
				r.MarkToMarketDrawdown = dd
				r.TerminalAt = at
				r.TerminalKnownAt = knownAt
				return r
			}
			if final {
				r.Status = C190Open
				r.TerminalAt = at
				r.TerminalKnownAt = knownAt
				return r
			}
			if pending > 0 {
				continue
			}
			move := int64(path.Side) * (m.PriceTicks - path.EntryPrice)
			switch variant {
			case 0:
				if move >= p.TakeProfitTicks {
					pending = r.OpenQty
				}
			case 1:
				if !partialTriggered && move >= p.TakeProfitTicks {
					pending = p.PartialQuantity
					partialTriggered = true
				}
			case 2:
				if !armed && move >= p.TakeProfitTicks {
					armed = true
					peakMove = move
				}
				if armed {
					if move > peakMove {
						peakMove = move
					}
					if peakMove-move >= p.TrailDistanceTicks {
						pending = r.OpenQty
					}
				}
			}
		}
		return r
	}
	for _, path := range p.Paths {
		var row [3]C190PathResult
		for i := range row {
			v := evaluate(path, i)
			row[i] = v
			out.Results = append(out.Results, v)
			d := &out.Distributions[i]
			if v.TotalKnown {
				d.Closed++
				d.KnownNetSum += v.Net
				if d.Closed == 1 || v.Net < d.WorstKnownNet {
					d.WorstKnownNet = v.Net
				}
				if v.Net < 0 {
					d.Negative++
				}
			} else if v.Status == C190Open {
				d.Open++
			} else {
				d.Unknown++
			}
		}
		for i := 1; i < 3; i++ {
			v := &out.Pairs[i-1]
			if row[0].TotalKnown && row[i].TotalKnown {
				v.Matched++
				v.MatchedNetDelta += row[i].Net - row[0].Net
			} else {
				v.Unmatched++
			}
		}
	}
	for i := range out.Distributions {
		out.Distributions[i].Complete = out.Distributions[i].Closed == len(p.Paths)
	}
	for i := range out.Pairs {
		out.Pairs[i].Complete = out.Pairs[i].Unmatched == 0
	}
	return out, nil
}
