package strategy

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// KILNE14Source identifies which independent research side produced a receipt.
type KILNE14Source string

const (
	KILNE14SourceFE KILNE14Source = "fe"
	KILNE14SourceNE KILNE14Source = "ne"
)

// KILNE14Finding is an explicit caller-supplied finding category. Routing is
// derived only from these explicit findings and the frozen precedence below.
// Poor profitability, missing data or exhausted retries are never inferred
// from metrics; they must be reported explicitly by the caller.
type KILNE14Finding string

const (
	KILNE14FindingFactorEvidenceFailure      KILNE14Finding = "factor_evidence_failure"
	KILNE14FindingFactorRedundancy           KILNE14Finding = "factor_redundancy"
	KILNE14FindingStrategyCombinationFailure KILNE14Finding = "strategy_combination_failure"
	KILNE14FindingCostErosion                KILNE14Finding = "cost_erosion"
	KILNE14FindingMarketStateShift           KILNE14Finding = "market_state_shift"
	KILNE14FindingInsufficientData           KILNE14Finding = "insufficient_data"
	KILNE14FindingCodeFailure                KILNE14Finding = "code_failure"
	KILNE14FindingUnknown                    KILNE14Finding = "unknown"
)

// KILNE14Route is a typed next-hypothesis routing suggestion. It is only a
// suggestion; this primitive never dispatches workers, mutates hypotheses,
// retries tasks or changes any strategy registry.
type KILNE14Route string

const (
	KILNE14RouteFEHypothesisReview  KILNE14Route = "fe_hypothesis_review"
	KILNE14RouteNECombinationReview KILNE14Route = "ne_combination_review"
	KILNE14RouteDataHold            KILNE14Route = "data_hold"
	KILNE14RouteCodeEscalation      KILNE14Route = "code_escalation"
	KILNE14RouteUnknown             KILNE14Route = "unknown"
)

// Frozen routing precedence. Lower numeric rank wins. This order is fixed and
// must not be altered post hoc: genuine code failure escalates first, missing
// or shifted data causes a data HOLD, factor evidence issues go to FE
// hypothesis review, and strategy combination / cost issues go to NE review.
const (
	KILNE14PrecedenceCodeFailure                = 1
	KILNE14PrecedenceInsufficientData           = 2
	KILNE14PrecedenceMarketStateShift           = 3
	KILNE14PrecedenceFactorEvidenceFailure      = 4
	KILNE14PrecedenceFactorRedundancy           = 5
	KILNE14PrecedenceStrategyCombinationFailure = 6
	KILNE14PrecedenceCostErosion                = 7
)

// KILNE14UnknownLabel is the explicit display sentinel for absent evidence.
// Consumers must render KILNE14UnknownLabel instead of treating a missing
// metric as numeric zero.
const KILNE14UnknownLabel = "UNKNOWN"

const (
	KILNE14ReasonSelectedByPrecedence = "selected_by_frozen_precedence"
	KILNE14ReasonNoEvidence           = "no_evidence_unknown"
)

// KILNE14EvidenceIdentity is the exact snapshot identity that every receipt
// must match. Version, cutoff and manifest are opaque caller-supplied tokens
// and are compared for exact string equality only; there is no clock access.
type KILNE14EvidenceIdentity struct {
	KILNE14Version  string
	KILNE14Cutoff   string
	KILNE14Manifest string
}

// KILNE14Receipt is one independent FE or NE evidence receipt. Identity fields
// (Version, Cutoff, Manifest, EvidenceID, TaskID) are required; HypothesisID is
// optional. RetryAttempts must be between 0 and MaxRetries inclusive, and an
// exhausted task (RetryAttempts == MaxRetries) can never be retried by the
// routing suggestion. When KILNE14MetricKnown is false the metric name must be
// empty and the value must be +0 (so UNKNOWN is never conflated with zero); a
// known metric must have a non-empty name and a finite value. Negative metric
// values are preserved, not rejected.
type KILNE14Receipt struct {
	KILNE14Source        KILNE14Source
	KILNE14Finding       KILNE14Finding
	KILNE14Version       string
	KILNE14Cutoff        string
	KILNE14Manifest      string
	KILNE14EvidenceID    string
	KILNE14TaskID        string
	KILNE14HypothesisID  string
	KILNE14RetryAttempts int
	KILNE14MaxRetries    int
	KILNE14MetricKnown   bool
	KILNE14MetricName    string
	KILNE14MetricValue   float64
	KILNE14Summary       string
}

