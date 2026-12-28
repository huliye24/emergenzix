package historical

import (
	"errors"
	"math/big"
	"sort"
	"strings"
)

const KRAAOAC314SideBuy = "BUY"
const KRAAOAC314SideSell = "SELL"

type KRAAOAC314EventType string

const (
	KRAAOAC314EventTrade      KRAAOAC314EventType = "TRADE"
	KRAAOAC314EventFunding    KRAAOAC314EventType = "FUNDING"
	KRAAOAC314EventSettlement KRAAOAC314EventType = "SETTLEMENT"
	KRAAOAC314EventTransfer   KRAAOAC314EventType = "TRANSFER"
)
const KRAAOAC314MaxEvents = 10000
const KRAAOAC314MaxQty int64 = 1000000000
const KRAAOAC314MaxPosition int64 = 1000000000000
const KRAAOAC314MaxPriceTicks int64 = 1000000000000
const KRAAOAC314MaxSats int64 = 1000000000000000
const KRAAOAC314MaxBits = 16384

// Synthetic, noncommercial generic inverse-contract audit. Prices and fixed
// USD multiplier are integer USD cents per BTC and USD cents per contract.
// Fees/cashflows are signed BTC satoshis, no conversion or real exchange rule
// inference. Gross settlement uses exact rational BTC (FIFO cost lots), not
// unverified historic exchange rounding; wallet receipt must match that convention.
type KRAAOAC314Plan struct {
	DatasetSHA, SourceSHA, Venue, Instrument, ContractVersion, Partition, SettlementRule string
	MultiplierTicks, Start, End, Cutoff                                                  int64
	InitialFlatKnown                                                                     bool
	WalletKnown                                                                          bool
	InitialSats, FinalSats                                                               int64
	WalletReceiptSHA                                                                     string
	ExpectedEvents                                                                       []KRAAOAC314ExpectedEvent // frozen unique census for wallet reconciliation
	EventManifestSHA                                                                     string                    // caller-supplied synthetic manifest receipt

}
type KRAAOAC314ExpectedEvent struct {
	ID   string
	Type KRAAOAC314EventType
}
type KRAAOAC314Event struct {
	ExecutionID, OrderID, Side, Venue, Instrument               string
	Qty                                                         int64
	Price                                                       float64 // deprecated legacy price, must be zero in strict audit
	Timestamp                                                   int64   // UTC event ms
	Multiplier                                                  float64 // deprecated legacy multiplier, must be zero
	Type                                                        KRAAOAC314EventType
	DatasetSHA, SourceSHA, ContractVersion, Currency, Liquidity string
	ReceiptAt, Sequence, PriceTicks                             int64 // Sequence required for event-time ties
	FeeKnown                                                    bool
	FeeSats                                                     int64 // positive fee, negative rebate
	CashflowSats                                                int64 // signed BTC funding/settlement/transfer credit
}

// Historical compatibility adapter intentionally cannot assert episodes without
// frozen contract/evidence, and cannot leak raw caller identifiers.
type KRAAOAC314Episode struct {
	StartTime, EndTime, Position int64
	EntryPrice, ExitPrice, PnL   float64
	Censored                     bool
}
type KRAAOAC314Audit struct{}

func NewKRAAOAC314Audit(_ []KRAAOAC314Event) *KRAAOAC314Audit      { return &KRAAOAC314Audit{} }
func (a *KRAAOAC314Audit) Process() map[string][]KRAAOAC314Episode { return nil }

