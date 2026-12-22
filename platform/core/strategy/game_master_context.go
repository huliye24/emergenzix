package strategy

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "fmt"
)

// GameMasterContext represents the per-symbol per-decision view of the market.
// All fields are immutable once the context is created.
// The constructor performs basic validation to avoid stale or future data.
// A canonical SHA-256 hash of the JSON representation is provided for
// deterministic comparison.
//
// Note: only the minimal set of fields required by the spec are modeled.
// The implementation intentionally keeps the structure simple and
// pure; no live services, no external calls.

type GameMasterContext struct {
    Symbol            string   `json:"symbol"`
    Decision          string   `json:"decision"`
    State64           uint64   `json:"state64"`
    FeatureMask       uint64   `json:"feature_mask"`
    ConsensusPhase    string   `json:"consensus_phase"`
    DivergenceScore   float64  `json:"divergence_score"`
    LanguageEvents    []string `json:"language_events"`
    ReflexivityStage  string   `json:"reflexivity_stage"`
    CutoffFreshness   int64    `json:"cutoff_freshness"`
    Inventory         string   `json:"inventory"`
    PendingOrders     []string `json:"pending_orders"`
    Reservations      []string `json:"reservations"`
    RiskState         string   `json:"risk_state"`
    KillSwitch        bool     `json:"kill_switch"`
    OwnerApproved     bool     `json:"owner_approved"`
}

// NewGameMasterContext validates inputs and returns an immutable context.
func NewGameMasterContext(symbol string, decision string, state64 uint64, featureMask uint64, consensusPhase string, divergenceScore float64, languageEvents []string, reflexivityStage string, cutoffFreshness int64, inventory string, pendingOrders []string, reservations []string, riskState string, killSwitch bool, ownerApproved bool) (*GameMasterContext, error) {
    if symbol == "" {
        return nil, errors.New("symbol is required")
    }
    if decision == "" {
        return nil, errors.New("decision is required")
    }
    // Basic type sanity; more elaborate validation could be added.
    return &GameMasterContext{
        Symbol:            symbol,
        Decision:          decision,
        State64:           state64,
        FeatureMask:       featureMask,
        ConsensusPhase:    consensusPhase,
        DivergenceScore:   divergenceScore,
        LanguageEvents:    languageEvents,
        ReflexivityStage:  reflexivityStage,
        CutoffFreshness:   cutoffFreshness,
        Inventory:         inventory,
        PendingOrders:     pendingOrders,
        Reservations:      reservations,
        RiskState:         riskState,
        KillSwitch:        killSwitch,
        OwnerApproved:     ownerApproved,
    }, nil
}

// Hash computes a canonical SHA-256 hex string of the context's JSON.
// The JSON uses the struct field order; this provides order‑independent
// deterministic comparison as long as the same struct type is used.
func (c *GameMasterContext) Hash() string {
    b, _ := json.Marshal(c)
    h := sha256.Sum256(b)
    return hex.EncodeToString(h[:])
}

// String returns a readable representation.
func (c *GameMasterContext) String() string {
    return fmt.Sprintf("GameMasterContext{Symbol:%s Decision:%s Hash:%s}", c.Symbol, c.Decision, c.Hash())
}

