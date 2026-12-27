package historical

import (
	"math"
	"sort"
	"strings"
	"time"
)

// KRA AOA C318: maker/taker fee and execution contribution attribution.
// This is an offline, caller-supplied synthetic audit only. It never uses an
// exchange adapter, a network call, or a live account.

const (
	KRAAOAC318LiquidityMaker   = "maker"
	KRAAOAC318LiquidityTaker   = "taker"
	KRAAOAC318LiquidityUnknown = "unknown"
)

const (
	KRAAOAC318StatusOK       = "OK"
	KRAAOAC318StatusPartial  = "PARTIAL"
	KRAAOAC318StatusUnknown  = "UNKNOWN"
	KRAAOAC318StatusConflict = "CONFLICT"
)

// KRAAOAC318Fill is one already-executed fill. Liquidity is the venue-provided
// flag; it is never inferred from order type. A negative fee is a rebate.
type KRAAOAC318Fill struct {
	FillID          string
	OrderID         string
	Symbol          string
	EventTime       time.Time
	Liquidity       string
	Notional        float64
	NotionalUnit    string
	Fee             float64
	FeeCurrency     string
	ContractVersion string
	SettlementKey   string
}

// KRAAOAC318Settlement is an independent posted-fee record matched by key.
type KRAAOAC318Settlement struct {
	SettlementKey string
	Fee           float64
	Currency      string
}

// KRAAOAC318Funding is a separately reported funding item; it is never blended
// into trading fees.
type KRAAOAC318Funding struct {
	Symbol    string
	Currency  string
	Amount    float64
	EventTime time.Time
}

// KRAAOAC318Group is one symbol/liquidity/contract-version bucket.
type KRAAOAC318Group struct {
	Key             string
	Symbol          string
	Liquidity       string
	ContractVersion string
	Count           int
	Notional        float64
	GrossFee        float64
	Rebate          float64
	NetFee          float64
	PerUnitCost     float64
	HasPerUnitCost  bool
	UnknownCount    int
	ConflictCount   int
}

type KRAAOAC318FundingTotal struct {
	Symbol   string
	Currency string
	Net      float64
	Count    int
}

// KRAAOAC318Report keeps fees and funding separate and reports the frozen
// observation period. Groups are sorted by key for deterministic output.
type KRAAOAC318Report struct {
	Status       string
	PeriodStart  time.Time
	PeriodEnd    time.Time
	Unit         string
	Groups       []KRAAOAC318Group
	Funding      []KRAAOAC318FundingTotal
	FundingNet   float64
	FundingCount int
	UnknownCount int
	Conflicts    []string
	Notes        []string
}

func krac318Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func krac318Liquidity(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case KRAAOAC318LiquidityMaker:
		return KRAAOAC318LiquidityMaker
	case KRAAOAC318LiquidityTaker:
		return KRAAOAC318LiquidityTaker
	default:
		return KRAAOAC318LiquidityUnknown
	}
}

func krac318GroupKey(symbol, liquidity, version string) string {
	return strings.ToUpper(strings.TrimSpace(symbol)) + "|" + liquidity + "|" + strings.TrimSpace(version)
}

