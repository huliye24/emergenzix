package strategy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"reflect"
	"testing"
)

func KILFE05Op(op string, n int) KILFE05Token {
	return KILFE05Token{Kind: "operator", Opcode: op, Lookback: n}
}
func KILFE05Feat(id, unit string) KILFE05Token {
	return KILFE05Token{Kind: "operand", FeatureID: id, Unit: unit}
}
func KILFE05Num(unit string, v float64) KILFE05Token {
	return KILFE05Token{Kind: "constant", Unit: unit, Number: v}
}
func KILFE05Fixture() KILFE05Request {
	x, y, z := KILFE05Feat("close", "price"), KILFE05Feat("open", "price"), KILFE05Feat("high", "price")
	sub, lag := KILFE05Op("sub", 0), KILFE05Op("lag", 2)
	return KILFE05Request{Parent: []KILFE05Token{x, y, sub, lag}, Features: []KILFE05Feature{{"close", "price"}, {"open", "price"}, {"high", "price"}, {"volume", "volume"}},
		Substitutions: []KILFE05Substitution{{x, z}, {sub, KILFE05Op("add", 0)}, {lag, KILFE05Op("lag", 3)}}, Lookbacks: []int{3, 1}, Seed: 41, MaxResults: 32}
}
func TestKILFE05DeterministicAlternativesOneChange(t *testing.T) {
	q := KILFE05Fixture()
	orig := append([]KILFE05Token(nil), q.Parent...)
	allowed := append([]KILFE05Substitution(nil), q.Substitutions...)
	look := append([]int(nil), q.Lookbacks...)
	a := KILFE05Generate(q)
	if a.Status != "PROPOSED_FOR_REVIEW" || a.ActualVerified || a.Eligible != 4 || a.DuplicateSkipped != 1 || len(a.Mutations) != 4 || !reflect.DeepEqual(orig, q.Parent) || !reflect.DeepEqual(allowed, q.Substitutions) || !reflect.DeepEqual(look, q.Lookbacks) {
		t.Fatal(a)
	}
	ids := map[string]bool{}
	for _, m := range a.Mutations {
		if len(m.Child) != len(orig) || m.Before != orig[m.Index] || m.After != m.Child[m.Index] || m.Before == m.After ||
			m.ParentSHA != a.ParentSHA || m.ParentSHA == m.ChildSHA || len(m.MutationSHA) != 64 || ids[m.MutationSHA] || m.Result.Unit != "price" {
			t.Fatal(m)
		}
		ids[m.MutationSHA] = true
		n := 0
		for i, v := range m.Child {
			if v != orig[i] {
				n++
			}
		}
		if n != 1 {
			t.Fatal(m)
		}
	}
	// Stable order and canonical identities independent of allowlist/catalog ordering.
	q.Substitutions[0], q.Substitutions[2] = q.Substitutions[2], q.Substitutions[0]
	q.Lookbacks[0], q.Lookbacks[1] = q.Lookbacks[1], q.Lookbacks[0]
	q.Features[0], q.Features[3] = q.Features[3], q.Features[0]
	b := KILFE05Generate(q)
	if !reflect.DeepEqual(a, b) {
		t.Fatal(a, b)
	}
	a.Mutations[0].Child[0].FeatureID = "mutated"
	if !reflect.DeepEqual(orig, q.Parent) || b.Mutations[0].Child[0].FeatureID == "mutated" || a.Mutations[1].Child[0].FeatureID == "mutated" {
		t.Fatal("alias")
	}
	// Same mutation identity across different seeds when all alternatives emitted.
	q.Seed = 999
	b = KILFE05Generate(q)
	for _, m := range b.Mutations {
		if !ids[m.MutationSHA] {
			t.Fatal(m)
		}
	}
	q.MaxResults = 1
	if b = KILFE05Generate(q); b.Status != "PROPOSED_FOR_REVIEW" || b.Eligible != 4 || len(b.Mutations) != 1 {
		t.Fatal(b)
	}
}
func TestKILFE05InvalidAllowlistAndNoValidSpace(t *testing.T) {
	for _, edit := range []func(*KILFE05Request){
		func(q *KILFE05Request) { q.Substitutions[0].To = KILFE05Op("lag_future", 1) },
		func(q *KILFE05Request) { q.Substitutions[0].To = KILFE05Feat("volume", "volume") },
		func(q *KILFE05Request) { q.Substitutions[1].To = KILFE05Op("lag", 1) },
		func(q *KILFE05Request) { q.Substitutions = append(q.Substitutions, q.Substitutions[0]) },
		func(q *KILFE05Request) { q.Lookbacks = []int{1, 1} },
		func(q *KILFE05Request) { q.Lookbacks = []int{1, 65} },
		func(q *KILFE05Request) { q.MaxResults = 0 },
		func(q *KILFE05Request) { q.MaxResults = 33 },
		func(q *KILFE05Request) { q.Parent = q.Parent[:3]; q.Parent[2] = KILFE05Op("lag_future", 1) },
		func(q *KILFE05Request) { q.Parent = q.Parent[1:] },
		func(q *KILFE05Request) { q.Parent[0].Unit = "volume" },
		func(q *KILFE05Request) { q.Parent[0].Number = math.NaN() },
	} {
		q := KILFE05Fixture()
		edit(&q)
		if r := KILFE05Generate(q); r.Status != "INVALID" || len(r.Mutations) != 0 {
			t.Fatal(r)
		}
	}
	x := KILFE05Num("dimensionless", 1)
	q := KILFE05Request{Parent: []KILFE05Token{x}, Substitutions: []KILFE05Substitution{{x, x}}, MaxResults: 1}
	if r := KILFE05Generate(q); r.Status != "NO_VALID_MUTATION" || len(r.Mutations) != 0 || r.ParentSHA == "" {
		t.Fatal(r)
	}
	// Arithmetic substitution with same arity but incompatible or changed root
	// unit is rejected by context rather than proposed.
	q = KILFE05Fixture()
	q.Lookbacks = nil
	q.Substitutions = []KILFE05Substitution{{KILFE05Op("sub", 0), KILFE05Op("mul", 0)}, {KILFE05Op("sub", 0), KILFE05Op("eq", 0)}}
	if r := KILFE05Generate(q); r.Status != "NO_VALID_MUTATION" || r.RejectedCandidates != 2 || len(r.Mutations) != 0 {
		t.Fatal(r)
	}
}
func TestKILFE05CumulativeLookbackAndNumericIdentity(t *testing.T) {
	q := KILFE05Request{Parent: []KILFE05Token{KILFE05Feat("close", "price"), KILFE05Op("lag", 63), KILFE05Op("lag", 1)}, Features: []KILFE05Feature{{"close", "price"}}, Lookbacks: []int{2}, MaxResults: 8}
	r := KILFE05Generate(q)
	if r.Status != "PROPOSED_FOR_REVIEW" || r.Eligible != 1 || r.RejectedCandidates != 1 || r.Mutations[0].Index != 1 || r.Mutations[0].Result.Lookback != 3 {
		t.Fatal(r)
	}
	q.Parent[2] = KILFE05Op("lag", 2)
	if r := KILFE05Generate(q); r.Status != "INVALID" || len(r.Mutations) != 0 {
		t.Fatal(r)
	}
	a := KILFE05Num("dimensionless", math.Copysign(0, -1))
	b := KILFE05Num("dimensionless", 0)
	q = KILFE05Request{Parent: []KILFE05Token{a}, Substitutions: []KILFE05Substitution{{a, b}}, MaxResults: 1}
	r = KILFE05Generate(q)
	if r.Status != "NO_VALID_MUTATION" || !math.Signbit(q.Parent[0].Number) {
		t.Fatal(r)
	}
	q.Parent[0] = b
	if s := KILFE05Generate(q); s.ParentSHA != r.ParentSHA {
		t.Fatal(r, s)
	}
}
func TestKILFE05WorkBoundsAndConstantUnit(t *testing.T) {
	q := KILFE05Fixture()
	q.Substitutions = make([]KILFE05Substitution, KILFE05MaxSubstitutions+1)
	if r := KILFE05Generate(q); r.Status != "INVALID" {
		t.Fatal(r)
	}
	q = KILFE05Request{Parent: make([]KILFE05Token, KILFE05MaxTokens+1), MaxResults: 1}
	if r := KILFE05Generate(q); r.Status != "INVALID" {
		t.Fatal(r)
	}
	for _, bad := range []KILFE05Token{KILFE05Num("series", 1), KILFE05Num("boolean", 1), KILFE05Num("price", math.Inf(1)), KILFE05Num("volume", KILFE05MaxConstant+1)} {
		if r := KILFE05Generate(KILFE05Request{Parent: []KILFE05Token{bad}, MaxResults: 1}); r.Status != "INVALID" {
			t.Fatal(bad, r)
		}
	}
}

func TestKILFE05OnlyBoundedPublicEntryPoint(t *testing.T) {
	f, e := parser.ParseFile(token.NewFileSet(), "kil_fe_expression_mutator.go", nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.IsExported() && fn.Name.Name != "KILFE05Generate" {
			t.Errorf("unexpected public helper %s", fn.Name.Name)
		}
	}
	for _, bad := range [][]KILFE05Token{
		{KILFE05Feat("close", "price"), KILFE05Op("lag", 0)},
		{KILFE05Feat("close", "arbitrary")},
	} {
		r := KILFE05Generate(KILFE05Request{Parent: bad, Features: []KILFE05Feature{{"close", "price"}}, MaxResults: 1})
		if r.Status != "INVALID" || len(r.Mutations) != 0 {
			t.Fatal(r)
		}
	}
}
