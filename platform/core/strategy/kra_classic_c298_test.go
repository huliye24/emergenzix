package strategy

import "testing"

func TestKRAClassicC298Correlation(t *testing.T) {
	k := &KRAClassicC298{}

	acctA := Account{ID: "acct1"}
	acctB := Account{ID: "acct2"}
	acctC := Account{ID: "acct1"}

	if got := k.Correlation(acctA, acctB); got != 0.0 {
		t.Errorf("expected 0.0 correlation for distinct IDs, got %v", got)
	}

	if got := k.Correlation(acctA, acctC); got != 1.0 {
		t.Errorf("expected 1.0 correlation for same ID, got %v", got)
	}
}

func TestKRAClassicC298Evaluate(t *testing.T) {
	k := &KRAClassicC298{}

	accounts := []Account{{ID: "a1"}, {ID: "a2"}, {ID: "a3"}}
	if got := k.Evaluate(accounts, 0.9); got {
		t.Errorf("expected false for distinct accounts, got true")
	}

	accounts = []Account{{ID: "dup"}, {ID: "dup"}}
	if !k.Evaluate(accounts, 0.9) {
		t.Errorf("expected true for identical accounts")
	}
}
