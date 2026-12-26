package strategy

// ClassicC231 represents the bullish outsourcing line reversal short strategy.
// This placeholder implementation provides a minimal viable structure
// that can be compiled and unit‑tested.
//
// In a full implementation this would contain the logic to
// evaluate market data, identify the bullish outsourcing line,
// and generate a reverse short order. For the purpose of this
// test harness, it simply returns a deterministic placeholder
// string so that tests can verify the integration.

// ClassicC231 is an empty struct used to group strategy methods.
type ClassicC231 struct{}

// NewClassicC231 constructs a new ClassicC231 instance.
func NewClassicC231() *ClassicC231 { return &ClassicC231{} }

// Evaluate executes the strategy logic against a market snapshot.
// Here it returns a static string as a placeholder.
func (c *ClassicC231) Evaluate() string { return "placeholder" }

// Version returns the strategy version string.
func (c *ClassicC231) Version() string { return "C231-1.0" }
