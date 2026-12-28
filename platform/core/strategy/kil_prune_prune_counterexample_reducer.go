package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const KILPRN06MaxInstructions = 64
const KILPRN06MaxWork = 4096

type KILPRN06Instruction struct {
	Dst, Op string
	Args    []string
}
type KILPRN06Program struct {
	Instructions []KILPRN06Instruction
	Output       string
}
type KILPRN06Plan struct {
	Scope, Snapshot, Context, Rule, Version, OracleRule, OracleVersion string
	FrozenAt, Cutoff                                                   int64
	WorkCap                                                            int
}
type KILPRN06Receipt struct {
	Snapshot, Context, ProgramSHA, Decision, Rule, Version, Witness string
	AvailableAt                                                     int64
}
type KILPRN06Callback func(KILPRN06Plan, KILPRN06Program) (KILPRN06Receipt, error)
type KILPRN06Transform struct {
	Index                     int
	Kind, BeforeSHA, AfterSHA string
	Oracle, Prune             KILPRN06Receipt
}
type KILPRN06Tested struct {
	ProgramSHA, Outcome string
	Oracle, Prune       KILPRN06Receipt
}
type KILPRN06Report struct {
	Scope, Status, OriginalSHA, ReducedSHA, ReplaySHA string
	Original, Reduced                                 KILPRN06Program
	Work                                              int
	Transforms                                        []KILPRN06Transform
	Tested                                            []KILPRN06Tested
	LocalMinimal, ActualVerified                      bool
}

