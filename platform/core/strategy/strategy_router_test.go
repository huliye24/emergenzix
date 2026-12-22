package strategy

import (
    "testing"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestRegistryRegisterAndRoute(t *testing.T) {
    reg := NewStrategyRouterRegistry()
    spec1 := domain.StrategySpec{ID: "alpha", Version: 1, Family: "book"}
    spec2 := domain.StrategySpec{ID: "alpha", Version: 2, Family: "book"}
    if err := reg.Register(spec1, []string{"BTC"}, true); err != nil {
        t.Fatalf("register1 failed: %v", err)
    }
    if err := reg.Register(spec2, []string{"BTC"}, true); err != nil {
        t.Fatalf("register2 failed: %v", err)
    }
    chosen, status, _ := reg.Route("BTC", MarketContext{})
    if status != RouteStatusSelected {
        t.Fatalf("expected SELECTED, got %s", status)
    }
    if chosen.ID != "alpha" || chosen.Version != 2 {
        t.Fatalf("expected version 2, got %v", chosen)
    }
    // Re-route again to test determinism
    chosen2, status2, _ := reg.Route("BTC", MarketContext{})
    if status2 != RouteStatusSelected || chosen2.ID != chosen.ID || chosen2.Version != chosen.Version {
        t.Fatalf("deterministic routing failed")
    }
}

func TestRegistryUnknownSymbol(t *testing.T) {
    reg := NewStrategyRouterRegistry()
    _, status, _ := reg.Route("LTC", MarketContext{})
    if status != RouteStatusUnknown {
        t.Fatalf("expected UNKNOWN for unregistered symbol, got %s", status)
    }
}

func TestRoutingMultipleSymbols(t *testing.T) {
    reg := NewStrategyRouterRegistry()
    specBTC := domain.StrategySpec{ID: "btc-strat", Version: 1, Family: "book"}
    specETH := domain.StrategySpec{ID: "eth-strat", Version: 1, Family: "book"}
    reg.Register(specBTC, []string{"BTC"}, true)
    reg.Register(specETH, []string{"ETH"}, true)
    btc, statusBTC, _ := reg.Route("BTC", MarketContext{})
    if statusBTC != RouteStatusSelected || btc.ID != "btc-strat" {
        t.Fatalf("BTC routing failed, got %v", btc)
    }
    eth, statusETH, _ := reg.Route("ETH", MarketContext{})
    if statusETH != RouteStatusSelected || eth.ID != "eth-strat" {
        t.Fatalf("ETH routing failed, got %v", eth)
    }
}