// Counts and component amounts describe reconstruction of supplied rows.
// ObservedNetBTC is conditional on those rows; NetBTC requires complete
// event census plus receipt coverage and a closed episode.
type KRAAOAC314EpisodeResult struct {
	ObservedNetBTC                                       string
	ObservedNetKnown                                     bool
	Start, End, DurationMillis, PeakAbsQty, RemainingQty int64
	Side, Adds, Reductions, FillFragments                int
	OpenQty, ClosedQty                                   int64
	Censored                                             bool
	GrossBTC, FeesBTC, FundingBTC, NetBTC                string
	NetKnown                                             bool
}
type KRAAOAC314Report struct {
	Start, End, Cutoff                                     int64
	InputRows, ReceiptKnown                                int
	EventManifestSHA, Venue, SettlementRule, MonetaryScope string
	MultiplierTicks                                        int64
	PeriodCensusComplete, PositionPathComplete             bool
	ObservedRealizedNetBTC                                 string
	ObservedNetKnown                                       bool
	// Legacy Expected is input row count (including retransmissions); the
	// actual frozen unique census denominator is ExpectedEventCount.
	// GrossBTC, FeesBTC, FundingBTC, SettlementBTC, TransferBTC and counts
	// are observed-row components, not full period figures if census incomplete.
	Status, Scope, Empirical, WalletStatus, DatasetSHA, SourceSHA, Instrument, ContractVersion                                                                   string
	Expected, Unique, Duplicate, FillCount, KnownOrders, UnknownOrderFills, Maker, Taker, UnknownLiquidity                                                       int
	Completed, OpenEpisodes, CensoredEpisodes, Adds, Reductions, Reversals, ReceiptUnknown                                                                       int
	ClosedWins, ClosedLosses, ClosedFlat, ClosedNetUnknown, FeeKnownFills, FeeUnknownFills, MultiFillOrders, ShortDuration, DayDuration, LongDuration, TailCount int
	FinalPosition, BuyQty, SellQty, ClosedDurationMillis                                                                                                         int64
	GrossBTC, FeesBTC, FundingBTC, UnallocatedFundingBTC, SettlementBTC, TransferBTC, RealizedNetBTC, WalletDifferenceBTC, WorstClosedNetBTC, TailDecileMeanBTC  string
	NetKnown                                                                                                                                                     bool
	ExpectedEventCount, MissingEventCount, UnexpectedEventCount                                                                                                  int
	ExpectedByType, ObservedByType                                                                                                                               [4]int // TRADE,FUNDING,SETTLEMENT,TRANSFER
	EventCensusComplete                                                                                                                                          bool
	Episodes                                                                                                                                                     []KRAAOAC314EpisodeResult
}
type KRAAOAC314Lot struct{ qty, price int64 }
type KRAAOAC314Working struct {
	result               KRAAOAC314EpisodeResult
	lots                 []KRAAOAC314Lot
	head                 int
	position             int64
	gross, fees, funding big.Rat
	feesKnown            bool
}

