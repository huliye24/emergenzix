package risk

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Config is the single source of truth for account risk limits.
type Config struct {
	CapitalUSDT        float64
	TotalRiskUSDT      float64
	TrancheRiskUSDT    float64
	MaxTranches        int
	CumulativeLossUSDT float64
	BTCMaxLeverage     float64
	ETHMaxLeverage     float64
}

func DefaultConfig() Config {
	return Config{
		CapitalUSDT:        71,
		TotalRiskUSDT:      20,
		TrancheRiskUSDT:    5,
		MaxTranches:        4,
		CumulativeLossUSDT: 20,
		BTCMaxLeverage:     20,
		ETHMaxLeverage:     15,
	}
}

func (c Config) Validate() error {
	// Guard against non-finite values.
	if c.CapitalUSDT <= 0 || math.IsNaN(c.CapitalUSDT) || math.IsInf(c.CapitalUSDT, 0) {
		return fmt.Errorf("capital must be > 0")
	}
	if c.TotalRiskUSDT <= 0 || math.IsNaN(c.TotalRiskUSDT) || math.IsInf(c.TotalRiskUSDT, 0) {
		return fmt.Errorf("total risk must be > 0")
	}
	if c.TrancheRiskUSDT <= 0 || math.IsNaN(c.TrancheRiskUSDT) || math.IsInf(c.TrancheRiskUSDT, 0) {
		return fmt.Errorf("tranche risk must be > 0")
	}
	if c.TrancheRiskUSDT > c.TotalRiskUSDT {
		return fmt.Errorf("tranche risk must not exceed total risk")
	}
	if c.MaxTranches <= 0 {
		return fmt.Errorf("max tranches must be > 0")
	}
	if c.CumulativeLossUSDT <= 0 || math.IsNaN(c.CumulativeLossUSDT) || math.IsInf(c.CumulativeLossUSDT, 0) {
		return fmt.Errorf("cumulative loss cap must be > 0")
	}
	if c.BTCMaxLeverage <= 0 || c.ETHMaxLeverage <= 0 || math.IsNaN(c.BTCMaxLeverage) || math.IsInf(c.BTCMaxLeverage, 0) || math.IsNaN(c.ETHMaxLeverage) || math.IsInf(c.ETHMaxLeverage, 0) {
		return fmt.Errorf("leverage limits must be > 0")
	}
	return nil
}

type Engine struct {
	cfg Config
}

func New(cfg Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Engine{cfg: cfg}, nil
}

func (e *Engine) Config() Config { return e.cfg }

// OpenRisk is the sum of per-tranche stop loss risk in USDT.
func (e *Engine) OpenRisk(tranches []domain.Tranche) float64 {
	total := 0.0
	for _, t := range tranches {
		total += math.Abs(t.Qty) * math.Abs(t.Entry-t.Stop)
	}
	return total
}

func (e *Engine) MaxLeverage(instrument string) (float64, bool) {
	switch strings.ToUpper(strings.TrimSpace(instrument)) {
	case "BTCUSDT":
		return e.cfg.BTCMaxLeverage, true
	case "ETHUSDT":
		return e.cfg.ETHMaxLeverage, true
	default:
		return 0, false
	}
}

type Request struct {
	Instrument string
	Side       domain.Side
	Entry      float64
	Stop       float64
	RiskUSDT   float64
	EquityUSDT float64
	Existing   []domain.Tranche
}

// ApproveTranche is the only function allowed to approve a new risk tranche.
// It does not place orders; it returns an execution-neutral decision.
func (e *Engine) ApproveTranche(req Request) domain.RiskDecision {
	reason := func(s string) domain.RiskDecision {
		return domain.RiskDecision{Approved: false, Reason: s}
	}

	// Reject unknown side values.
	if req.Side != domain.Long && req.Side != domain.Short {
		return reason("side must be long or short")
	}

	// Reject non-finite core numeric fields.
	if math.IsNaN(req.Entry) || math.IsInf(req.Entry, 0) ||
		math.IsNaN(req.Stop) || math.IsInf(req.Stop, 0) ||
		math.IsNaN(req.RiskUSDT) || math.IsInf(req.RiskUSDT, 0) ||
		math.IsNaN(req.EquityUSDT) || math.IsInf(req.EquityUSDT, 0) {
		return reason("request numeric fields must be finite")
	}

	// Validate entry/stop sign and side relationship.
	if req.Entry <= 0 || req.Stop <= 0 {
		return reason("entry and stop must be > 0")
	}
	if req.Side == domain.Long && req.Stop >= req.Entry {
		return reason("long stop must be below entry")
	}
	if req.Side == domain.Short && req.Stop <= req.Entry {
		return reason("short stop must be above entry")
	}

	if req.RiskUSDT <= 0 {
		return reason("risk must be > 0")
	}
	if req.RiskUSDT > e.cfg.TrancheRiskUSDT+1e-9 {
		return reason("risk exceeds per-tranche risk")
	}

	if len(req.Existing) >= e.cfg.MaxTranches {
		return reason("max tranches reached")
	}

	if req.EquityUSDT <= 0 {
		return reason("equity must be > 0")
	}
	if req.EquityUSDT <= e.cfg.CapitalUSDT-e.cfg.CumulativeLossUSDT+1e-9 {
		return domain.RiskDecision{
			Approved: false, Halted: true,
			Reason: fmt.Sprintf("cumulative loss cap reached: equity %.2f <= %.2f", req.EquityUSDT, e.cfg.CapitalUSDT-e.cfg.CumulativeLossUSDT),
		}
	}

	lev, ok := e.MaxLeverage(req.Instrument)
	if !ok {
		return reason("unsupported instrument leverage")
	}

	// Guard against non-finite existing tranche numeric values.
	for _, t := range req.Existing {
		if math.IsNaN(t.Entry) || math.IsInf(t.Entry, 0) ||
			math.IsNaN(t.Stop) || math.IsInf(t.Stop, 0) ||
			math.IsNaN(t.Qty) || math.IsInf(t.Qty, 0) {
			return reason("existing tranche numeric values must be finite")
		}
	}

	distance := math.Abs(req.Entry - req.Stop)
	if distance <= 0 {
		return reason("entry and stop must differ")
	}
	qty := req.RiskUSDT / distance
	if qty <= 0 || math.IsNaN(qty) || math.IsInf(qty, 0) {
		return reason("invalid quantity")
	}

	notional := qty * req.Entry
	maxNotional := e.cfg.CapitalUSDT * lev
	if notional > maxNotional+1e-9 {
		return reason(fmt.Sprintf("notional %.2f exceeds leverage cap %.2f", notional, maxNotional))
	}

	open := e.OpenRisk(req.Existing)
	if math.IsNaN(open) {
		return reason("existing tranche risk computation invalid")
	}
	if open+req.RiskUSDT > e.cfg.TotalRiskUSDT+1e-9 {
		return reason(fmt.Sprintf("shared risk %.2f + %.2f exceeds %.2f", open, req.RiskUSDT, e.cfg.TotalRiskUSDT))
	}

	return domain.RiskDecision{
		Approved: true, Qty: qty, NotionalUSDT: notional, RiskUSDT: req.RiskUSDT,
		OpenRiskUSDT: open + req.RiskUSDT, MaxNotional: maxNotional,
	}
}

var ErrInvalid = errors.New("invalid risk request")
