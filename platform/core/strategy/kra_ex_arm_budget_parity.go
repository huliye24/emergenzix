package strategy

import (
	"fmt"
	"math"
)

// ArmMetadata holds immutable experimental arm parameters
// that must match across comparable experiment arms.
type ArmMetadata struct {
	World          string
	Cohort         string
	InitialCapital float64
	Currency       string
	FixedNotional  float64
	RiskBudget     float64
	Leverage       float64
	MarginMode     string
}

func ParityCheck(lhs, rhs ArmMetadata) error {
	numericFields := []struct {
		name string
		lhs  float64
		rhs  float64
	}{
		{"InitialCapital", lhs.InitialCapital, rhs.InitialCapital},
		{"FixedNotional", lhs.FixedNotional, rhs.FixedNotional},
		{"RiskBudget", lhs.RiskBudget, rhs.RiskBudget},
		{"Leverage", lhs.Leverage, rhs.Leverage},
	}
	for _, f := range numericFields {
		if math.IsNaN(f.lhs) || math.IsInf(f.lhs, 0) {
			return fmt.Errorf("lhs contains invalid numeric value for %s: %v", f.name, f.lhs)
		}
		if f.lhs < 0 {
			return fmt.Errorf("lhs contains negative %s: %v", f.name, f.lhs)
		}
		if math.IsNaN(f.rhs) || math.IsInf(f.rhs, 0) {
			return fmt.Errorf("rhs contains invalid numeric value for %s: %v", f.name, f.rhs)
		}
		if f.rhs < 0 {
			return fmt.Errorf("rhs contains negative %s: %v", f.name, f.rhs)
		}
	}

	if lhs.World != rhs.World {
		return fmt.Errorf("world mismatch: %s vs %s", lhs.World, rhs.World)
	}
	if lhs.Cohort != rhs.Cohort {
		return fmt.Errorf("cohort mismatch: %s vs %s", lhs.Cohort, rhs.Cohort)
	}
	if lhs.InitialCapital != rhs.InitialCapital {
		return fmt.Errorf("initial capital mismatch: %v vs %v", lhs.InitialCapital, rhs.InitialCapital)
	}
	if lhs.Currency != rhs.Currency {
		return fmt.Errorf("currency mismatch: %s vs %s", lhs.Currency, rhs.Currency)
	}
	if lhs.FixedNotional != rhs.FixedNotional {
		return fmt.Errorf("fixed notional mismatch: %v vs %v", lhs.FixedNotional, rhs.FixedNotional)
	}
	if lhs.RiskBudget != rhs.RiskBudget {
		return fmt.Errorf("risk budget mismatch: %v vs %v", lhs.RiskBudget, rhs.RiskBudget)
	}
	if lhs.Leverage != rhs.Leverage {
		return fmt.Errorf("leverage mismatch: %v vs %v", lhs.Leverage, rhs.Leverage)
	}
	if lhs.MarginMode != rhs.MarginMode {
		return fmt.Errorf("margin mode mismatch: %s vs %s", lhs.MarginMode, rhs.MarginMode)
	}
	return nil
}
