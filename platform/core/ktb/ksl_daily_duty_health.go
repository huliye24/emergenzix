package ktb

import (
    "sort"
    "time"
)

// DutyState represents the status of a duty slot after census processing.
// The naming follows the categories defined in the KSL duty census spec.
//
//   - NotDue: the duty slot has not started yet.
//   - VerifiedHealthy: an observed receipt exists, completed before the deadline, and validated as healthy.
//   - VerifiedDegraded: an observed receipt exists but either indicates failure, is late, or conflicts.
//   - Missed: the deadline has elapsed and no receipt was observed.
//   - StaleUnverified: receipt is incomplete or evidence is not verified – not used in current tests.
//   - Unknown: insufficient input data to make a determination.
//
// Each state is represented by a distinct integer value.
// It can be used for comparison or string conversion via DutyState.String.
//
// The silence of Unknown may indicate missing expected list or receipt information.
//
type DutyState int

const (
    // duty states atomic values
    DutyStateNotDue DutyState = iota
    DutyStateVerifiedHealthy
    DutyStateVerifiedDegraded
    DutyStateMissed
    DutyStateStaleUnverified
    DutyStateUnknown
)

func (s DutyState) String() string {
    switch s {
    case DutyStateNotDue:
        return "NotDue"
    case DutyStateVerifiedHealthy:
        return "VerifiedHealthy"
    case DutyStateVerifiedDegraded:
        return "VerifiedDegraded"
    case DutyStateMissed:
        return "Missed"
    case DutyStateStaleUnverified:
        return "StaleUnverified"
    default:
        return "Unknown"
    }
}

// ExpectedSlot describes a scheduled duty slot.
// ID uniquely identifies the duty and is matched against observed receipt identities.
// Start is the scheduled start UTC time; Deadline is the window by which the slot must complete.
// AsOf represents the snapshot time of the observation set – passed in for deterministic tests.
// It is currently not used inside the analysis but kept to satisfy spec.
//
// All times are representable in UTC.
//
// The struct is serializable to JSON if needed.
//
// Note: The structure intentionally mirrors the minimal fields required for census.
//
// It is recommended to embed this in larger domain types if additional metadata is needed.
//
// Example:
//   s := ExpectedSlot{ID:"T102.1", Start:time.Unix(1700000000,0), Deadline:time.Unix(1700000600,0)}
//
//
// The responsibilities for converting from raw schedule data are left to callers.
//
// When the spec expands to include system or day validation, the structure remains stable.
//
// If a duty slot appears twice the analysis will classify each ID independently.
//
// The DST is not relevant because all times are UTC.
//
//------------------------------------------------------------------------------

type ExpectedSlot struct {
    ID       string
    Start    time.Time
    Deadline time.Time
    AsOf     time.Time
}

// Receipt represents an observed completion of a duty slot.
// Identity is expected to match ExpectedSlot.ID.
// Completion is the UTC timestamp when the duty completed.
// Validated indicates whether the evidence passed validation (i.e., the duty ran properly).
//
// The struct can be extended to contain further evidence metrics.

type Receipt struct {
    Identity   string
    Completion time.Time
    Validated  bool
}

// DutyResult pairs an ExpectedSlot ID with its classified state.
// The struct is kept lightweight for simple comparision in tests.

type DutyResult struct {
    ID    string
    State DutyState
}

// AnalyzeDutyCensus processes a list of expected duty slots and a set of observed receipts.
// now represents the current UTC time used to evaluate deadlines and not‑due status.
// It returns a slice of DutyResult sorted lexically by ID.
// The function is deterministic and purely functional.
//
// Rules implemented:
//   1. If now < ExpectedSlot.Start: NotDue.
//   2. If now >= Deadline with no matching receipt: Missed.
//   3. If no receipt and now < Deadline: Unknown.
//   4. If multiple receipts for same ID: VerifiedDegraded.
//   5. If single receipt:
//          * If completion > Deadline or > now: VerifiedDegraded
//          * If Validated true: VerifiedHealthy
//          * Else: VerifiedDegraded
//   6. Precise matching of Identity to ID is required – mismatched identities produce no receipt.

func AnalyzeDutyCensus(expected []ExpectedSlot, receipts []Receipt, now time.Time) []DutyResult {
    // map receipts by identity for quick lookup
    recMap := make(map[string][]Receipt)
    for _, r := range receipts {
        recMap[r.Identity] = append(recMap[r.Identity], r)
    }

    var results []DutyResult
    for _, e := range expected {
        // The explicit snapshot as-of is authoritative when supplied; now is
        // only the fallback for callers that do not provide per-slot as-of.
        effectiveNow := now
        if !e.AsOf.IsZero() {
            effectiveNow = e.AsOf
        }
        // ensure deterministic order; raw expected slice order may not be sorted
        var state DutyState
        if effectiveNow.Before(e.Start) {
            state = DutyStateNotDue
        } else {
            recs := recMap[e.ID]
            if len(recs) == 0 {
                if effectiveNow.After(e.Deadline) || effectiveNow.Equal(e.Deadline) {
                    state = DutyStateMissed
                } else {
                    state = DutyStateUnknown
                }
            } else {
                // evaluate receipts
                if len(recs) > 1 {
                    state = DutyStateVerifiedDegraded
                } else {
                    r := recs[0]
                    // Check if receipt completion is within expected window.
                    if r.Completion.IsZero() || r.Completion.Before(e.Start) ||
                        r.Completion.After(e.Deadline) || r.Completion.After(effectiveNow) {
                        state = DutyStateVerifiedDegraded
                    } else if r.Validated {
                        state = DutyStateVerifiedHealthy
                    } else {
                        state = DutyStateStaleUnverified
                    }
                }
            }
        }
        results = append(results, DutyResult{ID: e.ID, State: state})
    }

    // ensure deterministic alphabetical order by ID for test reproducibility
    sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })

    return results
}

// Example human‑readable helper to convert slice of DutyResult into a string report.
// Not required for tests but helpful during debugging.
func DutyCensusReport(results []DutyResult) string {
    var sb string
    for _, r := range results {
        sb += r.ID + ": " + r.State.String() + "\n"
    }
    return sb
}
