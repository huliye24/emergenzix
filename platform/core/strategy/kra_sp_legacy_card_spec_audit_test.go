package strategy

import (
	"reflect"
	"testing"
)

func KRASP07Fixture(id int64, source string) KRASP07Card {
	c := KRASP07Card{IssueID: id, Version: 1, Scope: "SYNTHETIC_CARD_METADATA", SourceID: KRASP07Hash(source + "id"), SourceSHA: KRASP07Hash(source), Family: "FAMILY", HypothesisSHA: KRASP07Hash("hypothesis"), SourceText: source, AllowedFiles: []string{"platform/core/strategy/example.go", "platform/core/strategy/example_test.go"}}
	for i, name := range kraSP07Names() {
		v := KRASP07Clause{Field: name, Form: "FORMAL", RuleType: kraSP07RuleTypes()[i], DefinitionSHA: KRASP07Hash(name), Unit: "SCORE_ATOMS", Evidence: KRASP07Pointer{c.SourceSHA, c.SourceSHA, 0, len(source)}}
		if name == "TIME" {
			v.Unit = "UTC_UNIX_MS"
			v.ObservationMS = 100
			v.LabelMS = 200
			v.DecisionLagMS = 10
			v.AvailableOffsetMS = 5
		}
		c.Clauses = append(c.Clauses, v)
	}
	return c
}
func TestKRASP07CompleteAndImmutable(t *testing.T) {
	c := KRASP07Fixture(1, "synthetic source, inert text")
	r, e := KRASP07Audit([]KRASP07Card{c})
	if e != nil || r.Complete != 1 || r.ActualVerified || r.Cards[0].ActualVerified || r.Cards[0].Card.SourceText != c.SourceText || r.Cards[0].NextField != "" {
		t.Fatal(r, e)
	}
	for _, v := range r.Cards[0].Fields {
		if v.Status != "COMPLETE" {
			t.Fatal(v)
		}
	}
	q, e := KRASP07Audit([]KRASP07Card{c})
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	r.Cards[0].Card.Clauses[0].Form = "mutated"
	if c.Clauses[0].Form != "FORMAL" {
		t.Fatal("alias")
	}
}
func TestKRASP07ProseMissingHorizonEvidence(t *testing.T) {
	c := KRASP07Fixture(1, "synthetic source")
	c.Clauses[0].Form = "MISSING"
	c.Clauses[1].Form = "PROSE"
	c.Clauses[5].AvailableOffsetMS = 11
	c.Clauses[8].Evidence.SpanSHA = KRASP07Hash("wrong")
	r, e := KRASP07Audit([]KRASP07Card{c})
	if e != nil || r.Incomplete != 1 || r.Cards[0].NextField != "OBJECTIVE" || r.Cards[0].Fields[0].Status != "MISSING" || r.Cards[0].Fields[1].Status != "AMBIGUOUS" || r.Cards[0].Fields[5].Reason != "CONTRADICTORY_HORIZON" || r.Cards[0].Fields[8].Status != "UNSUPPORTED" {
		t.Fatal(r, e)
	}
}
func TestKRASP07RelationshipsAndMalformed(t *testing.T) {
	a := KRASP07Fixture(1, "same source")
	b := KRASP07Fixture(2, "version 2")
	b.Version = 2
	b.ParentIssueID = 1
	c := KRASP07Fixture(3, "same source")
	c.HypothesisSHA = KRASP07Hash("different hypothesis")
	d := KRASP07Fixture(4, "independent")
	d.HypothesisSHA = KRASP07Hash("third hypothesis")
	r, e := KRASP07Audit([]KRASP07Card{d, c, b, a})
	if e != nil || r.Cards[0].Relationship != "DUPLICATE_SOURCE_NOT_INDEPENDENT" || r.Cards[1].Relationship != "FAMILY_REVISION" || r.Cards[2].Relationship != "DUPLICATE_SOURCE_NOT_INDEPENDENT" || r.Cards[3].Relationship != "INDEPENDENT_HYPOTHESIS" {
		t.Fatal(r, e)
	}
	q, e := KRASP07Audit([]KRASP07Card{a, b, c, d})
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	for _, f := range []func(*KRASP07Card){func(c *KRASP07Card) { c.AllowedFiles[0] = "platform/core/../secret.go" }, func(c *KRASP07Card) { c.Clauses = append(c.Clauses, c.Clauses[0]) }, func(c *KRASP07Card) { c.SourceText = "changed" }} {
		v := KRASP07Fixture(1, "source")
		f(&v)
		if q, e := KRASP07Audit([]KRASP07Card{v}); e == nil || q.Expected != 0 {
			t.Fatal(q, e)
		}
	}
}
