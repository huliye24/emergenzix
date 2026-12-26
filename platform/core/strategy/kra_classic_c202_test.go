package strategy

import (
	"fmt"
	"testing"
	"time"
)

func parseT(layout, value string) time.Time {
	t, _ := time.Parse(layout, value)
	return t
}

func TestAnalyzeC202Simple(t *testing.T) {
	trades := []Trade{
		{No: "T1", Time: parseT("2006-01-02 15:04:05", "2024-01-01 10:00:00"), NetProfit: 5.0},
		{No: "T2", Time: parseT("2006-01-02 15:04:05", "2024-01-01 12:00:00"), NetProfit: -2.0},
		{No: "T3", Time: parseT("2006-01-02 15:04:05", "2024-01-02 09:30:00"), NetProfit: 1.5},
	}
	res := AnalyzeC202(trades, 10)
	if len(res.NetProfitByDate) != 2 || len(res.TradeCountByDate) != 2 {
		t.Fatalf("expected 2 days, got %d and %d", len(res.NetProfitByDate), len(res.TradeCountByDate))
	}
	if res.NetProfitByDate["2024-01-01"] != 3.0 {
		t.Fatalf("expected net 3.0 for 2024-01-01, got %v", res.NetProfitByDate["2024-01-01"])
	}
	if res.TradeCountByDate["2024-01-01"] != 2 {
		t.Fatalf("expected 2 trades for 2024-01-01, got %v", res.TradeCountByDate["2024-01-01"])
	}
	if res.NetProfitByDate["2024-01-02"] != 1.5 {
		t.Fatalf("expected net 1.5 for 2024-01-02, got %v", res.NetProfitByDate["2024-01-02"])
	}
	if res.Overtrade {
		t.Fatalf("did not expect overtrade flag to be set")
	}
}

func TestAnalyzeC202Overtrade(t *testing.T) {
	// 7 trades on same day; threshold 5
	trades := make([]Trade, 7)
	for i := 0; i < 7; i++ {
		trades[i] = Trade{No: fmt.Sprintf("T%d", i+1), Time: parseT("2006-01-02 15:04:05", "2024-01-05 08:00:00"), NetProfit: 1.0}
	}
	res := AnalyzeC202(trades, 5)
	if !res.Overtrade {
		t.Fatalf("expected overtrade flag to be true")
	}
	if res.TradeCountByDate["2024-01-05"] != 7 {
		t.Fatalf("expected 7 trades on 2024-01-05, got %v", res.TradeCountByDate["2024-01-05"])
	}
	if res.NetProfitByDate["2024-01-05"] != 7.0 {
		t.Fatalf("expected net 7.0 on 2024-01-05, got %v", res.NetProfitByDate["2024-01-05"])
	}
}
