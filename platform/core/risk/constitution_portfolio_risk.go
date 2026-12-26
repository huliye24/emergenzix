package risk

import (
	"errors"
	"math"
	"strings"
)

type ConstitutionPortfolioState string

const (
	ConstitutionPortfolioNormal       ConstitutionPortfolioState = "NORMAL"
	ConstitutionPortfolioPartialFill  ConstitutionPortfolioState = "PARTIAL_FILL_WAIT"
	ConstitutionPortfolioReconcile    ConstitutionPortfolioState = "RECONCILE_ONLY"
	ConstitutionPortfolioMarginBreach ConstitutionPortfolioState = "MARGIN_BREACH"
	ConstitutionPortfolioStressBreach ConstitutionPortfolioState = "STRESS_BREACH"
)

type ConstitutionPosition struct {
	Symbol  string
	Side    string // long or short
	Qty     float64
	Entry   float64
	Mark    float64
	Stop    float64
	BetaBTC float64
}

type ConstitutionOrder struct {
	ID     string
	Symbol string
	Side   string // long or short exposure side
	Qty    float64
	Price  float64
	Status string // open, partial, unknown, filled, cancelled
}

type ConstitutionStressScenario struct {
	Name       string
	PriceShock map[string]float64 // fractional price shocks, e.g. -0.10
}

type ConstitutionPortfolioInput struct {
	Positions         []ConstitutionPosition
	Orders            []ConstitutionOrder
	Scenarios         []ConstitutionStressScenario
	RoundTripCostRate float64
	RiskBudgetUSDT    float64
	MaintenanceMargin float64
	MarginBuffer      float64
	AvailableMargin   float64
}

type ConstitutionScenarioLoss struct {
	Name string
	Loss float64
}

type ConstitutionPortfolioReport struct {
	State             ConstitutionPortfolioState
	GrossExposure     float64
	NetExposure       float64
	NetBetaBTC        float64
	PlannedLossUSDT   float64 // stop distance + expected costs, NOT a maximum loss
	MaxStressLossUSDT float64 // adverse scenario loss, separate from planned loss
	MarginRequirement float64 // maintenance + buffer, independent constraint
	MarginShortfall   float64
	OpenOrders        int
	PartialOrders     int
	UnknownOrders     int
	NewRiskAllowed    bool
	ScenarioLosses    []ConstitutionScenarioLoss
}

func sideSign(side string) (float64, error) {
	switch strings.ToLower(side) {
	case "long":
		return 1, nil
	case "short":
		return -1, nil
	default:
		return 0, errors.New("side must be long or short")
	}
}

