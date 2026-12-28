package strategy

import (
	"fmt"
	"strings"
)

const c191MaxTrades = 1000
const c191MaxMarks = 100000
const c191MaxPrice int64 = 1000000000
const c191MaxQty int64 = 1000000
const c191MaxCash int64 = 1000000000000000

// C191Position freezes one hypothetical, isolated position in a synthetic
// integer minor currency unit. Side +/-1 is long/short. Quantity is positive
// instrument units, price is minor currency units per unit. Margin and
// Maintenance are caller-defined hypothetical cash; no exchange model or
// production margin/force-liquidation threshold is implied. Round-trip costs
// (fee, slippage and funding) are reserved at entry for conservative arithmetic.
type C191Position struct {
	Active                                                bool
	Side                                                  int
	Quantity, Margin, Maintenance, Fee, Slippage, Funding int64
}

// Frozen synthetic instrument and two independent source identities. Prices are
// cash atoms per one integer base unit; cash is ATOM, never a risk setting.
type C191Identity struct {
	Instrument, Venue, QuoteSource, EntrySource, DatasetVersion, PriceUnit, CashUnit string
}

// All times are caller-supplied UTC Unix milliseconds.
type C191Mark struct {
	At, AvailableAt, Price int64
	Known                  bool
	Identity               C191Identity
}
type C191EntryReceipt struct {
	Identity                   C191Identity
	TradeID, ReceiptID, Status string
	At, AvailableAt, Price     int64
}
type C191Trade struct {
	ID                  string
	Identity            C191Identity
	FrozenAt            int64
	Entry               C191EntryReceipt
	EntryAt, EntryPrice int64 // EntryPrice is legacy asserted observation, not an executable fill
	ExitAt              int64
	ExpectedMarkTimes   []int64    // preregistered complete event-time schedule including ExitAt
	Marks               []C191Mark // observed subset, with explicit or omitted missing marks
	Stress, Reference   C191Position
}
type C191Config struct {
	DatasetVersion, Partition, Unit string
	Cutoff                          int64
	Identity                        C191Identity
}
type C191Outcome struct {
	Known, Flat, NoFill, Liquidated bool
	Inspected                       int
	Net, Cost, WorstMarkNet         int64
	ExitEventAt, ExitKnownAt        int64 // retrospective mark event vs latest consumed availability
}
type C191Metrics struct {
	Expected, Valid, Unknown, Flat, NoFill, Liquidated, Losses, MaxConsecutiveLosses int
	Net, TotalCost, LeftTail, MaxDrawdown, WorstMarkNet                              int64
	Known                                                                            bool
}
type C191RowResult struct {
	ID                string
	Stress, Reference C191Outcome
}
type C191Report struct {
	DatasetVersion, Partition, Unit, Scope           string
	Cutoff                                           int64
	Identity                                         C191Identity
	Stress, Reference, PairedStress, PairedReference C191Metrics
	PairedValid, PairedUnknown                       int
	PairedNetDifference                              int64
	DifferenceKnown                                  bool
	Rows                                             []C191RowResult
}

