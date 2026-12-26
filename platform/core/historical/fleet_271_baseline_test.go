package historical

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestFleet271C4Run(t *testing.T) {
	for _, sym := range []string{"BTCUSDT", "ETHUSDT"} {
		h := generate4hBars(sym, 184*86400000, 222)
		d := generateDailyBars(sym, 0, 221)
		first, err := Fleet271C4Run(sym, h, d)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Fleet271C4Run(sym, h, d)
		if err != nil || !reflect.DeepEqual(first, again) {
			t.Fatal("replay drift", err)
		}
		if first.Version != "state64-baseline-v1" || first.Seed != 0 || first.Config.FeeRate != 0.0005 || first.Config.Slippage != 0.0002 || len(first.InputSHA256) != 64 {
			t.Fatal("baseline identity")
		}
		want, err := Run(sym, h, d, DefaultConfig())
		if err != nil || want.EquityPoints == 0 || !reflect.DeepEqual(first.Result, want) {
			t.Fatal("not Run baseline", err)
		}
		h[0].Volume++
		changed, err := Fleet271C4Run(sym, h, d)
		if err != nil || first.InputSHA256 == changed.InputSHA256 {
			t.Fatal("unbound input", err)
		}
	}
}

func TestFleet271C4CutoffExact(t *testing.T) {
	const s = "BTCUSDT"
	d := generateDailyBars(s, 0, 220)
	// 220 4h bars whose last close is exactly the daily close plus four hours.
	start := d[len(d)-1].CloseTime - 219*(4*60*60*1000)
	h := generate4hBars(s, start, 220)
	if h[len(h)-1].CloseTime != d[len(d)-1].CloseTime+4*60*60*1000 {
		t.Fatal("fixture must differ by exactly four hours")
	}
	if _, err := Fleet271C4Run(s, h, d); err == nil {
		t.Fatal("accepted a 4h cutoff that differs from the daily close")
	}
}

func TestFleet271C4Reject(t *testing.T) {
	const s = "BTCUSDT"
	h, d := generate4hBars(s, 184*86400000, 222), generateDailyBars(s, 0, 221)
	reject := func(sym string, h, d []domain.Bar) {
		t.Helper()
		if b, err := Fleet271C4Run(sym, h, d); err == nil || !reflect.DeepEqual(b, Fleet271C4Baseline{}) {
			t.Fatal("invalid baseline accepted", err)
		}
	}
	reject("", h, d)
	reject("ETHUSDT", h, d)
	reject(s, h[:219], d)
	reject(s, h, d[2:])
	reject(s, h, d[:220])
	reject(s, h[:221], d)
	reject(s, append(append([]domain.Bar{}, h[:5]...), h[6:]...), d)
	h[0].Open = math.NaN()
	reject(s, h, d)
	if err := Fleet271C4Clock(s, "4h", h, 0); err == nil {
		t.Fatal("zero clock step must be rejected, not panic")
	}
}
