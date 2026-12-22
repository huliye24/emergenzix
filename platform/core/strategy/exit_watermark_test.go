package strategy

import (
	"testing"
)

const (
	msPerMin  int64 = 60_000
	msPerHour int64 = 60 * msPerMin
)

func TestExitWatermark_Lifecycle(t *testing.T) {
	wm := NewExitWatermark()
	account := "acct1"
	instrumentBTC := "BTCUSDT"
	instrumentETH := "ETHUSDT"

	// 03:59:59.999 UTC close
	closeMs := 3*msPerHour + 59*msPerMin + 59_000 + 999
	wm.UpdateClose(account, instrumentBTC, closeMs)

	// 07:10 exit
	exitMs := 7*msPerHour + 10*msPerMin
	wm.UpdateExit(account, instrumentBTC, exitMs)

	// 07:56 recovery
	recoverMs := 7*msPerHour + 56*msPerMin
	wm.UpdateRecovery(account, instrumentBTC, recoverMs)

	// Signal before recovery – should be rejected
	signalPre := 7*msPerHour + 15*msPerMin
	if wm.Allowed(account, instrumentBTC, signalPre) {
		t.Fatalf("signal at %d should be blocked by watermark %d", signalPre, wm.Watermark(account, instrumentBTC))
	}

	// Signal exactly at recovery – should be rejected (equal not allowed)
	if wm.Allowed(account, instrumentBTC, recoverMs) {
		t.Fatalf("signal at recovery timestamp %d should be blocked", recoverMs)
	}

	// Signal after recovery – should be allowed
	signalPost := 7*msPerHour + 59*msPerMin + 59_000 + 999
	if !wm.Allowed(account, instrumentBTC, signalPost) {
		t.Fatalf("signal at %d should be allowed after recovery", signalPost)
	}

	// Cross‑currency isolation: BTC exit should not affect ETH signals
	if !wm.Allowed(account, instrumentETH, signalPost) {
		t.Fatalf("signal for different instrument should remain allowed")
	}

	// Verify internal watermark value is updated to recoveryMs
	if wm.Watermark(account, instrumentBTC) != recoverMs {
		t.Fatalf("expected watermark %d, got %d", recoverMs, wm.Watermark(account, instrumentBTC))
	}
}

func TestExitWatermark_Baseline(t *testing.T) {
	wm := NewExitWatermark()
	account := "acct2"
	instrument := "BTCUSDT"

	ts1 := 10 * msPerMin
	if !wm.Allowed(account, instrument, ts1) {
		t.Fatalf("without updates, early timestamp should be allowed")
	}

	wm.UpdateExit(account, instrument, ts1)
	if wm.Allowed(account, instrument, ts1) {
		t.Fatalf("timestamp equal to exit should be blocked")
	}
	if !wm.Allowed(account, instrument, ts1+msPerMin) {
		t.Fatalf("timestamp after exit should be allowed")
	}
}