// KRAAOAC318Attribute aggregates caller-supplied fills, matched settlement
// records and funding items. Missing/ambiguous evidence is counted as UNKNOWN
// or CONFLICT; it is never silently treated as zero cost.
func KRAAOAC318Attribute(
	periodStart, periodEnd time.Time,
	fills []KRAAOAC318Fill,
	settlements []KRAAOAC318Settlement,
	funding []KRAAOAC318Funding,
) KRAAOAC318Report {
	report := KRAAOAC318Report{Status: KRAAOAC318StatusUnknown, PeriodStart: periodStart, PeriodEnd: periodEnd}
	if !periodEnd.IsZero() && !periodStart.IsZero() && periodEnd.Before(periodStart) {
		report.Status = KRAAOAC318StatusConflict
		report.Conflicts = append(report.Conflicts, "period_end_before_start")
		return report
	}
	settlementByKey := make(map[string]KRAAOAC318Settlement, len(settlements))
	for _, s := range settlements {
		if strings.TrimSpace(s.SettlementKey) == "" {
			report.Conflicts = append(report.Conflicts, "settlement_missing_key")
			continue
		}
		if _, exists := settlementByKey[s.SettlementKey]; exists {
			report.Conflicts = append(report.Conflicts, "settlement_duplicate_key:"+s.SettlementKey)
			continue
		}
		settlementByKey[s.SettlementKey] = s
	}
	seen := make(map[string]struct{}, len(fills))
	groups := make(map[string]*KRAAOAC318Group)
	unit := ""
	for _, fill := range fills {
		if strings.TrimSpace(fill.FillID) == "" {
			report.UnknownCount++
			report.Notes = append(report.Notes, "fill_missing_id")
			continue
		}
		if _, duplicate := seen[fill.FillID]; duplicate {
			report.Conflicts = append(report.Conflicts, "duplicate_fill_id:"+fill.FillID)
			continue
		}
		seen[fill.FillID] = struct{}{}
		if !krac318Finite(fill.Notional) || !krac318Finite(fill.Fee) || fill.Notional <= 0 {
			report.UnknownCount++
			report.Notes = append(report.Notes, "fill_nonfinite_or_nonpositive:"+fill.FillID)
			continue
		}
		if !periodStart.IsZero() && fill.EventTime.Before(periodStart) {
			report.UnknownCount++
			report.Notes = append(report.Notes, "fill_before_frozen_period:"+fill.FillID)
			continue
		}
		if !periodEnd.IsZero() && !fill.EventTime.Before(periodEnd) {
			report.UnknownCount++
			report.Notes = append(report.Notes, "fill_after_frozen_period:"+fill.FillID)
			continue
		}
		if strings.TrimSpace(fill.Symbol) == "" || strings.TrimSpace(fill.NotionalUnit) == "" || strings.TrimSpace(fill.FeeCurrency) == "" {
			report.UnknownCount++
			report.Notes = append(report.Notes, "fill_missing_unit_or_symbol:"+fill.FillID)
			continue
		}
		if fill.NotionalUnit != fill.FeeCurrency {
			report.Conflicts = append(report.Conflicts, "fee_currency_mismatch:"+fill.FillID)
			continue
		}
		if unit == "" {
			unit = fill.NotionalUnit
		} else if unit != fill.NotionalUnit {
			report.Conflicts = append(report.Conflicts, "mixed_notional_units:"+fill.FillID)
			continue
		}
		if fill.SettlementKey != "" {
			settlement, ok := settlementByKey[fill.SettlementKey]
			if !ok {
				report.Conflicts = append(report.Conflicts, "missing_settlement:"+fill.FillID)
				continue
			}
			if settlement.Currency != fill.FeeCurrency || !krac318Finite(settlement.Fee) || math.Abs(settlement.Fee-fill.Fee) > 1e-9 {
				report.Conflicts = append(report.Conflicts, "settlement_fee_mismatch:"+fill.FillID)
				continue
			}
		}
		liquidity := krac318Liquidity(fill.Liquidity)
		key := krac318GroupKey(fill.Symbol, liquidity, fill.ContractVersion)
		g := groups[key]
		if g == nil {
			g = &KRAAOAC318Group{Key: key, Symbol: strings.ToUpper(strings.TrimSpace(fill.Symbol)),
				Liquidity: liquidity, ContractVersion: strings.TrimSpace(fill.ContractVersion)}
			groups[key] = g
		}
		g.Count++
		g.Notional += fill.Notional
		if fill.Fee >= 0 {
			g.GrossFee += fill.Fee
		} else {
			g.Rebate += fill.Fee
		}
		g.NetFee += fill.Fee
		if liquidity == KRAAOAC318LiquidityUnknown {
			g.UnknownCount++
		}
	}
	report.Unit = unit
	fundingBySymbol := make(map[string]*KRAAOAC318FundingTotal)
	for _, f := range funding {
		if strings.TrimSpace(f.Symbol) == "" || strings.TrimSpace(f.Currency) == "" || !krac318Finite(f.Amount) {
			report.UnknownCount++
			report.Notes = append(report.Notes, "funding_missing_or_invalid")
			continue
		}
		if unit != "" && f.Currency != unit {
			report.Conflicts = append(report.Conflicts, "funding_currency_mismatch:"+f.Symbol)
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(f.Symbol)) + "|" + f.Currency
		ft := fundingBySymbol[key]
		if ft == nil {
			ft = &KRAAOAC318FundingTotal{Symbol: strings.ToUpper(strings.TrimSpace(f.Symbol)), Currency: f.Currency}
			fundingBySymbol[key] = ft
		}
		ft.Count++
		ft.Net += f.Amount
		report.FundingNet += f.Amount
		report.FundingCount++
	}
	for _, g := range groups {
		if g.Notional > 0 {
			g.PerUnitCost = g.NetFee / g.Notional
			g.HasPerUnitCost = true
		}
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		report.Groups = append(report.Groups, *groups[key])
	}
	fundingKeys := make([]string, 0, len(fundingBySymbol))
	for key := range fundingBySymbol {
		fundingKeys = append(fundingKeys, key)
	}
	sort.Strings(fundingKeys)
	for _, key := range fundingKeys {
		report.Funding = append(report.Funding, *fundingBySymbol[key])
	}
	if len(report.Conflicts) > 0 {
		report.Status = KRAAOAC318StatusConflict
		return report
	}
	if len(report.Groups) == 0 && report.FundingCount == 0 {
		report.Status = KRAAOAC318StatusUnknown
		return report
	}
	if report.UnknownCount > 0 || report.FundingCount == 0 {
		report.Status = KRAAOAC318StatusPartial
		return report
	}
	report.Status = KRAAOAC318StatusOK
	return report
}
