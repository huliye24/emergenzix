package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

func KILRL03kilrl03TestDigest(label string) string {
	sum := sha256.Sum256([]byte("kilrl03-test:" + label))
	return hex.EncodeToString(sum[:])
}

func KILRL03kilrl03TestRequest() KILRL03RewardRequest {
	parentDigest := KILRL03kilrl03TestDigest("parent-pool")
	candidateDigest := KILRL03kilrl03TestDigest("candidate-pool")
	return KILRL03RewardRequest{
		Proposal:            KILRL03ProposalAccepted,
		Orientation:         KILRL03OrientationHigher,
		BaselineModelID:     "kilrl03-baseline-model",
		CandidateModelID:    "kilrl03-candidate-model",
		ParentPoolDigest:    parentDigest,
		CandidatePoolDigest: candidateDigest,
		Baseline: KILRL03ModelEvaluation{
			ModelID:     "kilrl03-baseline-model",
			PoolDigest:  parentDigest,
			CohortID:    "kilrl03-dev-cohort",
			FitVersion:  "kilrl03-fit-v1",
			CostVersion: "kilrl03-cost-v1",
			RiskVersion: "kilrl03-risk-v1",
			Partition:   KILRL03PartitionDevelopment,
			Score:       0.5,
		},
		Candidate: KILRL03ModelEvaluation{
			ModelID:     "kilrl03-candidate-model",
			PoolDigest:  candidateDigest,
			CohortID:    "kilrl03-dev-cohort",
			FitVersion:  "kilrl03-fit-v1",
			CostVersion: "kilrl03-cost-v1",
			RiskVersion: "kilrl03-risk-v1",
			Partition:   KILRL03PartitionDevelopment,
			Score:       1.0,
		},
		Complexity: 0.5,
		Compute:    0.5,
		Evidence: KILRL03Evidence{
			Status:  KILRL03EvidenceValid,
			Support: 4,
			Digest:  KILRL03kilrl03TestDigest("evidence"),
		},
	}
}

func KILRL03kilrl03TestRequireInvalid(t *testing.T, request KILRL03RewardRequest, context string) {
	t.Helper()
	_, err := KILRL03ComputeReward(request)
	if err == nil {
		t.Fatalf("kilrl03: expected error for %s", context)
	}
	if !errors.Is(err, KILRL03ErrInvalid) {
		t.Fatalf("kilrl03: error for %s does not wrap KILRL03ErrInvalid: %v", context, err)
	}
}

func TestKILRL03UsefulCorrelatedFactorReward(t *testing.T) {
	request := KILRL03kilrl03TestRequest()
	outcome, err := KILRL03ComputeReward(request)
	if err != nil {
		t.Fatalf("kilrl03 useful factor rejected: %v", err)
	}
	if outcome.Status != KILRL03RewardComputed {
		t.Fatalf("kilrl03 useful factor status = %q", outcome.Status)
	}
	if outcome.Reward != 0.25 {
		t.Fatalf("kilrl03 useful factor reward = %v, want 0.25", outcome.Reward)
	}
	if outcome.OrientedDelta != 0.5 || outcome.ComplexityPenalty != 0.125 || outcome.ComputePenalty != 0.125 {
		t.Fatalf("kilrl03 reward decomposition mismatch: %+v", outcome)
	}
	if outcome.Clipped {
		t.Fatalf("kilrl03 useful factor should not be clipped")
	}
	again, err := KILRL03ComputeReward(request)
	if err != nil || again != outcome {
		t.Fatalf("kilrl03 reward is not deterministic: first=%+v second=%+v err=%v", outcome, again, err)
	}
}

