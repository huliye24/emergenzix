package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

const TrialSchemaVersion = "kilne-trial.v0"

type SplitName string

const (
	SplitSearch  SplitName = "search"
	SplitRolling SplitName = "rolling"
	SplitSealed  SplitName = "sealed"
)

func validSplit(s SplitName) bool {
	return s == SplitSearch || s == SplitRolling || s == SplitSealed
}

type FailureClass string

const (
	FailureNone             FailureClass = ""
	FailureCodeError        FailureClass = "code_error"
	FailureInsufficientData FailureClass = "insufficient_data"
	FailureModelInvalid     FailureClass = "model_invalid"
	FailureCostErosion      FailureClass = "cost_erosion"
	FailureRiskViolation    FailureClass = "risk_violation"
	FailureRuntimeFailure   FailureClass = "runtime_failure"
)

func validFailureClass(f FailureClass) bool {
	switch f {
	case FailureNone, FailureCodeError, FailureInsufficientData, FailureModelInvalid,
		FailureCostErosion, FailureRiskViolation, FailureRuntimeFailure:
		return true
	default:
		return false
	}
}

type TrialBinding struct {
	GenomeSHA256     string    `json:"genome_sha256"`
	DataVersion      string    `json:"data_version"`
	Split            SplitName `json:"split"`
	CostRiskVersion  string    `json:"cost_risk_version"`
	BaselineID       string    `json:"baseline_id"`
	Seed             int64     `json:"seed"`
	CodeTree         string    `json:"code_tree"`
	EvaluatorVersion string    `json:"evaluator_version"`
}

func (b TrialBinding) Validate() error {
	if !isHex64(b.GenomeSHA256) {
		return errors.New("genome_sha256 must be 64 hex")
	}
	if strings.TrimSpace(b.DataVersion) == "" || strings.TrimSpace(b.BaselineID) == "" ||
		strings.TrimSpace(b.EvaluatorVersion) == "" {
		return errors.New("data_version, baseline_id and evaluator_version are required")
	}
	if !validSplit(b.Split) {
		return fmt.Errorf("invalid split %q", b.Split)
	}
	if !isHex64(b.CostRiskVersion) {
		return errors.New("cost_risk_version must be 64 hex")
	}
	if !(len(b.CodeTree) == 40 || len(b.CodeTree) == 64) || !isHex(b.CodeTree) {
		return errors.New("code_tree must be 40 or 64 hex")
	}
	if b.Seed < 0 {
		return errors.New("seed must be >= 0")
	}
	return nil
}

func isHex(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil
}

func (b TrialBinding) CanonicalBytes() ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(b)
}

