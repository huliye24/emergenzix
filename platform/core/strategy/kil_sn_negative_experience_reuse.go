package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const KILSN10Max = 2048

type KILSN10Context struct{ Scope, DataSHA, SplitSHA, EvaluatorSHA, WindowSHA string }
type KILSN10Plan struct {
	Scope, Seed    string
	Cutoff, MaxAge int64
	Cap            int
	Contexts       []KILSN10Context
}
type KILSN10Record struct {
	ID, ExpressionSHA, ProgramSHA, RunSHA, Origin, ContextSHA, Category, Kind, EvidenceSHA, ReceiptSHA string
	OccurredAt, AvailableAt                                                                            int64
	Parents                                                                                            []string
}
type KILSN10Pin struct {
	RecordID, ReceiptSHA, CheckerSHA string
	CheckedAt                        int64
}
type KILSN10Item struct {
	Record                                      KILSN10Record
	Status                                      string
	StatisticalNegative, Selected, PPOPermitted bool
}
type KILSN10Count struct {
	Origin, Category string
	Count            int
}
type KILSN10Report struct {
	Status, PlanSHA                                                            string
	Expected, Eligible, Duplicates, Stale, Unknown, Infrastructure, Successful int
	Items                                                                      []KILSN10Item
	SelectedIDs                                                                []string
	SelectedCounts                                                             []KILSN10Count
	ActualVerified, PPOPermitted                                               bool
}

func kILSN10SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kILSN10Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func kILSN10Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("KILSN10-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func KILSN10ContextSHA(c KILSN10Context) string {
	if c.Scope != "SYNTHETIC_TRAIN" && c.Scope != "SYNTHETIC_DEVELOPMENT" {
		return ""
	}
	for _, v := range []string{c.DataSHA, c.SplitSHA, c.EvaluatorSHA, c.WindowSHA} {
		if !kILSN10SHA(v) {
			return ""
		}
	}
	return kILSN10Hash(c)
}
func kILSN10Class(c, k string) bool {
	switch c {
	case "ILLEGAL_SEMANTICS":
		return k == "DETERMINISTIC_INVALID"
	case "NUMERIC_ERROR":
		return k == "DETERMINISTIC_INVALID" || k == "INFRASTRUCTURE"
	case "LOW_SCORE":
		return k == "HYPOTHESIS_NEGATIVE"
	case "REDUNDANT":
		return k == "RESEARCH_DIAGNOSTIC"
	case "INSUFFICIENT_DATA", "STALE_EVIDENCE", "UNKNOWN":
		return k == "UNKNOWN"
	case "INFRASTRUCTURE_FAILURE":
		return k == "INFRASTRUCTURE"
	case "SUCCESS":
		return k == "SUCCESS"
	}
	return false
}
func KILSN10ReceiptSHA(r KILSN10Record) string {
	for _, v := range []string{r.ID, r.ExpressionSHA, r.ProgramSHA, r.RunSHA, r.ContextSHA, r.EvidenceSHA} {
		if !kILSN10SHA(v) {
			return ""
		}
	}
	if !kILSN10Token(r.Origin) || !kILSN10Class(r.Category, r.Kind) || r.OccurredAt <= 0 || r.AvailableAt < r.OccurredAt || len(r.Parents) > 16 {
		return ""
	}
	for _, v := range r.Parents {
		if !kILSN10SHA(v) {
			return ""
		}
	}
	r.ReceiptSHA = ""
	return kILSN10Hash(r)
}