func TestKILRL03NegativeLiftAndLowerOrientation(t *testing.T) {
	negative := KILRL03kilrl03TestRequest()
	negative.Baseline.Score = 1.0
	negative.Candidate.Score = 0.75
	negative.Complexity = 0
	negative.Compute = 0
	outcome, err := KILRL03ComputeReward(negative)
	if err != nil {
		t.Fatalf("kilrl03 negative lift rejected: %v", err)
	}
	if outcome.Reward != -0.25 || outcome.OrientedDelta != -0.25 || outcome.Status != KILRL03RewardComputed {
		t.Fatalf("kilrl03 negative lift outcome mismatch: %+v", outcome)
	}

	lower := KILRL03kilrl03TestRequest()
	lower.Orientation = KILRL03OrientationLower
	lower.Baseline.Score = 0.25
	lower.Candidate.Score = 0.125
	lower.Complexity = 0
	lower.Compute = 0
	lowerOutcome, err := KILRL03ComputeReward(lower)
	if err != nil {
		t.Fatalf("kilrl03 lower-is-better request rejected: %v", err)
	}
	if lowerOutcome.Reward != 0.125 || lowerOutcome.OrientedDelta != 0.125 {
		t.Fatalf("kilrl03 lower-is-better outcome mismatch: %+v", lowerOutcome)
	}
}

func TestKILRL03HugePenaltyClipsAtLowerBound(t *testing.T) {
	request := KILRL03kilrl03TestRequest()
	request.Baseline.Score = 0
	request.Candidate.Score = 1.0
	request.Complexity = KILRL03MaxPenalty
	request.Compute = KILRL03MaxPenalty
	outcome, err := KILRL03ComputeReward(request)
	if err != nil {
		t.Fatalf("kilrl03 huge penalty rejected: %v", err)
	}
	if outcome.Reward != KILRL03ClipMin || !outcome.Clipped || outcome.Status != KILRL03RewardComputed {
		t.Fatalf("kilrl03 huge penalty outcome mismatch: %+v", outcome)
	}
	if outcome.ComplexityPenalty != KILRL03MaxPenalty*KILRL03ComplexityScale ||
		outcome.ComputePenalty != KILRL03MaxPenalty*KILRL03ComputeScale {
		t.Fatalf("kilrl03 penalty decomposition mismatch: %+v", outcome)
	}
}

func TestKILRL03MissingAndUnknownEvidenceNeverEarnPositiveReward(t *testing.T) {
	missing := KILRL03kilrl03TestRequest()
	missing.Evidence = KILRL03Evidence{}
	outcome, err := KILRL03ComputeReward(missing)
	if err != nil {
		t.Fatalf("kilrl03 missing evidence should remain explicit UNKNOWN, got error: %v", err)
	}
	if outcome.Status != KILRL03RewardUnknown || outcome.Reward != 0 || outcome.OrientedDelta != 0 {
		t.Fatalf("kilrl03 missing evidence outcome mismatch: %+v", outcome)
	}

	unknown := KILRL03kilrl03TestRequest()
	unknown.Evidence = KILRL03Evidence{Status: KILRL03EvidenceUnknown, Support: 0, Digest: "missing"}
	unknownOutcome, err := KILRL03ComputeReward(unknown)
	if err != nil {
		t.Fatalf("kilrl03 explicit UNKNOWN rejected: %v", err)
	}
	if unknownOutcome.Status != KILRL03RewardUnknown || unknownOutcome.Reward != 0 {
		t.Fatalf("kilrl03 explicit UNKNOWN outcome mismatch: %+v", unknownOutcome)
	}
}

