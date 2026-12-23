package historical

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// Bar represents a single OHLCV candle.
type Bar struct {
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume float64
}

// Decision describes an action that a strategy would take.
type Decision struct {
	Timestamp time.Time
	Action    string
	Amount    float64
}

// ExperimentManifest defines the immutable metadata for a run.
type ExperimentManifest struct {
	DataHash        string
	Start           time.Time
	End             time.Time
	Symbols         []string
	StrategyID      string
	StrategyVersion string
	Parameters      map[string]string
	RegimeVersion   string
	RiskAssumption  string
	RandomSeed      int64
	Cutoff          int
	RunVersion      string
}

// ExperimentResult aggregates all arm results and a global hash.
type ExperimentResult struct {
	ArmResults   []ArmResult
	EvidenceHash string
}

// ArmResult is the immutable outcome for a single arm.
type ArmResult struct {
	Symbol        string
	StrategyID    string
	Decisions     []Decision
	Failure       string
	Position      float64
	EquitySummary float64
}

// Strategy is the interface a strategy must implement.
// Run receives the full historical data slice and a dedicated rand source.
type Strategy interface {
	Run(ctx context.Context, bars []Bar, rnd *rand.Rand) ([]Decision, error)
}

// StrategyFactory creates a new strategy instance.
type StrategyFactory func(strategyID, version string, params map[string]string) Strategy

// ValidateManifest verifies a manifest is well‑formed.
func ValidateManifest(m ExperimentManifest) error {
	if m.DataHash == "" {
		return fmt.Errorf("data hash missing")
	}
	if m.Start.After(m.End) {
		return fmt.Errorf("start time after end time")
	}
	if len(m.Symbols) == 0 {
		return fmt.Errorf("no symbols provided")
	}
	seen := make(map[string]struct{})
	for _, s := range m.Symbols {
		if s == "" {
			return fmt.Errorf("empty symbol")
		}
		if _, ok := seen[s]; ok {
			return fmt.Errorf("duplicate symbol: %s", s)
		}
		seen[s] = struct{}{}
	}
	if m.StrategyID == "" {
		return fmt.Errorf("strategy id missing")
	}
	return nil
}

// Runner orchestrates multi‑strategy experiments.
// It isolates each arm’s state and logs immutable evidence.
func NewRunner(dataLoader func(string) ([]Bar, error), factory StrategyFactory) *Runner {
	return &Runner{DataLoader: dataLoader, StrategyFactory: factory}
}

// Runner executes an experiment manifest.
// It returns a result containing arm outcomes and a reproducible hash.
func (r *Runner) Run(ctx context.Context, m ExperimentManifest) (*ExperimentResult, error) {
	if err := ValidateManifest(m); err != nil {
		return nil, err
	}

	armResults := make([]ArmResult, len(m.Symbols))
	for i, symbol := range m.Symbols {
		bars, err := r.DataLoader(symbol)
		if err != nil {
			return nil, fmt.Errorf("load bars for %s: %w", symbol, err)
		}

		// Ensure each arm receives a copy of the bars to avoid shared mutation.
		copyBars := make([]Bar, len(bars))
		copy(copyBars, bars)

		paramsCopy := make(map[string]string, len(m.Parameters))
		for k, v := range m.Parameters {
			paramsCopy[k] = v
		}
		rnd := rand.New(rand.NewSource(m.RandomSeed + int64(i)))
		strat := r.StrategyFactory(m.StrategyID, m.StrategyVersion, paramsCopy)
		decisions, err := strat.Run(ctx, copyBars, rnd)
		// Make a defensive copy of decisions to protect against reuse by strategy.
		decCopy := make([]Decision, len(decisions))
		copy(decCopy, decisions)

		ar := ArmResult{
			Symbol:     symbol,
			StrategyID: m.StrategyID,
			Decisions:  decCopy,
		}
		if err != nil {
			ar.Failure = err.Error()
		}
		var pos float64
		for _, d := range decisions {
			pos += d.Amount
		}
		ar.Position = pos
		if len(bars) > 0 {
			ar.EquitySummary = bars[len(bars)-1].Close + pos
		}
		armResults[i] = ar
	}

	res := &ExperimentResult{ArmResults: armResults}
	// Simple deterministic hash of the arm results.
	// In a production system this would include more context.
	// We marshal decisions structure for reproducibility.
	data, _ := json.Marshal(res.ArmResults)
	h := sha256.Sum256(data)
	res.EvidenceHash = fmt.Sprintf("%x", h)
	return res, nil
}

// Runner holds dependencies for executing experiments.
// It isolates state per arm.
// This type must be in the same file as NewRunner for simplicity.
// (Planned to keep conformance with current code layout.)
//go:generate -n

type Runner struct {
	DataLoader      func(string) ([]Bar, error)
	StrategyFactory StrategyFactory
}