func (b TrialBinding) Hash() (string, error) {
	raw, err := b.CanonicalBytes()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func TrialIDFor(b TrialBinding) (string, error) {
	h, err := b.Hash()
	if err != nil {
		return "", err
	}
	return "trial-" + h[:24], nil
}

type TrialStatus string

const (
	TrialStatusRegistered TrialStatus = "registered"
	TrialStatusEvaluated  TrialStatus = "evaluated"
	TrialStatusRejected   TrialStatus = "rejected"
	TrialStatusInvalid    TrialStatus = "invalid"
	TrialStatusFailed     TrialStatus = "failed"
)

func validTrialStatus(s TrialStatus) bool {
	switch s {
	case TrialStatusRegistered, TrialStatusEvaluated, TrialStatusRejected, TrialStatusInvalid, TrialStatusFailed:
		return true
	default:
		return false
	}
}

// FitnessVector is the multi-objective evidence vector. Higher is better for
// NetReturnDelta and WindowStability/SampleSupport; lower is better for
// drawdown, tail loss, cost sensitivity and complexity. No single profit metric
// can override a hard constraint.
type FitnessVector struct {
	NetReturnDelta  float64 `json:"net_return_delta"`
	MaxDrawdown     float64 `json:"max_drawdown"`
	LeftTailLoss    float64 `json:"left_tail_loss"`
	WindowStability float64 `json:"window_stability"`
	CostSensitivity float64 `json:"cost_sensitivity"`
	SampleSupport   int     `json:"sample_support"`
	Complexity      int     `json:"complexity"`
}

func (f FitnessVector) finite() bool {
	return finite(f.NetReturnDelta) && finite(f.MaxDrawdown) && finite(f.LeftTailLoss) &&
		finite(f.WindowStability) && finite(f.CostSensitivity)
}

type FitnessLimits struct {
	MinSampleSupport   int
	MaxDrawdown        float64
	MaxLeftTailLoss    float64
	MaxCostSensitivity float64
	MaxComplexity      int
	MinWindowStability float64
}

func DefaultFitnessLimits() FitnessLimits {
	return FitnessLimits{
		MinSampleSupport: 30, MaxDrawdown: 0.25, MaxLeftTailLoss: 0.20,
		MaxCostSensitivity: 0.50, MaxComplexity: 96, MinWindowStability: 0.40,
	}
}

func (l FitnessLimits) validate() error {
	if l.MinSampleSupport < 0 || !finite(l.MaxDrawdown) || l.MaxDrawdown < 0 ||
		!finite(l.MaxLeftTailLoss) || l.MaxLeftTailLoss < 0 || !finite(l.MaxCostSensitivity) ||
		l.MaxCostSensitivity < 0 || l.MaxComplexity <= 0 || !finite(l.MinWindowStability) ||
		l.MinWindowStability < 0 || l.MinWindowStability > 1 {
		return errors.New("invalid fitness limits")
	}
	return nil
}

// GateFitness applies non-finite, sample, risk, cost and complexity hard gates
// before any Pareto ranking. NetReturnDelta cannot offset a failed hard gate.
func GateFitness(f FitnessVector, limits FitnessLimits) (TrialStatus, FailureClass, string) {
	if err := limits.validate(); err != nil {
		return TrialStatusInvalid, FailureModelInvalid, err.Error()
	}
	if !f.finite() {
		return TrialStatusInvalid, FailureModelInvalid, "non-finite fitness statistic"
	}
	if f.SampleSupport < limits.MinSampleSupport {
		return TrialStatusRejected, FailureInsufficientData, fmt.Sprintf("sample support %d < %d", f.SampleSupport, limits.MinSampleSupport)
	}
	if f.MaxDrawdown < 0 || f.MaxDrawdown > limits.MaxDrawdown {
		return TrialStatusRejected, FailureRiskViolation, fmt.Sprintf("max drawdown %.6f outside [0,%.6f]", f.MaxDrawdown, limits.MaxDrawdown)
	}
	if f.LeftTailLoss < 0 || f.LeftTailLoss > limits.MaxLeftTailLoss {
		return TrialStatusRejected, FailureRiskViolation, fmt.Sprintf("left tail loss %.6f outside [0,%.6f]", f.LeftTailLoss, limits.MaxLeftTailLoss)
	}
	if f.CostSensitivity < 0 || f.CostSensitivity > limits.MaxCostSensitivity {
		return TrialStatusRejected, FailureCostErosion, fmt.Sprintf("cost sensitivity %.6f outside [0,%.6f]", f.CostSensitivity, limits.MaxCostSensitivity)
	}
	if f.Complexity <= 0 || f.Complexity > limits.MaxComplexity {
		return TrialStatusRejected, FailureRiskViolation, fmt.Sprintf("complexity %d outside 1..%d", f.Complexity, limits.MaxComplexity)
	}
	if f.WindowStability < limits.MinWindowStability || f.WindowStability > 1 {
		return TrialStatusRejected, FailureModelInvalid, fmt.Sprintf("window stability %.6f outside [%.6f,1]", f.WindowStability, limits.MinWindowStability)
	}
	return TrialStatusEvaluated, FailureNone, ""
}

type TrialResult struct {
	TrialID       string        `json:"trial_id"`
	GenomeSHA256  string        `json:"genome_sha256"`
	Status        TrialStatus   `json:"status"`
	Fitness       FitnessVector `json:"fitness"`
	FailureClass  FailureClass  `json:"failure_class,omitempty"`
	FailureReason string        `json:"failure_reason,omitempty"`
}

func (r TrialResult) Validate() error {
	if strings.TrimSpace(r.TrialID) == "" || !isHex64(r.GenomeSHA256) {
		return errors.New("result requires trial_id and genome_sha256")
	}
	if !validTrialStatus(r.Status) || r.Status == TrialStatusRegistered {
		return errors.New("result status must be evaluated/rejected/invalid/failed")
	}
	if !validFailureClass(r.FailureClass) {
		return fmt.Errorf("unknown failure class %q", r.FailureClass)
	}
	if r.Status == TrialStatusEvaluated {
		if r.FailureClass != FailureNone || r.FailureReason != "" {
			return errors.New("evaluated result must not carry a failure")
		}
		if !r.Fitness.finite() {
			return errors.New("evaluated fitness must be finite")
		}
	} else {
		if r.FailureClass == FailureNone || strings.TrimSpace(r.FailureReason) == "" {
			return errors.New("failed/rejected/invalid result needs failure class and reason")
		}
		if r.Status == TrialStatusRejected && !r.Fitness.finite() {
			return errors.New("rejected fitness must be finite")
		}
	}
	return nil
}

func (r TrialResult) Hash() (string, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

type TrialRecord struct {
	TrialID string       `json:"trial_id"`
	Binding TrialBinding `json:"binding"`
	Result  *TrialResult `json:"result,omitempty"`
}

type TrialRegistry struct {
	mu      sync.RWMutex
	records map[string]*TrialRecord
	order   []string
}

func NewTrialRegistry() *TrialRegistry {
	return &TrialRegistry{records: map[string]*TrialRecord{}}
}

func (r *TrialRegistry) Register(b TrialBinding) (TrialRecord, error) {
	if err := b.Validate(); err != nil {
		return TrialRecord{}, err
	}
	id, err := TrialIDFor(b)
	if err != nil {
		return TrialRecord{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if rec, ok := r.records[id]; ok {
		if rec.Binding != b {
			return TrialRecord{}, fmt.Errorf("trial %s already registered with different binding", id)
		}
		return *rec, nil
	}
	rec := &TrialRecord{TrialID: id, Binding: b}
	r.records[id] = rec
	r.order = append(r.order, id)
	return *rec, nil
}

func (r *TrialRegistry) RecordResult(res TrialResult) error {
	if err := res.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[res.TrialID]
	if !ok {
		return fmt.Errorf("trial %s is not registered before evaluation", res.TrialID)
	}
	if rec.Binding.GenomeSHA256 != res.GenomeSHA256 {
		return errors.New("result genome_sha256 does not match trial binding")
	}
	if rec.Result != nil {
		oldHash, err := rec.Result.Hash()
		if err != nil {
			return err
		}
		newHash, err := res.Hash()
		if err != nil {
			return err
		}
		if oldHash == newHash {
			return nil
		}
		return fmt.Errorf("duplicate receipt for trial %s with different payload", res.TrialID)
	}
	copyRes := res
	rec.Result = &copyRes
	return nil
}

func (r *TrialRegistry) Get(trialID string) (TrialRecord, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[trialID]
	if !ok {
		return TrialRecord{}, false
	}
	out := *rec
	if rec.Result != nil {
		cp := *rec.Result
		out.Result = &cp
	}
	return out, true
}

func (r *TrialRegistry) All() []TrialRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]TrialRecord, 0, len(r.order))
	for _, id := range r.order {
		rec := *r.records[id]
		if r.records[id].Result != nil {
			cp := *r.records[id].Result
			rec.Result = &cp
		}
		out = append(out, rec)
	}
	return out
}

func (r *TrialRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.records)
}

