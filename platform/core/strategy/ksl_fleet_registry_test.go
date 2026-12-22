package strategy

import (
	"testing"
	"time"
)

func TestRegisterSuccess(t *testing.T) {
	reg := NewKSLFleetRegistry()
	ticket := "T1"
	expiry := time.Now().Add(time.Hour)
	if err := reg.Register("BTC", "v1", ticket, expiry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	act := reg.Active("BTC")
	if act == nil || act.Version != "v1" || act.Ticket != ticket {
		t.Fatalf("active entry incorrect: %+v", act)
	}
}

func TestTicketConflict(t *testing.T) {
	reg := NewKSLFleetRegistry()
	ticket := "T2"
	expiry := time.Now().Add(time.Hour)
	_ = reg.Register("BTC", "v1", ticket, expiry)
	if err := reg.Register("ETH", "v1", ticket, expiry); err != ErrTicketConflict {
		t.Fatalf("expected ticket conflict error, got %v", err)
	}
}

func TestExpiredTicket(t *testing.T) {
	reg := NewKSLFleetRegistry()
	expired := time.Now().Add(-time.Hour)
	if err := reg.Register("BTC", "v1", "T3", expired); err != ErrTicketExpired {
		t.Fatalf("expected ticket expired error, got %v", err)
	}
}

func TestRetireOnReplace(t *testing.T) {
	reg := NewKSLFleetRegistry()
	expiry := time.Now().Add(time.Hour)
	_ = reg.Register("BTC", "v1", "T4", expiry)
	if reg.Active("BTC").Retired {
		t.Fatalf("first entry should be active")
	}
	_ = reg.Register("BTC", "v2", "T5", expiry)
	if reg.Active("BTC").Version != "v2" {
		t.Fatalf("active version should be v2")
	}
	hist := reg.History("BTC")
	if len(hist) != 2 {
		t.Fatalf("history should contain two entries, got %d", len(hist))
	}
	if !hist[0].Retired {
		t.Fatalf("first entry should be retired in history")
	}
}