func c191ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func c191IdentityValid(i C191Identity, c C191Config) bool {
	return c191ID(i.Instrument) && c191ID(i.Venue) && c191ID(i.QuoteSource) && c191ID(i.EntrySource) && i.QuoteSource != i.EntrySource && i.DatasetVersion == c.DatasetVersion && i.PriceUnit == "ATOMS_PER_BASE_UNIT" && i.CashUnit == "ATOM" && c.Unit == i.CashUnit
}
func c191Cost(p C191Position) int64 { return p.Fee + p.Slippage + p.Funding }
func c191ValidPosition(p C191Position) bool {
	if !p.Active {
		return p == (C191Position{})
	}
	if (p.Side != 1 && p.Side != -1) || p.Quantity <= 0 || p.Quantity > c191MaxQty || p.Margin <= 0 || p.Margin > c191MaxCash || p.Maintenance < 0 || p.Maintenance >= p.Margin {
		return false
	}
	for _, v := range []int64{p.Fee, p.Slippage, p.Funding} {
		if v < 0 || v > c191MaxCash {
			return false
		}
	}
	// Starting equity after reserved round-trip costs must exceed maintenance.
	return c191Cost(p) < p.Margin-p.Maintenance
}
func c191Run(t C191Trade, p C191Position) C191Outcome {
	if !p.Active {
		return C191Outcome{Known: true, Flat: true}
	}
	if t.Entry.Status == "" {
		return C191Outcome{}
	}
	if t.Entry.Status == "NO_FILL" {
		return C191Outcome{Known: true, NoFill: true, ExitEventAt: t.EntryAt, ExitKnownAt: t.Entry.AvailableAt}
	}
	cost := c191Cost(p)
	var worst int64
	knownAt := t.Entry.AvailableAt
	j := 0
	for i, at := range t.ExpectedMarkTimes {
		// A shorter observed slice is not a shorter experiment. Missing any
		// preregistered event before terminal evidence makes the path unknown.
		if j >= len(t.Marks) || t.Marks[j].At != at || !t.Marks[j].Known {
			return C191Outcome{Inspected: i + 1}
		}
		m := t.Marks[j]
		j++
		if m.AvailableAt > knownAt {
			knownAt = m.AvailableAt
		}
		// A mark is a PnL snapshot relative to entry, never a sum of snapshots.
		net := int64(p.Side)*(m.Price-t.Entry.Price)*p.Quantity - cost
		if i == 0 || net < worst {
			worst = net
		}
		if p.Margin+net <= p.Maintenance {
			return C191Outcome{Known: true, Liquidated: true, Inspected: i + 1, Net: net, Cost: cost, WorstMarkNet: worst, ExitEventAt: at, ExitKnownAt: knownAt}
		}
		if at == t.ExitAt {
			return C191Outcome{Known: true, Inspected: i + 1, Net: net, Cost: cost, WorstMarkNet: worst, ExitEventAt: at, ExitKnownAt: knownAt}
		}
	}
	return C191Outcome{}
}

type c191Accum struct {
	m           C191Metrics
	peak        int64
	consecutive int
}

func (a *c191Accum) add(o C191Outcome) {
	if !o.Known {
		a.consecutive = 0
		return
	}
	m := &a.m
	m.Valid++
	if o.Flat {
		m.Flat++
	}
	if o.NoFill {
		m.NoFill++
	}
	if o.Liquidated {
		m.Liquidated++
	}
	if o.Net < 0 {
		m.Losses++
		a.consecutive++
		if a.consecutive > m.MaxConsecutiveLosses {
			m.MaxConsecutiveLosses = a.consecutive
		}
	} else {
		a.consecutive = 0
	}
	m.Net += o.Net
	m.TotalCost += o.Cost
	if m.Valid == 1 || o.WorstMarkNet < m.WorstMarkNet {
		m.WorstMarkNet = o.WorstMarkNet
	}
	if m.Valid == 1 || o.Net < m.LeftTail {
		m.LeftTail = o.Net
	}
	if m.Net > a.peak {
		a.peak = m.Net
	}
	if dd := a.peak - m.Net; dd > m.MaxDrawdown {
		m.MaxDrawdown = dd
	}
}
func (a c191Accum) finish(n int) C191Metrics {
	m := a.m
	m.Expected = n
	m.Unknown = n - m.Valid
	m.Known = m.Valid > 0
	return m
}