// SplitDatum is one frozen decision/label observation for the split firewall.
type SplitDatum struct {
	ID                string    `json:"id"`
	Split             SplitName `json:"split"`
	DecisionTime      int64     `json:"decision_time"`
	SnapshotAvailable int64     `json:"snapshot_available"`
	LabelStart        int64     `json:"label_start"`
	LabelEnd          int64     `json:"label_end"`
	LabelTime         int64     `json:"label_time"`
}

// ValidateSplitFirewall enforces the M0 decision-time rule:
// SnapshotAvailable <= DecisionTime (NOT merely <= LabelEnd).
func ValidateSplitFirewall(datums []SplitDatum) error {
	if len(datums) == 0 {
		return errors.New("split firewall requires at least one datum")
	}
	seen := map[string]bool{}
	for _, d := range datums {
		if strings.TrimSpace(d.ID) == "" {
			return errors.New("split datum id is empty")
		}
		if seen[d.ID] {
			return fmt.Errorf("duplicate split datum id %q", d.ID)
		}
		seen[d.ID] = true
		if !validSplit(d.Split) {
			return fmt.Errorf("datum %s has invalid split %q", d.ID, d.Split)
		}
		if d.DecisionTime <= 0 || d.LabelStart <= 0 || d.LabelEnd <= d.LabelStart || d.LabelTime <= 0 {
			return fmt.Errorf("datum %s has invalid decision/label times", d.ID)
		}
		if d.LabelTime < d.LabelStart || d.LabelTime >= d.LabelEnd {
			return fmt.Errorf("datum %s label_time outside [label_start,label_end)", d.ID)
		}
		if d.SnapshotAvailable <= 0 {
			return fmt.Errorf("datum %s snapshot availability missing", d.ID)
		}
		if d.SnapshotAvailable > d.DecisionTime {
			return fmt.Errorf("%w: datum %s snapshot=%d decision=%d label_end=%d", ErrTemporalLeak, d.ID, d.SnapshotAvailable, d.DecisionTime, d.LabelEnd)
		}
	}
	for i := 0; i < len(datums); i++ {
		for j := i + 1; j < len(datums); j++ {
			a, b := datums[i], datums[j]
			if a.Split == b.Split {
				continue
			}
			if a.LabelStart < b.LabelEnd && b.LabelStart < a.LabelEnd {
				return fmt.Errorf("label windows overlap across splits: %s and %s", a.ID, b.ID)
			}
		}
	}
	return nil
}

// AllTrialStatuses returns a stable list for reports.
func AllTrialStatuses() []TrialStatus {
	out := []TrialStatus{TrialStatusEvaluated, TrialStatusRejected, TrialStatusInvalid, TrialStatusFailed}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
