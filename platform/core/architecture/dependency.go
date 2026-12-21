// ... existing code ...
var Rules = []Rule{
	{
		Path: "domain",
		Note: "domain is the base layer and may not import any core package",
	},
	{
		Path:  "risk",
		Allow: []string{"domain"},
		Note:  "one risk kernel with domain-only inputs",
	},
	{
		Path:  "ledger",
		Allow: []string{"domain"},
		Note:  "one ledger with domain-only inputs",
	},
	{
		Path:    "feature",
		Subtree: true,
		Allow:   []string{"domain"},
		Note:    "features are pure transforms over domain types",
	},
	{
		Path:  "strategy",
		Allow: []string{"domain"},
		Note:  "strategy contracts depend on domain only",
	},
	{
		Path:  "strategy/state64ladder",
		Allow: []string{"domain", "feature/state64"},
		Note:  "the ladder composes domain and the state64 feature",
	},
	{
		Path:  "historical",
		Allow: []string{"domain", "feature", "risk", "ledger", "strategy"},
		Note:  "the backtest harness wires features, risk, ledger and strategies",
	},
+    {
+        Path: "notifications",
+        Note: "notifications package implements alerting interface; only stdlib imports allowed",
+    },
	{
		Path: "architecture",
		Note: "the enforcer itself may not import core packages",
	},
}
