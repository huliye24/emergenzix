package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AP05 is a bounded request builder, not an optimizer or approval gate.
const (
	KILAP05MaxFactors  = 256
	KILAP05MaxIDBytes  = 256
	KILAP05RefitStatus = "UNKNOWN"
)

// KILAP05Evidence identifies the frozen training problem. The expanded pool
// hash is an upstream identity, not independently verified provenance.
// Q is the caller-supplied target self-product; it is unchanged by removal.
type KILAP05Evidence struct {
	ExpandedPoolHash string
	FitID            string
	CohortID         string
	ScalerID         string
	TargetID         string
	Q                float64
}

// KILAP05KILPool owns copies of all its inputs. Accessors return copies.
// Old weights describe the expanded problem only, not an accepted refit.
type KILAP05KILPool struct {
	gram     [][]float64
	target   []float64
	weights  []float64
	ids      []string
	evidence KILAP05Evidence
	hash     string
}

// KILAP05Nomination binds a removal to one exact snapshot and training
// problem. RequestKey is caller-issued: retrying the same nomination is
// idempotent; a distinct trial must supply a different key, not clock/RNG.
type KILAP05Nomination struct {
	RequestKey       string
	FactorID         string
	ExpectedPoolHash string
	Evidence         KILAP05Evidence
}

// KILAP05FitRequest carries an immutable reduced problem and a warm-start
// hint only. No accepted coefficients, metric, or verdict can be produced.
type KILAP05FitRequest struct {
	id            string
	parentHash    string
	reducedHash   string
	requestKey    string
	removedID     string
	removedIndex  int
	gram          [][]float64
	target        []float64
	ids           []string
	warmStartHint []float64
	evidence      KILAP05Evidence
}

func KILAP05validID(s string) bool {
	if len(s) == 0 || len(s) > KILAP05MaxIDBytes || !utf8.ValidString(s) || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return false
		}
	}
	return true
}

