package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// KILNE14TestIdentity is the exact expected snapshot identity for tests.
func KILNE14TestIdentity() KILNE14EvidenceIdentity {
	return KILNE14EvidenceIdentity{
		KILNE14Version:  "v1",
		KILNE14Cutoff:   "2026-12-20T00:00:00Z",
		KILNE14Manifest: "manifest-001",
	}
}

// KILNE14TestReceipt builds a valid receipt with an unknown metric.
func KILNE14TestReceipt(id string, source KILNE14Source, finding KILNE14Finding) KILNE14Receipt {
	identity := KILNE14TestIdentity()
	return KILNE14Receipt{
		KILNE14Source:        source,
		KILNE14Finding:       finding,
		KILNE14Version:       identity.KILNE14Version,
		KILNE14Cutoff:        identity.KILNE14Cutoff,
		KILNE14Manifest:      identity.KILNE14Manifest,
		KILNE14EvidenceID:    id,
		KILNE14TaskID:        "task-" + id,
		KILNE14HypothesisID:  "hyp-" + id,
		KILNE14RetryAttempts: 0,
		KILNE14MaxRetries:    2,
		KILNE14MetricKnown:   false,
	}
}

// KILNE14TestRequest builds a bounded request for the supplied receipts.
func KILNE14TestRequest(receipts ...KILNE14Receipt) KILNE14FeedbackRequest {
	return KILNE14FeedbackRequest{
		KILNE14Expected:    KILNE14TestIdentity(),
		KILNE14Receipts:    receipts,
		KILNE14MaxReceipts: 32,
		KILNE14MaxWork:     1000,
	}
}

