package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"sync"
	"testing"
)

// Test that an attempt to register a batch of symbols that contains a duplicate symbol
// or would result in a duplicate strategy for a symbol results in no modifications being
// applied to the registry. The error should be returned and the registry state should
// be unchanged.
func TestRegisterAllOrNothing(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	spec := domain.StrategySpec{ID: "A", Version: 1, Family: "book"}

	// Pre-register BTC to establish baseline
	if err := reg.Register(spec, []string{"BTC"}, true); err != nil {
		t.Fatalf("setup register failed: %v", err)
	}

	// Attempt to register ETH, LTC, BTC with the same spec. BTC already exists
	if err := reg.Register(spec, []string{"ETH", "LTC", "BTC"}, true); err == nil {
		t.Fatalf("expected error for duplicate strategy but got nil")
	}

	// BTC should remain as before
	v, ok := reg.Resolve("BTC", "A", 1)
	if !ok {
		t.Fatalf("BTC should still be registered")
	}
	if v.Enabled != true {
		t.Fatalf("registered BTC should be enabled")
	}

	// ETH and LTC should not be registered
	if _, ok := reg.Resolve("ETH", "A", 1); ok {
		t.Fatalf("ETH should not be registered due to failure of batch")
	}
	if _, ok := reg.Resolve("LTC", "A", 1); ok {
		t.Fatalf("LTC should not be registered due to failure of batch")
	}
}

// Test that the Register method rejects a request containing the same symbol more
// than once.
func TestDuplicateSymbolInRequest(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	spec := domain.StrategySpec{ID: "B", Version: 2, Family: "book"}
	if err := reg.Register(spec, []string{"BTC", "BTC"}, true); err == nil {
		t.Fatalf("expected error for duplicate symbol in request")
	}
}

// Test that the same strategy version can be registered to distinct symbols.
func TestSameVersionDifferentSymbols(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	spec := domain.StrategySpec{ID: "C", Version: 3, Family: "book"}
	if err := reg.Register(spec, []string{"BTC", "ETH"}, true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := reg.Resolve("BTC", "C", 3); !ok {
		t.Fatalf("BTC should have C v3 registered")
	}
	if _, ok := reg.Resolve("ETH", "C", 3); !ok {
		t.Fatalf("ETH should have C v3 registered")
	}
}

// Test Route returns SELECTED when there is an enabled strategy, HOLD when none is enabled,
// and UNKNOWN for unregistered symbols.
func TestRouteEnabledDisabled(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	spec := domain.StrategySpec{ID: "D", Version: 1, Family: "book"}
	// Register as disabled
	if err := reg.Register(spec, []string{"BTC"}, false); err != nil {
		t.Fatalf("register error: %v", err)
	}
	_, status, _ := reg.Route("BTC", MarketContext{})
	if status != RouteStatusHold {
		t.Fatalf("expected HOLD status for disabled strategy, got %s", status)
	}
	// Enable and route again
	reg2 := NewStrategyRouterRegistry()
	if err := reg2.Register(spec, []string{"BTC"}, true); err != nil {
		t.Fatalf("register error: %v", err)
	}
	_, status, _ = reg2.Route("BTC", MarketContext{})
	if status != RouteStatusSelected {
		t.Fatalf("expected SELECTED status for enabled strategy, got %s", status)
	}
	// Unknown symbol
	_, status, _ = reg2.Route("ETH", MarketContext{})
	if status != RouteStatusUnknown {
		t.Fatalf("expected UNKNOWN for unregistered symbol, got %s", status)
	}
}

// Test List returns distinct specs sorted by ID then version.
func TestListSortedUnique(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	specs := []domain.StrategySpec{{ID: "Z", Version: 1, Family: "book"}, {ID: "A", Version: 2, Family: "book"}, {ID: "Z", Version: 3, Family: "book"}}
	// Register each spec to a distinct symbol
	if err := reg.Register(specs[0], []string{"SYM1"}, true); err != nil {
		t.Fatalf("register %v failed: %v", specs[0], err)
	}
	if err := reg.Register(specs[1], []string{"SYM2"}, true); err != nil {
		t.Fatalf("register %v failed: %v", specs[1], err)
	}
	if err := reg.Register(specs[2], []string{"SYM3"}, true); err != nil {
		t.Fatalf("register %v failed: %v", specs[2], err)
	}
	list := reg.List()
	if len(list) != 3 {
		t.Fatalf("expected 3 unique specs, got %d", len(list))
	}
	// Ordering: A v2, Z v1, Z v3 (ID lexicographic, then version)
	if list[0].ID != "A" || list[0].Version != 2 {
		t.Fatalf("expected first spec A v2, got %v", list[0])
	}
	if list[1].ID != "Z" || list[1].Version != 1 {
		t.Fatalf("expected second spec Z v1, got %v", list[1])
	}
	if list[2].ID != "Z" || list[2].Version != 3 {
		t.Fatalf("expected third spec Z v3, got %v", list[2])
	}
}

// Existing concurrent race test - verifies that only one winner remains.
func TestConcurrentRegisterRace(t *testing.T) {
	reg := NewStrategyRouterRegistry()
	spec := domain.StrategySpec{ID: "A", Version: 1, Family: "book"}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = reg.Register(spec, []string{"BTC"}, true)
	}()
	go func() {
		defer wg.Done()
		_ = reg.Register(spec, []string{"BTC"}, true)
	}()
	wg.Wait()
	v, ok := reg.Resolve("BTC", "A", 1)
	if !ok {
		t.Fatalf("registration failed, no spec found")
	}
	if !v.Enabled {
		t.Fatalf("spec should be enabled")
	}
}
