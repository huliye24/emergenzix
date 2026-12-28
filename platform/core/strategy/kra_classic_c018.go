package strategy

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"strings"
	"time"
)

// Legacy Bar adapter has no inventory or L2 evidence and cannot produce
// an admissible entry. It is deliberately inert even for a valid bar.
type T900x333KRAClassicC018 struct{}

func T900x333NewKRAClassicC018() *T900x333KRAClassicC018 { return &T900x333KRAClassicC018{} }
func (k *T900x333KRAClassicC018) ID() string             { return "kra_classic_c018" }
func (k *T900x333KRAClassicC018) Version() int           { return 1 }
func (k *T900x333KRAClassicC018) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: ctx.Instrument, Side: domain.Flat, Reason: "UNKNOWN_L2_INVENTORY"}}
}

const (
	C018MaxRows          = 1024
	C018MaxPriceTicks    = 1000000
	C018MaxLots          = 1000
	C018MaxInventoryLots = 1024 * C018MaxLots
	C018MoneyScale       = 10000
)

// C018SyntheticConfig is an explicit fixed synthetic hypothesis, not the
// calibrated Avellaneda–Stoikov optimal quote model. One lot is a caller
// frozen quantity; prices are integer quote ticks per lot. All money
// outputs are integer 1/10000 tick-lot units, exact including fee bps.
// Compare one capped-inventory policy against same-size uncapped baseline.
// No actual market input, execution, margin feasibility or orders.
type C018SyntheticConfig struct {
	FixtureID                           string
	ExpectedRows                        int
	QuoteLots, InventoryCapLots, FeeBPS int64
	Cutoff                              time.Time
}

// Each complete event is one post-decision synthetic demand receipt against
// a known bid/ask snapshot, with a subsequent mark. Side +1 means simulated
// buy at bid, -1 sell at ask. Under the explicit first-queue assumption,
// replayable matched size is min(policy capacity, displayed depth, demand).
// These are hypothetical matches, not inferred real fills. Complete=false
// means unknown evidence and prevents all path accounting. Its payload is
// ignored as untrusted (including side, price, and timestamps); no field of
// such a row may establish evidence or contribute metrics.
type C018SyntheticEvent struct {
	Complete                                                          bool
	BookTime, BookAvailableAt, Decision                               time.Time
	EventTime, EventAvailableAt, MarkTime, MarkAvailableAt            time.Time
	BidTicks, AskTicks, BidLots, AskLots, Side, DemandLots, MarkTicks int64
}
type C018SyntheticStep struct {
	CapacityLots, MatchedLots, InventoryLots int64
	Commission, Markout, Cash, Equity        int64
}
type C018SyntheticPath struct {
	Steps                                                                                                 []C018SyntheticStep
	FilledEvents, NoFillEvents, PartialEvents, CappedEvents                                               int
	TotalLots, Commission, AdverseMarkouts, EndingInventory, NetEquityChange, MaxDrawdown, WorstStepDelta int64
}
type C018SyntheticResult struct {
	Status                      string
	Defined                     bool
	Expected, Complete, Missing int
	Capped, Uncapped            C018SyntheticPath
	NetDifference               int64
}