// TestKILNE14SeparatesFindingsAndRoutes verifies each finding category maps to
// its own route with frozen precedence and explicit provenance.
func TestKILNE14SeparatesFindingsAndRoutes(t *testing.T) {
	cases := []struct {
		KILNE14name    string
		KILNE14source  KILNE14Source
		KILNE14finding KILNE14Finding
		KILNE14route   KILNE14Route
		KILNE14rank    int
	}{
		{"fe_factor_failure", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure, KILNE14RouteFEHypothesisReview, KILNE14PrecedenceFactorEvidenceFailure},
		{"fe_factor_redundancy", KILNE14SourceFE, KILNE14FindingFactorRedundancy, KILNE14RouteFEHypothesisReview, KILNE14PrecedenceFactorRedundancy},
		{"ne_strategy_combination_failure", KILNE14SourceNE, KILNE14FindingStrategyCombinationFailure, KILNE14RouteNECombinationReview, KILNE14PrecedenceStrategyCombinationFailure},
		{"ne_cost_erosion", KILNE14SourceNE, KILNE14FindingCostErosion, KILNE14RouteNECombinationReview, KILNE14PrecedenceCostErosion},
		{"ne_market_state_shift", KILNE14SourceNE, KILNE14FindingMarketStateShift, KILNE14RouteDataHold, KILNE14PrecedenceMarketStateShift},
		{"fe_insufficient_data", KILNE14SourceFE, KILNE14FindingInsufficientData, KILNE14RouteDataHold, KILNE14PrecedenceInsufficientData},
		{"ne_insufficient_data", KILNE14SourceNE, KILNE14FindingInsufficientData, KILNE14RouteDataHold, KILNE14PrecedenceInsufficientData},
		{"fe_code_failure", KILNE14SourceFE, KILNE14FindingCodeFailure, KILNE14RouteCodeEscalation, KILNE14PrecedenceCodeFailure},
		{"ne_code_failure", KILNE14SourceNE, KILNE14FindingCodeFailure, KILNE14RouteCodeEscalation, KILNE14PrecedenceCodeFailure},
	}
	for _, tc := range cases {
		t.Run(tc.KILNE14name, func(t *testing.T) {
			receipt := KILNE14TestReceipt("evidence-1", tc.KILNE14source, tc.KILNE14finding)
			suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if suggestion.KILNE14Route != tc.KILNE14route {
				t.Fatalf("expected route %q, got %q", tc.KILNE14route, suggestion.KILNE14Route)
			}
			if suggestion.KILNE14PrecedenceRank != tc.KILNE14rank {
				t.Fatalf("expected rank %d, got %d", tc.KILNE14rank, suggestion.KILNE14PrecedenceRank)
			}
			if suggestion.KILNE14DrivingEvidenceID != "evidence-1" || suggestion.KILNE14DrivingSource != tc.KILNE14source || suggestion.KILNE14DrivingFinding != tc.KILNE14finding {
				t.Fatalf("unexpected driving provenance: %+v", suggestion)
			}
			if suggestion.KILNE14ReasonCode != KILNE14ReasonSelectedByPrecedence {
				t.Fatalf("unexpected reason code %q", suggestion.KILNE14ReasonCode)
			}
			if !strings.Contains(suggestion.KILNE14Reason, string(tc.KILNE14finding)) || !strings.Contains(suggestion.KILNE14Reason, "evidence-1") || !strings.Contains(suggestion.KILNE14Reason, "rank") {
				t.Fatalf("reason lacks deterministic provenance: %q", suggestion.KILNE14Reason)
			}
			if !reflect.DeepEqual(suggestion.KILNE14EvidenceIDs, []string{"evidence-1"}) {
				t.Fatalf("unexpected evidence IDs: %v", suggestion.KILNE14EvidenceIDs)
			}
			if !reflect.DeepEqual(suggestion.KILNE14Findings, []KILNE14Finding{tc.KILNE14finding}) {
				t.Fatalf("unexpected findings: %v", suggestion.KILNE14Findings)
			}
			if suggestion.KILNE14EvidenceIdentity != KILNE14TestIdentity() {
				t.Fatalf("identity provenance not echoed: %+v", suggestion.KILNE14EvidenceIdentity)
			}
			if !suggestion.KILNE14RetryAllowed || len(suggestion.KILNE14ExhaustedTaskIDs) != 0 {
				t.Fatalf("unexpected retry state: allowed=%v exhausted=%v", suggestion.KILNE14RetryAllowed, suggestion.KILNE14ExhaustedTaskIDs)
			}
			if suggestion.KILNE14MetricKnown || suggestion.KILNE14MetricDisplay != KILNE14UnknownLabel || suggestion.KILNE14MetricName != "" || suggestion.KILNE14MetricValue != 0 {
				t.Fatalf("absent metric must be explicit UNKNOWN: %+v", suggestion)
			}
			if suggestion.KILNE14WorkUnits != 1 {
				t.Fatalf("expected one work unit, got %d", suggestion.KILNE14WorkUnits)
			}
		})
	}
}

