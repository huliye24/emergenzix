package ktb

import (
	"strings"
	"testing"
)

func TestValidateLedger(t *testing.T) {
	// baseline valid ledger: BUY and SELL of 100 each, same fee asset
	entry1 := Entry{ID: "tx1", Amount: 100, Direction: "BUY", Asset: "BTC", FeeAsset: "BTC", Fee: 0.001}
	entry2 := Entry{ID: "tx2", Amount: 100, Direction: "SELL", Asset: "BTC", FeeAsset: "BTC", Fee: 0.001}
	base := NewLedger(entry1, entry2)

	tests := []struct {
		name    string
		ledger  Ledger
		wantErr bool
		errPart string
	}{
		{"valid", base, false, ""},
		{"duplicate", CorruptDuplicate(base, entry1), true, "duplicate"},
		{"direction flip", CorruptDirectionFlip(base, "tx1"), true, "net amount"},
		{"missing part", CorruptMissingPart(base, "tx2"), true, "net amount"},
		{"cross asset", CorruptCrossAsset(base, "tx1", "ETH"), true, "fee asset"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLedger(tt.ledger)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				if !strings.Contains(err.Error(), tt.errPart) {
					t.Fatalf("expected error containing %q, got %s", tt.errPart, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %s", err.Error())
				}
			}
		})
	}
}
