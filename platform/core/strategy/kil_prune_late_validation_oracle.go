package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const KILPRN04MaxLength = 5
const KILPRN04MaxWork = 400000

type KILPRN04Plan struct {
	Scope, Snapshot, Asset, Quote, Venue string
	FrozenAt, Cutoff, EventAt            int64
	CloseAt, OpenAt, HighAt, VolumeAt    int64 // zero means absent
	MaxLength, WorkCap                   int
}
type KILPRN04Candidate struct {
	PlanSHA  string
	Complete bool
	IDs      []string
}
type KILPRN04Report struct {
	PlanSHA, Status                                                             string
	Complete, ExhaustiveEquality, ActualVerified                                bool
	ExpectedPrograms, Enumerated, Work                                          int
	Valid, Invalid, Unknown, FalseOmissions, FalseAdmissions, UnknownAdmissions []string
	ShortestOmission, ShortestAdmission                                         string
}

func KILPRN04Token(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
func KILPRN04DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILPRN04ValidPlan(p KILPRN04Plan) bool {
	if p.Scope != "SYNTHETIC_V1" || !KILPRN04DigestOK(p.Snapshot) || !KILPRN04Token(p.Asset) || !KILPRN04Token(p.Quote) || !KILPRN04Token(p.Venue) || p.FrozenAt <= 0 || p.EventAt <= p.FrozenAt || p.Cutoff < p.EventAt || p.MaxLength < 1 || p.MaxLength > KILPRN04MaxLength || p.WorkCap < 1 || p.WorkCap > KILPRN04MaxWork {
		return false
	}
	for _, at := range []int64{p.CloseAt, p.OpenAt, p.HighAt, p.VolumeAt} {
		if at != 0 && at < p.EventAt {
			return false
		}
	}
	return true
}
func KILPRN04PlanSHA(p KILPRN04Plan) string {
	if !KILPRN04ValidPlan(p) {
		return ""
	}
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("KILPRN04/tiny/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func KILPRN04Vocabulary() []string {
	return []string{"ADD_HIGH", "ADD_VOLUME", "DIV_OPEN_GUARDED", "DIV_OPEN_UNGUARDED", "LOAD_CLOSE", "LOAD_VOLUME", "SUB_OPEN"}
}
func KILPRN04ParseID(id string, max int) ([]string, bool) {
	if max < 1 || max > KILPRN04MaxLength || len(id) == 0 || len(id) > max*20 {
		return nil, false
	}
	ops := strings.Split(id, ",")
	if len(ops) > max {
		return nil, false
	}
	for _, op := range ops {
		ok := false
		for _, s := range KILPRN04Vocabulary() {
			if op == s {
				ok = true
				break
			}
		}
		if !ok {
			return nil, false
		}
	}
	return ops, true
}

// Terminal validation uses a tiny single-accumulator type-state, not
// early pruning or a reusable general market/VM/unit evaluator. LOAD initializes
// exactly once; price +/- price, volume+volume, guarded price/open yields
// dimensionless. All required operands are checked at this frozen cutoff.
// Unguarded division has unknown domain, never a proved valid program.
// A terminal must contain at least two instructions.
func kilPRN04Terminal(p KILPRN04Plan, ops []string) string {
	dim := ""
	unknown := false
	use := func(at int64) {
		if at == 0 || at > p.Cutoff {
			unknown = true
		}
	}
	for i, op := range ops {
		switch op {
		case "LOAD_CLOSE":
			if i != 0 {
				return "INVALID"
			}
			dim = "PRICE"
			use(p.CloseAt)
		case "LOAD_VOLUME":
			if i != 0 {
				return "INVALID"
			}
			dim = "VOLUME"
			use(p.VolumeAt)
		case "ADD_HIGH":
			if dim != "PRICE" {
				return "INVALID"
			}
			use(p.HighAt)
		case "ADD_VOLUME":
			if dim != "VOLUME" {
				return "INVALID"
			}
			use(p.VolumeAt)
		case "SUB_OPEN":
			if dim != "PRICE" {
				return "INVALID"
			}
			use(p.OpenAt)
		case "DIV_OPEN_GUARDED", "DIV_OPEN_UNGUARDED":
			if dim != "PRICE" {
				return "INVALID"
			}
			use(p.OpenAt)
			dim = "DIMENSIONLESS"
			if op == "DIV_OPEN_UNGUARDED" {
				unknown = true
			}
		default:
			return "INVALID"
		}
	}
	if len(ops) < 2 || dim == "" {
		return "INVALID"
	}
	if unknown {
		return "UNKNOWN"
	}
	return "VALID"
}
func KILPRN04Evaluate(p KILPRN04Plan, c KILPRN04Candidate) (KILPRN04Report, error) {
	fail := func() (KILPRN04Report, error) { return KILPRN04Report{}, fmt.Errorf("INVALID tiny oracle request") }
	digest := KILPRN04PlanSHA(p)
	if digest == "" || c.PlanSHA != digest {
		return fail()
	}
	vocab := KILPRN04Vocabulary()
	count, work, pow := 0, 0, 1
	for n := 1; n <= p.MaxLength; n++ {
		pow *= len(vocab)
		count += pow
		work += n * pow
	}
	if len(c.IDs) > count {
		return fail()
	}
	// Preflight before allocating maps or enumerating any program.
	r := KILPRN04Report{PlanSHA: digest, ExpectedPrograms: count, Status: "HOLD_WORK_CAP"}
	if work > p.WorkCap {
		return r, nil
	}
	seen := make(map[string]bool, len(c.IDs))
	for _, id := range c.IDs {
		if _, ok := KILPRN04ParseID(id, p.MaxLength); !ok || seen[id] {
			return fail()
		}
		seen[id] = true
	}
	// Enumeration by length then lexical alphabet. No semantic predicate
	// in the generation step; all strings including invalid ones reach terminal.
	for n := 1; n <= p.MaxLength; n++ {
		ops := make([]string, n)
		var visit func(int)
		visit = func(i int) {
			if i < n {
				for _, v := range vocab {
					ops[i] = v
					visit(i + 1)
				}
				return
			}
			id := strings.Join(ops, ",")
			r.Enumerated++
			r.Work += n
			switch kilPRN04Terminal(p, ops) {
			case "VALID":
				r.Valid = append(r.Valid, id)
				if c.Complete && !seen[id] {
					r.FalseOmissions = append(r.FalseOmissions, id)
				}
			case "INVALID":
				r.Invalid = append(r.Invalid, id)
				if seen[id] {
					r.FalseAdmissions = append(r.FalseAdmissions, id)
				}
			case "UNKNOWN":
				r.Unknown = append(r.Unknown, id)
				if seen[id] {
					r.UnknownAdmissions = append(r.UnknownAdmissions, id)
				}
			}
		}
		visit(0)
	}
	r.Complete = true
	r.Status = "COMPLETE_ORACLE_CANDIDATE_INCOMPLETE"
	if c.Complete {
		r.Status = "COMPLETE_COMPARISON"
		r.ExhaustiveEquality = len(r.FalseOmissions) == 0 && len(r.FalseAdmissions) == 0 && len(r.UnknownAdmissions) == 0 && len(r.Unknown) == 0
	}
	if len(r.FalseOmissions) > 0 {
		r.ShortestOmission = r.FalseOmissions[0]
	}
	if len(r.FalseAdmissions) > 0 {
		r.ShortestAdmission = r.FalseAdmissions[0]
	}
	return r, nil
}
