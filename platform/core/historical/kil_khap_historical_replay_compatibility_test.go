package historical

import (
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKILKHAPKH04ReplayCompatibility(t *testing.T) {
	// Create a minimal bar for testing.
	bar := domain.Bar{
		Instrument:    "EURUSD",
		Interval:      "1h",
		OpenTime:      0,
		CloseTime:     3600000,
		Open:          1.0,
		High:          1.2,
		Low:           0.9,
		Close:         1.1,
		Volume:        0,
		QuoteVolume:   0,
		TakerBuyQuote: 0,
	}

	cfg := DefaultConfig()

	// Run using the current implementation.
	res1, err1 := Run("EURUSD", []domain.Bar{bar}, []domain.Bar{bar}, cfg)
	if err1 != nil {
		t.Fatalf("Run failed: %v", err1)
	}

	// Run using the compatibility wrapper.
	archive := KILKHAPKH04Archive{
		Instrument: "EURUSD",
		BarH4:      []domain.Bar{bar},
		BarD1:      []domain.Bar{bar},
	}
	res2, err2 := KILKHAPKH04ReplayCompatible(archive, cfg)
	if err2 != nil {
		t.Fatalf("KILKHAPKH04ReplayCompatible failed: %v", err2)
	}

	// Compare outputs. They should be deeply equal.
	if !reflect.DeepEqual(res1, res2) {
		t.Errorf("Results differ.\nRun: %+v\nCompatible: %+v", res1, res2)
	}
}
