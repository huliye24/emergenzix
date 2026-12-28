package strategy

import (
	"errors"
	"fmt"
)

// KILNEAblationPlan defines a deterministic plan for factor ablation experiments.
// It lists base genome, factor set, ablation factors, seed, cohort and cost.
// The plan generates unique trial keys per ablation factor.
// Unsupported factors (i.e., not in the provided factor set) are returned
// in the Unsupported slice.
// The plan is immutable; callers should treat its fields as read‑only.
// The size of the ablation list is bounded by PlanMaxSize.
// It is safe for concurrent use because no mutation occurs after construction.
// All identifiers are prefixed with "KILNE_" to avoid naming collisions.
// The deterministic key generation uses fmt.Sprintf with the order in which
// factors are provided.
// Example key format: "baseID_factorID_seed_cohort"
// No external resources, time or network are accessed.
const KILNE09PlanMaxSize = 100

// KILNEAblationPlan is the main struct returned by the plan constructor.
// Fields are exported for read‑only consumption.
// KILNE prefix ensures naming uniqueness across the codebase.
// The struct is intentionally kept simple.
type KILNE09KILNEAblationPlan struct {
	Base        string
	Factors     []string
	Ablations   []string
	Seed        int64
	Cohort      int
	Cost        int
	TrialKeys   []string
	Unsupported []string
}

// NewKILNEAblationPlan constructs a plan from the supplied parameters.
// It validates that each ablation id is present in the factor set.
// Duplicate ablations are removed preserving the first appearance order.
// Unsupported ids are collected but do not abort the construction.
// If the effective number of ablations exceeds PlanMaxSize an error is returned.
func KILNE09NewKILNEAblationPlan(base string, factors []string, ablate []string, seed int64, cohort, cost int) (*KILNE09KILNEAblationPlan, error) {
	if base == "" {
		return nil, errors.New("base genome cannot be empty")
	}

	factorSet := make(map[string]struct{}, len(factors))
	for _, f := range factors {
		factorSet[f] = struct{}{}
	}

	seen := make(map[string]struct{}, len(ablate))
	uniqueAblate := []string{}
	unsupported := []string{}
	for _, a := range ablate {
		if a == "" {
			continue
		}
		if _, ok := seen[a]; ok {
			continue
		}
		seen[a] = struct{}{}
		if _, ok := factorSet[a]; !ok {
			unsupported = append(unsupported, a)
			continue
		}
		uniqueAblate = append(uniqueAblate, a)
	}

	if len(uniqueAblate) > KILNE09PlanMaxSize {
		return nil, fmt.Errorf("ablation list exceeds allowed size %d", KILNE09PlanMaxSize)
	}

	trialKeys := []string{}
	for _, a := range uniqueAblate {
		key := fmt.Sprintf("%s_%s_%d_%d", base, a, seed, cohort)
		trialKeys = append(trialKeys, key)
	}

	plan := &KILNE09KILNEAblationPlan{
		Base:        base,
		Factors:     factors,
		Ablations:   uniqueAblate,
		Seed:        seed,
		Cohort:      cohort,
		Cost:        cost,
		TrialKeys:   trialKeys,
		Unsupported: unsupported,
	}
	return plan, nil
}