func KILPRN06Token(s string) bool {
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
func KILPRN06DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILPRN06Shape(v KILPRN06Program) bool {
	if len(v.Instructions) == 0 || len(v.Instructions) > KILPRN06MaxInstructions || !KILPRN06Token(v.Output) {
		return false
	}
	known := map[string]bool{"CLOSE": true, "OPEN": true, "HIGH": true, "VOLUME": true}
	for _, x := range v.Instructions {
		if !KILPRN06Token(x.Dst) || known[x.Dst] || len(x.Args) > 2 {
			return false
		}
		switch x.Op {
		case "COPY":
			if len(x.Args) != 1 {
				return false
			}
		case "ADD", "SUB", "DIV_GUARDED", "DIV_UNGUARDED":
			if len(x.Args) != 2 {
				return false
			}
		default:
			return false
		}
		for _, a := range x.Args {
			if !KILPRN06Token(a) || !known[a] {
				return false
			}
		}
		known[x.Dst] = true
	}
	return known[v.Output] && v.Output != "CLOSE" && v.Output != "OPEN" && v.Output != "HIGH" && v.Output != "VOLUME"
}
func KILPRN06ProgramSHA(v KILPRN06Program) string {
	if !KILPRN06Shape(v) {
		return ""
	}
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("KILPRN06/program/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kilPRN06Copy(p KILPRN06Program) KILPRN06Program {
	q := KILPRN06Program{Output: p.Output, Instructions: make([]KILPRN06Instruction, len(p.Instructions))}
	for i, x := range p.Instructions {
		q.Instructions[i] = KILPRN06Instruction{x.Dst, x.Op, append([]string(nil), x.Args...)}
	}
	return q
}

// Only dead-instruction deletion or removal of COPY with all references
// substituted by its already-defined argument are allowed.
func kilPRN06Delete(p KILPRN06Program, i int) (KILPRN06Program, string, bool) {
	q := kilPRN06Copy(p)
	x := q.Instructions[i]
	used := q.Output == x.Dst
	for j := i + 1; j < len(q.Instructions); j++ {
		for _, a := range q.Instructions[j].Args {
			if a == x.Dst {
				used = true
			}
		}
	}
	kind := "DELETE_DEAD"
	if used {
		if x.Op != "COPY" {
			return KILPRN06Program{}, "", false
		}
		kind = "SUBSTITUTE_COPY_ALL_REFS"
		if q.Output == x.Dst {
			q.Output = x.Args[0]
		}
		for j := i + 1; j < len(q.Instructions); j++ {
			for k, a := range q.Instructions[j].Args {
				if a == x.Dst {
					q.Instructions[j].Args[k] = x.Args[0]
				}
			}
		}
	}
	q.Instructions = append(q.Instructions[:i], q.Instructions[i+1:]...)
	return q, kind, KILPRN06Shape(q)
}
func KILPRN06SameReceipt(r KILPRN06Receipt, p KILPRN06Plan, sha string) bool {
	return r.Snapshot == p.Snapshot && r.Context == p.Context && r.ProgramSHA == sha && KILPRN06Token(r.Rule) && KILPRN06Token(r.Version) && KILPRN06DigestOK(r.Witness) && r.AvailableAt >= p.FrozenAt && r.AvailableAt <= p.Cutoff
}

// Callbacks must be deterministic pure and bounded; they receive defensive
// copies. This primitive cannot sandbox arbitrary caller code, certify a
// callback's authority or guarantee its internal work. It invokes each
// callback twice per tested program and bounds the total call count.
func KILPRN06Reduce(p KILPRN06Plan, original KILPRN06Program, hard KILPRN06Receipt, oracle, prune KILPRN06Callback) (KILPRN06Report, error) {
	fail := func() (KILPRN06Report, error) {
		return KILPRN06Report{}, fmt.Errorf("INVALID synthetic counterexample evidence")
	}
	sha := KILPRN06ProgramSHA(original)
	if p.Scope != "SYNTHETIC" || !KILPRN06DigestOK(p.Snapshot) || !KILPRN06DigestOK(p.Context) || !KILPRN06Token(p.Rule) || !KILPRN06Token(p.Version) || !KILPRN06Token(p.OracleRule) || !KILPRN06Token(p.OracleVersion) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.WorkCap < 1 || p.WorkCap > KILPRN06MaxWork || sha == "" || oracle == nil || prune == nil || !KILPRN06SameReceipt(hard, p, sha) || hard.Decision != "HARD_REJECT" || hard.Rule != p.Rule || hard.Version != p.Version {
		return fail()
	}
	used := 0
	var tested []KILPRN06Tested
	test := func(v KILPRN06Program) (KILPRN06Receipt, KILPRN06Receipt, string, error) {
		if used > p.WorkCap-4 {
			return KILPRN06Receipt{}, KILPRN06Receipt{}, "HOLD_BUDGET", nil
		}
		h := KILPRN06ProgramSHA(v)
		var aa, bb KILPRN06Receipt
		for i := 0; i < 2; i++ {
			a, e := oracle(p, kilPRN06Copy(v))
			used++
			if e != nil {
				return aa, bb, "", e
			}
			b, e := prune(p, kilPRN06Copy(v))
			used++
			if e != nil {
				return aa, bb, "", e
			}
			if !KILPRN06SameReceipt(a, p, h) || a.Rule != p.OracleRule || a.Version != p.OracleVersion || !KILPRN06SameReceipt(b, p, h) || i == 1 && (a != aa || b != bb) {
				return aa, bb, "", fmt.Errorf("invalid or nonrepeatable receipt")
			}
			aa, bb = a, b
		}
		switch aa.Decision {
		case "VALID", "INVALID", "UNKNOWN":
		default:
			return aa, bb, "", fmt.Errorf("invalid oracle verdict")
		}
		switch bb.Decision {
		case "HARD_REJECT", "ADMIT", "UNKNOWN":
		default:
			return aa, bb, "", fmt.Errorf("invalid prune verdict")
		}
		if aa.Decision == "UNKNOWN" || bb.Decision == "UNKNOWN" {
			tested = append(tested, KILPRN06Tested{h, "HOLD_UNKNOWN", aa, bb})
			return aa, bb, "HOLD_UNKNOWN", nil
		}
		if aa.Decision == "VALID" && bb.Decision == "HARD_REJECT" && bb.Rule == p.Rule && bb.Version == p.Version {
			tested = append(tested, KILPRN06Tested{h, "MATCH", aa, bb})
			return aa, bb, "MATCH", nil
		}
		tested = append(tested, KILPRN06Tested{h, "NO_MATCH", aa, bb})
		return aa, bb, "NO_MATCH", nil
	}
	hold := func(status string) KILPRN06Report {
		return KILPRN06Report{Scope: "SYNTHETIC_LOCAL_REDUCTION", Status: status, OriginalSHA: sha, Original: kilPRN06Copy(original), Work: used, Tested: tested}
	}
	oa, ob, status, e := test(original)
	if e != nil {
		return fail()
	}
	if status == "HOLD_BUDGET" || status == "HOLD_UNKNOWN" {
		return hold(status), nil
	}
	if status != "MATCH" || ob != hard {
		return fail()
	}
	current := kilPRN06Copy(original)
	var transforms []KILPRN06Transform
	for i := 0; i < len(current.Instructions); i++ {
		candidate, kind, ok := kilPRN06Delete(current, i)
		if !ok {
			continue
		}
		a, b, status, e := test(candidate)
		if e != nil {
			return fail()
		}
		if status == "HOLD_BUDGET" || status == "HOLD_UNKNOWN" {
			return hold(status), nil
		}
		if status == "MATCH" {
			transforms = append(transforms, KILPRN06Transform{i, kind, KILPRN06ProgramSHA(current), KILPRN06ProgramSHA(candidate), a, b})
			current = candidate
			i = -1
		}
	}
	r := KILPRN06Report{Scope: "SYNTHETIC_LOCAL_REDUCTION", Status: "LOCAL_MINIMUM_DECLARED_ORDER", OriginalSHA: sha, ReducedSHA: KILPRN06ProgramSHA(current), Original: kilPRN06Copy(original), Reduced: kilPRN06Copy(current), Work: used, Transforms: transforms, Tested: tested, LocalMinimal: true}
	b, _ := json.Marshal(struct {
		Plan          KILPRN06Plan
		Oracle, Prune KILPRN06Receipt
		Report        KILPRN06Report
	}{p, oa, ob, r})
	h := sha256.Sum256(append([]byte("KILPRN06/replay/v1\x00"), b...))
	r.ReplaySHA = hex.EncodeToString(h[:])
	return r, nil
}
