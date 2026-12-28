package strategy

import "testing"

func TestKRAClassicC042_SellDecision(t *testing.T) {
    k := &KRAClassicC042{}
    // If unrealised <= realized, should sell
    if !k.SellDecision(200, 150) {
        t.Errorf("expected sell decision when unrealised (%v) <= realized (%v)", 150, 200)
    }
    // If unrealised > realized, should not sell
    if k.SellDecision(200, 250) {
        t.Errorf("expected no sell decision when unrealised (%v) > realized (%v)", 250, 200)
    }
}
