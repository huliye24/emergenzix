package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const KILQB07MaxRecords = 1024
const KILQB07MaxBudget = 10000
const KILQB07MaxScoreAtom int64 = 1000000000000

type KILQB07Config struct {
	BetaPPM, K, Budget, ExplorationPPM int
	Backup, TiePolicy                  string
}
type KILQB07Context struct{ Scope, Market, Environment, Data, Evaluator, Reward, Pool, Model, Seeds, ScoreUnit string }
type KILQB07Arm struct {
	ID                                    string
	Config                                KILQB07Config
	Attempted, Succeeded, Failed, Missing int
	ScoreAtoms                            int64
}
type KILQB07Receipt struct {
	RunID, ReceiptSHA, CheckerID, SourceEvidence, Supersedes string
	Context                                                  KILQB07Context
	Candidate, Baseline                                      KILQB07Arm
	FrozenAt, FinishedAt, AvailableAt, Cutoff                int64
}
type KILQB07Pin struct {
	RunID, ReceiptSHA, CheckerID string
	CheckedAt                    int64
}
type KILQB07Record struct {
	Receipt                         KILQB07Receipt
	Pin                             KILQB07Pin
	Status                          string
	DifferenceKnown, ActualVerified bool
	DifferenceNumerator             int64
	DifferenceDenominator           int
}
type KILQB07Match struct {
	Record             KILQB07Record
	Reusable, Obsolete bool
}
type KILQB07Lookup struct{ Compatible, Incompatible []KILQB07Match }
type KILQB07Ledger struct {
	cutoff   int64
	pins     map[string]KILQB07Pin
	records  map[string]KILQB07Record
	obsolete map[string]bool
	members  map[string]string // global identity ownership by run; no replay across roles
}

