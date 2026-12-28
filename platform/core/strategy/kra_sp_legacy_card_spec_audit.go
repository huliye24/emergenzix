package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

const KRASP07MaxCards = 256
const KRASP07MaxText = 16384

type KRASP07Pointer struct {
	SourceSHA, SpanSHA string
	Start, End         int
}
type KRASP07Clause struct {
	Field, Form, RuleType, DefinitionSHA, Unit, DefinitionRef string
	Evidence                                                  KRASP07Pointer
	ObservationMS, DecisionLagMS, AvailableOffsetMS, LabelMS  int64
}
type KRASP07Card struct {
	IssueID, ParentIssueID, Version                               int64
	Scope, SourceID, SourceSHA, Family, HypothesisSHA, SourceText string
	AllowedFiles                                                  []string
	Clauses                                                       []KRASP07Clause
}
type KRASP07FieldResult struct {
	Field, Status, Reason string
	Evidence              KRASP07Pointer
}
type KRASP07CardResult struct {
	Card                                                KRASP07Card
	Fields                                              []KRASP07FieldResult
	Status, NextField, Relationship, SourceRelationship string
	DuplicateSource                                     bool
	ActualVerified                                      bool
}
type KRASP07Report struct {
	Expected, Complete, Incomplete int
	Cards                          []KRASP07CardResult
	ActualVerified                 bool
}