func TestKILRL03ZeroOutcomeAndExactClipBounds(t *testing.T) {
	zero := KILRL03kilrl03TestRequest()
	zero.Candidate.Score = zero.Baseline.Score
	zero.Complexity = 0
	zero.Compute = 0
	zeroOutcome, err := KILRL03ComputeReward(zero)
	if err != nil {
		t.Fatalf("kilrl03 zero outcome rejected: %v", err)
	}
	if zeroOutcome.Reward != 0 || zeroOutcome.Status != KILRL03RewardComputed || zeroOutcome.Clipped {
		t.Fatalf("kilrl03 zero outcome mismatch: %+v", zeroOutcome)
	}

	atUpper := KILRL03kilrl03TestRequest()
	atUpper.Baseline.Score = 0
	atUpper.Candidate.Score = 1.0
	atUpper.Complexity = 0
	atUpper.Compute = 0
	upperOutcome, err := KILRL03ComputeReward(atUpper)
	if err != nil {
		t.Fatalf("kilrl03 exact upper bound rejected: %v", err)
	}
	if upperOutcome.Reward != KILRL03ClipMax || upperOutcome.Clipped {
		t.Fatalf("kilrl03 exact upper bound should equal the clip bound without clipping: %+v", upperOutcome)
	}

	atLower := KILRL03kilrl03TestRequest()
	atLower.Baseline.Score = 1.0
	atLower.Candidate.Score = 0
	atLower.Complexity = 0
	atLower.Compute = 0
	lowerOutcome, err := KILRL03ComputeReward(atLower)
	if err != nil {
		t.Fatalf("kilrl03 exact lower bound rejected: %v", err)
	}
	if lowerOutcome.Reward != KILRL03ClipMin || lowerOutcome.Clipped {
		t.Fatalf("kilrl03 exact lower bound should equal the clip bound without clipping: %+v", lowerOutcome)
	}

	overUpper := KILRL03kilrl03TestRequest()
	overUpper.Baseline.Score = 0
	overUpper.Candidate.Score = 1.25
	overUpper.Complexity = 0
	overUpper.Compute = 0
	overOutcome, err := KILRL03ComputeReward(overUpper)
	if err != nil {
		t.Fatalf("kilrl03 over upper bound rejected: %v", err)
	}
	if overOutcome.Reward != KILRL03ClipMax || !overOutcome.Clipped {
		t.Fatalf("kilrl03 over upper bound outcome mismatch: %+v", overOutcome)
	}

	underLower := KILRL03kilrl03TestRequest()
	underLower.Baseline.Score = 1.25
	underLower.Candidate.Score = 0
	underLower.Complexity = 0
	underLower.Compute = 0
	underOutcome, err := KILRL03ComputeReward(underLower)
	if err != nil {
		t.Fatalf("kilrl03 under lower bound rejected: %v", err)
	}
	if underOutcome.Reward != KILRL03ClipMin || !underOutcome.Clipped {
		t.Fatalf("kilrl03 under lower bound outcome mismatch: %+v", underOutcome)
	}
}

func TestKILRL03NonAcceptedProposalsHavePredeclaredOutcomes(t *testing.T) {
	cases := []struct {
		proposal KILRL03ProposalStatus
		reward   float64
	}{
		{KILRL03ProposalInvalid, KILRL03InvalidReward},
		{KILRL03ProposalNoOp, KILRL03NoOpReward},
		{KILRL03ProposalDuplicate, KILRL03DuplicateReward},
	}
	for _, testCase := range cases {
		request := KILRL03RewardRequest{Proposal: testCase.proposal}
		outcome, err := KILRL03ComputeReward(request)
		if err != nil {
			t.Fatalf("kilrl03 predeclared outcome for %q returned error: %v", testCase.proposal, err)
		}
		if outcome.Status != KILRL03RewardNonAccepted || outcome.Reward != testCase.reward {
			t.Fatalf("kilrl03 predeclared outcome for %q mismatch: %+v", testCase.proposal, outcome)
		}
	}
	if _, err := KILRL03ComputeReward(KILRL03RewardRequest{Proposal: KILRL03ProposalStatus("bogus")}); !errors.Is(err, KILRL03ErrInvalid) {
		t.Fatalf("kilrl03 unknown proposal status not rejected with KILRL03ErrInvalid: %v", err)
	}
}