func KILQB07DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILQB07Token(s string) bool {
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
func KILQB07ConfigOK(c KILQB07Config) bool {
	return c.BetaPPM >= 0 && c.BetaPPM <= 1000000 && c.K > 0 && c.K <= c.Budget && c.Budget <= KILQB07MaxBudget && c.ExplorationPPM >= 0 && c.ExplorationPPM <= 100000000 && KILQB07Token(c.Backup) && KILQB07Token(c.TiePolicy)
}
func KILQB07ContextOK(c KILQB07Context) bool {
	if c.Scope != "SYNTHETIC_DEVELOPMENT" || !KILQB07Token(c.Market) || !KILQB07Token(c.ScoreUnit) {
		return false
	}
	for _, v := range []string{c.Environment, c.Data, c.Evaluator, c.Reward, c.Pool, c.Model, c.Seeds} {
		if !KILQB07DigestOK(v) {
			return false
		}
	}
	return true
}
func KILQB07ArmOK(a KILQB07Arm) bool {
	if !KILQB07DigestOK(a.ID) || !KILQB07ConfigOK(a.Config) || a.Attempted < 0 || a.Attempted > a.Config.Budget || a.Succeeded < 0 || a.Succeeded > a.Attempted || a.Failed < 0 || a.Failed != a.Attempted-a.Succeeded || a.Missing != a.Config.Budget-a.Attempted {
		return false
	}
	limit := int64(a.Succeeded) * KILQB07MaxScoreAtom
	return a.ScoreAtoms >= -limit && a.ScoreAtoms <= limit
}
func KILQB07ReceiptOK(r KILQB07Receipt) bool {
	return KILQB07DigestOK(r.RunID) && KILQB07DigestOK(r.CheckerID) && KILQB07DigestOK(r.SourceEvidence) && (r.ReceiptSHA == "" || KILQB07DigestOK(r.ReceiptSHA)) && (r.Supersedes == "" || KILQB07DigestOK(r.Supersedes)) && KILQB07ContextOK(r.Context) && KILQB07ArmOK(r.Candidate) && KILQB07ArmOK(r.Baseline) && r.Candidate.Config.Budget == r.Baseline.Config.Budget && r.Candidate.ID != r.Baseline.ID && r.Candidate.Config != r.Baseline.Config && r.FrozenAt > 0 && r.FinishedAt > r.FrozenAt && r.AvailableAt >= r.FinishedAt && r.Cutoff >= r.AvailableAt
}
func KILQB07ReceiptSHA(r KILQB07Receipt) string {
	if !KILQB07ReceiptOK(r) {
		return ""
	}
	r.ReceiptSHA = ""
	b, _ := json.Marshal(r)
	h := sha256.Sum256(append([]byte("KILQB07/receipt/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// NewKILQB07Ledger freezes caller-pinned checked synthetic receipt metadata.
// Pin matching does not authenticate a real checker or establish actual
// market evidence. All data is scalar immutable; no filesystem or clock.
func NewKILQB07Ledger(cutoff int64, pins []KILQB07Pin) (*KILQB07Ledger, error) {
	if cutoff <= 0 || len(pins) == 0 || len(pins) > KILQB07MaxRecords {
		return nil, fmt.Errorf("INVALID synthetic pins")
	}
	l := &KILQB07Ledger{cutoff: cutoff, pins: make(map[string]KILQB07Pin, len(pins)), records: map[string]KILQB07Record{}, obsolete: map[string]bool{}, members: map[string]string{}}
	for _, p := range pins {
		if !KILQB07DigestOK(p.RunID) || !KILQB07DigestOK(p.ReceiptSHA) || !KILQB07DigestOK(p.CheckerID) || p.CheckedAt <= 0 || p.CheckedAt > cutoff {
			return nil, fmt.Errorf("INVALID synthetic pin")
		}
		if _, ok := l.pins[p.RunID]; ok {
			return nil, fmt.Errorf("duplicate run pin")
		}
		l.pins[p.RunID] = p
	}
	return l, nil
}
func (l *KILQB07Ledger) Add(r KILQB07Receipt) (KILQB07Record, error) {
	fail := func() (KILQB07Record, error) {
		return KILQB07Record{}, fmt.Errorf("INVALID or conflicting synthetic receipt")
	}
	if l == nil || !KILQB07ReceiptOK(r) || r.Cutoff > l.cutoff || !KILQB07DigestOK(r.ReceiptSHA) || KILQB07ReceiptSHA(r) != r.ReceiptSHA {
		return fail()
	}
	p, ok := l.pins[r.RunID]
	if !ok || p.ReceiptSHA != r.ReceiptSHA || p.CheckerID != r.CheckerID || p.CheckedAt < r.AvailableAt || p.CheckedAt > r.Cutoff {
		return fail()
	}
	if _, ok := l.records[r.RunID]; ok || len(l.records) >= KILQB07MaxRecords {
		return fail()
	}
	ids := [4]string{r.RunID, r.Candidate.ID, r.Baseline.ID, r.SourceEvidence}
	for i, id := range ids {
		if _, ok := l.members[id]; ok {
			return fail()
		}
		for j := 0; j < i; j++ {
			if ids[j] == id {
				return fail()
			}
		}
	}
	q := KILQB07Record{Receipt: r, Pin: p, Status: "UNKNOWN_INCOMPLETE_PAIR"}
	// Do not substitute zero for missing/failure outcomes. Only complete
	// success in both arms gives matched common-budget mean comparisons.
	if r.Candidate.Succeeded == r.Candidate.Config.Budget && r.Baseline.Succeeded == r.Baseline.Config.Budget {
		q.DifferenceKnown = true
		q.DifferenceNumerator = r.Candidate.ScoreAtoms - r.Baseline.ScoreAtoms
		q.DifferenceDenominator = r.Candidate.Config.Budget
		q.Status = "NO_IMPROVEMENT"
		if q.DifferenceNumerator > 0 {
			q.Status = "POSITIVE_SYNTHETIC_DIFFERENCE"
		}
	}
	if r.Supersedes != "" {
		old, ok := l.records[r.Supersedes]
		if !ok || l.obsolete[r.Supersedes] || !q.DifferenceKnown || old.Receipt.Context != r.Context || old.Receipt.Candidate.Config != r.Candidate.Config || old.Receipt.Baseline.Config != r.Baseline.Config || old.Receipt.Cutoff >= r.FrozenAt {
			return fail()
		}
	}
	l.records[r.RunID] = q
	for _, id := range ids {
		l.members[id] = r.RunID
	}
	if r.Supersedes != "" {
		l.obsolete[r.Supersedes] = true
	}
	return q, nil
}
func (l *KILQB07Ledger) Lookup(config, baseline KILQB07Config, context KILQB07Context) (KILQB07Lookup, error) {
	if l == nil || !KILQB07ConfigOK(config) || !KILQB07ConfigOK(baseline) || !KILQB07ContextOK(context) {
		return KILQB07Lookup{}, fmt.Errorf("INVALID lookup")
	}
	ids := make([]string, 0, len(l.records))
	for id := range l.records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var q KILQB07Lookup
	for _, id := range ids {
		v := l.records[id]
		if v.Receipt.Candidate.Config != config {
			continue
		}
		m := KILQB07Match{Record: v, Obsolete: l.obsolete[id]}
		if v.Receipt.Context == context && v.Receipt.Baseline.Config == baseline {
			m.Reusable = v.DifferenceKnown && !m.Obsolete
			q.Compatible = append(q.Compatible, m)
		} else {
			q.Incompatible = append(q.Incompatible, m)
		}
	}
	return q, nil
}
func (l *KILQB07Ledger) Count() int {
	if l == nil {
		return 0
	}
	return len(l.records)
}
