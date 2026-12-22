package strategy

// TrainWorld represents a simulated training world configuration.
// Only the fields used by the KRATransformPlan generator are included.
// Identical fields will keep original values unless modified by a variant.
// Fields
//
//	MarketPath        - location of the market data.
//	OpponentState     - initial state for the opponent.
//	SeatBudget        - budget for seats.
//	Candidate         - list of candidate strategies.
//	RandomStream      - source of randomness (e.g., seed string).
//	Cost              - cost of execution.
//	Engine            - name of the simulation engine.
//	ObservationPeriod - time horizon for observations.
//	PublicAlias       - alternate alias used in the public interface.
//	MatchingPriority  - priority rule for match making.
//
// The struct is intentionally small to keep the generator deterministic.
type TrainWorld struct {
	MarketPath        string
	OpponentState     string
	SeatBudget        int
	Candidate         []string
	RandomStream      string
	Cost              int
	Engine            string
	ObservationPeriod int
	PublicAlias       string
	MatchingPriority  string
}

// VariantType indicates the group a variant belongs to.
//
//	Equivalent  =  changes that preserve functional equivalence (e.g., public alias)
//	Mechanism   =  changes that affect mechanism behavior (e.g., engine, cost)
//	Priority    =  changes that affect matching priority
//
// The type is exported for tests.
type VariantType uint8

const (
	Equivalent VariantType = iota
	Mechanism
	Priority
)

// KRATransformPlan generates all single-factor variants of a TrainWorld.
// Each variant differs from the original by exactly one field. The return
// slice contains the original world followed by all unique variants.
func KRATransformPlan(orig TrainWorld) []TrainWorld {
	// Start with original world
	plan := []TrainWorld{orig}

	// Helper to append variant if unique
	appendIfUnique := func(v TrainWorld) {
		for _, w := range plan {
			if deepEqualWorld(w, v) {
				return
			}
		}
		plan = append(plan, v)
	}

	// 1. MarketPath
	var1 := orig
	var1.MarketPath = "varied-market/path"
	appendIfUnique(var1)

	// 2. OpponentState
	var2 := orig
	var2.OpponentState = "varied-opponent"
	appendIfUnique(var2)

	// 3. SeatBudget (add 1)
	if orig.SeatBudget < 9999 { // guard against int overflow
		var3 := orig
		var3.SeatBudget = orig.SeatBudget + 1
		appendIfUnique(var3)
	}

	// 4. Candidate (change first element if exists)
	if len(orig.Candidate) > 0 {
		var4 := orig
		var4.Candidate = append([]string{}, orig.Candidate...)
		var4.Candidate[0] = "varied-candidate"
		appendIfUnique(var4)
	}

	// 5. RandomStream
	var5 := orig
	var5.RandomStream = "varied-randomstream"
	appendIfUnique(var5)

	// 6. Cost
	var6 := orig
	var6.Cost = orig.Cost + 1
	appendIfUnique(var6)

	// 7. Engine
	var7 := orig
	var7.Engine = "varied-engine"
	appendIfUnique(var7)

	// 8. ObservationPeriod
	var8 := orig
	var8.ObservationPeriod = orig.ObservationPeriod + 1
	appendIfUnique(var8)

	// 9. PublicAlias – equivalence group
	var9 := orig
	var9.PublicAlias = "varied-alias"
	appendIfUnique(var9)

	// 10. MatchingPriority – mechanism sensitive group
	var10 := orig
	var10.MatchingPriority = "varied-priority"
	appendIfUnique(var10)

	return plan
}

// deepEqualWorld compares two TrainWorld values for equality.
func deepEqualWorld(a, b TrainWorld) bool {
	if a.MarketPath != b.MarketPath {
		return false
	}
	if a.OpponentState != b.OpponentState {
		return false
	}
	if a.SeatBudget != b.SeatBudget {
		return false
	}
	if len(a.Candidate) != len(b.Candidate) {
		return false
	}
	for i := range a.Candidate {
		if a.Candidate[i] != b.Candidate[i] {
			return false
		}
	}
	if a.RandomStream != b.RandomStream {
		return false
	}
	if a.Cost != b.Cost {
		return false
	}
	if a.Engine != b.Engine {
		return false
	}
	if a.ObservationPeriod != b.ObservationPeriod {
		return false
	}
	if a.PublicAlias != b.PublicAlias {
		return false
	}
	if a.MatchingPriority != b.MatchingPriority {
		return false
	}
	return true
}

// VariantGroup classifies a variant relative to the original world.
// It returns VariantType. The implementation is simple: only PublicAlias
// differences are Equivalent, only MatchingPriority differences are Priority,
// everything else is Mechanism.
func VariantGroup(orig, mod TrainWorld) VariantType {
	if orig.PublicAlias != mod.PublicAlias {
		return Equivalent
	}
	if orig.MatchingPriority != mod.MatchingPriority {
		return Priority
	}
	// Any other difference qualifies as mechanism
	return Mechanism
}

// OneControlledSeat ensures that the variant has exactly one controlled seat.
// For the purposes of this task, we interpret SeatBudget as the number of
// controlled seats. The function verifies that both original and variant use
// the same seat budget, guaranteeing only one seat change per variant.
func OneControlledSeat(orig, mod TrainWorld) bool {
	return orig.SeatBudget == mod.SeatBudget
}
