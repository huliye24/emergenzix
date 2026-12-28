package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"strings"
)

const KILPV07MaxTensors = 64
const KILPV07MaxElements = 65536

type KILPV07TensorSpec struct {
	Name  string
	Shape []int
}
type KILPV07Tensor struct {
	Name                              string
	Shape                             []int
	Values, FirstMoment, SecondMoment []float64
}
type KILPV07Meta struct {
	Scope, ArchitectureSHA, SchemaSHA, ActionVocabSHA, OptimizerKind, ContractSHA, DatasetSHA, ExperienceSHA, RewardSHA, PoolSHA, Stage, ParentSHA string
	Generation, OptimizerStep, Seed                                                                                                                uint64
}
type KILPV07Snapshot struct {
	meta    KILPV07Meta
	specs   []KILPV07TensorSpec
	tensors []KILPV07Tensor
	digest  string
}

func kILPV07id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func kILPV07sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func kILPV07finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kILPV07hash(domain string, ss []string, ns []uint64) string {
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	str(domain)
	num(uint64(len(ss)))
	for _, s := range ss {
		str(s)
	}
	num(uint64(len(ns)))
	for _, v := range ns {
		num(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func kILPV07shape(v []int) (int, bool) {
	if len(v) == 0 || len(v) > 8 {
		return 0, false
	}
	n := 1
	for _, x := range v {
		if x <= 0 || x > KILPV07MaxElements/n {
			return 0, false
		}
		n *= x
	}
	return n, true
}
func kILPV07sameShape(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i, x := range a {
		if x != b[i] {
			return false
		}
	}
	return true
}

// Frozen tensor order and shapes form part of the architecture contract.
func KILPV07ContractDigest(m KILPV07Meta, specs []KILPV07TensorSpec) string {
	if !kILPV07sha(m.ArchitectureSHA) || !kILPV07sha(m.SchemaSHA) || !kILPV07sha(m.ActionVocabSHA) || m.OptimizerKind != "ADAM_MOMENTS_V1" || len(specs) == 0 || len(specs) > KILPV07MaxTensors {
		return ""
	}
	ss := []string{m.ArchitectureSHA, m.SchemaSHA, m.ActionVocabSHA, m.OptimizerKind}
	ns := []uint64{uint64(len(specs))}
	seen := map[string]bool{}
	sum := 0
	for _, s := range specs {
		n, ok := kILPV07shape(s.Shape)
		if !ok || !kILPV07id(s.Name) || seen[s.Name] || n > KILPV07MaxElements-sum {
			return ""
		}
		sum += n
		seen[s.Name] = true
		ss = append(ss, s.Name)
		ns = append(ns, uint64(len(s.Shape)))
		for _, d := range s.Shape {
			ns = append(ns, uint64(d))
		}
	}
	return kILPV07hash("KILPV07-contract-v1", ss, ns)
}
func kILPV07meta(m KILPV07Meta) bool {
	if m.Scope != "SYNTHETIC_OFFLINE" || !kILPV07sha(m.ArchitectureSHA) || !kILPV07sha(m.SchemaSHA) || !kILPV07sha(m.ActionVocabSHA) || m.OptimizerKind != "ADAM_MOMENTS_V1" || !kILPV07sha(m.ContractSHA) || !kILPV07sha(m.DatasetSHA) || !kILPV07sha(m.ExperienceSHA) || !kILPV07sha(m.RewardSHA) || !kILPV07sha(m.PoolSHA) || m.Generation == 0 || m.Generation > math.MaxInt64 || m.OptimizerStep > math.MaxInt64 {
		return false
	}
	return m.Stage == "BASELINE" && m.Generation == 1 && m.ParentSHA == "" || m.Stage == "CANDIDATE" && m.Generation > 1 && kILPV07sha(m.ParentSHA)
}
func kILPV07cloneSpecs(s []KILPV07TensorSpec) []KILPV07TensorSpec {
	r := make([]KILPV07TensorSpec, len(s))
	for i, v := range s {
		r[i] = KILPV07TensorSpec{v.Name, append([]int(nil), v.Shape...)}
	}
	return r
}
func kILPV07cloneTensors(s []KILPV07Tensor) []KILPV07Tensor {
	r := make([]KILPV07Tensor, len(s))
	for i, v := range s {
		r[i] = KILPV07Tensor{v.Name, append([]int(nil), v.Shape...), append([]float64(nil), v.Values...), append([]float64(nil), v.FirstMoment...), append([]float64(nil), v.SecondMoment...)}
	}
	return r
}

// Immutable in-memory snapshot, no global registry. Canonical IEEE754
// binary64 bits in big-endian order PRESERVE signed zero. Finite tensors,
// moments and shape counts required before allocating/copying.
func KILPV07NewSnapshot(m KILPV07Meta, specs []KILPV07TensorSpec, tensors []KILPV07Tensor) (*KILPV07Snapshot, error) {
	bad := func() (*KILPV07Snapshot, error) { return nil, errors.New("invalid KILPV07 synthetic snapshot") }
	if !kILPV07meta(m) || KILPV07ContractDigest(m, specs) != m.ContractSHA || len(tensors) != len(specs) {
		return bad()
	}
	ss := []string{m.Scope, m.ContractSHA, m.DatasetSHA, m.ExperienceSHA, m.RewardSHA, m.PoolSHA, m.Stage, m.ParentSHA}
	ns := []uint64{m.Generation, m.OptimizerStep, m.Seed, uint64(len(tensors))}
	for i, v := range tensors {
		s := specs[i]
		n, _ := kILPV07shape(s.Shape)
		if v.Name != s.Name || !kILPV07sameShape(s.Shape, v.Shape) || len(v.Values) != n || len(v.FirstMoment) != n || len(v.SecondMoment) != n {
			return bad()
		}
		ns = append(ns, uint64(n))
		for j := 0; j < n; j++ {
			a, b, c := v.Values[j], v.FirstMoment[j], v.SecondMoment[j]
			if !kILPV07finite(a) || !kILPV07finite(b) || !kILPV07finite(c) || c < 0 || m.OptimizerStep == 0 && (b != 0 || c != 0) {
				return bad()
			}
			ns = append(ns, math.Float64bits(a), math.Float64bits(b), math.Float64bits(c))
		}
	}
	return &KILPV07Snapshot{m, kILPV07cloneSpecs(specs), kILPV07cloneTensors(tensors), kILPV07hash("KILPV07-snapshot-v1", ss, ns)}, nil
}
func (s *KILPV07Snapshot) KILPV07Digest() string {
	if s == nil {
		return ""
	}
	return s.digest
}
func (s *KILPV07Snapshot) KILPV07Meta() (KILPV07Meta, bool) {
	if s == nil || !kILPV07sha(s.digest) {
		return KILPV07Meta{}, false
	}
	return s.meta, true
}
func (s *KILPV07Snapshot) KILPV07Data() ([]KILPV07TensorSpec, []KILPV07Tensor) {
	if s == nil {
		return nil, nil
	}
	return kILPV07cloneSpecs(s.specs), kILPV07cloneTensors(s.tensors)
}
func kILPV07restore(s *KILPV07Snapshot) (*KILPV07Snapshot, error) {
	if s == nil {
		return nil, errors.New("missing KILPV07 previous snapshot")
	}
	r, e := KILPV07NewSnapshot(s.meta, s.specs, s.tensors)
	if e != nil || r.digest != s.digest {
		return nil, errors.New("invalid KILPV07 snapshot digest")
	}
	return r, nil
}
func KILPV07Restore(s *KILPV07Snapshot, expectedSHA string) (*KILPV07Snapshot, error) {
	if !kILPV07sha(expectedSHA) || s == nil || s.digest != expectedSHA {
		return nil, errors.New("snapshot identity mismatch")
	}
	return kILPV07restore(s)
}

type KILPV07PromotionPlan struct {
	ExpectedParentSHA                                     string
	ExpectedCandidate                                     KILPV07Meta
	TrainSource, DevSource, DevDatasetSHA, DevProtocolSHA string
	FrozenAt, Cutoff                                      int64
}
type KILPV07TrainingReceipt struct {
	PlanSHA, ParentSHA, CandidateSHA, Source, Role, RunSHA, ReceiptSHA, Status string
	StartedAt, AvailableAt                                                     int64
}
type KILPV07DevReceipt struct {
	PlanSHA, CandidateSHA, TrainingReceiptSHA, Source, Role, DatasetSHA, ProtocolSHA, RunSHA, ReceiptSHA, Status string
	StartedAt, AvailableAt                                                                                       int64
}
type KILPV07PromotionResult struct {
	Status, Reason          string
	Current                 *KILPV07Snapshot
	Changed, ActualVerified bool
}

func KILPV07PromotionPlanDigest(p KILPV07PromotionPlan) string {
	m := p.ExpectedCandidate
	if !kILPV07meta(m) || m.Stage != "CANDIDATE" || !kILPV07sha(p.ExpectedParentSHA) || m.ParentSHA != p.ExpectedParentSHA || !kILPV07id(p.TrainSource) || !kILPV07id(p.DevSource) || p.TrainSource == p.DevSource || !kILPV07sha(p.DevDatasetSHA) || p.DevDatasetSHA == m.DatasetSHA || p.DevDatasetSHA == m.ExperienceSHA || !kILPV07sha(p.DevProtocolSHA) || p.FrozenAt <= 0 || p.Cutoff <= p.FrozenAt {
		return ""
	}
	return kILPV07hash("KILPV07-promotion-plan-v1", []string{p.ExpectedParentSHA, m.Scope, m.ArchitectureSHA, m.SchemaSHA, m.ActionVocabSHA, m.OptimizerKind, m.ContractSHA, m.DatasetSHA, m.ExperienceSHA, m.RewardSHA, m.PoolSHA, m.Stage, m.ParentSHA, p.TrainSource, p.DevSource, p.DevDatasetSHA, p.DevProtocolSHA}, []uint64{m.Generation, m.OptimizerStep, m.Seed, uint64(p.FrozenAt), uint64(p.Cutoff)})
}
func KILPV07TrainingReceiptDigest(t KILPV07TrainingReceipt) string {
	for _, s := range []string{t.PlanSHA, t.ParentSHA, t.CandidateSHA, t.RunSHA} {
		if !kILPV07sha(s) {
			return ""
		}
	}
	if !kILPV07id(t.Source) || t.Role != "SYNTHETIC_TRAIN" || (t.Status != "COMPLETE" && t.Status != "FAILED") || t.StartedAt <= 0 || t.AvailableAt < t.StartedAt {
		return ""
	}
	return kILPV07hash("KILPV07-training-receipt-v1", []string{t.PlanSHA, t.ParentSHA, t.CandidateSHA, t.Source, t.Role, t.RunSHA, t.Status}, []uint64{uint64(t.StartedAt), uint64(t.AvailableAt)})
}
func KILPV07DevReceiptDigest(d KILPV07DevReceipt) string {
	for _, s := range []string{d.PlanSHA, d.CandidateSHA, d.TrainingReceiptSHA, d.DatasetSHA, d.ProtocolSHA, d.RunSHA} {
		if !kILPV07sha(s) {
			return ""
		}
	}
	if !kILPV07id(d.Source) || d.Role != "INDEPENDENT_SYNTHETIC_DEVELOPMENT" || (d.Status != "PASS" && d.Status != "FAIL" && d.Status != "UNKNOWN") || d.StartedAt <= 0 || d.AvailableAt < d.StartedAt {
		return ""
	}
	return kILPV07hash("KILPV07-dev-receipt-v1", []string{d.PlanSHA, d.CandidateSHA, d.TrainingReceiptSHA, d.Source, d.Role, d.DatasetSHA, d.ProtocolSHA, d.RunSHA, d.Status}, []uint64{uint64(d.StartedAt), uint64(d.AvailableAt)})
}

// Pure proposal check. On any rejected proposal, return an independently
// deep-copied exact previous snapshot, never a partially promoted candidate.
// Receipts and independent source/role declarations are structurally bound,
// not authentication or real model promotion. No file/global state mutation.
func KILPV07Propose(current, candidate *KILPV07Snapshot, p KILPV07PromotionPlan, t KILPV07TrainingReceipt, d KILPV07DevReceipt) KILPV07PromotionResult {
	old, e := kILPV07restore(current)
	if e != nil {
		return KILPV07PromotionResult{Status: "INVALID_PREVIOUS", Reason: "NO_VALID_RESTORE"}
	}
	reject := func(reason string) KILPV07PromotionResult {
		return KILPV07PromotionResult{Status: "RETAINED_PREVIOUS", Reason: reason, Current: old}
	}
	next, e := kILPV07restore(candidate)
	if e != nil {
		return reject("INVALID_CANDIDATE")
	}
	ps := KILPV07PromotionPlanDigest(p)
	if ps == "" || p.ExpectedParentSHA != old.digest || next.meta != p.ExpectedCandidate || next.meta.ParentSHA != old.digest || next.meta.ContractSHA != old.meta.ContractSHA || old.meta.Generation >= math.MaxInt64 || next.meta.Generation != old.meta.Generation+1 || next.meta.OptimizerStep <= old.meta.OptimizerStep {
		return reject("STALE_PARENT_CONTRACT_GENERATION_OR_STEP")
	}
	// Direct lineage only: the immediate parent training corpus/experience
	// cannot be reused as development. No claim about unseen ancestors.
	if p.DevDatasetSHA == old.meta.DatasetSHA || p.DevDatasetSHA == old.meta.ExperienceSHA {
		return reject("DIRECT_PARENT_DEVELOPMENT_REUSE")
	}
	if t.PlanSHA != ps || t.ParentSHA != old.digest || t.CandidateSHA != next.digest || t.Source != p.TrainSource || t.Status != "COMPLETE" || !kILPV07sha(t.ReceiptSHA) || KILPV07TrainingReceiptDigest(t) != t.ReceiptSHA || t.StartedAt <= p.FrozenAt || t.AvailableAt > p.Cutoff {
		return reject("MISSING_OR_FAILED_TRAIN_RECEIPT")
	}
	if d.PlanSHA != ps || d.CandidateSHA != next.digest || d.TrainingReceiptSHA != t.ReceiptSHA || d.Source != p.DevSource || d.DatasetSHA != p.DevDatasetSHA || d.ProtocolSHA != p.DevProtocolSHA || d.RunSHA == t.RunSHA || d.Status != "PASS" || !kILPV07sha(d.ReceiptSHA) || KILPV07DevReceiptDigest(d) != d.ReceiptSHA || d.StartedAt < t.AvailableAt || d.AvailableAt > p.Cutoff {
		return reject("MISSING_FAILED_OR_NONINDEPENDENT_DEV_RECEIPT")
	}
	return KILPV07PromotionResult{Status: "STRUCTURAL_SYNTHETIC_PROPOSAL_ONLY", Current: next, Changed: true}
}