func KRASP07DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KRASP07Hash(s string) string {
	if len(s) > KRASP07MaxText {
		return ""
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
func KRASP07Token(s string) bool {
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
func kraSP07Names() []string {
	return []string{"OBJECTIVE", "FACTOR", "INPUT", "SCORE", "POLICY", "TIME", "COST", "RISK", "EVALUATION"}
}
func kraSP07RuleTypes() []string {
	return []string{"FALSIFIABLE_METRIC", "DETERMINISTIC_EXPRESSION", "PIT_SCHEMA", "TYPED_COMPOSITION", "HYPOTHETICAL_ONLY", "UTC_HORIZON", "COST_MODEL", "RESEARCH_ENVELOPE", "INDEPENDENT_PREREGISTERED"}
}
func KRASP07PathOK(s string) bool {
	if len(s) == 0 || len(s) > 256 || !strings.HasPrefix(s, "platform/core/") || !strings.HasSuffix(s, ".go") || path.Clean(s) != s {
		return false
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '/' || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	for _, part := range strings.Split(strings.ToLower(s), "/") {
		if part == "live" || part == "secret" || part == "secrets" {
			return false
		}
	}
	return true
}
func kraSP07CardOK(c KRASP07Card) bool {
	if c.Scope != "SYNTHETIC_CARD_METADATA" || c.IssueID <= 0 || c.Version < 1 || c.Version > 1000000 || c.ParentIssueID < 0 || c.ParentIssueID == c.IssueID || !KRASP07Token(c.Family) || !KRASP07DigestOK(c.SourceID) || !KRASP07DigestOK(c.SourceSHA) || !KRASP07DigestOK(c.HypothesisSHA) || len(c.SourceText) > KRASP07MaxText || !utf8.ValidString(c.SourceText) || KRASP07Hash(c.SourceText) != c.SourceSHA || len(c.AllowedFiles) > 16 || len(c.Clauses) > 9 {
		return false
	}
	seen := map[string]bool{}
	for _, f := range c.AllowedFiles {
		if !KRASP07PathOK(f) || seen[f] {
			return false
		}
		seen[f] = true
	}
	names := map[string]bool{}
	for _, f := range kraSP07Names() {
		names[f] = true
	}
	seen = map[string]bool{}
	for _, v := range c.Clauses {
		if len(v.Field) > 64 || !names[v.Field] || seen[v.Field] || len(v.Form) > 64 || len(v.RuleType) > 64 || len(v.DefinitionSHA) > 64 || len(v.DefinitionRef) > 64 || len(v.Unit) > 64 || len(v.Evidence.SourceSHA) > 64 || len(v.Evidence.SpanSHA) > 64 {
			return false
		}
		seen[v.Field] = true
	}
	return true
}
func kraSP07PointerOK(c KRASP07Card, p KRASP07Pointer) bool {
	if p.SourceSHA != c.SourceSHA || !KRASP07DigestOK(p.SpanSHA) || p.Start < 0 || p.End <= p.Start || p.End > len(c.SourceText) {
		return false
	}
	v := c.SourceText[p.Start:p.End]
	return utf8.ValidString(v) && strings.TrimSpace(v) != "" && KRASP07Hash(v) == p.SpanSHA
}

// A COMPLETE status is a structural declaration only: its individual
// source span must contain the exact canonical typed clause descriptor,
// including the referenced definition identity. No inference from prose,
// independent authentication, or validation of that referenced rule.
func KRASP07CanonicalClause(v KRASP07Clause) string {
	if v.Form != "FORMAL" || !KRASP07Token(v.Field) || !KRASP07Token(v.RuleType) || !KRASP07Token(v.Unit) || !KRASP07DigestOK(v.DefinitionRef) {
		return ""
	}
	known := false
	for i, name := range kraSP07Names() {
		if v.Field == name && v.RuleType == kraSP07RuleTypes()[i] {
			known = true
			break
		}
	}
	if !known {
		return ""
	}
	b, _ := json.Marshal(struct {
		Field, RuleType, Unit, DefinitionRef                     string
		ObservationMS, DecisionLagMS, AvailableOffsetMS, LabelMS int64
	}{v.Field, v.RuleType, v.Unit, v.DefinitionRef, v.ObservationMS, v.DecisionLagMS, v.AvailableOffsetMS, v.LabelMS})
	return string(b)
}
func kraSP07Field(c KRASP07Card, v KRASP07Clause, field, ruleType string, ok bool) KRASP07FieldResult {
	r := KRASP07FieldResult{Field: field, Status: "MISSING", Reason: "NO_DECLARATION"}
	if !ok {
		return r
	}
	r.Evidence = v.Evidence
	if v.Form == "MISSING" {
		return r
	}
	if v.Form == "PROSE" {
		r.Status = "AMBIGUOUS"
		r.Reason = "PROSE_NOT_FORMAL"
		return r
	}
	if v.Form != "FORMAL" {
		r.Status = "UNSUPPORTED"
		r.Reason = "UNSUPPORTED_DECLARATION"
		return r
	}
	if !kraSP07PointerOK(c, v.Evidence) || !KRASP07DigestOK(v.DefinitionSHA) {
		r.Status = "UNSUPPORTED"
		r.Reason = "UNKNOWN_OR_UNBOUND_EVIDENCE"
		return r
	}
	if v.RuleType != ruleType || !KRASP07Token(v.Unit) {
		r.Status = "AMBIGUOUS"
		r.Reason = "MISSING_TYPED_RULE_OR_UNIT"
		return r
	}
	if field == "TIME" {
		if v.Unit != "UTC_UNIX_MS" || v.ObservationMS <= 0 || v.ObservationMS > 31536000000 || v.LabelMS <= 0 || v.LabelMS > 31536000000 || v.DecisionLagMS < 0 || v.DecisionLagMS > 31536000000 || v.AvailableOffsetMS < 0 || v.AvailableOffsetMS > v.DecisionLagMS {
			r.Status = "AMBIGUOUS"
			r.Reason = "CONTRADICTORY_HORIZON"
			return r
		}
	} else if v.ObservationMS != 0 || v.LabelMS != 0 || v.DecisionLagMS != 0 || v.AvailableOffsetMS != 0 {
		r.Status = "AMBIGUOUS"
		r.Reason = "UNEXPECTED_TIMING_FIELDS"
		return r
	}
	canonical := KRASP07CanonicalClause(v)
	if canonical == "" || v.DefinitionSHA != KRASP07Hash(canonical) || c.SourceText[v.Evidence.Start:v.Evidence.End] != canonical {
		r.Status = "AMBIGUOUS"
		r.Reason = "CALLER_ONLY_OR_UNBOUND_CANONICAL_DECLARATION"
		return r
	}
	r.Status = "COMPLETE"
	r.Reason = "CANONICAL_TYPED_DECLARATION_BOUND_NOT_INDEPENDENTLY_VERIFIED"
	return r
}

// Audit is a bounded structural migration checklist, not a parser that
// infers formulas from prose or authenticates a source. The exact caller
// text is preserved as opaque data. Never executes it, reads a repository,
// rewrites an issue or marks a research strategy validated.
func KRASP07Audit(cards []KRASP07Card) (KRASP07Report, error) {
	fail := func() (KRASP07Report, error) {
		return KRASP07Report{}, fmt.Errorf("INVALID synthetic legacy card audit")
	}
	if len(cards) == 0 || len(cards) > KRASP07MaxCards {
		return fail()
	}
	by := map[int64]KRASP07Card{}
	sourceCount := map[string]int{}
	sourceGroups := map[string][]KRASP07Card{}
	familyRevision := map[string]bool{}
	ids := make([]int64, 0, len(cards))
	for _, c := range cards {
		if !kraSP07CardOK(c) {
			return fail()
		}
		if _, ok := by[c.IssueID]; ok {
			return fail()
		}
		// Version denotes a unique revision of a family+hypothesis, not merely a title.
		key := fmt.Sprintf("%s/%s/%d", c.Family, c.HypothesisSHA, c.Version)
		if familyRevision[key] {
			return fail()
		}
		familyRevision[key] = true
		by[c.IssueID] = c
		ids = append(ids, c.IssueID)
		sourceCount[c.SourceSHA]++
		sourceGroups[c.SourceID] = append(sourceGroups[c.SourceID], c)
	}
	sourceState := map[string]string{}
	for source, group := range sourceGroups {
		hashes := map[string]bool{}
		for _, c := range group {
			hashes[c.SourceSHA] = true
		}
		if len(hashes) <= 1 {
			continue
		}
		sort.Slice(group, func(i, j int) bool { return group[i].Version < group[j].Version })
		chain := true
		for i := 1; i < len(group); i++ {
			a, b := group[i-1], group[i]
			if b.ParentIssueID != a.IssueID || b.Version != a.Version+1 || b.Family != a.Family || b.HypothesisSHA != a.HypothesisSHA {
				chain = false
				break
			}
		}
		if chain {
			sourceState[source] = "SOURCE_VERSION_CHAIN"
		} else {
			sourceState[source] = "AMBIGUOUS_SOURCE_ID_REUSE"
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	r := KRASP07Report{Expected: len(cards)}
	for _, id := range ids {
		c := by[id]
		copyCard := c
		copyCard.AllowedFiles = append([]string(nil), c.AllowedFiles...)
		copyCard.Clauses = append([]KRASP07Clause(nil), c.Clauses...)
		sort.Strings(copyCard.AllowedFiles)
		index := map[string]KRASP07Clause{}
		for _, v := range c.Clauses {
			index[v.Field] = v
		}
		out := KRASP07CardResult{Card: copyCard, Status: "COMPLETE_DECLARATION_ONLY", Relationship: "INDEPENDENT_HYPOTHESIS", DuplicateSource: sourceCount[c.SourceSHA] > 1}
		out.Card.Clauses = nil
		out.SourceRelationship = sourceState[c.SourceID]
		if out.SourceRelationship == "" {
			out.SourceRelationship = "SINGLE_CONTENT_IDENTITY"
		}
		if c.Version > 1 || c.ParentIssueID != 0 {
			parent, ok := by[c.ParentIssueID]
			if ok && c.Version == parent.Version+1 && c.Family == parent.Family && c.HypothesisSHA == parent.HypothesisSHA {
				out.Relationship = "FAMILY_REVISION"
			} else {
				out.Relationship = "AMBIGUOUS_REVISION"
				out.NextField = "PARENT_REVISION"
			}
		}
		if out.DuplicateSource && out.Relationship != "FAMILY_REVISION" {
			out.Relationship = "DUPLICATE_SOURCE_NOT_INDEPENDENT"
			if out.NextField == "" {
				out.NextField = "SOURCE_RELATION"
			}
		}
		if out.SourceRelationship == "AMBIGUOUS_SOURCE_ID_REUSE" {
			out.Relationship = "AMBIGUOUS_SOURCE_ID_REUSE_NOT_INDEPENDENT"
			out.NextField = "SOURCE_IDENTITY"
		}
		if len(c.AllowedFiles) == 0 && out.NextField == "" {
			out.NextField = "ALLOWED_FILES"
		}
		for i, name := range kraSP07Names() {
			v, ok := index[name]
			if ok {
				out.Card.Clauses = append(out.Card.Clauses, v)
			}
			f := kraSP07Field(c, v, name, kraSP07RuleTypes()[i], ok)
			out.Fields = append(out.Fields, f)
			if f.Status != "COMPLETE" && out.NextField == "" {
				out.NextField = name
			}
		}
		if out.NextField != "" {
			out.Status = "INCOMPLETE_OR_AMBIGUOUS"
			r.Incomplete++
		} else {
			r.Complete++
		}
		r.Cards = append(r.Cards, out)
	}
	return r, nil
}