func KILAP05validSHA(s string) bool {
	if len(s) != sha256.Size*2 || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func KILAP05finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func KILAP05checkEvidence(e KILAP05Evidence) error {
	if !KILAP05validSHA(e.ExpandedPoolHash) ||
		!KILAP05validID(e.FitID) || !KILAP05validID(e.CohortID) ||
		!KILAP05validID(e.ScalerID) || !KILAP05validID(e.TargetID) {
		return errors.New("UNKNOWN: missing or malformed frozen evidence identity")
	}
	if !KILAP05finite(e.Q) || e.Q < 0 {
		return errors.New("INVALID: target self-product")
	}
	return nil
}

func KILAP05validate(gram [][]float64, target, weights []float64, ids []string, evidence KILAP05Evidence) error {
	if err := KILAP05checkEvidence(evidence); err != nil {
		return err
	}
	n := len(ids)
	if n == 0 || n > KILAP05MaxFactors || len(gram) != n || len(target) != n || len(weights) != n {
		return errors.New("INVALID: factor count or matrix/vector shape")
	}
	seen := make(map[string]bool, n)
	for i, id := range ids {
		if !KILAP05validID(id) || seen[id] {
			return errors.New("INVALID: missing or duplicate factor ID")
		}
		seen[id] = true
		if len(gram[i]) != n || !KILAP05finite(target[i]) || !KILAP05finite(weights[i]) {
			return errors.New("INVALID: row shape or nonfinite vector")
		}
	}
	// All row lengths have been checked before indexing across rows.
	// This is structural Gram validation, not a PSD/factorization certificate.
	for i, row := range gram {
		if row[i] < 0 {
			return errors.New("INVALID: negative Gram diagonal")
		}
		for j, v := range row {
			if !KILAP05finite(v) || v != gram[j][i] {
				return errors.New("INVALID: nonfinite or asymmetric Gram")
			}
		}
	}
	return nil
}

func KILAP05copyGram(gram [][]float64) [][]float64 {
	out := make([][]float64, len(gram))
	for i, row := range gram {
		out[i] = append([]float64(nil), row...)
	}
	return out
}

func KILAP05hashUint(h hash.Hash, v uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	_, _ = h.Write(buf[:])
}

func KILAP05hashString(h hash.Hash, s string) {
	KILAP05hashUint(h, uint64(len(s)))
	_, _ = h.Write([]byte(s))
}

func KILAP05hashEvidence(h hash.Hash, e KILAP05Evidence) {
	KILAP05hashString(h, e.ExpandedPoolHash)
	KILAP05hashString(h, e.FitID)
	KILAP05hashString(h, e.CohortID)
	KILAP05hashString(h, e.ScalerID)
	KILAP05hashString(h, e.TargetID)
	KILAP05hashUint(h, math.Float64bits(e.Q))
}

// Exact IEEE bits, ordered IDs, and length-delimited values/metadata avoid
// decimal rounding, concatenation ambiguity and unordered map encoding.
func KILAP05problemHash(domain string, gram [][]float64, target, weights []float64, ids []string, e KILAP05Evidence) string {
	h := sha256.New()
	KILAP05hashString(h, domain)
	KILAP05hashEvidence(h, e)
	KILAP05hashUint(h, uint64(len(ids)))
	for _, id := range ids {
		KILAP05hashString(h, id)
	}
	for _, row := range gram {
		for _, v := range row {
			KILAP05hashUint(h, math.Float64bits(v))
		}
	}
	for _, vec := range [][]float64{target, weights} {
		for _, v := range vec {
			KILAP05hashUint(h, math.Float64bits(v))
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// KILAP05NewKILPool retains the existing four positional arguments but
// requires exactly one explicit evidence record. The historical four-arg
// form cannot establish a refit context and returns UNKNOWN rather than
// inventing Q/IDs or silently accepting a fit request.
func KILAP05NewKILPool(gram [][]float64, target []float64, weights []float64, ids []string, evidence ...KILAP05Evidence) (*KILAP05KILPool, error) {
	if len(evidence) != 1 {
		return nil, errors.New("UNKNOWN: exactly one frozen evidence record required")
	}
	e := evidence[0]
	if err := KILAP05validate(gram, target, weights, ids, e); err != nil {
		return nil, err
	}
	p := &KILAP05KILPool{
		gram:     KILAP05copyGram(gram),
		target:   append([]float64(nil), target...),
		weights:  append([]float64(nil), weights...),
		ids:      append([]string(nil), ids...),
		evidence: e,
	}
	p.hash = KILAP05problemHash("KILAP05/expanded/v1", p.gram, p.target, p.weights, p.ids, p.evidence)
	return p, nil
}

func (p *KILAP05KILPool) KILAP05Hash() string { return p.hash }

func (p *KILAP05KILPool) KILAP05Evidence() KILAP05Evidence { return p.evidence }

func (p *KILAP05KILPool) KILAP05IDs() []string { return append([]string(nil), p.ids...) }

func (p *KILAP05KILPool) KILAP05Gram() [][]float64 { return KILAP05copyGram(p.gram) }

func (p *KILAP05KILPool) KILAP05Target() []float64 { return append([]float64(nil), p.target...) }

func (p *KILAP05KILPool) KILAP05OldWeights() []float64 {
	return append([]float64(nil), p.weights...)
}

// KILAP05PlanDrop does one stable principal-submatrix reduction. Work is
// O(n²), bounded by MaxFactors; it performs no numerical solve. The requested
// index and factor ID must agree. Every other identity must match exactly.
func (p *KILAP05KILPool) KILAP05PlanDrop(index int, nomination KILAP05Nomination) (*KILAP05FitRequest, error) {
	if p == nil {
		return nil, errors.New("UNKNOWN: no expanded pool")
	}
	if err := KILAP05validate(p.gram, p.target, p.weights, p.ids, p.evidence); err != nil {
		return nil, err
	}
	want := KILAP05problemHash("KILAP05/expanded/v1", p.gram, p.target, p.weights, p.ids, p.evidence)
	if p.hash != want || nomination.ExpectedPoolHash != p.hash {
		return nil, errors.New("INVALID: expanded snapshot identity mismatch")
	}
	if err := KILAP05checkEvidence(nomination.Evidence); err != nil {
		return nil, err
	}
	if nomination.Evidence != p.evidence || math.Float64bits(nomination.Evidence.Q) != math.Float64bits(p.evidence.Q) {
		return nil, errors.New("INVALID: fit/cohort/scaler/target/expanded pool evidence mismatch")
	}
	if !KILAP05validID(nomination.RequestKey) || !KILAP05validID(nomination.FactorID) {
		return nil, errors.New("UNKNOWN: nomination identity missing or malformed")
	}
	n := len(p.ids)
	if n <= 1 || index < 0 || index >= n || p.ids[index] != nomination.FactorID {
		return nil, errors.New("INVALID: nominated index/factor mismatch or last factor removal")
	}

	r := &KILAP05FitRequest{
		parentHash:    p.hash,
		requestKey:    nomination.RequestKey,
		removedID:     nomination.FactorID,
		removedIndex:  index,
		gram:          make([][]float64, 0, n-1),
		target:        make([]float64, 0, n-1),
		ids:           make([]string, 0, n-1),
		warmStartHint: make([]float64, 0, n-1),
		evidence:      p.evidence,
	}
	for i := 0; i < n; i++ {
		if i == index {
			continue
		}
		row := make([]float64, 0, n-1)
		for j, v := range p.gram[i] {
			if j != index {
				row = append(row, v)
			}
		}
		r.gram = append(r.gram, row)
		r.target = append(r.target, p.target[i])
		r.ids = append(r.ids, p.ids[i])
		r.warmStartHint = append(r.warmStartHint, p.weights[i])
	}
	r.reducedHash = KILAP05problemHash("KILAP05/reduced-request/v1", r.gram, r.target, r.warmStartHint, r.ids, r.evidence)
	h := sha256.New()
	for _, s := range []string{"KILAP05/request/v1", r.parentHash, r.reducedHash, r.requestKey, r.removedID} {
		KILAP05hashString(h, s)
	}
	KILAP05hashUint(h, uint64(r.removedIndex))
	r.id = hex.EncodeToString(h.Sum(nil))
	return r, nil
}

// KILAP05PlanDropByID resolves the exact nominated ID; no fallback ranking.
func (p *KILAP05KILPool) KILAP05PlanDropByID(nomination KILAP05Nomination) (*KILAP05FitRequest, error) {
	if p == nil {
		return nil, errors.New("UNKNOWN: no expanded pool")
	}
	if len(p.ids) == 0 || len(p.ids) > KILAP05MaxFactors {
		return nil, errors.New("INVALID: factor count")
	}
	for i, id := range p.ids {
		if id == nomination.FactorID {
			return p.KILAP05PlanDrop(i, nomination)
		}
	}
	return nil, errors.New("INVALID: nominated factor not found")
}

// Historical optimizer-shaped entry points remain source-compatible but
// cannot return an accepted or truncated pool. Use the explicit request APIs.
func (p *KILAP05KILPool) DropRefit(index int) (*KILAP05KILPool, error) {
	return nil, errors.New("UNKNOWN: use KILAP05PlanDrop with explicit nomination")
}

func (p *KILAP05KILPool) DropRefitByID(id string) (*KILAP05KILPool, error) {
	return nil, errors.New("UNKNOWN: use KILAP05PlanDropByID with explicit nomination")
}

func (r *KILAP05FitRequest) KILAP05ID() string { return r.id }

func (r *KILAP05FitRequest) KILAP05ParentHash() string { return r.parentHash }

func (r *KILAP05FitRequest) KILAP05ReducedHash() string { return r.reducedHash }

func (r *KILAP05FitRequest) KILAP05RequestKey() string { return r.requestKey }

func (r *KILAP05FitRequest) KILAP05RemovedID() string { return r.removedID }

func (r *KILAP05FitRequest) KILAP05RemovedIndex() int { return r.removedIndex }

func (r *KILAP05FitRequest) KILAP05IDs() []string { return append([]string(nil), r.ids...) }

func (r *KILAP05FitRequest) KILAP05Gram() [][]float64 { return KILAP05copyGram(r.gram) }

func (r *KILAP05FitRequest) KILAP05Target() []float64 { return append([]float64(nil), r.target...) }

func (r *KILAP05FitRequest) KILAP05WarmStartHint() []float64 {
	return append([]float64(nil), r.warmStartHint...)
}

func (r *KILAP05FitRequest) KILAP05Evidence() KILAP05Evidence { return r.evidence }

// There is no final-weight output; another independently accepted optimizer
// must solve the frozen reduced problem and supply separate evidence.
func (r *KILAP05FitRequest) KILAP05Status() string { return KILAP05RefitStatus }

func (r *KILAP05FitRequest) String() string {
	if r == nil {
		return "UNKNOWN: no fit request"
	}
	return fmt.Sprintf("KILAP05FitRequest{id=%s, parent=%s, reduced=%s, status=%s}", r.id, r.parentHash, r.reducedHash, r.KILAP05Status())
}
