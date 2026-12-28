package strategy

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// RouteStatus represents the outcome of a routing decision.
// SELECTED indicates a strategy was chosen, HOLD signifies no order should be
// placed due to lack of an approved strategy, and UNKNOWN means the router
// could not resolve a strategy for the supplied symbol.
type RouteStatus string

const (
	RouteStatusSelected RouteStatus = "SELECTED"
	RouteStatusHold     RouteStatus = "HOLD"
	RouteStatusUnknown  RouteStatus = "UNKNOWN"
)

// MarketContext provides the information the router uses to select a strategy.
// The fields are intentionally minimal for the unit tests. In production the
// router would consider consensus phase, event, reflexivity, freshness and the
// State64 snapshot.
type MarketContext struct {
	State  uint64
	Phase  domain.ConsensusPhase
	Event  string
	Reflex string
	DataMs int64
	Fresh  bool
}

// Variant describes a single strategy configuration for a symbol.
// The registry treats each Variant as immutable; new versions are added
// without modifying existing ones.
type Variant struct {
	Spec    domain.StrategySpec
	Enabled bool
}

// Registry holds all strategy variants keyed by symbol and strategy id+ver.
// It is safe for concurrent access.
type StrategyRouterRegistry struct {
	mu    sync.RWMutex
	items map[string]map[string]Variant // symbol → id@ver → Variant
}

// NewRegistry constructs an empty registry.
func NewStrategyRouterRegistry() *StrategyRouterRegistry {
	return &StrategyRouterRegistry{items: map[string]map[string]Variant{}}
}

func strategyRouterKey(id string, version int) string {
	return strings.TrimSpace(id) + "@" + strings.TrimSpace(fmt.Sprint(version))
}

// Register adds a new variant for the supplied symbols. An error is returned
// if the id/version pair is already present for any of the symbols. The
// operation is idempotent per symbol–id@ver.
func (r *StrategyRouterRegistry) Register(spec domain.StrategySpec, symbols []string, enabled bool) error {
	if strings.TrimSpace(spec.ID) == "" || spec.Version <= 0 {
		return fmt.Errorf("invalid strategy spec: %v", spec)
	}
	k := strategyRouterKey(spec.ID, spec.Version)

	// Pre-check: ensure symbols slice has no duplicates
	symSeen := make(map[string]struct{})
	for _, sym := range symbols {
		if _, ok := symSeen[sym]; ok {
			return fmt.Errorf("duplicate symbol %s in request", sym)
		}
		symSeen[sym] = struct{}{}
	}

	// Lock for checks and mutations
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate against existing registry
	for _, sym := range symbols {
		if cur, ok := r.items[sym]; ok {
			if _, exists := cur[k]; exists {
				return fmt.Errorf("duplicate strategy %s for symbol %s", k, sym)
			}
		}
	}

	// All checks passed; perform the atomically
	for _, sym := range symbols {
		if cur, ok := r.items[sym]; ok {
			cur[k] = Variant{Spec: spec, Enabled: enabled}
		} else {
			r.items[sym] = map[string]Variant{k: Variant{Spec: spec, Enabled: enabled}}
		}
	}
	return nil
}

// List returns all distinct strategy specs registered in the registry.
func (r *StrategyRouterRegistry) List() []domain.StrategySpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	set := map[string]domain.StrategySpec{}
	for _, symMap := range r.items {
		for _, v := range symMap {
			key := v.Spec.ID + "@" + fmt.Sprint(v.Spec.Version)
			set[key] = v.Spec
		}
	}
	out := make([]domain.StrategySpec, 0, len(set))
	for _, spec := range set {
		out = append(out, spec)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == out[j].ID {
			return out[i].Version < out[j].Version
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Resolve retrieves a variant by id and version for a specific symbol.
func (r *StrategyRouterRegistry) Resolve(symbol, id string, version int) (Variant, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if symMap, ok := r.items[symbol]; ok {
		if v, exists := symMap[strategyRouterKey(id, version)]; exists {
			return v, true
		}
	}
	return Variant{}, false
}

// Route selects the best enabled variant for the given symbol based on the
// internal ordering: highest version wins, ties broken by lexicographic
// strategy ID. If no enabled variant exists the status is HOLD; if the
// symbol has no registered variants the status is UNKNOWN.
func (r *StrategyRouterRegistry) Route(symbol string, ctx MarketContext) (domain.StrategySpec, RouteStatus, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	symMap, ok := r.items[symbol]
	if !ok || len(symMap) == 0 {
		return domain.StrategySpec{}, RouteStatusUnknown, "symbol not registered"
	}
	var candidates []Variant
	for _, v := range symMap {
		if v.Enabled {
			candidates = append(candidates, v)
		}
	}
	if len(candidates) == 0 {
		return domain.StrategySpec{}, RouteStatusHold, "no enabled strategy"
	}
	// sort candidates by version desc, then ID asc
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Spec.Version == candidates[j].Spec.Version {
			return candidates[i].Spec.ID < candidates[j].Spec.ID
		}
		return candidates[i].Spec.Version > candidates[j].Spec.Version
	})
	chosen := candidates[0].Spec
	return chosen, RouteStatusSelected, ""
}
