package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KIL-RL v0 RL03: bounded offline terminal reward from matched downstream
// combination-improvement evidence.
//
// The reward is never raw profit or standalone factor IC and never a model
// self-score. The caller supplies the candidate/parent pool identities, the
// matched baseline and candidate model evaluations (identical development
// cohort, fit, cost and risk versions), a preregistered orientation, explicit
// complexity/compute costs and the evidence status. Only the development
// partition is eligible. Missing or UNKNOWN evidence is reported explicitly
// with zero reward and can never earn a positive reward.

const (
	KILRL03PartitionDevelopment = "development"
	KILRL03OrientationHigher    = "higher_is_better"
	KILRL03OrientationLower     = "lower_is_better"

	// Fixed preregistered reward scale and clipping bounds.
	KILRL03ScoreScale      = 1.0
	KILRL03ComplexityScale = 0.25
	KILRL03ComputeScale    = 0.25
	KILRL03ClipMin         = -1.0
	KILRL03ClipMax         = 1.0

	// Checked input bounds.
	KILRL03MaxAbsScore  = 1e6
	KILRL03MaxPenalty   = 1e6
	KILRL03MaxStringLen = 128
	KILRL03DigestHex    = 32
	KILRL03MinSupport   = 2
	KILRL03MaxSupport   = 1_000_000_000

	// Predeclared outcomes for non-accepted proposals and absent evidence.
	KILRL03InvalidReward   = -1.0
	KILRL03NoOpReward      = 0.0
	KILRL03DuplicateReward = 0.0
	KILRL03UnknownReward   = 0.0
)

// KILRL03ErrInvalid marks every rejected reward request or evidence input.
var KILRL03ErrInvalid = errors.New("kilrl03: invalid synergy reward request")

// KILRL03ProposalStatus declares how the candidate proposal reached the pool.
type KILRL03ProposalStatus string

const (
	KILRL03ProposalAccepted  KILRL03ProposalStatus = "accepted"
	KILRL03ProposalInvalid   KILRL03ProposalStatus = "invalid"
	KILRL03ProposalNoOp      KILRL03ProposalStatus = "no_op"
	KILRL03ProposalDuplicate KILRL03ProposalStatus = "duplicate"
)

// KILRL03EvidenceStatus keeps absent evidence explicit as UNKNOWN.
type KILRL03EvidenceStatus string

const (
	KILRL03EvidenceValid   KILRL03EvidenceStatus = "valid"
	KILRL03EvidenceUnknown KILRL03EvidenceStatus = "unknown"
)

// KILRL03RewardStatus classifies the returned outcome.
type KILRL03RewardStatus string

const (
	KILRL03RewardComputed    KILRL03RewardStatus = "computed"
	KILRL03RewardUnknown     KILRL03RewardStatus = "unknown"
	KILRL03RewardNonAccepted KILRL03RewardStatus = "non_accepted"
)

// KILRL03ModelEvaluation is one independently supplied evaluation. Score must
// already be oriented according to the preregistered request orientation.
type KILRL03ModelEvaluation struct {
	ModelID     string
	PoolDigest  string
	CohortID    string
	FitVersion  string
	CostVersion string
	RiskVersion string
	Partition   string
	Score       float64
}

// KILRL03Evidence describes independently supplied support for the evaluation.
type KILRL03Evidence struct {
	Status  KILRL03EvidenceStatus
	Support int
	Digest  string
}

// KILRL03RewardRequest is the complete immutable reward input.
type KILRL03RewardRequest struct {
	Proposal            KILRL03ProposalStatus
	Orientation         string
	BaselineModelID     string
	CandidateModelID    string
	ParentPoolDigest    string
	CandidatePoolDigest string
	Baseline            KILRL03ModelEvaluation
	Candidate           KILRL03ModelEvaluation
	Complexity          float64
	Compute             float64
	Evidence            KILRL03Evidence
}

// KILRL03RewardOutcome is the bounded reward plus its decomposition.
type KILRL03RewardOutcome struct {
	Reward            float64
	Status            KILRL03RewardStatus
	OrientedDelta     float64
	ComplexityPenalty float64
	ComputePenalty    float64
	Clipped           bool
	Reason            string
}