// KILNE14FeedbackRequest is a bounded, deterministic routing request. Expected
// identity must be non-empty and every receipt must match it exactly, which
// rejects stale, future-cutoff, foreign-manifest and otherwise incompatible
// receipts. MaxReceipts and MaxWork must be positive; work units are checked
// during validation, metric inspection and duplicate comparison.
type KILNE14FeedbackRequest struct {
	KILNE14Expected    KILNE14EvidenceIdentity
	KILNE14Receipts    []KILNE14Receipt
	KILNE14MaxReceipts int
	KILNE14MaxWork     int
}

// KILNE14RoutingSuggestion is the immutable, deterministic result of routing
// explicit FE and NE evidence. It carries the frozen-precedence primary route,
// the driving evidence and rank, all explicitly observed findings (rank sorted)
// and evidence IDs (lexicographically sorted), exact identity provenance,
// retry state and the driving metric (with explicit UNKNOWN when absent). It
// is a suggestion only and performs no dispatch, retry or mutation.
type KILNE14RoutingSuggestion struct {
	KILNE14Route             KILNE14Route
	KILNE14ReasonCode        string
	KILNE14Reason            string
	KILNE14PrecedenceRank    int
	KILNE14DrivingEvidenceID string
	KILNE14DrivingSource     KILNE14Source
	KILNE14DrivingFinding    KILNE14Finding
	KILNE14EvidenceIdentity  KILNE14EvidenceIdentity
	KILNE14EvidenceIDs       []string
	KILNE14Findings          []KILNE14Finding
	KILNE14RetryAllowed      bool
	KILNE14ExhaustedTaskIDs  []string
	KILNE14DuplicateCount    int
	KILNE14MetricKnown       bool
	KILNE14MetricName        string
	KILNE14MetricValue       float64
	KILNE14MetricDisplay     string
	KILNE14WorkUnits         int
}

// KILNE14workBudget is a checked, per-call work counter.
type KILNE14workBudget struct {
	KILNE14used int
	KILNE14max  int
}

// KILNE14spend consumes n work units and fails closed when the cap is exceeded.
func (w *KILNE14workBudget) KILNE14spend(n int) error {
	if n < 0 || w.KILNE14max <= 0 || n > w.KILNE14max || w.KILNE14used > w.KILNE14max-n {
		return fmt.Errorf("kilne14: work limit %d exceeded", w.KILNE14max)
	}
	w.KILNE14used += n
	return nil
}

// KILNE14validToken reports whether s is non-empty and free of control
// characters. The value is retained verbatim for provenance equality.
func KILNE14validToken(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7f {
			return false
		}
	}
	return true
}

// KILNE14findingPrecedence returns the frozen rank of an explicit finding, or
// (0, false) for unknown values.
func KILNE14findingPrecedence(finding KILNE14Finding) (int, bool) {
	switch finding {
	case KILNE14FindingCodeFailure:
		return KILNE14PrecedenceCodeFailure, true
	case KILNE14FindingInsufficientData:
		return KILNE14PrecedenceInsufficientData, true
	case KILNE14FindingMarketStateShift:
		return KILNE14PrecedenceMarketStateShift, true
	case KILNE14FindingFactorEvidenceFailure:
		return KILNE14PrecedenceFactorEvidenceFailure, true
	case KILNE14FindingFactorRedundancy:
		return KILNE14PrecedenceFactorRedundancy, true
	case KILNE14FindingStrategyCombinationFailure:
		return KILNE14PrecedenceStrategyCombinationFailure, true
	case KILNE14FindingCostErosion:
		return KILNE14PrecedenceCostErosion, true
	}
	return 0, false
}

// KILNE14findingRoute maps an explicit finding to its review route.
func KILNE14findingRoute(finding KILNE14Finding) (KILNE14Route, bool) {
	switch finding {
	case KILNE14FindingCodeFailure:
		return KILNE14RouteCodeEscalation, true
	case KILNE14FindingInsufficientData, KILNE14FindingMarketStateShift:
		return KILNE14RouteDataHold, true
	case KILNE14FindingFactorEvidenceFailure, KILNE14FindingFactorRedundancy:
		return KILNE14RouteFEHypothesisReview, true
	case KILNE14FindingStrategyCombinationFailure, KILNE14FindingCostErosion:
		return KILNE14RouteNECombinationReview, true
	}
	return KILNE14RouteUnknown, false
}

