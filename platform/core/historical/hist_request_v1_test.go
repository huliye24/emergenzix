package historical

import (
	"encoding/json"
	"testing"
	"time"
)

func TestValidRequest(t *testing.T) {
	req := HistRequestV1{
		RequestID:       "req-001",
		Source:          "test-sys",
		Purpose:         "analysis",
		Contract:        "BTCUSD",
		Start:           time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC),
		End:             time.Date(2021, 1, 2, 0, 0, 0, 0, time.UTC),
		DataCutoff:      1609545600,
		StrategyVersion: "v1.0",
		EngineVersion:   "v2",
		Fee:             0.01,
		Risk:            0.1,
		Seed:            "seed123",
		Budget:          1000.0,
		InputSummaries:  map[string]string{"input1": "desc"},
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	// roundtrip via JSON
	data, err := json.Marshal(&req)
	if err != nil {
		t.Fatalf("marshaling failed: %v", err)
	}
	var got HistRequestV1
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshaling failed: %v", err)
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("roundtrip validation failed: %v", err)
	}
}

func TestEmptyVersions(t *testing.T) {
	req := HistRequestV1{RequestID: "id", Source: "s", Purpose: "p", Contract: "BTCUSD", Start: time.Now(), End: time.Now().Add(1 * time.Hour), DataCutoff: 0, Fee: 0, Risk: 0, Budget: 0}
	err := req.Validate()
	if err == nil || err.Error() != "strategy and engine versions must be specified" {
		t.Fatalf("expected error for empty versions, got %v", err)
	}
}

func TestReversedInterval(t *testing.T) {
	req := HistRequestV1{RequestID: "id", Source: "s", Purpose: "p", Contract: "BTCUSD", Start: time.Now().Add(1 * time.Hour), End: time.Now(), DataCutoff: 0, StrategyVersion: "v", EngineVersion: "e", Fee: 0, Risk: 0, Budget: 0}
	if err := req.Validate(); err == nil {
		t.Fatalf("expected interval validation error")
	}
}

func TestCutoffOutOfBounds(t *testing.T) {
	start := time.Now()
	end := start.Add(1 * time.Hour)
	req := HistRequestV1{RequestID: "id", Source: "s", Purpose: "p", Contract: "BTCUSD", Start: start, End: end, DataCutoff: end.Unix() + 1000, StrategyVersion: "v", EngineVersion: "e", Fee: 0, Risk: 0, Budget: 0}
	if err := req.Validate(); err == nil {
		t.Fatalf("expected cutoff out of bounds error")
	}
}

func TestUnknownField(t *testing.T) {
	data := `{"request_id":"id","source":"s","purpose":"p","contract":"BTCUSD","start":"2021-01-01T00:00:00Z","end":"2021-01-02T00:00:00Z","data_cutoff":1610000000,"strategy_version":"v","engine_version":"e","fee":0.01,"risk":0.1,"seed":"seed","budget":1000,"input_summaries":{"inp":"d"},"extra":"oops"}`
	var req HistRequestV1
	err := json.Unmarshal([]byte(data), &req)
	if err == nil {
		t.Fatalf("expected unknown field error, got nil")
	}
}
