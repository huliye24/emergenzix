package historical

import "testing"

func TestLab219ResupplySuccess(t *testing.T) {
	f := Lab219Fair{}
	requests := map[string]int{"BTC": 10, "ETH": 5}
	failures := map[string]int{"BTC": 2, "ETH": 0}
	res := f.Resupply(requests, failures, 3)
	if res.Successes["BTC"] != 8 {
		t.Fatalf("expected 8 BTC successes, got %d", res.Successes["BTC"])
	}
	if res.Successes["ETH"] != 5 {
		t.Fatalf("expected 5 ETH successes, got %d", res.Successes["ETH"])
	}
	if len(res.PermanentlyFailed) != 0 {
		t.Fatalf("expected no permanent failures, got %v", res.PermanentlyFailed)
	}
}

func TestLab219PermanentFailure(t *testing.T) {
	f := Lab219Fair{}
	requests := map[string]int{"BTC": 5, "ETH": 5}
	failures := map[string]int{"BTC": 4, "ETH": 0}
	res := f.Resupply(requests, failures, 3)
	if res.Successes["BTC"] != 0 {
		t.Fatalf("expected 0 BTC successes before permanent, got %d", res.Successes["BTC"])
	}
	if len(res.PermanentlyFailed) != 1 || res.PermanentlyFailed[0] != "BTC" {
		t.Fatalf("expected BTC permanent fail, got %v", res.PermanentlyFailed)
	}
}

func TestLab219NoRequests(t *testing.T) {
	f := Lab219Fair{}
	requests := map[string]int{}
	failures := map[string]int{"BTC": 0, "ETH": 0}
	res := f.Resupply(requests, failures, 3)
	if len(res.Successes) != 0 {
		t.Fatalf("expected no successes, got %v", res.Successes)
	}
}
