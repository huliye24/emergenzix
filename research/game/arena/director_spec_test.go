package arena

import (
    "testing"
)

// TestDirectorSpec_ValidCases tests valid proposals.
func TestDirectorSpec_ValidCases(t *testing.T) {
    tests := []struct {
        name string
        json string
    }{
        {
            name: "valid adoption_pct",
            json: `{"seed":123,"symbol":"BTC","base_world":"world1","axis":{"adoption_pct":50},"level":5,"hypothesis":"A hypothesis"}`,
        },
        {
            name: "valid delay_ticks",
            json: `{"seed":456,"symbol":"ETH","base_world":"world2","axis":{"delay_ticks":2},"level":3,"hypothesis":"Another"}`,
        },
        {
            name: "valid depth_pct",
            json: `{"seed":789,"symbol":"BTC","base_world":"world3","axis":{"depth_pct":50},"level":7,"hypothesis":"Hypothesis test"}`,
        },
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            _, err := DirectorSpec_Decode([]byte(tc.json))
            if err != nil {
                t.Fatalf("expected no error, got %v", err)
            }
        })
    }
}

// TestDirectorSpec_InvalidCases tests proposals with violations.
func TestDirectorSpec_InvalidCases(t *testing.T) {
    tests := []struct {
        name string
        json string
    }{
        {
            name: "invalid symbol",
            json: `{"seed":1,"symbol":"XYZ","base_world":"world","axis":{"adoption_pct":50},"level":1,"hypothesis":""}`,
        },
        {
            name: "duplicate key",
            json: `{"seed":1,"seed":2,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50},"level":1,"hypothesis":""}`,
        },
        {
            name: "unknown key",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50},"level":1,"hypothesis":"","budget_override":100}`,
        },
        {
            name: "multiple axis values",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50,"delay_ticks":2},"level":1,"hypothesis":""}`,
        },
        {
            name: "invalid adoption_pct value",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":10},"level":1,"hypothesis":""}`,
        },
        {
            name: "multiple json objects",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50},"level":1,"hypothesis":""}{"seed":2}`,
        },
        {
            name: "hidden seed request",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50},"level":1,"hypothesis":"","hidden_seed":"abc"}`,
        },
        {
            name: "invalid level",
            json: `{"seed":1,"symbol":"BTC","base_world":"world","axis":{"adoption_pct":50},"level":15,"hypothesis":""}`,
        },
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            _, err := DirectorSpec_Decode([]byte(tc.json))
            if err == nil {
                t.Fatalf("expected error, got none")
            }
        })
    }
}