// KILNE14findingAllowedForSource enforces that each side reports only its own
// independent findings (both sides may explicitly report insufficient data or
// code failure).
func KILNE14findingAllowedForSource(source KILNE14Source, finding KILNE14Finding) bool {
	switch source {
	case KILNE14SourceFE:
		switch finding {
		case KILNE14FindingFactorEvidenceFailure, KILNE14FindingFactorRedundancy, KILNE14FindingInsufficientData, KILNE14FindingCodeFailure:
			return true
		}
	case KILNE14SourceNE:
		switch finding {
		case KILNE14FindingStrategyCombinationFailure, KILNE14FindingCostErosion, KILNE14FindingMarketStateShift, KILNE14FindingInsufficientData, KILNE14FindingCodeFailure:
			return true
		}
	}
	return false
}

// KILNE14receiptEqual compares every receipt field bit-exactly.
func KILNE14receiptEqual(a, b KILNE14Receipt) bool {
	return a.KILNE14Source == b.KILNE14Source &&
		a.KILNE14Finding == b.KILNE14Finding &&
		a.KILNE14Version == b.KILNE14Version &&
		a.KILNE14Cutoff == b.KILNE14Cutoff &&
		a.KILNE14Manifest == b.KILNE14Manifest &&
		a.KILNE14EvidenceID == b.KILNE14EvidenceID &&
		a.KILNE14TaskID == b.KILNE14TaskID &&
		a.KILNE14HypothesisID == b.KILNE14HypothesisID &&
		a.KILNE14RetryAttempts == b.KILNE14RetryAttempts &&
		a.KILNE14MaxRetries == b.KILNE14MaxRetries &&
		a.KILNE14MetricKnown == b.KILNE14MetricKnown &&
		a.KILNE14MetricName == b.KILNE14MetricName &&
		math.Float64bits(a.KILNE14MetricValue) == math.Float64bits(b.KILNE14MetricValue) &&
		a.KILNE14Summary == b.KILNE14Summary
}

// KILNE14validateReceipt validates one receipt against the expected identity.
// Unknown findings, malformed identities, source/finding mismatches, non-finite
// metrics and inconsistent retry counters are rejected with deterministic
// errors rather than guessed.
func KILNE14validateReceipt(receipt KILNE14Receipt, expected KILNE14EvidenceIdentity) error {
	if receipt.KILNE14Source != KILNE14SourceFE && receipt.KILNE14Source != KILNE14SourceNE {
		return fmt.Errorf("kilne14: receipt has invalid source %q", receipt.KILNE14Source)
	}
	if _, ok := KILNE14findingPrecedence(receipt.KILNE14Finding); !ok {
		return fmt.Errorf("kilne14: receipt has unknown finding %q", receipt.KILNE14Finding)
	}
	if !KILNE14validToken(receipt.KILNE14EvidenceID) {
		return fmt.Errorf("kilne14: receipt evidence id is required")
	}
	if !KILNE14validToken(receipt.KILNE14TaskID) {
		return fmt.Errorf("kilne14: receipt %q task id is required", receipt.KILNE14EvidenceID)
	}
	if receipt.KILNE14HypothesisID != "" && !KILNE14validToken(receipt.KILNE14HypothesisID) {
		return fmt.Errorf("kilne14: receipt %q has malformed hypothesis id", receipt.KILNE14EvidenceID)
	}
	if !KILNE14validToken(receipt.KILNE14Version) {
		return fmt.Errorf("kilne14: receipt %q version is required", receipt.KILNE14EvidenceID)
	}
	if !KILNE14validToken(receipt.KILNE14Cutoff) {
		return fmt.Errorf("kilne14: receipt %q cutoff is required", receipt.KILNE14EvidenceID)
	}
	if !KILNE14validToken(receipt.KILNE14Manifest) {
		return fmt.Errorf("kilne14: receipt %q manifest is required", receipt.KILNE14EvidenceID)
	}
	if receipt.KILNE14Version != expected.KILNE14Version {
		return fmt.Errorf("kilne14: receipt %q version %q does not match expected %q", receipt.KILNE14EvidenceID, receipt.KILNE14Version, expected.KILNE14Version)
	}
	if receipt.KILNE14Cutoff != expected.KILNE14Cutoff {
		return fmt.Errorf("kilne14: receipt %q cutoff %q does not match expected %q", receipt.KILNE14EvidenceID, receipt.KILNE14Cutoff, expected.KILNE14Cutoff)
	}
	if receipt.KILNE14Manifest != expected.KILNE14Manifest {
		return fmt.Errorf("kilne14: receipt %q manifest %q does not match expected %q", receipt.KILNE14EvidenceID, receipt.KILNE14Manifest, expected.KILNE14Manifest)
	}
	if !KILNE14findingAllowedForSource(receipt.KILNE14Source, receipt.KILNE14Finding) {
		return fmt.Errorf("kilne14: receipt %q finding %q is not valid for source %q", receipt.KILNE14EvidenceID, receipt.KILNE14Finding, receipt.KILNE14Source)
	}
	if receipt.KILNE14RetryAttempts < 0 {
		return fmt.Errorf("kilne14: receipt %q has negative retry attempts", receipt.KILNE14EvidenceID)
	}
	if receipt.KILNE14MaxRetries < 1 {
		return fmt.Errorf("kilne14: receipt %q max retries must be positive", receipt.KILNE14EvidenceID)
	}
	if receipt.KILNE14RetryAttempts > receipt.KILNE14MaxRetries {
		return fmt.Errorf("kilne14: receipt %q retry attempts exceed max retries", receipt.KILNE14EvidenceID)
	}
	if receipt.KILNE14MetricKnown {
		if !KILNE14validToken(receipt.KILNE14MetricName) {
			return fmt.Errorf("kilne14: receipt %q known metric requires a name", receipt.KILNE14EvidenceID)
		}
		if math.IsNaN(receipt.KILNE14MetricValue) || math.IsInf(receipt.KILNE14MetricValue, 0) {
			return fmt.Errorf("kilne14: receipt %q metric is not finite", receipt.KILNE14EvidenceID)
		}
	} else {
		if receipt.KILNE14MetricName != "" {
			return fmt.Errorf("kilne14: receipt %q unknown metric must not have a name", receipt.KILNE14EvidenceID)
		}
		if math.Float64bits(receipt.KILNE14MetricValue) != 0 {
			return fmt.Errorf("kilne14: receipt %q unknown metric must have zero value placeholder", receipt.KILNE14EvidenceID)
		}
	}
	if receipt.KILNE14Summary != "" && !KILNE14validToken(receipt.KILNE14Summary) {
		return fmt.Errorf("kilne14: receipt %q summary contains control characters", receipt.KILNE14EvidenceID)
	}
	return nil
}