func c018UTC(t time.Time) bool {
	_, off := t.Zone()
	return !t.IsZero() && off == 0 && time.Unix(0, t.UnixNano()).Equal(t)
}
func c018Min(x, y int64) int64 {
	if x < y {
		return x
	}
	return y
}
func c018Price(x int64) bool { return x > 0 && x <= C018MaxPriceTicks }
func c018Size(x int64) bool  { return x >= 0 && x <= C018MaxLots }
func C018ReplaySynthetic(cfg C018SyntheticConfig, rows []C018SyntheticEvent) (C018SyntheticResult, error) {
	if len(cfg.FixtureID) == 0 || len(cfg.FixtureID) > 128 || strings.TrimSpace(cfg.FixtureID) != cfg.FixtureID || cfg.ExpectedRows < 1 || cfg.ExpectedRows > C018MaxRows || len(rows) > cfg.ExpectedRows || cfg.QuoteLots < 1 || cfg.QuoteLots > C018MaxLots || cfg.InventoryCapLots < 1 || cfg.InventoryCapLots > C018MaxInventoryLots || cfg.FeeBPS < 0 || cfg.FeeBPS > 10000 || !c018UTC(cfg.Cutoff) {
		return C018SyntheticResult{}, fmt.Errorf("invalid frozen synthetic config")
	}
	result := C018SyntheticResult{Expected: cfg.ExpectedRows, Status: "UNKNOWN_MISSING_EVIDENCE"}
	var previous C018SyntheticEvent
	for _, r := range rows {
		if !r.Complete {
			continue
		} // explicitly unknown, no payload is trusted
		for _, ts := range []time.Time{r.BookTime, r.BookAvailableAt, r.Decision, r.EventTime, r.EventAvailableAt, r.MarkTime, r.MarkAvailableAt} {
			if !c018UTC(ts) {
				return C018SyntheticResult{}, fmt.Errorf("invalid UTC timestamp")
			}
		}
		if r.BookAvailableAt.Before(r.BookTime) || r.Decision.Before(r.BookAvailableAt) || !r.EventTime.After(r.Decision) || r.EventAvailableAt.Before(r.EventTime) || !r.MarkTime.After(r.EventTime) || r.MarkAvailableAt.Before(r.MarkTime) || r.MarkAvailableAt.After(cfg.Cutoff) || r.EventAvailableAt.After(cfg.Cutoff) || (result.Complete > 0 && (!r.Decision.After(previous.Decision) || r.Decision.Before(previous.MarkAvailableAt) || r.Decision.Before(previous.EventAvailableAt))) {
			return C018SyntheticResult{}, fmt.Errorf("noncausal synthetic event chronology")
		}
		if !c018Price(r.BidTicks) || !c018Price(r.AskTicks) || r.BidTicks >= r.AskTicks || !c018Price(r.MarkTicks) || !c018Size(r.BidLots) || !c018Size(r.AskLots) || !c018Size(r.DemandLots) || (r.Side != 1 && r.Side != -1) {
			return C018SyntheticResult{}, fmt.Errorf("invalid synthetic book or demand")
		}
		result.Complete++
		previous = r
	}
	result.Missing = result.Expected - result.Complete
	if result.Missing != 0 {
		return result, nil
	}
	// With 1024*1000 lots, max 1e6 ticks and scale 1e4 all cumulative
	// cash/fees/markouts/equity and drawdown differences are <1e18 in int64.
	run := func(capped bool) C018SyntheticPath {
		p := C018SyntheticPath{Steps: make([]C018SyntheticStep, 0, len(rows))}
		var inv, cash, peak, prev int64
		for i, r := range rows {
			cap := cfg.QuoteLots
			if capped {
				cap = c018Min(cap, cfg.InventoryCapLots-r.Side*inv)
			}
			if cap < cfg.QuoteLots {
				p.CappedEvents++
			}
			price, depth := r.BidTicks, r.BidLots
			if r.Side < 0 {
				price, depth = r.AskTicks, r.AskLots
			}
			q := c018Min(c018Min(cap, depth), r.DemandLots)
			if q == 0 {
				p.NoFillEvents++
			} else {
				p.FilledEvents++
				if q < cap {
					p.PartialEvents++
				}
			}
			fee := price * q * cfg.FeeBPS
			markout := r.Side * (r.MarkTicks - price) * q * C018MoneyScale
			if markout < 0 {
				p.AdverseMarkouts += markout
			}
			inv += r.Side * q
			cash -= r.Side*price*q*C018MoneyScale + fee
			equity := cash + inv*r.MarkTicks*C018MoneyScale
			if equity > peak {
				peak = equity
			}
			if dd := peak - equity; dd > p.MaxDrawdown {
				p.MaxDrawdown = dd
			}
			if d := equity - prev; i == 0 || d < p.WorstStepDelta {
				p.WorstStepDelta = d
			}
			prev = equity
			p.TotalLots += q
			p.Commission += fee
			p.Steps = append(p.Steps, C018SyntheticStep{cap, q, inv, fee, markout, cash, equity})
		}
		p.EndingInventory = inv
		p.NetEquityChange = prev
		return p
	}
	result.Capped = run(true)
	result.Uncapped = run(false)
	result.NetDifference = result.Capped.NetEquityChange - result.Uncapped.NetEquityChange
	result.Defined = true
	result.Status = "DEFINED_SYNTHETIC_ONLY"
	return result, nil
}
