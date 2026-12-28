package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
)

const KILFE05MaxTokens = 64
const KILFE05MaxLookback = 64
const KILFE05MaxFeatures = 256
const KILFE05MaxSubstitutions = 256
const KILFE05MaxResults = 32
const KILFE05MaxTrials = 20480
const KILFE05MaxConstant = 1e6

type KILFE05Feature struct{ ID, Unit string }
type KILFE05Token struct {
	Kind, Unit, FeatureID, Opcode string
	Number                        float64
	Bool                          bool
	Lookback                      int
}
type KILFE05Substitution struct{ From, To KILFE05Token }
type KILFE05Request struct {
	Parent        []KILFE05Token // caller frozen RPN tokens, never evaluated
	Features      []KILFE05Feature
	Substitutions []KILFE05Substitution // exact directed allowed replacements
	Lookbacks     []int                 // explicit domain for causal window changes
	Seed          uint64
	MaxResults    int
}
type KILFE05StackItem struct {
	Unit     string
	Series   bool
	Lookback int
}
type KILFE05Mutation struct {
	Index                            int
	Before, After                    KILFE05Token
	ParentSHA, ChildSHA, MutationSHA string
	Child                            []KILFE05Token // one independent proposed token sequence, not execution
	Result                           KILFE05StackItem
}
type KILFE05Report struct {
	Status, Reason, ParentSHA                              string
	Seed                                                   uint64
	Trials, RejectedCandidates, DuplicateSkipped, Eligible int
	Mutations                                              []KILFE05Mutation
	ActualVerified                                         bool
}

func kilFE05ID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
			continue
		}
		if i > 0 && (c >= '0' && c <= '9' || c == '_' || c == '.' || c == ':' || c == '-') {
			continue
		}
		return false
	}
	return true
}
func kilFE05Unit(s string) bool {
	return s == "series" || s == "price" || s == "volume" || s == "dimensionless" || s == "boolean"
}
func kilFE05Arity(op string) (int, bool) {
	switch op {
	case "add", "sub", "mul", "div", "eq", "neq", "lt", "le", "gt", "ge":
		return 2, false
	case "lag", "trailing_sum", "trailing_mean":
		return 1, true
	default:
		return 0, false
	}
}
func kilFE05Normalize(t KILFE05Token, schema map[string]string) (KILFE05Token, bool) {
	if math.IsNaN(t.Number) || math.IsInf(t.Number, 0) || math.Abs(t.Number) > KILFE05MaxConstant {
		return KILFE05Token{}, false
	}
	if t.Number == 0 {
		t.Number = 0
	} // numeric identity normalizes signed zero
	switch t.Kind {
	case "operand":
		if !kilFE05ID(t.FeatureID) || !kilFE05Unit(t.Unit) || schema[t.FeatureID] != t.Unit || t.Opcode != "" || t.Number != 0 || t.Bool || t.Lookback != 0 {
			return KILFE05Token{}, false
		}
	case "constant":
		if !kilFE05Unit(t.Unit) || t.Unit == "series" || t.FeatureID != "" || t.Opcode != "" || t.Lookback != 0 {
			return KILFE05Token{}, false
		}
		if t.Unit == "boolean" {
			if t.Number != 0 {
				return KILFE05Token{}, false
			}
		} else if t.Bool {
			return KILFE05Token{}, false
		}
	case "operator":
		arity, window := kilFE05Arity(t.Opcode)
		if arity == 0 || t.Unit != "" || t.FeatureID != "" || t.Number != 0 || t.Bool {
			return KILFE05Token{}, false
		}
		if window {
			if t.Lookback < 1 || t.Lookback > KILFE05MaxLookback {
				return KILFE05Token{}, false
			}
		} else if t.Lookback != 0 {
			return KILFE05Token{}, false
		}
	default:
		return KILFE05Token{}, false
	}
	return t, true
}

