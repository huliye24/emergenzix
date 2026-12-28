package strategy

import (
	"testing"
	"time"
)

func TestT900x326WeeklyMultiplier(t *testing.T) {
	// Monday, 2024-01-01
	monday := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326WeeklyMultiplier(monday) != 1.2 {
		t.Fatalf("expected 1.2 on Monday, got %v", T900x326WeeklyMultiplier(monday))
	}
	// Wednesday, 2024-01-03
	wednesday := time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326WeeklyMultiplier(wednesday) != 1.2 {
		t.Fatalf("expected 1.2 on Wednesday, got %v", T900x326WeeklyMultiplier(wednesday))
	}
	// Friday, 2024-01-05
	friday := time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326WeeklyMultiplier(friday) != 0.8 {
		t.Fatalf("expected 0.8 on Friday, got %v", T900x326WeeklyMultiplier(friday))
	}
	// Thursday, 2024-01-04
	thursday := time.Date(2024, time.January, 4, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326WeeklyMultiplier(thursday) != 1.0 {
		t.Fatalf("expected 1.0 on Thursday, got %v", T900x326WeeklyMultiplier(thursday))
	}
}

func TestT900x326MonthlyMultiplier(t *testing.T) {
	// January
	jan := time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326MonthlyMultiplier(jan) != 1.3 {
		t.Fatalf("expected 1.3 in January, got %v", T900x326MonthlyMultiplier(jan))
	}
	// December
	dec := time.Date(2024, time.December, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326MonthlyMultiplier(dec) != 1.3 {
		t.Fatalf("expected 1.3 in December, got %v", T900x326MonthlyMultiplier(dec))
	}
	// July
	jul := time.Date(2024, time.July, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326MonthlyMultiplier(jul) != 0.9 {
		t.Fatalf("expected 0.9 in July, got %v", T900x326MonthlyMultiplier(jul))
	}
	// August
	aug := time.Date(2024, time.August, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326MonthlyMultiplier(aug) != 0.9 {
		t.Fatalf("expected 0.9 in August, got %v", T900x326MonthlyMultiplier(aug))
	}
	// March
	mar := time.Date(2024, time.March, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326MonthlyMultiplier(mar) != 1.0 {
		t.Fatalf("expected 1.0 in March, got %v", T900x326MonthlyMultiplier(mar))
	}
}

func TestT900x326UTCHourMultiplier(t *testing.T) {
	// 02:00 UTC
	early := time.Date(2024, time.January, 1, 2, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326UTCHourMultiplier(early) != 0.85 {
		t.Fatalf("expected 0.85 early hour, got %v", T900x326UTCHourMultiplier(early))
	}
	// 13:00 UTC
	peak := time.Date(2024, time.January, 1, 13, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326UTCHourMultiplier(peak) != 1.15 {
		t.Fatalf("expected 1.15 peak hour, got %v", T900x326UTCHourMultiplier(peak))
	}
	// 21:00 UTC
	late := time.Date(2024, time.January, 1, 21, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326UTCHourMultiplier(late) != 0.85 {
		t.Fatalf("expected 0.85 late hour, got %v", T900x326UTCHourMultiplier(late))
	}
	// 10:00 UTC
	normal := time.Date(2024, time.January, 1, 10, 0, 0, 0, time.UTC).UnixMilli()
	if T900x326UTCHourMultiplier(normal) != 1.0 {
		t.Fatalf("expected 1.0 normal hour, got %v", T900x326UTCHourMultiplier(normal))
	}
}

func TestT900x326TotalSeasonalFactor(t *testing.T) {
	// Pick a timestamp: 2024-01-03 13:00 UTC (Wednesday, Jan 3, 13:00 UTC)
	timestamp := time.Date(2024, time.January, 3, 13, 0, 0, 0, time.UTC).UnixMilli()
	// Expected factors: Weekly 1.2, Monthly 1.3 (Jan), UTCHour 1.15 => product
	expected := 1.2 * 1.3 * 1.15
	actual := T900x326TotalSeasonalFactor(timestamp)
	if actual != expected {
		t.Fatalf("expected total %v, got %v", expected, actual)
	}
}
