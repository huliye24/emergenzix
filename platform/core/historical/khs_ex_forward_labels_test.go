package historical

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

func KHSEX05generateBars(start time.Time, step time.Duration, count int, startPrice float64, increment float64) []Bar {
	bars := make([]Bar, count)
	for i := 0; i < count; i++ {
		bars[i] = Bar{Time: start.Add(time.Duration(i) * step), Close: startPrice + float64(i)*increment, Open: 0, High: 0, Low: 0, Volume: 0}
	}
	return bars
}

func TestKHSEX05BuildForwardReturnLabelsSimple(t *testing.T) {
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := KHSEX05generateBars(start, 4*time.Hour, 5, 100, 2)

	horizons := []time.Duration{4 * time.Hour, 8 * time.Hour}

	labels := KHSEX05BuildForwardReturnLabels(bars, horizons, false)
	if len(labels) != 10 {
		t.Fatalf("expected 10 labels, got %d", len(labels))
	}

	for i, l := range labels {
		if i < 7 {
			if !l.Valid {
				t.Fatalf("label %d expected valid", i)
			}
		} else {
			if l.Valid {
				t.Fatalf("label %d expected invalid", i)
			}
		}
	}

	idx := KHSEX05FindLabelIndex(labels, 0, 4*time.Hour)
	if idx == -1 || !labels[idx].Valid || math.Abs(labels[idx].Value-0.02) > 1e-12 {
		t.Fatalf("unexpected value for 4h at index0: %+v", labels[idx])
	}
	idx = KHSEX05FindLabelIndex(labels, 0, 8*time.Hour)
	if idx == -1 || !labels[idx].Valid || math.Abs(labels[idx].Value-0.04) > 1e-12 {
		t.Fatalf("unexpected value for 8h at index0: %+v", labels[idx])
	}
}

func TestKHSEX05BuildForwardReturnLabelsLog(t *testing.T) {
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := KHSEX05generateBars(start, 4*time.Hour, 3, 100, 20)

	horizons := []time.Duration{4 * time.Hour}

	labels := KHSEX05BuildForwardReturnLabels(bars, horizons, true)
	if len(labels) != 3 {
		t.Fatalf("expected 3 labels, got %d", len(labels))
	}

	exp := math.Log(120.0 / 100.0)
	if !labels[0].Valid || math.Abs(labels[0].Value-exp) > 1e-12 {
		t.Fatalf("unexpected log return first label: %+v", labels[0])
	}
	exp = math.Log(140.0 / 120.0)
	if !labels[1].Valid || math.Abs(labels[1].Value-exp) > 1e-12 {
		t.Fatalf("unexpected log return second label: %+v", labels[1])
	}
	if labels[2].Valid {
		t.Fatalf("last label should be invalid: %+v", labels[2])
	}
}

func TestKHSEX05BuildForwardReturnLabelsInvalidPrices(t *testing.T) {
	start := time.Now()
	bars := []Bar{{Time: start, Close: 100}, {Time: start.Add(time.Hour), Close: math.NaN()}, {Time: start.Add(2 * time.Hour), Close: 110}}

	labels := KHSEX05BuildForwardReturnLabels(bars, []time.Duration{time.Hour}, false)
	if len(labels) != 3 {
		t.Fatalf("expected 3 labels, got %d", len(labels))
	}

	idx0 := KHSEX05FindLabelIndex(labels, 0, time.Hour)
	if idx0 == -1 || labels[idx0].Valid {
		t.Fatalf("expected invalid label for index 0 due to future NaN, got %+v", labels[idx0])
	}

	idx1 := KHSEX05FindLabelIndex(labels, 1, time.Hour)
	if idx1 == -1 || labels[idx1].Valid {
		t.Fatalf("expected invalid label for index 1, got %+v", labels[idx1])
	}

	idx2 := KHSEX05FindLabelIndex(labels, 2, time.Hour)
	if idx2 == -1 || labels[idx2].Valid {
		t.Fatalf("expected invalid label for index 2 (no future bar), got %+v", labels[idx2])
	}
}

func TestKHSEX05BuildForwardReturnLabelsMisalignedBars(t *testing.T) {
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := KHSEX05generateBars(start, 4*time.Hour, 4, 100, 2)
	bars = append(bars, Bar{Time: start.Add(17 * time.Hour), Close: 110})

	labels := KHSEX05BuildForwardReturnLabels(bars, []time.Duration{8 * time.Hour}, false)
	validCount := 0
	for _, l := range labels {
		if l.Valid {
			validCount++
		}
	}
	if validCount != 2 {
		t.Fatalf("expected 2 valid labels, got %d", validCount)
	}
}

func KHSEX05BenchmarkBuildForwardReturnLabels(b *testing.B) {
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := KHSEX05generateBars(start, 4*time.Hour, 1000, 100, 0.1)

	horizons := []time.Duration{4 * time.Hour, 8 * time.Hour, 12 * time.Hour}

	for i := 0; i < b.N; i++ {
		_ = KHSEX05BuildForwardReturnLabels(bars, horizons, false)
	}
}

func TestKHSEX05BuildForwardReturnLabelsRandom(t *testing.T) {
	start := time.Now()
	bars := make([]Bar, 10)
	for i := 0; i < 10; i++ {
		bars[i] = Bar{Time: start.Add(time.Duration(i) * time.Hour), Close: rand.Float64() * 1000}
	}

	labels := KHSEX05BuildForwardReturnLabels(bars, []time.Duration{2 * time.Hour}, false)
	for _, l := range labels {
		if l.Valid && (math.IsNaN(l.Value) || math.IsInf(l.Value, 0)) {
			t.Fatalf("label value not finite: %+v", l)
		}
	}
}