func TestKILRL03RejectsSealedPaperLiveAndMismatchedIdentities(t *testing.T) {
	for _, partition := range []string{"sealed", "paper", "oos", "live", "current_live", ""} {
		request := KILRL03kilrl03TestRequest()
		request.Baseline.Partition = partition
		KILRL03kilrl03TestRequireInvalid(t, request, "baseline partition "+partition)

		request = KILRL03kilrl03TestRequest()
		request.Candidate.Partition = partition
		KILRL03kilrl03TestRequireInvalid(t, request, "candidate partition "+partition)
	}

	cohortMismatch := KILRL03kilrl03TestRequest()
	cohortMismatch.Candidate.CohortID = "kilrl03-other-cohort"
	KILRL03kilrl03TestRequireInvalid(t, cohortMismatch, "cohort mismatch")

	fitMismatch := KILRL03kilrl03TestRequest()
	fitMismatch.Candidate.FitVersion = "kilrl03-fit-v2"
	KILRL03kilrl03TestRequireInvalid(t, fitMismatch, "fit version mismatch")

	costMismatch := KILRL03kilrl03TestRequest()
	costMismatch.Candidate.CostVersion = "kilrl03-cost-v2"
	KILRL03kilrl03TestRequireInvalid(t, costMismatch, "cost version mismatch")

	riskMismatch := KILRL03kilrl03TestRequest()
	riskMismatch.Candidate.RiskVersion = "kilrl03-risk-v2"
	KILRL03kilrl03TestRequireInvalid(t, riskMismatch, "risk version mismatch")

	evalModelMismatch := KILRL03kilrl03TestRequest()
	evalModelMismatch.Candidate.ModelID = "kilrl03-other-model"
	KILRL03kilrl03TestRequireInvalid(t, evalModelMismatch, "evaluation model identity mismatch")

	requestModelSame := KILRL03kilrl03TestRequest()
	requestModelSame.BaselineModelID = requestModelSame.CandidateModelID
	KILRL03kilrl03TestRequireInvalid(t, requestModelSame, "baseline and candidate model identities equal")

	poolDigestMismatch := KILRL03kilrl03TestRequest()
	poolDigestMismatch.Candidate.PoolDigest = KILRL03kilrl03TestDigest("third-pool")
	KILRL03kilrl03TestRequireInvalid(t, poolDigestMismatch, "evaluation pool digest mismatch")

	samePool := KILRL03kilrl03TestRequest()
	samePool.CandidatePoolDigest = samePool.ParentPoolDigest
	samePool.Candidate.PoolDigest = samePool.ParentPoolDigest
	KILRL03kilrl03TestRequireInvalid(t, samePool, "candidate pool equals parent pool")

	badOrientation := KILRL03kilrl03TestRequest()
	badOrientation.Orientation = "maximize_profit"
	KILRL03kilrl03TestRequireInvalid(t, badOrientation, "unregistered orientation")

	badParentDigest := KILRL03kilrl03TestRequest()
	badParentDigest.ParentPoolDigest = "not-a-digest"
	KILRL03kilrl03TestRequireInvalid(t, badParentDigest, "malformed pool digest")
}

func TestKILRL03RejectsNonfiniteOverflowAndInvalidEvidence(t *testing.T) {
	scores := []float64{math.NaN(), math.Inf(1), math.Inf(-1), KILRL03MaxAbsScore + 1, -KILRL03MaxAbsScore - 1}
	for _, score := range scores {
		request := KILRL03kilrl03TestRequest()
		request.Baseline.Score = score
		KILRL03kilrl03TestRequireInvalid(t, request, "baseline score out of bounds")

		request = KILRL03kilrl03TestRequest()
		request.Candidate.Score = score
		KILRL03kilrl03TestRequireInvalid(t, request, "candidate score out of bounds")
	}

	penalties := []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.01, KILRL03MaxPenalty + 1}
	for _, penalty := range penalties {
		request := KILRL03kilrl03TestRequest()
		request.Complexity = penalty
		KILRL03kilrl03TestRequireInvalid(t, request, "invalid complexity penalty")

		request = KILRL03kilrl03TestRequest()
		request.Compute = penalty
		KILRL03kilrl03TestRequireInvalid(t, request, "invalid compute penalty")
	}

	lowSupport := KILRL03kilrl03TestRequest()
	lowSupport.Evidence.Support = KILRL03MinSupport - 1
	KILRL03kilrl03TestRequireInvalid(t, lowSupport, "insufficient evidence support")

	highSupport := KILRL03kilrl03TestRequest()
	highSupport.Evidence.Support = KILRL03MaxSupport + 1
	KILRL03kilrl03TestRequireInvalid(t, highSupport, "evidence support over bound")

	badEvidenceDigest := KILRL03kilrl03TestRequest()
	badEvidenceDigest.Evidence.Digest = "not-a-digest"
	KILRL03kilrl03TestRequireInvalid(t, badEvidenceDigest, "malformed evidence digest")

	badEvidenceStatus := KILRL03kilrl03TestRequest()
	badEvidenceStatus.Evidence.Status = KILRL03EvidenceStatus("assumed")
	KILRL03kilrl03TestRequireInvalid(t, badEvidenceStatus, "unsupported evidence status")
}
