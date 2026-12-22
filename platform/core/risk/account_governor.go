package risk

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

// AccountRiskGovernor manages risk for a single account across multiple strategies.
// It wraps the existing Engine to enforce account‑level invariants such as
// total risk budget, tranche limits and prevents duplicate risk allocation.
// The implementation is minimal but sufficient for unit tests that focus on
// risk budgeting and rejection when limits are exceeded.
// For a production system, additional checks (instrument‑level cardinality,
// idempotency, reduce‑only handling, etc.) would be required.

type AccountRiskGovernor struct {
	accountID  string
	equityUSDT float64
	cfg        Config
	eng        *Engine
	openRisk   float64
	tranches   map[string][]domain.Tranche // strategy ID → list of approved tranches
}

// NewAccountRiskGovernor constructs a governor for the given account.
func NewAccountRiskGovernor(accountID string, equityUSDT float64, cfg Config) (*AccountRiskGovernor, error) {
	eng, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return &AccountRiskGovernor{
		accountID:  accountID,
		equityUSDT: equityUSDT,
		cfg:        cfg,
		eng:        eng,
		tranches:   make(map[string][]domain.Tranche),
	}, nil
}

// Approve attempts to approve a new tranche for a strategy.
// It returns the engine's RiskDecision augmented with account‑level checks.
func (g *AccountRiskGovernor) Approve(strategyID string, req Request) domain.RiskDecision {
	// Populate existing tranches for this strategy.
	req.Existing = g.tranches[strategyID]
	decision := g.eng.ApproveTranche(req)
	if !decision.Approved {
		// Engine‑level rejection, surface as‑is.
		return decision
	}
	// Prevent duplicate tranche for same strategy, instrument and side.
	for _, t := range g.tranches[strategyID] {
		if t.Instrument == req.Instrument && t.Side == req.Side && math.Abs(t.RiskUSDT-req.RiskUSDT) < 1e-9 {
			return domain.RiskDecision{Approved: false, Reason: "duplicate tranche request"}
		}
	}
	// Account‑level capacity check.
	if g.openRisk+decision.RiskUSDT > g.cfg.TotalRiskUSDT+1e-9 {
		return domain.RiskDecision{Approved: false, Reason: "account total risk limit exceeded"}
	}
	// Record tranche and update account risk.
	g.openRisk += decision.RiskUSDT
	g.tranches[strategyID] = append(g.tranches[strategyID], domain.Tranche{ // minimal fields
		Instrument: req.Instrument,
		Side:       req.Side,
		Qty:        decision.Qty,
		RiskUSDT:   decision.RiskUSDT,
	})
	decision.OpenRiskUSDT = g.openRisk
	return decision
}

// OpenRisk returns the cumulative risk across all strategies.
func (g *AccountRiskGovernor) OpenRisk() float64 { return g.openRisk }

// Tranches returns a copy of approved tranches per strategy.
func (g *AccountRiskGovernor) Tranches() map[string][]domain.Tranche {
	copy := make(map[string][]domain.Tranche)
	for k, v := range g.tranches {
		copy[k] = append([]domain.Tranche(nil), v...)
	}
	return copy
}
