package risk

import "testing"

func TestConfigValidation(t *testing.T) {
	base := DefaultConfig()
	tests := []struct {
		name      string
		mutate    func(*Config)
		expectErr bool
	}{
		{"capital <=0", func(c *Config) { c.CapitalUSDT = 0 }, true},
		{"capital negative", func(c *Config) { c.CapitalUSDT = -5 }, true},
		{"totalrisk <=0", func(c *Config) { c.TotalRiskUSDT = 0 }, true},
		{"totalrisk negative", func(c *Config) { c.TotalRiskUSDT = -10 }, true},
		{"trangerrisk <=0", func(c *Config) { c.TrancheRiskUSDT = 0 }, true},
		{"trangerrisk negative", func(c *Config) { c.TrancheRiskUSDT = -1 }, true},
		{"trangerrisk > totalrisk", func(c *Config) { c.TrancheRiskUSDT = 30 }, true},
		{"trangerrisk == totalrisk", func(c *Config) { c.TrancheRiskUSDT = c.TotalRiskUSDT }, false},
		{"maxtranches <=0", func(c *Config) { c.MaxTranches = 0 }, true},
		{"maxtranches negative", func(c *Config) { c.MaxTranches = -3 }, true},
		{"cumulativeloss <=0", func(c *Config) { c.CumulativeLossUSDT = 0 }, true},
		{"cumulativeloss negative", func(c *Config) { c.CumulativeLossUSDT = -2 }, true},
		{"btcmaxleverage <=0", func(c *Config) { c.BTCMaxLeverage = 0 }, true},
		{"btcmaxleverage negative", func(c *Config) { c.BTCMaxLeverage = -4 }, true},
		{"ethmaxleverage <=0", func(c *Config) { c.ETHMaxLeverage = 0 }, true},
		{"ethmaxleverage negative", func(c *Config) { c.ETHMaxLeverage = -5 }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.mutate(&cfg)
			if _, err := New(cfg); (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v got err=%v", tc.expectErr, err)
			}
		})
	}
	// valid default config should create engine
	if _, err := New(DefaultConfig()); err != nil {
		t.Fatalf("valid default config should not error, got %v", err)
	}
}