// TestKILNE14CombinedFailuresFrozenPrecedence exercises combined failures and
// the frozen precedence across FE, NE and data findings.
func TestKILNE14CombinedFailuresFrozenPrecedence(t *testing.T) {
	factor := KILNE14TestReceipt("e-factor", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
	redundancy := KILNE14TestReceipt("e-redundancy", KILNE14SourceFE, KILNE14FindingFactorRedundancy)
	combination := KILNE14TestReceipt("e-combo", KILNE14SourceNE, KILNE14FindingStrategyCombinationFailure)
	cost := KILNE14TestReceipt("e-cost", KILNE14SourceNE, KILNE14FindingCostErosion)
	insufficient := KILNE14TestReceipt("e-insufficient", KILNE14SourceFE, KILNE14FindingInsufficientData)
	regime := KILNE14TestReceipt("e-regime", KILNE14SourceNE, KILNE14FindingMarketStateShift)
	code := KILNE14TestReceipt("e-code", KILNE14SourceFE, KILNE14FindingCodeFailure)

	t.Run("factor_family", func(t *testing.T) {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(factor, redundancy, combination, cost))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteFEHypothesisReview || suggestion.KILNE14DrivingEvidenceID != "e-factor" {
			t.Fatalf("expected factor failure to drive FE review, got route=%q driver=%q", suggestion.KILNE14Route, suggestion.KILNE14DrivingEvidenceID)
		}
		wantFindings := []KILNE14Finding{KILNE14FindingFactorEvidenceFailure, KILNE14FindingFactorRedundancy, KILNE14FindingStrategyCombinationFailure, KILNE14FindingCostErosion}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("unexpected findings order: %v", suggestion.KILNE14Findings)
		}
		wantIDs := []string{"e-combo", "e-cost", "e-factor", "e-redundancy"}
		if !reflect.DeepEqual(suggestion.KILNE14EvidenceIDs, wantIDs) {
			t.Fatalf("unexpected evidence IDs: %v", suggestion.KILNE14EvidenceIDs)
		}
	})

	t.Run("insufficient_data_outranks_factor", func(t *testing.T) {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(factor, redundancy, combination, cost, insufficient))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteDataHold || suggestion.KILNE14DrivingEvidenceID != "e-insufficient" || suggestion.KILNE14DrivingFinding != KILNE14FindingInsufficientData {
			t.Fatalf("expected insufficient data to drive data HOLD, got %+v", suggestion)
		}
		if suggestion.KILNE14PrecedenceRank != KILNE14PrecedenceInsufficientData {
			t.Fatalf("unexpected rank %d", suggestion.KILNE14PrecedenceRank)
		}
	})

	t.Run("market_shift_without_insufficient_data", func(t *testing.T) {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(regime, factor, combination))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteDataHold || suggestion.KILNE14DrivingEvidenceID != "e-regime" {
			t.Fatalf("expected market shift to drive data HOLD, got route=%q driver=%q", suggestion.KILNE14Route, suggestion.KILNE14DrivingEvidenceID)
		}
		wantFindings := []KILNE14Finding{KILNE14FindingMarketStateShift, KILNE14FindingFactorEvidenceFailure, KILNE14FindingStrategyCombinationFailure}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("unexpected findings: %v", suggestion.KILNE14Findings)
		}
	})

	t.Run("insufficient_data_precedes_market_shift", func(t *testing.T) {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(regime, insufficient, factor))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteDataHold || suggestion.KILNE14DrivingEvidenceID != "e-insufficient" {
			t.Fatalf("expected insufficient data to outrank market shift, got route=%q driver=%q", suggestion.KILNE14Route, suggestion.KILNE14DrivingEvidenceID)
		}
		wantFindings := []KILNE14Finding{KILNE14FindingInsufficientData, KILNE14FindingMarketStateShift, KILNE14FindingFactorEvidenceFailure}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("unexpected findings: %v", suggestion.KILNE14Findings)
		}
	})

	t.Run("code_failure_outranks_all", func(t *testing.T) {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(cost, regime, redundancy, insufficient, combination, code, factor))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteCodeEscalation || suggestion.KILNE14DrivingEvidenceID != "e-code" {
			t.Fatalf("expected code failure to drive escalation, got route=%q driver=%q", suggestion.KILNE14Route, suggestion.KILNE14DrivingEvidenceID)
		}
		wantFindings := []KILNE14Finding{
			KILNE14FindingCodeFailure,
			KILNE14FindingInsufficientData,
			KILNE14FindingMarketStateShift,
			KILNE14FindingFactorEvidenceFailure,
			KILNE14FindingFactorRedundancy,
			KILNE14FindingStrategyCombinationFailure,
			KILNE14FindingCostErosion,
		}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("unexpected full findings order: %v", suggestion.KILNE14Findings)
		}
	})
}

