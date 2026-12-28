package strategy

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	C113MaxTrades     = 100000
	C113MaxBins       = 10000
	C113SyntheticTape = "SYNTHETIC_EXECUTION_TAPE"
	C113OHLCVOnly     = "OHLCV_ONLY"
)

// C113Config freezes the synthetic venue/session and integer price/quantity
// units before evaluation (UTC Unix milliseconds; session [Start,End)).
// InputMode distinguishes per-execution evidence from OHLCV-only summaries.
// A caller may supply an expected unique trade count, explicitly known or
// unknown. Only synthetic engineering evidence is supported; actual data
// access, provenance and E0/holdout/registry review remain separately gated.
type C113Config struct {
	SourceID, DatasetVersion, Market, PriceTickUnit, QuantityLotUnit, TimeUnit, Scope, InputMode string
	FrozenAt, SessionStart, SessionEnd, Cutoff                                                   int64
	LowerTick, UpperTickExclusive, BinWidthTicks                                                 int64
	ExpectedTradesKnown                                                                          bool
	ExpectedTrades                                                                               int
}

// C113Trade is one supplied synthetic execution (not an order/quote/bar).
// Equal event timestamps are allowed: histogram aggregation does not infer
// order between them. Availability may vary per row; only payload available
// by cutoff is consumed. Known=false denotes a caller-declared missing event, no payload.
type C113Trade struct {
	ID                                                                                string
	SourceID, DatasetVersion, Market, PriceTickUnit, QuantityLotUnit, TimeUnit, Scope string
	EventAt, AvailableAt                                                              int64
	Known                                                                             bool
	PriceTick, QuantityLots                                                           int64
}
type C113Bin struct {
	LowerTick, UpperTickExclusive int64
	QuantityLots                  int64
	TradeCount                    int
}
type C113Report struct {
	Config                                                                               C113Config
	Status, CostStatus, PerformanceStatus                                                string
	ExpectedTradesKnown                                                                  bool
	ExpectedTrades, InputRows, KnownTrades, MissingTrades, ObservedMissingRows, LateRows int
	ObservedQuantityLots                                                                 int64
	Bins                                                                                 []C113Bin
	POCKnown                                                                             bool
	POCLowerTick, POCUpperTickExclusive                                                  int64
	POCTieCount                                                                          int
	TradingPermitted                                                                     bool
}

func c113ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c113Validate(c C113Config) (int, error) {
	if c.Scope != "SYNTHETIC_ENGINEERING" || c.TimeUnit != "UTC_UNIX_MS" ||
		!c113ID(c.SourceID) || !c113ID(c.DatasetVersion) || !c113ID(c.Market) || !c113ID(c.PriceTickUnit) || !c113ID(c.QuantityLotUnit) ||
		(c.InputMode != C113SyntheticTape && c.InputMode != C113OHLCVOnly) ||
		c.FrozenAt <= 0 || c.FrozenAt > c.SessionStart || c.SessionStart <= 0 || c.SessionEnd <= c.SessionStart || c.Cutoff < c.FrozenAt ||
		c.LowerTick <= 0 || c.UpperTickExclusive <= c.LowerTick || c.BinWidthTicks <= 0 ||
		c.ExpectedTrades < 0 || c.ExpectedTrades > C113MaxTrades || (!c.ExpectedTradesKnown && c.ExpectedTrades != 0) {
		return 0, fmt.Errorf("C113 invalid frozen synthetic volume config")
	}
	span := c.UpperTickExclusive - c.LowerTick
	if span%c.BinWidthTicks != 0 || span/c.BinWidthTicks < 1 || span/c.BinWidthTicks > C113MaxBins {
		return 0, fmt.Errorf("C113 invalid grid budget/alignment")
	}
	return int(span / c.BinWidthTicks), nil
}