// ConstitutionEvaluatePortfolioRisk is a pure offline portfolio gate. It
// includes partial/unknown orders in committed exposure, evaluates planned
// loss separately from stress loss, and treats maintenance-margin buffer as an
// independent constraint rather than adding it to loss a second time.
func ConstitutionEvaluatePortfolioRisk(in ConstitutionPortfolioInput) (ConstitutionPortfolioReport, error) {
	if !constitutionFinite(in.RoundTripCostRate, in.RiskBudgetUSDT, in.MaintenanceMargin, in.MarginBuffer, in.AvailableMargin) {
		return ConstitutionPortfolioReport{}, errors.New("portfolio input contains non-finite value")
	}
	if in.RoundTripCostRate < 0 || in.RiskBudgetUSDT < 0 || in.MaintenanceMargin < 0 || in.MarginBuffer < 0 || in.AvailableMargin < 0 {
		return ConstitutionPortfolioReport{}, errors.New("portfolio input must be non-negative")
	}
	seenPositions := make(map[string]struct{}, len(in.Positions))
	symbols := make(map[string]struct{})
	var gross, net, beta, planned float64
	for _, p := range in.Positions {
		if p.Symbol == "" || strings.TrimSpace(p.Symbol) != p.Symbol {
			return ConstitutionPortfolioReport{}, errors.New("position symbol must be canonical non-empty")
		}
		if _, exists := seenPositions[p.Symbol]; exists {
			return ConstitutionPortfolioReport{}, errors.New("duplicate position symbol")
		}
		seenPositions[p.Symbol] = struct{}{}
		s, err := sideSign(p.Side)
		if err != nil {
			return ConstitutionPortfolioReport{}, err
		}
		if !constitutionFinite(p.Qty, p.Entry, p.Mark, p.Stop, p.BetaBTC) || p.Qty <= 0 || p.Entry <= 0 || p.Mark <= 0 || p.Stop <= 0 {
			return ConstitutionPortfolioReport{}, errors.New("invalid position values")
		}
		notional := p.Qty * p.Mark
		if !constitutionFinite(notional) {
			return ConstitutionPortfolioReport{}, errors.New("position notional overflow")
		}
		gross += notional
		net += s * notional
		beta += s * notional * p.BetaBTC
		var adverseStop float64
		if s > 0 {
			adverseStop = math.Max(0, p.Mark-p.Stop) * p.Qty
		} else {
			adverseStop = math.Max(0, p.Stop-p.Mark) * p.Qty
		}
		planned += adverseStop
		symbols[p.Symbol] = struct{}{}
	}
	seenOrders := make(map[string]struct{}, len(in.Orders))
	open, partial, unknown := 0, 0, 0
	for _, o := range in.Orders {
		if o.ID == "" || o.Symbol == "" || strings.TrimSpace(o.ID) != o.ID || strings.TrimSpace(o.Symbol) != o.Symbol {
			return ConstitutionPortfolioReport{}, errors.New("order ID and symbol are required")
		}
		if _, exists := seenOrders[o.ID]; exists {
			return ConstitutionPortfolioReport{}, errors.New("duplicate order ID")
		}
		seenOrders[o.ID] = struct{}{}
		if !constitutionFinite(o.Qty, o.Price) || o.Qty <= 0 || o.Price <= 0 {
			return ConstitutionPortfolioReport{}, errors.New("invalid order values")
		}
		s, err := sideSign(o.Side)
		if err != nil {
			return ConstitutionPortfolioReport{}, err
		}
		notional := o.Qty * o.Price
		if !constitutionFinite(notional) {
			return ConstitutionPortfolioReport{}, errors.New("order notional overflow")
		}
		switch strings.ToLower(o.Status) {
		case "filled", "cancelled":
			continue
		case "open":
			open++
		case "partial":
			partial++
		case "unknown":
			unknown++
		default:
			return ConstitutionPortfolioReport{}, errors.New("unknown order status")
		}
		// Include all non-terminal orders conservatively in committed risk.
		// Round-trip cost is applied once to gross exposure below; do not add
		// it again here for open orders.
		gross += notional
		net += s * notional
		symbols[o.Symbol] = struct{}{}
	}
	if len(in.Scenarios) == 0 {
		return ConstitutionPortfolioReport{}, errors.New("at least one stress scenario is required")
	}
	seenScenarios := make(map[string]struct{}, len(in.Scenarios))
	var maxStress float64
	scenarioLosses := make([]ConstitutionScenarioLoss, 0, len(in.Scenarios))
	for _, sc := range in.Scenarios {
		if sc.Name == "" || strings.TrimSpace(sc.Name) != sc.Name {
			return ConstitutionPortfolioReport{}, errors.New("scenario name is required")
		}
		if _, exists := seenScenarios[sc.Name]; exists {
			return ConstitutionPortfolioReport{}, errors.New("duplicate scenario name")
		}
		seenScenarios[sc.Name] = struct{}{}
		scenarioPnL := 0.0
		for sym := range symbols {
			shock, ok := sc.PriceShock[sym]
			if !ok || !constitutionFinite(shock) {
				return ConstitutionPortfolioReport{}, errors.New("scenario missing finite shock for symbol")
			}
		}
		for sym := range sc.PriceShock {
			if _, ok := symbols[sym]; !ok {
				return ConstitutionPortfolioReport{}, errors.New("scenario contains unknown symbol")
			}
		}
		for _, p := range in.Positions {
			s, _ := sideSign(p.Side)
			scenarioPnL += s * p.Qty * p.Mark * sc.PriceShock[p.Symbol]
		}
		for _, o := range in.Orders {
			status := strings.ToLower(o.Status)
			if status == "filled" || status == "cancelled" {
				continue
			}
			s, _ := sideSign(o.Side)
			scenarioPnL += s * o.Qty * o.Price * sc.PriceShock[o.Symbol]
		}
		loss := math.Max(0, -scenarioPnL) + gross*in.RoundTripCostRate
		if !constitutionFinite(loss) {
			return ConstitutionPortfolioReport{}, errors.New("stress loss overflow")
		}
		scenarioLosses = append(scenarioLosses, ConstitutionScenarioLoss{Name: sc.Name, Loss: loss})
		if loss > maxStress {
			maxStress = loss
		}
	}
	planned += gross * in.RoundTripCostRate
	marginReq := in.MaintenanceMargin + in.MarginBuffer
	if !constitutionFinite(planned, marginReq, gross, net, beta) {
		return ConstitutionPortfolioReport{}, errors.New("portfolio result overflow")
	}
	marginShortfall := math.Max(0, marginReq-in.AvailableMargin)
	report := ConstitutionPortfolioReport{
		GrossExposure: gross, NetExposure: net, NetBetaBTC: beta, PlannedLossUSDT: planned,
		MaxStressLossUSDT: maxStress, MarginRequirement: marginReq, MarginShortfall: marginShortfall,
		OpenOrders: open, PartialOrders: partial, UnknownOrders: unknown, ScenarioLosses: scenarioLosses,
	}
	switch {
	case unknown > 0:
		report.State = ConstitutionPortfolioReconcile
	case marginShortfall > 0:
		report.State = ConstitutionPortfolioMarginBreach
	case maxStress > in.RiskBudgetUSDT:
		report.State = ConstitutionPortfolioStressBreach
	case partial > 0:
		report.State = ConstitutionPortfolioPartialFill
	default:
		report.State = ConstitutionPortfolioNormal
		report.NewRiskAllowed = true
	}
	return report, nil
}