// TestKILNE14RejectsInvalidReceipts covers incompatible identities, conflicting
// receipts, unknown evidence, malformed metrics/retries and work caps.
func TestKILNE14RejectsInvalidReceipts(t *testing.T) {
	base := KILNE14TestReceipt("e1", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
	requests := []struct {
		KILNE14name    string
		KILNE14request KILNE14FeedbackRequest
		KILNE14want    string
	}{}
	KILNE14add := func(name, want string, mutate func(*KILNE14FeedbackRequest)) {
		req := KILNE14TestRequest(base)
		mutate(&req)
		requests = append(requests, struct {
			KILNE14name    string
			KILNE14request KILNE14FeedbackRequest
			KILNE14want    string
		}{name, req, want})
	}

	KILNE14add("empty_expected_version", "expected version", func(req *KILNE14FeedbackRequest) { req.KILNE14Expected.KILNE14Version = "" })
	KILNE14add("empty_expected_cutoff", "expected cutoff", func(req *KILNE14FeedbackRequest) { req.KILNE14Expected.KILNE14Cutoff = "" })
	KILNE14add("empty_expected_manifest", "expected manifest", func(req *KILNE14FeedbackRequest) { req.KILNE14Expected.KILNE14Manifest = "" })
	KILNE14add("max_receipts_zero", "max receipts", func(req *KILNE14FeedbackRequest) { req.KILNE14MaxReceipts = 0 })
	KILNE14add("max_work_zero", "max work", func(req *KILNE14FeedbackRequest) { req.KILNE14MaxWork = 0 })
	KILNE14add("too_many_receipts", "exceeds max", func(req *KILNE14FeedbackRequest) {
		req.KILNE14MaxReceipts = 1
		req.KILNE14Receipts = []KILNE14Receipt{base, KILNE14TestReceipt("e2", KILNE14SourceNE, KILNE14FindingCostErosion)}
	})
	KILNE14add("version_mismatch", "version", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Version = "v2" })
	KILNE14add("cutoff_mismatch", "cutoff", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Cutoff = "2026-11-30T00:00:00Z" })
	KILNE14add("manifest_mismatch", "manifest", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Manifest = "manifest-002" })
	KILNE14add("invalid_source", "source", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Source = "gpt" })
	KILNE14add("unknown_finding", "unknown finding", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Finding = KILNE14FindingUnknown })
	KILNE14add("empty_finding", "unknown finding", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Finding = "" })
	KILNE14add("fe_reports_ne_finding", "not valid for source", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts = []KILNE14Receipt{KILNE14TestReceipt("e1", KILNE14SourceFE, KILNE14FindingStrategyCombinationFailure)}
	})
	KILNE14add("ne_reports_fe_finding", "not valid for source", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts = []KILNE14Receipt{KILNE14TestReceipt("e1", KILNE14SourceNE, KILNE14FindingFactorEvidenceFailure)}
	})
	KILNE14add("empty_evidence_id", "evidence id", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14EvidenceID = "" })
	KILNE14add("empty_task_id", "task id", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14TaskID = "" })
	KILNE14add("malformed_hypothesis_id", "hypothesis", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14HypothesisID = "bad\nhyp" })
	KILNE14add("empty_version", "version", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Version = "" })
	KILNE14add("empty_cutoff", "cutoff", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Cutoff = "" })
	KILNE14add("empty_manifest", "manifest", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Manifest = "" })
	KILNE14add("negative_retries", "negative retry", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14RetryAttempts = -1 })
	KILNE14add("zero_max_retries", "max retries", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14MaxRetries = 0 })
	KILNE14add("retries_exceed_max", "exceed max retries", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14RetryAttempts = 3
		req.KILNE14Receipts[0].KILNE14MaxRetries = 2
	})
	KILNE14add("known_metric_missing_name", "requires a name", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricKnown = true
		req.KILNE14Receipts[0].KILNE14MetricValue = 0.5
	})
	KILNE14add("known_metric_nan", "not finite", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricKnown = true
		req.KILNE14Receipts[0].KILNE14MetricName = "m"
		req.KILNE14Receipts[0].KILNE14MetricValue = math.NaN()
	})
	KILNE14add("known_metric_inf", "not finite", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricKnown = true
		req.KILNE14Receipts[0].KILNE14MetricName = "m"
		req.KILNE14Receipts[0].KILNE14MetricValue = math.Inf(1)
	})
	KILNE14add("unknown_metric_with_name", "must not have a name", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricName = "m"
	})
	KILNE14add("unknown_metric_nonzero", "zero value placeholder", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricValue = 0.5
	})
	KILNE14add("unknown_metric_negative_zero", "zero value placeholder", func(req *KILNE14FeedbackRequest) {
		req.KILNE14Receipts[0].KILNE14MetricValue = math.Copysign(0, -1)
	})
	KILNE14add("malformed_summary", "summary", func(req *KILNE14FeedbackRequest) { req.KILNE14Receipts[0].KILNE14Summary = "bad\nsummary" })
	KILNE14add("conflicting_same_id", "conflicting", func(req *KILNE14FeedbackRequest) {
		second := KILNE14TestReceipt("e1", KILNE14SourceFE, KILNE14FindingFactorRedundancy)
		req.KILNE14Receipts = []KILNE14Receipt{base, second}
	})
	KILNE14add("conflicting_retries_same_id", "conflicting", func(req *KILNE14FeedbackRequest) {
		second := base
		second.KILNE14RetryAttempts = 1
		req.KILNE14Receipts = []KILNE14Receipt{base, second}
	})
	KILNE14add("work_limit", "work limit", func(req *KILNE14FeedbackRequest) {
		req.KILNE14MaxWork = 1
		req.KILNE14Receipts = []KILNE14Receipt{base, KILNE14TestReceipt("e2", KILNE14SourceNE, KILNE14FindingCostErosion)}
	})

	for _, tc := range requests {
		t.Run(tc.KILNE14name, func(t *testing.T) {
			suggestion, err := KILNE14RouteFeedback(tc.KILNE14request)
			if err == nil {
				t.Fatalf("expected error containing %q, got suggestion %+v", tc.KILNE14want, suggestion)
			}
			if !reflect.DeepEqual(suggestion, KILNE14RoutingSuggestion{}) {
				t.Fatalf("expected zero suggestion on rejection, got %+v", suggestion)
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.KILNE14want)) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.KILNE14want)
			}
		})
	}
}

