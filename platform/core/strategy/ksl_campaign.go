package strategy

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// KSLCampaign represents a frozen campaign configuration.
// The struct holds key campaign attributes and can output a
// human‑readable representation via String.
// Fields are intentionally simple to keep tests focused.
// The type is part of the 'strategy' package and is not used by
// other modules; it is added for the test harness.

type KSLCampaign struct {
	SessionID        string
	Symbol           string
	Strategy         map[string]any
	Cycle            int
	TrainWindow      time.Duration
	ValidWindow      time.Duration
	Experiment       string
	ComputeLimit     int
	Counterexamples  []string
	NegativeControls []string
}

// NewCampaign allocates a KSLCampaign with the given session ID.
func NewCampaign(id string) *KSLCampaign {
	return &KSLCampaign{SessionID: id}
}

// Freeze sets a flag indicating the campaign is frozen. In this simplified
// implementation we do not store the flag, but the function mirrors the
// intended API.
func (c *KSLCampaign) Freeze() {
	// placeholder: no-op
}

// String returns a helpful string including all significant fields.
func (c *KSLCampaign) String() string {
	var b strings.Builder
	b.WriteString("KSLCampaign{SessionID: " + c.SessionID)
	if c.Symbol != "" {
		b.WriteString(", Symbol: " + c.Symbol)
	}
	if len(c.Strategy) > 0 {
		b.WriteString(", Strategy: " + strategyValues(c.Strategy))
	}
	if c.Cycle != 0 {
		b.WriteString(", Cycle: " + itoa(c.Cycle))
	}
	if c.TrainWindow > 0 {
		b.WriteString(", TrainWindow: " + c.TrainWindow.String())
	}
	if c.ValidWindow > 0 {
		b.WriteString(", ValidWindow: " + c.ValidWindow.String())
	}
	if c.Experiment != "" {
		b.WriteString(", Experiment: " + c.Experiment)
	}
	if c.ComputeLimit != 0 {
		b.WriteString(", ComputeLimit: " + itoa(c.ComputeLimit))
	}
	if len(c.Counterexamples) > 0 {
		b.WriteString(", Counterexamples: " + strings.Join(c.Counterexamples, ", "))
	}
	if len(c.NegativeControls) > 0 {
		b.WriteString(", NegativeControls: " + strings.Join(c.NegativeControls, ", "))
	}
	b.WriteString("}")
	return b.String()
}

// strategyValues returns a stable key=value summary including values.
func strategyValues(m map[string]any) string {
	ks := keys(m)
	parts := make([]string, 0, len(ks))
	for _, k := range ks {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

// keys returns a sorted slice of map keys.
func keys(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// itoa converts an int to string.
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
