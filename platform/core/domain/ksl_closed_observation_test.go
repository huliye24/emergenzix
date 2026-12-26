package domain

import "testing"

// helper to generate a hex zero hash.
func hexZeroHash() string {
	return "0000000000000000000000000000000000000000000000000000000000000000"
}

func TestValidObservations(t *testing.T) {
	tests := []struct {
		name  string
		obs   KSLClosedObservation
		valid bool
	}{
		{
			name: "long up/up",
			obs: KSLClosedObservation{
				Instrument:      "BTCUSD",
				AsOfMs:          1000,
				CloseMs:         500,
				State:           63, // 111111
				Label:           "111111",
				Side:            Long,
				Trend1D:         "up",
				Trend4H:         "up",
				Source:          "paper",
				DataHash:        hexZeroHash(),
				ContractVersion: ContractVersionKslClosedObservation,
			},
			valid: true,
		},
		{
			name: "short down/down",
			obs: KSLClosedObservation{
				Instrument:      "ETHUSD",
				AsOfMs:          2000,
				CloseMs:         1000,
				State:           1, // 000001
				Label:           "000001",
				Side:            Short,
				Trend1D:         "down",
				Trend4H:         "down",
				Source:          "synthetic",
				DataHash:        hexZeroHash(),
				ContractVersion: ContractVersionKslClosedObservation,
			},
			valid: true,
		},
		{
			name: "flat up/down",
			obs: KSLClosedObservation{
				Instrument:      "EURUSD",
				AsOfMs:          3000,
				CloseMs:         1500,
				State:           32, // 100000: 1d up, 4h not-up
				Label:           "100000",
				Side:            Flat,
				Trend1D:         "up",
				Trend4H:         "down",
				Source:          "historical",
				DataHash:        hexZeroHash(),
				ContractVersion: ContractVersionKslClosedObservation,
			},
			valid: true,
		},
		{
			name: "state0 legend flat range/range",
			obs: KSLClosedObservation{
				Instrument:      "LTCUSD",
				AsOfMs:          4000,
				CloseMs:         2000,
				State:           0,
				Label:           "000000",
				Side:            Flat,
				Trend1D:         "range",
				Trend4H:         "range",
				Source:          "paper",
				DataHash:        hexZeroHash(),
				ContractVersion: ContractVersionKslClosedObservation,
			},
			valid: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.obs.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("expected valid=%v, got error %v", tt.valid, err)
			}
		})
	}
}

func TestStateBitsMustMatchTrends(t *testing.T) {
	obs := KSLClosedObservation{
		Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000",
		Side: Long, Trend1D: "up", Trend4H: "up", Source: "paper",
		DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation,
	}
	if err := obs.Validate(); err == nil {
		t.Fatal("State=0/Label=000000 with up/up Long was accepted")
	}
	// State 0 remains legitimate when both trend bits are genuinely 0.
	obs.Trend1D, obs.Trend4H, obs.Side = "range", "range", Flat
	if err := obs.Validate(); err != nil {
		t.Fatalf("legitimate all-zero state was rejected: %v", err)
	}
}

func TestAllowedSourceWhitelistCannotBeBypassed(t *testing.T) {
	old, had := AllowedSource["live"]
	AllowedSource["live"] = struct{}{}
	defer func() {
		if had {
			AllowedSource["live"] = old
		} else {
			delete(AllowedSource, "live")
		}
	}()
	obs := KSLClosedObservation{
		Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000",
		Side: Flat, Trend1D: "range", Trend4H: "range", Source: "live",
		DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation,
	}
	if err := obs.Validate(); err == nil {
		t.Fatal("mutating AllowedSource bypassed the source whitelist")
	}
}

func TestArbitraryStateBitsDoNotDetermineDirection(t *testing.T) {
	base := KSLClosedObservation{
		Instrument: "BTC", AsOfMs: 100, CloseMs: 50, Source: "paper",
		DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation,
	}
	cases := []struct {
		name             string
		state            int
		label            string
		trend1d, trend4h string
		side             Side
	}{
		{"non-trend bits 100000", 32, "100000", "up", "range", Flat},
		{"non-trend bits 010000", 16, "010000", "range", "up", Flat},
		{"non-trend bits 111100", 60, "111100", "up", "up", Long},
		{"non-trend bits 000011", 3, "000011", "down", "down", Short},
		{"all zero mature range", 0, "000000", "range", "range", Flat},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			obs := base
			obs.State, obs.Label, obs.Trend1D, obs.Trend4H, obs.Side = c.state, c.label, c.trend1d, c.trend4h, c.side
			if err := obs.Validate(); err != nil {
				t.Fatalf("valid arbitrary state bits rejected: %v", err)
			}
		})
	}
	// Non-trend bits must not override the trend-derived side.
	for _, bad := range []KSLClosedObservation{
		{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 32, Label: "100000", Trend1D: "up", Trend4H: "range", Side: Long, Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 3, Label: "000011", Trend1D: "down", Trend4H: "down", Side: Long, Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
	} {
		if err := bad.Validate(); err == nil {
			t.Fatalf("non-trend bits overrode direction: %+v", bad)
		}
	}
}

func TestInvalidTrendValues(t *testing.T) {
	base := KSLClosedObservation{
		Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000",
		Side: Flat, Trend1D: "range", Trend4H: "range", Source: "paper",
		DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation,
	}
	for _, bad := range []struct{ t1, t4 string }{
		{"", "range"}, {"range", ""}, {"bullish", "range"}, {"range", "sideways"}, {"Up", "range"},
	} {
		obs := base
		obs.Trend1D, obs.Trend4H = bad.t1, bad.t4
		if err := obs.Validate(); err == nil {
			t.Fatalf("invalid trend accepted: %q / %q", bad.t1, bad.t4)
		}
	}
}

func TestInvalidObservations(t *testing.T) {
	tests := []struct {
		name string
		obs  KSLClosedObservation
	}{
		{
			name: "blank instrument",
			obs:  KSLClosedObservation{Instrument: "", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "nonpositive timestamps",
			obs:  KSLClosedObservation{Instrument: "ETH", AsOfMs: 0, CloseMs: 0, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "close after asof",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 200, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "state out of bounds",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 64, Label: "100000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "label mismatch",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 1, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "label nonbinary",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "abcdef", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "invalid side",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Side(2), Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "trends up/up but side short",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Short, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "invalid source",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "bad", DataHash: hexZeroHash(), ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "invalid hash length",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: "1234", ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "invalid hash nonhex",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", ContractVersion: ContractVersionKslClosedObservation},
		},
		{
			name: "bad contract version",
			obs:  KSLClosedObservation{Instrument: "BTC", AsOfMs: 100, CloseMs: 50, State: 0, Label: "000000", Side: Flat, Trend1D: "up", Trend4H: "up", Source: "paper", DataHash: hexZeroHash(), ContractVersion: "bad-version"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.obs.Validate(); err == nil {
				t.Fatalf("expected error for %s", tt.name)
			}
		})
	}
}