func KILRL03kilrl03ValidText(value string) bool {
	return len(value) > 0 && len(value) <= KILRL03MaxStringLen
}

func KILRL03kilrl03ValidDigest(value string) bool {
	if len(value) != KILRL03DigestHex*2 {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func KILRL03kilrl03ValidScore(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) <= KILRL03MaxAbsScore
}

func KILRL03kilrl03ValidPenalty(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= KILRL03MaxPenalty
}

func KILRL03kilrl03ValidateRequest(request KILRL03RewardRequest) error {
	switch request.Orientation {
	case KILRL03OrientationHigher, KILRL03OrientationLower:
	default:
		return fmt.Errorf("%w: orientation %q is not preregistered", KILRL03ErrInvalid, request.Orientation)
	}
	if !KILRL03kilrl03ValidText(request.BaselineModelID) || !KILRL03kilrl03ValidText(request.CandidateModelID) {
		return fmt.Errorf("%w: model identities must be 1..%d bytes", KILRL03ErrInvalid, KILRL03MaxStringLen)
	}
	if request.BaselineModelID == request.CandidateModelID {
		return fmt.Errorf("%w: baseline and candidate model identities must differ", KILRL03ErrInvalid)
	}
	if !KILRL03kilrl03ValidDigest(request.ParentPoolDigest) || !KILRL03kilrl03ValidDigest(request.CandidatePoolDigest) {
		return fmt.Errorf("%w: parent and candidate pool digests must be 64 lowercase hex digits", KILRL03ErrInvalid)
	}
	if request.ParentPoolDigest == request.CandidatePoolDigest {
		return fmt.Errorf("%w: candidate pool must differ from the parent pool", KILRL03ErrInvalid)
	}
	baseline, candidate := request.Baseline, request.Candidate
	if baseline.ModelID != request.BaselineModelID || candidate.ModelID != request.CandidateModelID {
		return fmt.Errorf("%w: evaluation model identity does not match the request", KILRL03ErrInvalid)
	}
	if baseline.PoolDigest != request.ParentPoolDigest || candidate.PoolDigest != request.CandidatePoolDigest {
		return fmt.Errorf("%w: evaluation pool identity does not match the request", KILRL03ErrInvalid)
	}
	if !KILRL03kilrl03ValidText(baseline.CohortID) || baseline.CohortID != candidate.CohortID {
		return fmt.Errorf("%w: baseline and candidate must share the exact development cohort", KILRL03ErrInvalid)
	}
	if !KILRL03kilrl03ValidText(baseline.FitVersion) || baseline.FitVersion != candidate.FitVersion {
		return fmt.Errorf("%w: baseline and candidate must share the exact fit version", KILRL03ErrInvalid)
	}
	if !KILRL03kilrl03ValidText(baseline.CostVersion) || baseline.CostVersion != candidate.CostVersion {
		return fmt.Errorf("%w: baseline and candidate must share the exact cost version", KILRL03ErrInvalid)
	}
	if !KILRL03kilrl03ValidText(baseline.RiskVersion) || baseline.RiskVersion != candidate.RiskVersion {
		return fmt.Errorf("%w: baseline and candidate must share the exact risk version", KILRL03ErrInvalid)
	}
	if baseline.Partition != KILRL03PartitionDevelopment || candidate.Partition != KILRL03PartitionDevelopment {
		return fmt.Errorf("%w: reward evidence must come from the %s partition only", KILRL03ErrInvalid, KILRL03PartitionDevelopment)
	}
	if !KILRL03kilrl03ValidScore(baseline.Score) || !KILRL03kilrl03ValidScore(candidate.Score) {
		return fmt.Errorf("%w: evaluation scores must be finite and within ±%g", KILRL03ErrInvalid, KILRL03MaxAbsScore)
	}
	if !KILRL03kilrl03ValidPenalty(request.Complexity) || !KILRL03kilrl03ValidPenalty(request.Compute) {
		return fmt.Errorf("%w: complexity and compute penalties must be finite and within 0..%g", KILRL03ErrInvalid, KILRL03MaxPenalty)
	}
	return nil
}

// KILRL03ComputeReward computes the bounded terminal reward. Invalid, no-op and
// duplicate proposals return their predeclared non-accepted outcomes before
// evidence is consulted. Accepted proposals require exact identity matching and
// valid development evidence; UNKNOWN or missing evidence returns zero reward
// with an explicit UNKNOWN status. Reward is
// clip(scoreScale*orientedDelta - complexityScale*complexity - computeScale*compute).
func KILRL03ComputeReward(request KILRL03RewardRequest) (KILRL03RewardOutcome, error) {
	switch request.Proposal {
	case KILRL03ProposalInvalid:
		return KILRL03RewardOutcome{Reward: KILRL03InvalidReward, Status: KILRL03RewardNonAccepted, Reason: "predeclared invalid proposal outcome"}, nil
	case KILRL03ProposalNoOp:
		return KILRL03RewardOutcome{Reward: KILRL03NoOpReward, Status: KILRL03RewardNonAccepted, Reason: "predeclared no-op proposal outcome"}, nil
	case KILRL03ProposalDuplicate:
		return KILRL03RewardOutcome{Reward: KILRL03DuplicateReward, Status: KILRL03RewardNonAccepted, Reason: "predeclared duplicate proposal outcome"}, nil
	case KILRL03ProposalAccepted:
	default:
		return KILRL03RewardOutcome{}, fmt.Errorf("%w: unsupported proposal status %q", KILRL03ErrInvalid, request.Proposal)
	}
	if err := KILRL03kilrl03ValidateRequest(request); err != nil {
		return KILRL03RewardOutcome{}, err
	}
	switch request.Evidence.Status {
	case KILRL03EvidenceUnknown, "":
		return KILRL03RewardOutcome{Reward: KILRL03UnknownReward, Status: KILRL03RewardUnknown, Reason: "unknown or missing evidence"}, nil
	case KILRL03EvidenceValid:
		if request.Evidence.Support < KILRL03MinSupport || request.Evidence.Support > KILRL03MaxSupport {
			return KILRL03RewardOutcome{}, fmt.Errorf("%w: evidence support %d outside %d..%d", KILRL03ErrInvalid, request.Evidence.Support, KILRL03MinSupport, KILRL03MaxSupport)
		}
		if !KILRL03kilrl03ValidDigest(request.Evidence.Digest) {
			return KILRL03RewardOutcome{}, fmt.Errorf("%w: evidence digest must be 64 lowercase hex digits", KILRL03ErrInvalid)
		}
	default:
		return KILRL03RewardOutcome{}, fmt.Errorf("%w: unsupported evidence status %q", KILRL03ErrInvalid, request.Evidence.Status)
	}

	orientedDelta := request.Candidate.Score - request.Baseline.Score
	if request.Orientation == KILRL03OrientationLower {
		orientedDelta = -orientedDelta
	}
	if math.IsNaN(orientedDelta) || math.IsInf(orientedDelta, 0) {
		return KILRL03RewardOutcome{}, fmt.Errorf("%w: oriented score difference is not finite", KILRL03ErrInvalid)
	}
	complexityPenalty := request.Complexity * KILRL03ComplexityScale
	computePenalty := request.Compute * KILRL03ComputeScale
	raw := KILRL03ScoreScale*orientedDelta - complexityPenalty - computePenalty
	if math.IsNaN(raw) || math.IsInf(raw, 0) {
		return KILRL03RewardOutcome{}, fmt.Errorf("%w: reward arithmetic is not finite", KILRL03ErrInvalid)
	}
	reward := raw
	clipped := false
	if reward > KILRL03ClipMax {
		reward = KILRL03ClipMax
		clipped = true
	} else if reward < KILRL03ClipMin {
		reward = KILRL03ClipMin
		clipped = true
	}
	if reward == 0 {
		reward = math.Abs(reward)
	}
	return KILRL03RewardOutcome{
		Reward:            reward,
		Status:            KILRL03RewardComputed,
		OrientedDelta:     orientedDelta,
		ComplexityPenalty: complexityPenalty,
		ComputePenalty:    computePenalty,
		Clipped:           clipped,
		Reason:            "computed from matched development evidence",
	}, nil
}
