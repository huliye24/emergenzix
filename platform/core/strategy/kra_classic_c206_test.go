package strategy

import (
	"testing"
	"time"
)

func TestDetectAnomalies_MonotonicCalls(t *testing.T) {
	now := time.Now()
	quotes := []Quote{
		{Expiry: now.Add(24 * time.Hour), Strike: 100, IsCall: true, Price: 5.0, Updated: now},
		{Expiry: now.Add(24 * time.Hour), Strike: 110, IsCall: true, Price: 6.0, Updated: now},
		{Expiry: now.Add(24 * time.Hour), Strike: 120, IsCall: true, Price: 7.0, Updated: now},
	}
	anomalies := DetectAnomalies(quotes, now, time.Minute)
	if len(anomalies) != 0 {
		t.Fatalf("expected no anomalies, got %v", anomalies)
	}
}

func TestDetectAnomalies_NonMonotonicCalls(t *testing.T) {
	now := time.Now()
	quotes := []Quote{
		{Expiry: now.Add(24 * time.Hour), Strike: 100, IsCall: true, Price: 5.0, Updated: now},
		{Expiry: now.Add(24 * time.Hour), Strike: 110, IsCall: true, Price: 4.5, Updated: now},
	}
	anomalies := DetectAnomalies(quotes, now, time.Minute)
	if len(anomalies) != 1 {
		t.Fatalf("expected one anomaly, got %v", anomalies)
	}
}

func TestDetectAnomalies_StaleQuote(t *testing.T) {
	now := time.Now()
	stale := now.Add(-10 * time.Minute)
	quotes := []Quote{
		{Expiry: now.Add(24 * time.Hour), Strike: 100, IsCall: true, Price: 5.0, Updated: stale},
		{Expiry: now.Add(24 * time.Hour), Strike: 110, IsCall: true, Price: 6.0, Updated: now},
	}
	anomalies := DetectAnomalies(quotes, now, 5*time.Minute)
	if len(anomalies) != 0 {
		t.Fatalf("expected no anomalies after dropping stale quote, got %v", anomalies)
	}
}
