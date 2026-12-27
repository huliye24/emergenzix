package historical

import (
	"testing"
	"time"
)

// helper to create a trade conveniently.
func krafabioc324MkTraded(id string, side KRAFABIOC324Side, price, qty float64, ts time.Time) KRAFABIOC324ExchangeTrade {
	return KRAFABIOC324ExchangeTrade{
		ID:            id,
		Price:         price,
		Quantity:      qty,
		AggressorSide: side,
		Time:          ts,
		AvailableAt:   ts,
	}
}

func TestKRAFABIOC324AggressionTapeSpeedZeroTrades(t *testing.T) {
	window := 5 * time.Second
	res := KRAFABIOC324AggressionTapeSpeed([]KRAFABIOC324ExchangeTrade{}, window, 1000)
	if res.VolumeBuy != 0 || res.VolumeSell != 0 || res.UnknownCount != 0 || res.LargeTradeCount != 0 {
		t.Fatalf("expected zeros for all counters, got %+v", res)
	}
}

func TestKRAFABIOC324AggressionTapeSpeedSingleBuy(t *testing.T) {
	ts := time.Now()
	trade := krafabioc324MkTraded("T1", KRAFABIOC324SideBuy, 10.5, 100, ts)
	window := 20 * time.Second
	res := KRAFABIOC324AggressionTapeSpeed([]KRAFABIOC324ExchangeTrade{trade}, window, 500)
	expectedVolume := trade.Price * trade.Quantity
	if res.VolumeBuy != expectedVolume {
		t.Fatalf("expected VolumeBuy %v, got %v", expectedVolume, res.VolumeBuy)
	}
	if res.VolumeSell != 0 {
		t.Fatalf("expected VolumeSell 0, got %v", res.VolumeSell)
	}
	if res.Delta != expectedVolume {
		t.Fatalf("expected Delta %v, got %v", expectedVolume, res.Delta)
	}
	if res.CVD != expectedVolume {
		t.Fatalf("expected CVD %v, got %v", expectedVolume, res.CVD)
	}
	if res.UnknownCount != 0 {
		t.Fatalf("expected UnknownCount 0, got %v", res.UnknownCount)
	}
	if res.LargeTradeCount != 0 {
		t.Fatalf("expected LargeTradeCount 0, got %v", res.LargeTradeCount)
	}
	if res.PrintsPerSecond != 1.0/float64(window.Seconds()) {
		t.Fatalf("unexpected PrintsPerSecond %v", res.PrintsPerSecond)
	}
	if res.QuantityPerSecond != trade.Quantity/float64(window.Seconds()) {
		t.Fatalf("unexpected QuantityPerSecond %v", res.QuantityPerSecond)
	}
}

func TestKRAFABIOC324AggressionTapeSpeedMultipleTrades(t *testing.T) {
	ts := time.Now()
	trades := []KRAFABIOC324ExchangeTrade{
		krafabioc324MkTraded("T1", KRAFABIOC324SideBuy, 10, 200, ts),
		krafabioc324MkTraded("T2", KRAFABIOC324SideSell, 20, 150, ts),
		krafabioc324MkTraded("T3", KRAFABIOC324SideUnknown, 15, 50, ts),
		krafabioc324MkTraded("T4", KRAFABIOC324SideBuy, 12, 600, ts),
	}
	window := 10 * time.Second
	res := KRAFABIOC324AggressionTapeSpeed(trades, window, 500)

	// Expected calculations
	expectVolumeBuy := float64(10)*200 + float64(12)*600
	expectVolumeSell := float64(20) * 150
	if res.VolumeBuy != expectVolumeBuy {
		t.Fatalf("VolumeBuy expected %v got %v", expectVolumeBuy, res.VolumeBuy)
	}
	if res.VolumeSell != expectVolumeSell {
		t.Fatalf("VolumeSell expected %v got %v", expectVolumeSell, res.VolumeSell)
	}
	if res.UnknownCount != 1 {
		t.Fatalf("UnknownCount expected 1 got %v", res.UnknownCount)
	}
	if res.LargeTradeCount != 1 {
		t.Fatalf("LargeTradeCount expected 1 got %v", res.LargeTradeCount)
	}
	if res.LargeTradePct != 0.25 {
		t.Fatalf("LargeTradePct expected 0.25 got %v", res.LargeTradePct)
	}
	if res.Delta != expectVolumeBuy-expectVolumeSell {
		t.Fatalf("Delta expected %v got %v", expectVolumeBuy-expectVolumeSell, res.Delta)
	}
	if res.CVD != res.Delta {
		t.Fatalf("CVD expected %v got %v", res.Delta, res.CVD)
	}
	if res.PrintsPerSecond != 4.0/float64(window.Seconds()) {
		t.Fatalf("PrintsPerSecond expected %v got %v", 4.0/float64(window.Seconds()), res.PrintsPerSecond)
	}
	totalQty := 200 + 150 + 50 + 600
	if res.QuantityPerSecond != float64(totalQty)/float64(window.Seconds()) {
		t.Fatalf("QuantityPerSecond expected %v got %v", float64(totalQty)/float64(window.Seconds()), res.QuantityPerSecond)
	}
}

func TestKRAFABIOC324AggressionTapeSpeedLargeThresholdZero(t *testing.T) {
	ts := time.Now()
	trade := krafabioc324MkTraded("T1", KRAFABIOC324SideBuy, 10, 600, ts)
	res := KRAFABIOC324AggressionTapeSpeed([]KRAFABIOC324ExchangeTrade{trade}, 5*time.Second, 0)
	if res.LargeTradeCount != 0 {
		t.Fatalf("LargeTradeCount expected 0 with zero threshold, got %v", res.LargeTradeCount)
	}
	if res.LargeTradePct != 0 {
		t.Fatalf("LargeTradePct expected 0 with zero threshold, got %v", res.LargeTradePct)
	}
}

func TestKRAFABIOC324AggressionTapeSpeedZeroWindow(t *testing.T) {
	ts := time.Now()
	trade := krafabioc324MkTraded("T1", KRAFABIOC324SideBuy, 10, 600, ts)
	res := KRAFABIOC324AggressionTapeSpeed([]KRAFABIOC324ExchangeTrade{trade}, 0, 500)
	if res.VolumeBuy != 0 || res.VolumeSell != 0 || res.PrintsPerSecond != 0 || res.QuantityPerSecond != 0 {
		t.Fatalf("Expected zero metrics for zero window, got %+v", res)
	}
}