// TestKILNE14UnknownEvidenceAndNegativeMetrics verifies explicit UNKNOWN for
// missing evidence, missing data not being zeroed, and poor profitability never
// being silently classified as a code bug.
func TestKILNE14UnknownEvidenceAndNegativeMetrics(t *testing.T) {
	t.Run("empty_receipts_explicit_unknown", func(t *testing.T) {
		req := KILNE14TestRequest()
		suggestion, err := KILNE14RouteFeedback(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteUnknown || suggestion.KILNE14ReasonCode != KILNE14ReasonNoEvidence {
			t.Fatalf("expected explicit UNKNOWN route, got %+v", suggestion)
		}
		if !strings.Contains(suggestion.KILNE14Reason, "UNKNOWN") {
			t.Fatalf("reason must state UNKNOWN: %q", suggestion.KILNE14Reason)
		}
		if len(suggestion.KILNE14Findings) != 0 || len(suggestion.KILNE14EvidenceIDs) != 0 || suggestion.KILNE14PrecedenceRank != 0 || suggestion.KILNE14WorkUnits != 0 {
			t.Fatalf("empty evidence must not invent findings or work: %+v", suggestion)
		}
		if suggestion.KILNE14RetryAllowed {
			t.Fatalf("empty evidence must not allow retries")
		}
		if suggestion.KILNE14MetricKnown || suggestion.KILNE14MetricDisplay != KILNE14UnknownLabel {
			t.Fatalf("empty evidence metric must be explicit UNKNOWN: %+v", suggestion)
		}
		if suggestion.KILNE14EvidenceIdentity != KILNE14TestIdentity() {
			t.Fatalf("identity provenance not echoed: %+v", suggestion.KILNE14EvidenceIdentity)
		}
	})

	t.Run("insufficient_data_is_hold_not_zero_or_code", func(t *testing.T) {
		receipt := KILNE14TestReceipt("e-data", KILNE14SourceFE, KILNE14FindingInsufficientData)
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteDataHold || suggestion.KILNE14DrivingFinding != KILNE14FindingInsufficientData {
			t.Fatalf("expected data HOLD from insufficient data, got %+v", suggestion)
		}
		if suggestion.KILNE14Route == KILNE14RouteCodeEscalation {
			t.Fatalf("missing data must not become code escalation")
		}
		if suggestion.KILNE14MetricKnown || suggestion.KILNE14MetricDisplay != KILNE14UnknownLabel || suggestion.KILNE14MetricName != "" {
			t.Fatalf("missing metric must stay UNKNOWN, not zero: %+v", suggestion)
		}
	})

	t.Run("negative_profitability_not_code_bug", func(t *testing.T) {
		receipt := KILNE14TestReceipt("e-profit", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		receipt.KILNE14MetricKnown = true
		receipt.KILNE14MetricName = "net_expectancy"
		receipt.KILNE14MetricValue = -0.5
		receipt.KILNE14Summary = "negative expectancy after costs"
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteFEHypothesisReview || suggestion.KILNE14DrivingFinding != KILNE14FindingFactorEvidenceFailure {
			t.Fatalf("poor profitability must route by explicit finding, got %+v", suggestion)
		}
		if suggestion.KILNE14Route == KILNE14RouteCodeEscalation {
			t.Fatalf("poor profitability must not be treated as code failure")
		}
		if !suggestion.KILNE14MetricKnown || suggestion.KILNE14MetricName != "net_expectancy" || suggestion.KILNE14MetricValue != -0.5 || suggestion.KILNE14MetricDisplay != "-0.5" {
			t.Fatalf("negative metric must be preserved: %+v", suggestion)
		}
		if !strings.Contains(suggestion.KILNE14Reason, "negative expectancy after costs") || !strings.Contains(suggestion.KILNE14Reason, "e-profit") {
			t.Fatalf("reason lacks explicit summary/provenance: %q", suggestion.KILNE14Reason)
		}
	})

	t.Run("explicit_code_failure_with_positive_metric", func(t *testing.T) {
		receipt := KILNE14TestReceipt("e-code", KILNE14SourceFE, KILNE14FindingCodeFailure)
		receipt.KILNE14MetricKnown = true
		receipt.KILNE14MetricName = "sharpe"
		receipt.KILNE14MetricValue = 2.0
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteCodeEscalation {
			t.Fatalf("explicit code failure must escalate regardless of metric")
		}
		if suggestion.KILNE14MetricDisplay != "2" || !suggestion.KILNE14MetricKnown {
			t.Fatalf("unexpected metric display: %+v", suggestion)
		}
	})
}

// TestKILNE14ExhaustedDuplicatesProvenanceAndPreservation verifies retry
// exhaustion, duplicate deduplication, deterministic tie-breaking, provenance
// ordering and input preservation.
func TestKILNE14ExhaustedDuplicatesProvenanceAndPreservation(t *testing.T) {
	t.Run("exhausted_disallows_retry", func(t *testing.T) {
		receipt := KILNE14TestReceipt("e-exhausted", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		receipt.KILNE14RetryAttempts = 2
		receipt.KILNE14MaxRetries = 2
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14Route != KILNE14RouteFEHypothesisReview {
			t.Fatalf("unexpected route %q", suggestion.KILNE14Route)
		}
		if suggestion.KILNE14RetryAllowed {
			t.Fatalf("exhausted task must not be retried")
		}
		if !reflect.DeepEqual(suggestion.KILNE14ExhaustedTaskIDs, []string{"task-e-exhausted"}) {
			t.Fatalf("unexpected exhausted tasks: %v", suggestion.KILNE14ExhaustedTaskIDs)
		}
	})

	t.Run("available_retry_allowed", func(t *testing.T) {
		receipt := KILNE14TestReceipt("e-open", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		receipt.KILNE14RetryAttempts = 1
		receipt.KILNE14MaxRetries = 2
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(receipt))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !suggestion.KILNE14RetryAllowed || len(suggestion.KILNE14ExhaustedTaskIDs) != 0 {
			t.Fatalf("expected retry still allowed: %+v", suggestion)
		}
	})

	t.Run("any_exhausted_task_blocks_retry", func(t *testing.T) {
		exhausted := KILNE14TestReceipt("e-exhausted", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		exhausted.KILNE14RetryAttempts = 2
		exhausted.KILNE14MaxRetries = 2
		combo := KILNE14TestReceipt("e-combo", KILNE14SourceNE, KILNE14FindingStrategyCombinationFailure)
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(exhausted, combo))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if suggestion.KILNE14RetryAllowed {
			t.Fatalf("conservative routing must disallow retry when any task is exhausted")
		}
		if !reflect.DeepEqual(suggestion.KILNE14ExhaustedTaskIDs, []string{"task-e-exhausted"}) {
			t.Fatalf("unexpected exhausted tasks: %v", suggestion.KILNE14ExhaustedTaskIDs)
		}
		if suggestion.KILNE14Route != KILNE14RouteFEHypothesisReview || suggestion.KILNE14DrivingEvidenceID != "e-exhausted" {
			t.Fatalf("unexpected routing: %+v", suggestion)
		}
	})

	t.Run("duplicates_sorted_provenance_tie_break_and_preservation", func(t *testing.T) {
		receiptB := KILNE14TestReceipt("e-b", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		receiptA := KILNE14TestReceipt("e-a", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure)
		receiptCombo := KILNE14TestReceipt("e-combo", KILNE14SourceNE, KILNE14FindingStrategyCombinationFailure)
		req := KILNE14TestRequest(receiptB, receiptA, receiptCombo, receiptA)
		before := append([]KILNE14Receipt(nil), req.KILNE14Receipts...)

		suggestion, err := KILNE14RouteFeedback(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(req.KILNE14Receipts, before) {
			t.Fatalf("request receipts mutated")
		}
		if suggestion.KILNE14DrivingEvidenceID != "e-a" {
			t.Fatalf("expected deterministic tie-break to smallest evidence id, got %q", suggestion.KILNE14DrivingEvidenceID)
		}
		if suggestion.KILNE14Route != KILNE14RouteFEHypothesisReview || suggestion.KILNE14DuplicateCount != 1 {
			t.Fatalf("unexpected routing/duplicate count: %+v", suggestion)
		}
		wantIDs := []string{"e-a", "e-b", "e-combo"}
		if !reflect.DeepEqual(suggestion.KILNE14EvidenceIDs, wantIDs) {
			t.Fatalf("unexpected sorted evidence IDs: %v", suggestion.KILNE14EvidenceIDs)
		}
		wantFindings := []KILNE14Finding{KILNE14FindingFactorEvidenceFailure, KILNE14FindingStrategyCombinationFailure}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("unexpected findings order: %v", suggestion.KILNE14Findings)
		}
		if suggestion.KILNE14DuplicateCount != 1 {
			t.Fatalf("expected one duplicate, got %d", suggestion.KILNE14DuplicateCount)
		}

		// Replay from an independent copy before mutating the original request.
		again, err := KILNE14RouteFeedback(KILNE14TestRequest(before...))
		if err != nil {
			t.Fatalf("unexpected replay error: %v", err)
		}
		if !reflect.DeepEqual(suggestion, again) {
			t.Fatalf("repeated records are not deterministic:\n%+v\n%+v", suggestion, again)
		}
		// Mutating the request after the call must not alter the suggestion.
		req.KILNE14Receipts[0].KILNE14Finding = KILNE14FindingFactorRedundancy
		req.KILNE14Receipts[0].KILNE14TaskID = "tampered"
		if !reflect.DeepEqual(suggestion, again) {
			t.Fatalf("suggestion aliases request data")
		}
	})
}

// TestKILNE14DeterministicAcrossPermutations verifies output independence from
// input order, frozen rank ordering and deterministic tie-breaking.
func TestKILNE14DeterministicAcrossPermutations(t *testing.T) {
	receipts := []KILNE14Receipt{
		KILNE14TestReceipt("e-code", KILNE14SourceFE, KILNE14FindingCodeFailure),
		KILNE14TestReceipt("e-insufficient", KILNE14SourceNE, KILNE14FindingInsufficientData),
		KILNE14TestReceipt("e-regime", KILNE14SourceNE, KILNE14FindingMarketStateShift),
		KILNE14TestReceipt("e-factor", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure),
		KILNE14TestReceipt("e-redundancy", KILNE14SourceFE, KILNE14FindingFactorRedundancy),
		KILNE14TestReceipt("e-combo", KILNE14SourceNE, KILNE14FindingStrategyCombinationFailure),
		KILNE14TestReceipt("e-cost", KILNE14SourceNE, KILNE14FindingCostErosion),
	}
	KILNE14reverse := func(in []KILNE14Receipt) []KILNE14Receipt {
		out := make([]KILNE14Receipt, len(in))
		for i := range in {
			out[i] = in[len(in)-1-i]
		}
		return out
	}
	KILNE14rotate := func(in []KILNE14Receipt) []KILNE14Receipt {
		out := make([]KILNE14Receipt, 0, len(in))
		out = append(out, in[1:]...)
		out = append(out, in[0])
		return out
	}
	orders := [][]KILNE14Receipt{
		receipts,
		KILNE14reverse(receipts),
		KILNE14rotate(receipts),
		KILNE14reverse(KILNE14rotate(receipts)),
	}
	wantFindings := []KILNE14Finding{
		KILNE14FindingCodeFailure,
		KILNE14FindingInsufficientData,
		KILNE14FindingMarketStateShift,
		KILNE14FindingFactorEvidenceFailure,
		KILNE14FindingFactorRedundancy,
		KILNE14FindingStrategyCombinationFailure,
		KILNE14FindingCostErosion,
	}
	wantIDs := []string{"e-code", "e-combo", "e-cost", "e-factor", "e-insufficient", "e-redundancy", "e-regime"}
	var baseline KILNE14RoutingSuggestion
	for i, order := range orders {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(order...))
		if err != nil {
			t.Fatalf("order %d failed: %v", i, err)
		}
		if suggestion.KILNE14Route != KILNE14RouteCodeEscalation || suggestion.KILNE14DrivingEvidenceID != "e-code" || suggestion.KILNE14PrecedenceRank != KILNE14PrecedenceCodeFailure {
			t.Fatalf("order %d: unexpected routing: %+v", i, suggestion)
		}
		if !reflect.DeepEqual(suggestion.KILNE14Findings, wantFindings) {
			t.Fatalf("order %d: unexpected findings order: %v", i, suggestion.KILNE14Findings)
		}
		if !reflect.DeepEqual(suggestion.KILNE14EvidenceIDs, wantIDs) {
			t.Fatalf("order %d: unexpected evidence IDs: %v", i, suggestion.KILNE14EvidenceIDs)
		}
		if i == 0 {
			baseline = suggestion
		} else if !reflect.DeepEqual(suggestion, baseline) {
			t.Fatalf("order %d: suggestion depends on input order:\n%+v\n%+v", i, suggestion, baseline)
		}
	}

	// Equal-rank findings tie-break deterministically on evidence ID.
	tieOrders := [][]KILNE14Receipt{
		{
			KILNE14TestReceipt("e-b", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure),
			KILNE14TestReceipt("e-a", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure),
		},
		{
			KILNE14TestReceipt("e-a", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure),
			KILNE14TestReceipt("e-b", KILNE14SourceFE, KILNE14FindingFactorEvidenceFailure),
		},
	}
	var tieBaseline KILNE14RoutingSuggestion
	for i, order := range tieOrders {
		suggestion, err := KILNE14RouteFeedback(KILNE14TestRequest(order...))
		if err != nil {
			t.Fatalf("tie order %d failed: %v", i, err)
		}
		if suggestion.KILNE14DrivingEvidenceID != "e-a" {
			t.Fatalf("tie order %d: expected deterministic tie-break to e-a, got %q", i, suggestion.KILNE14DrivingEvidenceID)
		}
		if i == 0 {
			tieBaseline = suggestion
		} else if !reflect.DeepEqual(suggestion, tieBaseline) {
			t.Fatalf("tie order %d: suggestion depends on input order:\n%+v\n%+v", i, suggestion, tieBaseline)
		}
	}
}