// C191OfflineRisk compares preregistered stress/reference positions on the
// identical bounded synthetic price paths. Different trades have separate
// isolated margin; the aggregate is additive observed-only diagnostics, not
// a funded portfolio or production trading model. A missing pre-exit mark
// is UNKNOWN; it may conceal liquidation and breaks known loss streaks.
// ExpectedMarkTimes is a caller-frozen complete schedule; omitted and explicit
// missing marks are treated alike. ExitEventAt is the retrospective event,
// ExitKnownAt is the latest availability of all marks consumed through it.
// Future unobserved planned marks/entry receipts are omitted as of cutoff.
// Active paths require independent supplied synthetic entry evidence; no-fill
// is distinct from planned flat and missing evidence. No executable fills.
func C191OfflineRisk(c C191Config, trades []C191Trade) (C191Report, error) {
	fail := func() (C191Report, error) { return C191Report{}, fmt.Errorf("invalid C191 offline stress") }
	if !c191ID(c.DatasetVersion) || !c191IdentityValid(c.Identity, c) || (c.Partition != "SYNTHETIC" && c.Partition != "OFFLINE_DEVELOPMENT") || c.Cutoff <= 0 || len(trades) == 0 || len(trades) > c191MaxTrades {
		return fail()
	}
	total := 0
	rawTotal := 0
	receiptIDs := map[string]bool{}
	normalized := make([]C191Trade, 0, len(trades))
	ids := map[string]bool{}
	var last int64
	for _, t := range trades {
		if !c191ID(t.ID) || ids[t.ID] || t.Identity != c.Identity || t.FrozenAt < 0 || t.FrozenAt >= t.EntryAt || t.FrozenAt > c.Cutoff || t.EntryAt <= 0 || t.EntryAt < last || len(t.ExpectedMarkTimes) == 0 || len(t.ExpectedMarkTimes) > c191MaxMarks-total || len(t.Marks) > 2*c191MaxMarks-rawTotal || !c191ValidPosition(t.Stress) || !c191ValidPosition(t.Reference) {
			return fail()
		}
		ids[t.ID] = true
		total += len(t.ExpectedMarkTimes)
		rawTotal += len(t.Marks)
		prev := t.EntryAt
		for _, at := range t.ExpectedMarkTimes {
			if at <= prev {
				return fail()
			}
			prev = at
		}
		if t.ExitAt != prev {
			return fail()
		}
		// Only visible receipts may influence validation or the historical census.
		e := t.Entry
		if e.AvailableAt > c.Cutoff {
			t.Entry = C191EntryReceipt{}
		} else if e != (C191EntryReceipt{}) {
			if e.Identity != t.Identity || e.TradeID != t.ID || !c191ID(e.ReceiptID) || receiptIDs[e.ReceiptID] || e.At != t.EntryAt || e.AvailableAt < e.At {
				return fail()
			}
			receiptIDs[e.ReceiptID] = true
			switch e.Status {
			case "SYNTHETIC_MARK":
				if e.Price <= 0 || e.Price > c191MaxPrice || t.EntryPrice != 0 && t.EntryPrice != e.Price {
					return fail()
				}
			case "NO_FILL":
				if e.Price != 0 || t.EntryPrice != 0 {
					return fail()
				}
			default:
				return fail()
			}
		}
		visible := make([]C191Mark, 0, len(t.Marks))
		prev = t.EntryAt
		j := 0
		for _, m := range t.Marks {
			if m.At > c.Cutoff || m.AvailableAt > c.Cutoff {
				continue
			}
			if m.At <= prev || m.Identity != t.Identity {
				return fail()
			}
			for j < len(t.ExpectedMarkTimes) && t.ExpectedMarkTimes[j] < m.At {
				j++
			}
			if j == len(t.ExpectedMarkTimes) || t.ExpectedMarkTimes[j] != m.At {
				return fail()
			}
			j++
			if m.Known {
				if m.Price <= 0 || m.Price > c191MaxPrice || m.AvailableAt < m.At {
					return fail()
				}
			} else if m.Price != 0 || m.AvailableAt != 0 {
				return fail()
			}
			prev = m.At
			visible = append(visible, m)
		}
		t.Marks = visible
		normalized = append(normalized, t)
		last = t.ExitAt
	}
	r := C191Report{DatasetVersion: c.DatasetVersion, Partition: c.Partition, Unit: c.Unit, Cutoff: c.Cutoff, Identity: c.Identity, Scope: "SYNTHETIC_ISOLATED_MARGIN_MARK_DIAGNOSTIC_NOT_EXECUTABLE_RETURNS"}
	var s, b, ps, pb c191Accum
	for _, t := range normalized {
		a, z := c191Run(t, t.Stress), c191Run(t, t.Reference)
		r.Rows = append(r.Rows, C191RowResult{t.ID, a, z})
		s.add(a)
		b.add(z)
		if a.Known && z.Known {
			ps.add(a)
			pb.add(z)
			r.PairedValid++
		} else {
			ps.add(C191Outcome{})
			pb.add(C191Outcome{})
		}
	}
	n := len(trades)
	r.Stress = s.finish(n)
	r.Reference = b.finish(n)
	r.PairedStress = ps.finish(n)
	r.PairedReference = pb.finish(n)
	r.PairedUnknown = n - r.PairedValid
	if r.PairedValid > 0 {
		r.DifferenceKnown = true
		r.PairedNetDifference = r.PairedStress.Net - r.PairedReference.Net
	}
	return r, nil
}
