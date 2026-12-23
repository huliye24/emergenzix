package strategy

import "testing"

const (
	lossMsPerMin  int64 = 60_000
	lossMsPerHour int64 = 60 * lossMsPerMin
)

func TestLoss210Watermark_Lifecycle(t *testing.T) {
	wm := NewLoss210C1Watermark()
	account := "acct1"
	instrumentBTC := "BTCUSDT"

	// 03:59:59.999 close
	closeMs := 3*lossMsPerHour + 59*lossMsPerMin + 59_000 + 999
	wm.UpdateClose(account, instrumentBTC, closeMs)

	// 04:55:05 exit (loss-triggered)
	exitMs := 4*lossMsPerHour + 55*lossMsPerMin + 5_000
	wm.UpdateExit(account, instrumentBTC, exitMs)

	// A signal after the exit is newer than the watermark and may be evaluated.
	reopMs := 4*lossMsPerHour + 55*lossMsPerMin + 51_000
	if !wm.Allowed(account, instrumentBTC, reopMs) {
		t.Fatalf("reopen signal at %d should be allowed after exit watermark %d", reopMs, wm.Watermark(account, instrumentBTC))
	}

	// Signal after exit – should be allowed
	signalPost := 4*lossMsPerHour + 56*lossMsPerMin
	if !wm.Allowed(account, instrumentBTC, signalPost) {
		t.Fatalf("signal at %d should be allowed after exit", signalPost)
	}

	// Cross‑currency isolation: BTC exit should not affect ETH
	instrumentETH := "ETHUSDT"
	if !wm.Allowed(account, instrumentETH, signalPost) {
		t.Fatalf("signal for different instrument should remain allowed")
	}

	// Verify watermark equals exitMs
	if wm.Watermark(account, instrumentBTC) != exitMs {
		t.Fatalf("expected watermark %d, got %d", exitMs, wm.Watermark(account, instrumentBTC))
	}
}

func TestLoss210Watermark_Baseline(t *testing.T) {
	wm := NewLoss210C1Watermark()
	account := "acct2"
	instrument := "BTCUSDT"

	ts1 := 10 * lossMsPerMin
	if !wm.Allowed(account, instrument, ts1) {
		t.Fatalf("without updates, early timestamp should be allowed")
	}

	wm.UpdateExit(account, instrument, ts1)
	if wm.Allowed(account, instrument, ts1) {
		t.Fatalf("timestamp equal to exit should be blocked")
	}
	if !wm.Allowed(account, instrument, ts1+lossMsPerMin) {
		t.Fatalf("timestamp after exit should be allowed")
	}
}