// Immutable audit of caller synthetic failure receipts, never replay buffer.
// Eligibility is separate from statistical negative: deterministic semantic
// invalid and redundancy are useful diagnostic memory only. No PPO sample.
func KILSN10Sample(p KILSN10Plan, records []KILSN10Record, pins []KILSN10Pin) (KILSN10Report, error) {
	bad := func() (KILSN10Report, error) { return KILSN10Report{}, fmt.Errorf("INVALID synthetic failure archive") }
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || !kILSN10Token(p.Seed) || p.Cutoff <= 0 || p.MaxAge < 0 || p.Cap <= 0 || p.Cap > KILSN10Max || len(p.Contexts) < 1 || len(p.Contexts) > KILSN10Max || len(records) > KILSN10Max || len(pins) > KILSN10Max {
		return bad()
	}
	contexts := map[string]bool{}
	cs := append([]KILSN10Context(nil), p.Contexts...)
	for _, v := range cs {
		h := KILSN10ContextSHA(v)
		if h == "" || contexts[h] {
			return bad()
		}
		contexts[h] = true
	}
	sort.Slice(cs, func(i, j int) bool { return KILSN10ContextSHA(cs[i]) < KILSN10ContextSHA(cs[j]) })
	p.Contexts = cs
	pm := map[string]KILSN10Pin{}
	for _, x := range pins {
		// Future checker receipt has no as-of effect, including malformed payload or duplicate IDs.
		if x.CheckedAt > p.Cutoff {
			continue
		}
		if !kILSN10SHA(x.RecordID) || !kILSN10SHA(x.ReceiptSHA) || !kILSN10SHA(x.CheckerSHA) || x.CheckedAt <= 0 || x.CheckedAt > p.Cutoff {
			return bad()
		}
		if _, ok := pm[x.RecordID]; ok {
			return bad()
		}
		pm[x.RecordID] = x
	}
	by := map[string]KILSN10Record{}
	ordered := []KILSN10Record{}
	for _, r := range records {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if !kILSN10SHA(r.ReceiptSHA) || r.ReceiptSHA != KILSN10ReceiptSHA(r) || !contexts[r.ContextSHA] {
			return bad()
		}
		if _, ok := by[r.ID]; ok {
			return bad()
		}
		by[r.ID] = r
		ordered = append(ordered, r)
	}
	for _, r := range ordered {
		seen := map[string]bool{}
		for _, pid := range r.Parents {
			q, ok := by[pid]
			if !ok || seen[pid] || q.AvailableAt > r.OccurredAt || q.OccurredAt >= r.OccurredAt {
				return bad()
			}
			seen[pid] = true
		}
	}
	for id, x := range pm {
		r, ok := by[id]
		if !ok || x.ReceiptSHA != r.ReceiptSHA || x.CheckedAt < r.AvailableAt || x.CheckerSHA == r.RunSHA {
			return bad()
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	out := KILSN10Report{Status: "UNKNOWN_NO_ELIGIBLE", PlanSHA: kILSN10Hash(p), Expected: len(ordered)}
	type key struct{ Expression, Program, Context, Category, Kind string }
	type bucket struct{ Origin, Category string }
	dedup := map[key]bool{}
	groups := map[bucket][]int{}
	for _, r := range ordered {
		r.Parents = append([]string(nil), r.Parents...)
		item := KILSN10Item{Record: r}
		k := key{r.ExpressionSHA, r.ProgramSHA, r.ContextSHA, r.Category, r.Kind}
		switch {
		case r.Kind == "SUCCESS":
			item.Status = "SUCCESS_EXCLUDED"
			out.Successful++
		case r.Kind == "INFRASTRUCTURE":
			item.Status = "INFRASTRUCTURE_EXCLUDED"
			out.Infrastructure++
		case r.Category == "STALE_EVIDENCE" || p.Cutoff-r.OccurredAt > p.MaxAge:
			item.Status = "STALE_EXCLUDED"
			out.Stale++
		case r.Kind == "UNKNOWN":
			item.Status = "UNKNOWN_EXCLUDED"
			out.Unknown++
		default:
			if _, ok := pm[r.ID]; !ok {
				item.Status = "UNKNOWN_UNPINNED"
				out.Unknown++
			} else if dedup[k] {
				item.Status = "DUPLICATE_EXCLUDED"
				out.Duplicates++
			} else {
				dedup[k] = true
				item.Status = "ELIGIBLE_CALLER_PINNED"
				item.StatisticalNegative = r.Kind == "HYPOTHESIS_NEGATIVE"
				out.Eligible++
				b := bucket{r.Origin, r.Category}
				groups[b] = append(groups[b], len(out.Items))
			}
		}
		out.Items = append(out.Items, item)
	}
	keys := make([]bucket, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
		g := groups[k]
		sort.Slice(g, func(i, j int) bool {
			a := out.Items[g[i]].Record.ID
			b := out.Items[g[j]].Record.ID
			return kILSN10Hash([]string{p.Seed, a}) < kILSN10Hash([]string{p.Seed, b})
		})
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		return a.Origin < b.Origin || a.Origin == b.Origin && a.Category < b.Category
	})
	count := map[bucket]int{}
	for round := 0; len(out.SelectedIDs) < p.Cap; round++ {
		progress := false
		for _, k := range keys {
			g := groups[k]
			if round < len(g) && len(out.SelectedIDs) < p.Cap {
				j := g[round]
				out.Items[j].Selected = true
				out.SelectedIDs = append(out.SelectedIDs, out.Items[j].Record.ID)
				count[k]++
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	if len(out.SelectedIDs) > 0 {
		out.Status = "SYNTHETIC_MEMORY_SAMPLE_ONLY"
	}
	for _, k := range keys {
		if count[k] > 0 {
			out.SelectedCounts = append(out.SelectedCounts, KILSN10Count{k.Origin, k.Category, count[k]})
		}
	}
	return out, nil
}
