package strategy

import (
    "testing"

    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAClassicC051Trend(t *testing.T) {
    s := KRAClassicC051{}
    ctx := Context{}

    upBar := domain.Bar{Instrument: "TEST", Open: 100, Close: 110}
    downBar := domain.Bar{Instrument: "TEST", Open: 110, Close: 100}
    flatBar := domain.Bar{Instrument: "TEST", Open: 100, Close: 100}

    dec := s.OnBar(ctx, upBar)
    if len(dec) != 1 || dec[0].Side != domain.Long {
        t.Fatalf("expected single long entry for upBar, got %v", dec)
    }

    dec = s.OnBar(ctx, downBar)
    if len(dec) != 1 || dec[0].Side != domain.Short {
        t.Fatalf("expected single short entry for downBar, got %v", dec)
    }

    dec = s.OnBar(ctx, flatBar)
    if len(dec) != 0 {
        t.Fatalf("expected no decisions for flatBar, got %v", dec)
    }
}