// Local standalone structural arity/unit check aligned to causal FE01
// vocabulary; not an expression evaluator, a second discovery engine or
// a substitute for FE01 independent compile and adapter.
func kilFE05Binary(op string, a, b KILFE05StackItem) (KILFE05StackItem, bool) {
	unit := ""
	switch op {
	case "add", "sub":
		if a.Unit == b.Unit && a.Unit != "boolean" {
			unit = a.Unit
		}
	case "mul":
		if a.Unit != "boolean" && b.Unit != "boolean" {
			if a.Unit == "dimensionless" {
				unit = b.Unit
			} else if b.Unit == "dimensionless" {
				unit = a.Unit
			}
		}
	case "div":
		if a.Unit != "boolean" && b.Unit != "boolean" {
			if b.Unit == "dimensionless" {
				unit = a.Unit
			} else if a.Unit == b.Unit {
				unit = "dimensionless"
			}
		}
	case "eq", "neq":
		if a.Unit == b.Unit {
			unit = "boolean"
		}
	case "lt", "le", "gt", "ge":
		if a.Unit == b.Unit && a.Unit != "boolean" {
			unit = "boolean"
		}
	}
	if unit == "" {
		return KILFE05StackItem{}, false
	}
	depth := a.Lookback
	if b.Lookback > depth {
		depth = b.Lookback
	}
	return KILFE05StackItem{unit, a.Series || b.Series, depth}, true
}
func kilFE05CheckRPN(tokens []KILFE05Token) (KILFE05StackItem, bool) {
	if len(tokens) == 0 || len(tokens) > KILFE05MaxTokens {
		return KILFE05StackItem{}, false
	}
	stack := make([]KILFE05StackItem, 0, len(tokens))
	for _, t := range tokens {
		switch t.Kind {
		case "operand", "constant":
			stack = append(stack, KILFE05StackItem{Unit: t.Unit, Series: t.Kind == "operand"})
		case "operator":
			arity, window := kilFE05Arity(t.Opcode)
			if arity <= 0 || len(stack) < arity {
				return KILFE05StackItem{}, false
			}
			if window {
				a := stack[len(stack)-1]
				if !a.Series || a.Unit == "boolean" && t.Opcode != "lag" {
					return KILFE05StackItem{}, false
				}
				extra := t.Lookback
				if t.Opcode != "lag" {
					extra--
				}
				if extra < 0 || a.Lookback > KILFE05MaxLookback-extra {
					return KILFE05StackItem{}, false
				}
				a.Lookback += extra
				stack[len(stack)-1] = a
			} else {
				a, b := stack[len(stack)-2], stack[len(stack)-1]
				v, ok := kilFE05Binary(t.Opcode, a, b)
				if !ok {
					return KILFE05StackItem{}, false
				}
				stack = stack[:len(stack)-2]
				stack = append(stack, v)
			}
		default:
			return KILFE05StackItem{}, false
		}
	}
	if len(stack) != 1 {
		return KILFE05StackItem{}, false
	}
	return stack[0], true
}
func kilFE05Hash(v any) string {
	raw, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
func kilFE05ExpressionSHA(tokens []KILFE05Token, r KILFE05StackItem) string {
	return kilFE05Hash(struct {
		Domain string
		Tokens []KILFE05Token
		Result KILFE05StackItem
	}{"KILFE05/standalone-RPN/v1", tokens, r})
}
func kilFE05Compatible(a, b KILFE05Token) bool {
	if a.Kind != b.Kind {
		return false
	}
	if a.Kind != "operator" {
		return a.Unit == b.Unit
	}
	aa, _ := kilFE05Arity(a.Opcode)
	ba, _ := kilFE05Arity(b.Opcode)
	return aa != 0 && aa == ba
}
func kilFE05Next(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	z := *state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

type kilFE05CandidateKey struct {
	Index int
	Token KILFE05Token
}

// KILFE05Generate returns ALTERNATIVES that change exactly one token each,
// never a batch of edits to apply simultaneously. Invalid requirements
// return no partial mutations. Empty legal space is explicitly typed.
// Parent, catalog and caller allowlist are not mutated. Deterministic hash
// identities are local proposal references, not authenticated FE01 evidence.
func KILFE05Generate(q KILFE05Request) KILFE05Report {
	invalid := func(reason string) KILFE05Report {
		return KILFE05Report{Status: "INVALID", Reason: reason, Seed: q.Seed}
	}
	if len(q.Parent) == 0 || len(q.Parent) > KILFE05MaxTokens || len(q.Features) > KILFE05MaxFeatures ||
		len(q.Substitutions) > KILFE05MaxSubstitutions || len(q.Lookbacks) > KILFE05MaxLookback || q.MaxResults <= 0 || q.MaxResults > KILFE05MaxResults ||
		len(q.Parent)*(len(q.Substitutions)+len(q.Lookbacks)) > KILFE05MaxTrials {
		return invalid("WORK_OR_DIMENSION_BOUND")
	}
	schema := map[string]string{}
	for _, f := range q.Features {
		if !kilFE05ID(f.ID) || !kilFE05Unit(f.Unit) || schema[f.ID] != "" {
			return invalid("INVALID_FEATURE_CATALOG")
		}
		schema[f.ID] = f.Unit
	}
	parent := make([]KILFE05Token, len(q.Parent))
	for i, t := range q.Parent {
		v, ok := kilFE05Normalize(t, schema)
		if !ok {
			return invalid("INVALID_PARENT_TOKEN")
		}
		parent[i] = v
	}
	root, ok := kilFE05CheckRPN(parent)
	if !ok {
		return invalid("INVALID_PARENT_ARITY_UNIT_OR_LOOKBACK")
	}
	digest := kilFE05ExpressionSHA(parent, root)
	if digest == "" {
		return invalid("PARENT_HASH_FAILED")
	}
	domain := map[int]bool{}
	lookbacks := append([]int(nil), q.Lookbacks...)
	sort.Ints(lookbacks)
	for _, v := range lookbacks {
		if v < 1 || v > KILFE05MaxLookback || domain[v] {
			return invalid("INVALID_LOOKBACK_DOMAIN")
		}
		domain[v] = true
	}
	allowed := make([]KILFE05Substitution, 0, len(q.Substitutions))
	declared := map[KILFE05Substitution]bool{}
	for _, edit := range q.Substitutions {
		a, okA := kilFE05Normalize(edit.From, schema)
		b, okB := kilFE05Normalize(edit.To, schema)
		if !okA || !okB || !kilFE05Compatible(a, b) {
			return invalid("INCOMPATIBLE_ALLOWLIST_SUBSTITUTION")
		}
		pair := KILFE05Substitution{a, b}
		if declared[pair] {
			return invalid("DUPLICATE_ALLOWLIST_SUBSTITUTION")
		}
		declared[pair] = true
		if a == b {
			continue
		} // identity never proposed
		if _, window := kilFE05Arity(b.Opcode); window && !domain[b.Lookback] {
			return invalid("LOOKBACK_NOT_IN_FROZEN_DOMAIN")
		}
		allowed = append(allowed, pair)
	}
	out := KILFE05Report{Status: "NO_VALID_MUTATION", Reason: "EMPTY_LEGAL_SPACE", Seed: q.Seed, ParentSHA: digest}
	seen := map[kilFE05CandidateKey]bool{}
	candidates := []KILFE05Mutation{}
	// A single defensive scratch token slice is reused for candidate checks.
	// Only selected proposals receive independently copied child slices.
	scratch := append([]KILFE05Token(nil), parent...)
	propose := func(i int, to KILFE05Token) {
		if to == parent[i] {
			return
		}
		key := kilFE05CandidateKey{i, to}
		if seen[key] {
			out.DuplicateSkipped++
			return
		}
		seen[key] = true
		out.Trials++
		scratch[i] = to
		child, ok := kilFE05CheckRPN(scratch)
		if !ok || child.Unit != root.Unit || child.Series != root.Series {
			out.RejectedCandidates++
			scratch[i] = parent[i]
			return
		}
		childSHA := kilFE05ExpressionSHA(scratch, child)
		scratch[i] = parent[i]
		if childSHA == "" || childSHA == digest {
			out.RejectedCandidates++
			return
		}
		mutation := KILFE05Mutation{Index: i, Before: parent[i], After: to, ParentSHA: digest, ChildSHA: childSHA, Result: child}
		mutation.MutationSHA = kilFE05Hash(struct {
			Domain, ParentSHA, ChildSHA string
			Index                       int
			Before, After               KILFE05Token
		}{"KILFE05/one-edit/v1", digest, childSHA, i, parent[i], to})
		if mutation.MutationSHA == "" {
			out.RejectedCandidates++
			return
		}
		candidates = append(candidates, mutation)
	}
	for i, t := range parent {
		for _, edit := range allowed {
			if edit.From == t {
				propose(i, edit.To)
			}
		}
		if _, window := kilFE05Arity(t.Opcode); window {
			for _, v := range lookbacks {
				to := t
				to.Lookback = v
				propose(i, to)
			}
		}
	}
	out.Eligible = len(candidates)
	if len(candidates) == 0 {
		return out
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Index != candidates[j].Index {
			return candidates[i].Index < candidates[j].Index
		}
		return candidates[i].MutationSHA < candidates[j].MutationSHA
	})
	rng := q.Seed
	for i := len(candidates) - 1; i > 0; i-- {
		j := int(kilFE05Next(&rng) % uint64(i+1))
		candidates[i], candidates[j] = candidates[j], candidates[i]
	}
	count := q.MaxResults
	if len(candidates) < count {
		count = len(candidates)
	}
	out.Mutations = make([]KILFE05Mutation, count)
	for i, m := range candidates[:count] {
		m.Child = append([]KILFE05Token(nil), parent...)
		m.Child[m.Index] = m.After
		out.Mutations[i] = m
	}
	out.Status = "PROPOSED_FOR_REVIEW"
	out.Reason = "STRUCTURAL_ONLY_FE01_AND_INDEPENDENT_EVIDENCE_REQUIRED"
	return out
}