// KILNE14RouteFeedback produces a typed next-hypothesis routing suggestion from
// exact independent FE and NE evidence receipts. It never dispatches workers,
// mutates the request, retries tasks, infers findings from profitability or
// treats missing evidence as zero. Empty receipts yield an explicit UNKNOWN
// suggestion. Stale, conflicting, unknown or malformed receipts are rejected
// with deterministic errors. Identical repeated receipts are deduplicated
// deterministically; the same evidence ID with different content is rejected as
// a conflict. If any accepted receipt reports an exhausted task, the suggestion
// conservatively disallows retries and lists the exhausted task IDs.
func KILNE14RouteFeedback(req KILNE14FeedbackRequest) (KILNE14RoutingSuggestion, error) {
	if req.KILNE14MaxReceipts <= 0 {
		return KILNE14RoutingSuggestion{}, errors.New("kilne14: max receipts must be positive")
	}
	if req.KILNE14MaxWork <= 0 {
		return KILNE14RoutingSuggestion{}, errors.New("kilne14: max work must be positive")
	}
	if !KILNE14validToken(req.KILNE14Expected.KILNE14Version) {
		return KILNE14RoutingSuggestion{}, errors.New("kilne14: expected version is required")
	}
	if !KILNE14validToken(req.KILNE14Expected.KILNE14Cutoff) {
		return KILNE14RoutingSuggestion{}, errors.New("kilne14: expected cutoff is required")
	}
	if !KILNE14validToken(req.KILNE14Expected.KILNE14Manifest) {
		return KILNE14RoutingSuggestion{}, errors.New("kilne14: expected manifest is required")
	}
	if len(req.KILNE14Receipts) > req.KILNE14MaxReceipts {
		return KILNE14RoutingSuggestion{}, fmt.Errorf("kilne14: receipt count %d exceeds max %d", len(req.KILNE14Receipts), req.KILNE14MaxReceipts)
	}
	if len(req.KILNE14Receipts) == 0 {
		return KILNE14RoutingSuggestion{
			KILNE14Route:            KILNE14RouteUnknown,
			KILNE14ReasonCode:       KILNE14ReasonNoEvidence,
			KILNE14Reason:           "kilne14: UNKNOWN: no FE or NE evidence receipts supplied",
			KILNE14EvidenceIdentity: req.KILNE14Expected,
			KILNE14RetryAllowed:     false,
			KILNE14MetricKnown:      false,
			KILNE14MetricDisplay:    KILNE14UnknownLabel,
		}, nil
	}

	budget := &KILNE14workBudget{KILNE14max: req.KILNE14MaxWork}
	seen := make(map[string]KILNE14Receipt, len(req.KILNE14Receipts))
	exhausted := make(map[string]struct{})
	findingSet := make(map[KILNE14Finding]struct{})
	evidenceIDs := make([]string, 0, len(req.KILNE14Receipts))
	duplicateCount := 0
	var driving KILNE14Receipt
	drivingSet := false
	drivingRank := 0

	for i := range req.KILNE14Receipts {
		receipt := req.KILNE14Receipts[i]
		if err := KILNE14validateReceipt(receipt, req.KILNE14Expected); err != nil {
			return KILNE14RoutingSuggestion{}, err
		}
		if err := budget.KILNE14spend(1); err != nil {
			return KILNE14RoutingSuggestion{}, err
		}
		if receipt.KILNE14MetricKnown {
			// Metric validity (finiteness) was checked above; account for the
			// explicit metric inspection.
			if err := budget.KILNE14spend(1); err != nil {
				return KILNE14RoutingSuggestion{}, err
			}
		}
		if previous, ok := seen[receipt.KILNE14EvidenceID]; ok {
			if err := budget.KILNE14spend(1); err != nil {
				return KILNE14RoutingSuggestion{}, err
			}
			if !KILNE14receiptEqual(previous, receipt) {
				return KILNE14RoutingSuggestion{}, fmt.Errorf("kilne14: conflicting receipts share evidence id %q", receipt.KILNE14EvidenceID)
			}
			duplicateCount++
			continue
		}
		seen[receipt.KILNE14EvidenceID] = receipt
		evidenceIDs = append(evidenceIDs, receipt.KILNE14EvidenceID)
		findingSet[receipt.KILNE14Finding] = struct{}{}
		if receipt.KILNE14RetryAttempts >= receipt.KILNE14MaxRetries {
			exhausted[receipt.KILNE14TaskID] = struct{}{}
		}
		rank, _ := KILNE14findingPrecedence(receipt.KILNE14Finding)
		if !drivingSet || rank < drivingRank || (rank == drivingRank && receipt.KILNE14EvidenceID < driving.KILNE14EvidenceID) {
			driving = receipt
			drivingRank = rank
			drivingSet = true
		}
	}

	route, _ := KILNE14findingRoute(driving.KILNE14Finding)
	sortedEvidenceIDs := append([]string(nil), evidenceIDs...)
	sort.Strings(sortedEvidenceIDs)
	findings := make([]KILNE14Finding, 0, len(findingSet))
	for finding := range findingSet {
		findings = append(findings, finding)
	}
	sort.Slice(findings, func(i, j int) bool {
		leftRank, _ := KILNE14findingPrecedence(findings[i])
		rightRank, _ := KILNE14findingPrecedence(findings[j])
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		return findings[i] < findings[j]
	})
	exhaustedIDs := make([]string, 0, len(exhausted))
	for taskID := range exhausted {
		exhaustedIDs = append(exhaustedIDs, taskID)
	}
	sort.Strings(exhaustedIDs)

	metricDisplay := KILNE14UnknownLabel
	if driving.KILNE14MetricKnown {
		metricDisplay = strconv.FormatFloat(driving.KILNE14MetricValue, 'g', -1, 64)
	}
	reason := fmt.Sprintf("kilne14: %s selected by frozen precedence rank %d from %s evidence %q", driving.KILNE14Finding, drivingRank, driving.KILNE14Source, driving.KILNE14EvidenceID)
	if driving.KILNE14Summary != "" {
		reason += ": " + driving.KILNE14Summary
	}

	return KILNE14RoutingSuggestion{
		KILNE14Route:             route,
		KILNE14ReasonCode:        KILNE14ReasonSelectedByPrecedence,
		KILNE14Reason:            reason,
		KILNE14PrecedenceRank:    drivingRank,
		KILNE14DrivingEvidenceID: driving.KILNE14EvidenceID,
		KILNE14DrivingSource:     driving.KILNE14Source,
		KILNE14DrivingFinding:    driving.KILNE14Finding,
		KILNE14EvidenceIdentity:  req.KILNE14Expected,
		KILNE14EvidenceIDs:       sortedEvidenceIDs,
		KILNE14Findings:          findings,
		KILNE14RetryAllowed:      len(exhaustedIDs) == 0,
		KILNE14ExhaustedTaskIDs:  exhaustedIDs,
		KILNE14DuplicateCount:    duplicateCount,
		KILNE14MetricKnown:       driving.KILNE14MetricKnown,
		KILNE14MetricName:        driving.KILNE14MetricName,
		KILNE14MetricValue:       driving.KILNE14MetricValue,
		KILNE14MetricDisplay:     metricDisplay,
		KILNE14WorkUnits:         budget.KILNE14used,
	}, nil
}