func KRAAOAC314SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KRAAOAC314TypeIndex(t KRAAOAC314EventType) int {
	switch t {
	case KRAAOAC314EventTrade:
		return 0
	case KRAAOAC314EventFunding:
		return 1
	case KRAAOAC314EventSettlement:
		return 2
	case KRAAOAC314EventTransfer:
		return 3
	}
	return -1
}
func KRAAOAC314ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func KRAAOAC314Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
func KRAAOAC314Sign(v int64) int64 {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
func KRAAOAC314Sats(v int64) *big.Rat { return big.NewRat(v, 100000000) }
func KRAAOAC314Bound(v *big.Rat) bool {
	return v.Num().BitLen() <= KRAAOAC314MaxBits && v.Denom().BitLen() <= KRAAOAC314MaxBits
}
func KRAAOAC314Gross(q, mult, entry, exit, side int64) *big.Rat {
	// qty * USD multiplier * (1/entry-1/exit), with cents cancelling.
	d := new(big.Rat).Sub(big.NewRat(1, entry), big.NewRat(1, exit))
	d.Mul(d, new(big.Rat).SetInt(new(big.Int).Mul(big.NewInt(q), big.NewInt(mult))))
	if side < 0 {
		d.Neg(d)
	}
	return d
}
func KRAAOAC314NewEpisode(at, side int64) *KRAAOAC314Working {
	return &KRAAOAC314Working{result: KRAAOAC314EpisodeResult{Start: at, Side: int(side)}, feesKnown: true}
}
func KRAAOAC314Finish(w *KRAAOAC314Working, at int64, censored bool) KRAAOAC314EpisodeResult {
	r := w.result
	r.Censored = censored
	r.RemainingQty = w.position
	if !censored {
		r.End = at
		r.DurationMillis = at - r.Start
	}
	r.GrossBTC = w.gross.RatString()
	r.FeesBTC = w.fees.RatString()
	r.FundingBTC = w.funding.RatString()
	r.ObservedNetKnown = w.feesKnown && !censored
	if r.ObservedNetKnown {
		r.ObservedNetBTC = new(big.Rat).Sub(new(big.Rat).Add(&w.gross, &w.funding), &w.fees).RatString()
	}
	return r
}

// KRAAOAC314Reconstruct consumes one independent synthetic contract stream.
// Duplicate exact events are collapsed; conflicting execution IDs reject,
// equal event times without unique supplied sequence remain UNKNOWN. No
// inference of unfilled orders, decision intent, full equity or leverage.
// An initial flat position is required; an open terminal episode is censored.
func KRAAOAC314Reconstruct(p KRAAOAC314Plan, in []KRAAOAC314Event) (KRAAOAC314Report, error) {
	bad := KRAAOAC314Report{Status: "INVALID", Empirical: "HOLD", WalletStatus: "UNKNOWN", Scope: "SYNTHETIC_NONCOMMERCIAL_AUDIT_ONLY"}
	fail := func() (KRAAOAC314Report, error) { return bad, errors.New("invalid frozen episode audit") }
	if !KRAAOAC314SHA(p.DatasetSHA) || !KRAAOAC314SHA(p.SourceSHA) || !KRAAOAC314ID(p.Venue) || !KRAAOAC314ID(p.Instrument) || !KRAAOAC314ID(p.ContractVersion) || p.Partition != "SYNTHETIC" || p.Start <= 0 || p.End < p.Start || p.Cutoff < p.End || p.Cutoff-p.Start > 315360000000 || len(in) > KRAAOAC314MaxEvents {
		return fail()
	}
	if p.WalletKnown && (!KRAAOAC314SHA(p.WalletReceiptSHA) || p.InitialSats < 0 || p.FinalSats < 0 || p.InitialSats > KRAAOAC314MaxSats || p.FinalSats > KRAAOAC314MaxSats) || !p.WalletKnown && (p.InitialSats != 0 || p.FinalSats != 0 || p.WalletReceiptSHA != "") {
		return fail()
	}
	r := KRAAOAC314Report{Status: "UNKNOWN", Scope: bad.Scope, Empirical: "HOLD", WalletStatus: "UNKNOWN", DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, Instrument: p.Instrument, ContractVersion: p.ContractVersion, Expected: len(in), InputRows: len(in), Start: p.Start, End: p.End, Cutoff: p.Cutoff, EventManifestSHA: p.EventManifestSHA, Venue: p.Venue, SettlementRule: p.SettlementRule, MultiplierTicks: p.MultiplierTicks, MonetaryScope: "OBSERVED_ROWS_CONDITIONAL_NOT_COMPLETE_PERIOD"}
	expected := map[string]KRAAOAC314EventType{}
	if len(p.ExpectedEvents) > KRAAOAC314MaxEvents || (p.EventManifestSHA != "" && !KRAAOAC314SHA(p.EventManifestSHA)) || len(p.ExpectedEvents) > 0 && p.EventManifestSHA == "" {
		return fail()
	}
	for _, x := range p.ExpectedEvents {
		idx := KRAAOAC314TypeIndex(x.Type)
		if !KRAAOAC314ID(x.ID) || idx < 0 {
			return fail()
		}
		if _, dup := expected[x.ID]; dup {
			return fail()
		}
		expected[x.ID] = x.Type
		r.ExpectedByType[idx]++
	}
	r.ExpectedEventCount = len(expected)
	if p.Instrument != "XBTUSD" || p.SettlementRule != "INVERSE_FIFO_EXACT_USD_CENTS_BTC" || !p.InitialFlatKnown {
		return r, nil
	}
	if p.MultiplierTicks <= 0 || p.MultiplierTicks > KRAAOAC314MaxPriceTicks {
		return fail()
	}
	events := make([]KRAAOAC314Event, 0, len(in))
	seen := map[string]KRAAOAC314Event{}
	type orderIdentity struct{ side, venue, instrument, version string }
	orderIdentities := map[string]orderIdentity{}
	for _, e := range in {
		if !KRAAOAC314ID(e.ExecutionID) || e.OrderID != "" && !KRAAOAC314ID(e.OrderID) || e.DatasetSHA != p.DatasetSHA || e.SourceSHA != p.SourceSHA || e.Venue != p.Venue || e.Instrument != p.Instrument || e.ContractVersion != p.ContractVersion || e.Currency != "BTC" || e.Timestamp < p.Start || e.Timestamp > p.End || e.ReceiptAt != 0 && (e.ReceiptAt < e.Timestamp || e.ReceiptAt > p.Cutoff) || e.Sequence < 0 || e.Price != 0 || e.Multiplier != 0 || e.FeeSats < -KRAAOAC314MaxSats || e.FeeSats > KRAAOAC314MaxSats || e.CashflowSats < -KRAAOAC314MaxSats || e.CashflowSats > KRAAOAC314MaxSats {
			return fail()
		}
		if old, ok := seen[e.ExecutionID]; ok {
			if old != e {
				return fail()
			}
			r.Duplicate++
			continue
		}
		switch e.Type {
		case KRAAOAC314EventTrade:
			if (e.Side != "BUY" && e.Side != "SELL") || e.Qty <= 0 || e.Qty > KRAAOAC314MaxQty || e.PriceTicks <= 0 || e.PriceTicks > KRAAOAC314MaxPriceTicks || e.CashflowSats != 0 || !e.FeeKnown && e.FeeSats != 0 || (e.Liquidity != "" && e.Liquidity != "MAKER" && e.Liquidity != "TAKER") {
				return fail()
			}
			if e.OrderID != "" {
				identity := orderIdentity{e.Side, e.Venue, e.Instrument, e.ContractVersion}
				if prior, exists := orderIdentities[e.OrderID]; exists && prior != identity {
					return fail()
				}
				orderIdentities[e.OrderID] = identity
			}
		case KRAAOAC314EventFunding, KRAAOAC314EventSettlement, KRAAOAC314EventTransfer:
			if e.Side != "" || e.Qty != 0 || e.PriceTicks != 0 || e.OrderID != "" || e.Liquidity != "" || e.FeeKnown || e.FeeSats != 0 {
				return fail()
			}
		default:
			return fail()
		}
		seen[e.ExecutionID] = e
		events = append(events, e)
	}
	r.Unique = len(events)
	for id, t := range expected {
		e, ok := seen[id]
		if !ok || e.Type != t {
			r.MissingEventCount++
		}
	}
	for id, e := range seen {
		r.ObservedByType[KRAAOAC314TypeIndex(e.Type)]++
		if e.ReceiptAt == 0 {
			r.ReceiptUnknown++
		} else {
			r.ReceiptKnown++
		}
		if p.EventManifestSHA != "" && expected[id] != e.Type {
			r.UnexpectedEventCount++
		}
	}
	// A balance equality is not completeness: compensating omitted transfers
	// can cancel. This checks only caller-frozen synthetic identities, not
	// actual source authenticity or rights.
	r.EventCensusComplete = p.EventManifestSHA != "" && len(expected) > 0 && r.MissingEventCount == 0 && r.UnexpectedEventCount == 0 && r.ExpectedByType == r.ObservedByType
	r.PeriodCensusComplete = r.EventCensusComplete && r.ReceiptUnknown == 0
	// Retain header/census for unsupported paths without publishing partial
	// derived totals under an apparently complete result.
	header := r
	sort.Slice(events, func(i, j int) bool {
		if events[i].Timestamp == events[j].Timestamp {
			return events[i].Sequence < events[j].Sequence
		}
		return events[i].Timestamp < events[j].Timestamp
	})
	for i := 1; i < len(events); i++ {
		if events[i].Timestamp == events[i-1].Timestamp && (events[i].Sequence == 0 || events[i-1].Sequence == 0 || events[i].Sequence == events[i-1].Sequence) {
			return r, nil
		}
	}
	var totalGross, totalFee, totalFunding, unallocatedFunding, settlement, transfer, worst big.Rat
	feesKnown := true
	worstKnown := false
	orders := map[string]int{}
	closedNets := make([]*big.Rat, 0)
	var w *KRAAOAC314Working
	finish := func(at int64) {
		ep := KRAAOAC314Finish(w, at, false)
		if r.PeriodCensusComplete && ep.ObservedNetKnown {
			ep.NetKnown = true
			ep.NetBTC = ep.ObservedNetBTC
		}
		r.Episodes = append(r.Episodes, ep)
		r.Completed++
		r.ClosedDurationMillis += ep.DurationMillis
		if ep.DurationMillis <= 3600000 {
			r.ShortDuration++
		} else if ep.DurationMillis <= 86400000 {
			r.DayDuration++
		} else {
			r.LongDuration++
		}
		if ep.NetKnown {
			v, _ := new(big.Rat).SetString(ep.NetBTC)
			closedNets = append(closedNets, v)
			if !worstKnown || v.Cmp(&worst) < 0 {
				worst.Set(v)
				worstKnown = true
			}
			if v.Sign() > 0 {
				r.ClosedWins++
			} else if v.Sign() < 0 {
				r.ClosedLosses++
			} else {
				r.ClosedFlat++
			}
		} else {
			r.ClosedNetUnknown++
		}
	}
	for _, e := range events {
		switch e.Type {
		case KRAAOAC314EventFunding:
			v := KRAAOAC314Sats(e.CashflowSats)
			totalFunding.Add(&totalFunding, v)
			if w != nil {
				w.funding.Add(&w.funding, v)
			} else {
				unallocatedFunding.Add(&unallocatedFunding, v)
			}
		case KRAAOAC314EventTransfer:
			transfer.Add(&transfer, KRAAOAC314Sats(e.CashflowSats))
		case KRAAOAC314EventSettlement:
			// A cash-only settlement is interpretable at flat position. If an open
			// position may expire, no rules/price supplied to reconstruct it.
			if w != nil {
				return header, nil
			}
			settlement.Add(&settlement, KRAAOAC314Sats(e.CashflowSats))
		case KRAAOAC314EventTrade:
			r.FillCount++
			if e.OrderID == "" {
				r.UnknownOrderFills++
			} else {
				orders[e.OrderID]++
			}
			switch e.Liquidity {
			case "MAKER":
				r.Maker++
			case "TAKER":
				r.Taker++
			default:
				r.UnknownLiquidity++
			}
			side := int64(1)
			if e.Side == "SELL" {
				side = -1
				r.SellQty += e.Qty
			} else {
				r.BuyQty += e.Qty
			}
			if !e.FeeKnown {
				feesKnown = false
				r.FeeUnknownFills++
			} else {
				r.FeeKnownFills++
			}
			fee := KRAAOAC314Sats(e.FeeSats)
			totalFee.Add(&totalFee, fee)
			remaining := e.Qty
			if w != nil && KRAAOAC314Sign(w.position) != side {
				q := remaining
				if q > KRAAOAC314Abs(w.position) {
					q = KRAAOAC314Abs(w.position)
				}
				closed := q
				w.result.FillFragments++
				w.result.ClosedQty += q
				// Proportional fee allocation by actual closing/opening contracts.
				w.fees.Add(&w.fees, new(big.Rat).Mul(fee, big.NewRat(q, e.Qty)))
				w.feesKnown = w.feesKnown && e.FeeKnown
				for q > 0 {
					lot := &w.lots[w.head]
					take := q
					if take > lot.qty {
						take = lot.qty
					}
					g := KRAAOAC314Gross(take, p.MultiplierTicks, lot.price, e.PriceTicks, KRAAOAC314Sign(w.position))
					w.gross.Add(&w.gross, g)
					totalGross.Add(&totalGross, g)
					if !KRAAOAC314Bound(&w.gross) || !KRAAOAC314Bound(&totalGross) {
						return fail()
					}
					lot.qty -= take
					q -= take
					if lot.qty == 0 {
						w.head++
					}
				}
				w.position += side * closed
				remaining -= closed
				if w.position == 0 {
					finish(e.Timestamp)
					w = nil
					if remaining > 0 {
						r.Reversals++
					}
				} else {
					r.Reductions++
					w.result.Reductions++
				}
			}
			if remaining > 0 {
				if w == nil {
					w = KRAAOAC314NewEpisode(e.Timestamp, side)
				} else {
					w.result.Adds++
					r.Adds++
				}
				w.result.FillFragments++
				w.result.OpenQty += remaining
				w.lots = append(w.lots, KRAAOAC314Lot{remaining, e.PriceTicks})
				w.position += side * remaining
				if KRAAOAC314Abs(w.position) > KRAAOAC314MaxPosition {
					return fail()
				}
				if KRAAOAC314Abs(w.position) > w.result.PeakAbsQty {
					w.result.PeakAbsQty = KRAAOAC314Abs(w.position)
				}
				w.fees.Add(&w.fees, new(big.Rat).Mul(fee, big.NewRat(remaining, e.Qty)))
				w.feesKnown = w.feesKnown && e.FeeKnown
			}
			if w != nil && (!KRAAOAC314Bound(&w.fees) || !KRAAOAC314Bound(&w.funding)) {
				return fail()
			}
		}
	}
	r.KnownOrders = len(orders)
	for _, n := range orders {
		if n > 1 {
			r.MultiFillOrders++
		}
	}
	if w != nil {
		r.FinalPosition = w.position
		r.OpenEpisodes = 1
		r.CensoredEpisodes = 1
		r.Episodes = append(r.Episodes, KRAAOAC314Finish(w, 0, true))
	}
	if r.FinalPosition != r.BuyQty-r.SellQty {
		return fail()
	}
	r.GrossBTC = totalGross.RatString()
	r.FeesBTC = totalFee.RatString()
	r.FundingBTC = totalFunding.RatString()
	r.UnallocatedFundingBTC = unallocatedFunding.RatString()
	r.SettlementBTC = settlement.RatString()
	r.TransferBTC = transfer.RatString()
	if worstKnown {
		r.WorstClosedNetBTC = worst.RatString()
		sort.Slice(closedNets, func(i, j int) bool { return closedNets[i].Cmp(closedNets[j]) < 0 })
		r.TailCount = (len(closedNets) + 9) / 10
		var sum big.Rat
		for _, v := range closedNets[:r.TailCount] {
			sum.Add(&sum, v)
			if !KRAAOAC314Bound(&sum) {
				return fail()
			}
		}
		sum.Quo(&sum, big.NewRat(int64(r.TailCount), 1))
		r.TailDecileMeanBTC = sum.RatString()
	}
	r.PositionPathComplete = r.PeriodCensusComplete
	if r.PositionPathComplete {
		r.MonetaryScope = "COMPLETE_SYNTHETIC_CENSUS"
	}
	if feesKnown && len(events) > 0 {
		net := new(big.Rat).Sub(new(big.Rat).Add(&totalGross, &totalFunding), &totalFee)
		if !KRAAOAC314Bound(net) {
			return fail()
		}
		r.ObservedRealizedNetBTC = net.RatString()
		r.ObservedNetKnown = true
		if r.PeriodCensusComplete {
			r.RealizedNetBTC = r.ObservedRealizedNetBTC
			r.NetKnown = true
		}
		if p.WalletKnown && r.OpenEpisodes == 0 && r.NetKnown {
			computed := new(big.Rat).Add(KRAAOAC314Sats(p.InitialSats), net)
			computed.Add(computed, &settlement)
			computed.Add(computed, &transfer)
			diff := new(big.Rat).Sub(KRAAOAC314Sats(p.FinalSats), computed)
			r.WalletDifferenceBTC = diff.RatString()
			if diff.Sign() == 0 {
				r.WalletStatus = "MATCH_SYNTHETIC_CONVENTION"
			} else {
				r.WalletStatus = "MISMATCH"
			}
		}
	}
	if len(events) > 0 && feesKnown && r.OpenEpisodes == 0 && r.PositionPathComplete {
		r.Status = "SYNTHETIC_AUDIT_ONLY"
	}
	return r, nil
}