// CalculateC113VolumeProfile aggregates exact positive integer lots from
// unique, available synthetic trade records per frozen price bin. Unlike time
// occupancy, it never treats the time elapsed, quote, OHLCV close or a bar's
// high-low range as volume at a price. OHLCV-only input returns UNKNOWN and
// NO bins. Incomplete tape may expose observed volume with explicit unknown
// coverage, but no full-session POC. Ties use the lower price bin. This is
// descriptive evidence only: no orders or actual fills are generated, no
// returns, fees/funding/slippage, causal claim, or strategy promotion.
// InputRows counts only cutoff-visible rows, and LateRows is retained as a
// legacy field (zero): unseen future arrivals cannot be counted in a historical
// decision report. The physical input cap is independent of the frozen census.
func CalculateC113VolumeProfile(c C113Config, trades []C113Trade) (C113Report, error) {
	var zero C113Report
	nb, e := c113Validate(c)
	if e != nil {
		return zero, e
	}
	r := C113Report{Config: c, Status: "UNKNOWN_INCOMPLETE_TAPE", CostStatus: "NOT_EVALUATED_NO_SIMULATED_TRADES", PerformanceStatus: "UNKNOWN_NO_EXECUTION", ExpectedTradesKnown: c.ExpectedTradesKnown, ExpectedTrades: c.ExpectedTrades, InputRows: 0}
	if len(trades) > C113MaxTrades {
		return zero, fmt.Errorf("C113 trade row budget")
	}
	if c.InputMode == C113OHLCVOnly {
		visible := 0
		for _, x := range trades {
			if x.AvailableAt <= c.Cutoff && (x.Known || x.EventAt <= c.Cutoff) {
				visible++
			}
		}
		if visible != 0 || c.ExpectedTradesKnown {
			return zero, fmt.Errorf("C113 OHLCV cannot provide exact trade evidence/count")
		}
		r.Status = "UNKNOWN_OHLCV_NO_PRICE_LEVEL_TRADES"
		return r, nil
	}
	r.Bins = make([]C113Bin, nb)
	for i := range r.Bins {
		lo := c.LowerTick + int64(i)*c.BinWidthTicks
		r.Bins[i] = C113Bin{LowerTick: lo, UpperTickExclusive: lo + c.BinWidthTicks}
	}
	seen := make(map[string]bool, len(trades))
	var lastEvent int64
	for _, x := range trades {
		// Filter the receipt envelope before order, identity, count or payload checks.
		if x.AvailableAt > c.Cutoff || !x.Known && x.EventAt > c.Cutoff {
			continue
		}
		if c.ExpectedTradesKnown && r.InputRows >= c.ExpectedTrades {
			return zero, fmt.Errorf("C113 visible row exceeds expected count")
		}
		if x.EventAt < c.SessionStart || x.EventAt >= c.SessionEnd || (r.InputRows > 0 && x.EventAt < lastEvent) {
			return zero, fmt.Errorf("C113 event outside session or unordered at row %d", r.InputRows)
		}
		lastEvent = x.EventAt
		r.InputRows++
		if !x.Known {
			if x.ID != "" || x.AvailableAt != 0 || x.PriceTick != 0 || x.QuantityLots != 0 {
				return zero, fmt.Errorf("C113 missing row carries payload")
			}
			r.ObservedMissingRows++
			continue
		}
		if x.AvailableAt < x.EventAt {
			return zero, fmt.Errorf("C113 availability before event")
		}
		if x.SourceID != c.SourceID || x.DatasetVersion != c.DatasetVersion || x.Market != c.Market || x.PriceTickUnit != c.PriceTickUnit || x.QuantityLotUnit != c.QuantityLotUnit || x.TimeUnit != c.TimeUnit || x.Scope != c.Scope {
			return zero, fmt.Errorf("C113 execution identity/unit mismatch at row %d", r.InputRows-1)
		}
		if !c113ID(x.ID) || seen[x.ID] || x.PriceTick < c.LowerTick || x.PriceTick >= c.UpperTickExclusive || x.QuantityLots <= 0 {
			return zero, fmt.Errorf("C113 invalid execution, duplicate ID, or units/grid mismatch at row %d", r.InputRows-1)
		}
		if x.QuantityLots > math.MaxInt64-r.ObservedQuantityLots {
			return zero, fmt.Errorf("C113 quantity sum overflow")
		}
		seen[x.ID] = true
		k := int((x.PriceTick - c.LowerTick) / c.BinWidthTicks)
		r.Bins[k].QuantityLots += x.QuantityLots
		r.Bins[k].TradeCount++
		r.ObservedQuantityLots += x.QuantityLots
		r.KnownTrades++
	}
	if c.ExpectedTradesKnown {
		r.MissingTrades = c.ExpectedTrades - r.KnownTrades
	}
	if !c.ExpectedTradesKnown || r.MissingTrades != 0 || c.Cutoff < c.SessionEnd {
		return r, nil
	}
	if r.ObservedQuantityLots == 0 {
		r.Status = "EMPTY_CONFIRMED_SYNTHETIC_TAPE"
		return r, nil
	}
	r.Status = "COMPLETE_SYNTHETIC_VOLUME_PROFILE"
	poc := 0
	for i := 1; i < nb; i++ {
		if r.Bins[i].QuantityLots > r.Bins[poc].QuantityLots {
			poc = i
		}
	}
	for _, b := range r.Bins {
		if b.QuantityLots == r.Bins[poc].QuantityLots {
			r.POCTieCount++
		}
	}
	r.POCKnown = true
	r.POCLowerTick, r.POCUpperTickExclusive = r.Bins[poc].LowerTick, r.Bins[poc].UpperTickExclusive
	return r, nil
}
