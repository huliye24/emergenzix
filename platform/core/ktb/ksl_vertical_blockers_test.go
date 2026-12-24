package ktb

import (
	"reflect"
	"testing"
)

func TestKSLVerticalBlockersVerifiedChain(t *testing.T) {
	tasks := []KSLVerticalTask{{ID: "T1.1", Status: "done", Verified: true}, {ID: "T1.2", Status: "reviewed", Verified: true, Dependencies: []string{"T1.1"}}, {ID: "T1.3", Status: "reported", Verified: true, Dependencies: []string{"T1.2"}}}
	got := KSLVerticalBlockers(tasks, []string{"T1.3"})
	if !got.Ready || !got.GraphValid || len(got.Blockers) != 0 || len(got.Next) != 0 {
		t.Fatalf("expected verified chain: %+v", got)
	}
}

func TestKSLVerticalBlockersDiamondAndOrdering(t *testing.T) {
	tasks := []KSLVerticalTask{
		{ID: "tip", Status: "done", Verified: true, Dependencies: []string{"right", "left"}},
		{ID: "left", Status: "done", Verified: true, Dependencies: []string{"leaf"}},
		{ID: "right", Status: "backlog", Dependencies: []string{"leaf"}},
		{ID: "leaf", Status: "needs_fix"},
	}
	before := []KSLVerticalTask{{ID: "tip", Status: "done", Verified: true, Dependencies: []string{"right", "left"}}, {ID: "left", Status: "done", Verified: true, Dependencies: []string{"leaf"}}, {ID: "right", Status: "backlog", Dependencies: []string{"leaf"}}, {ID: "leaf", Status: "needs_fix"}}
	a := KSLVerticalBlockers(tasks, []string{"tip", "tip"})
	b := KSLVerticalBlockers([]KSLVerticalTask{tasks[3], tasks[2], tasks[1], {ID: "tip", Status: "done", Verified: true, Dependencies: []string{"left", "right"}}}, []string{"tip"})
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(tasks, before) {
		t.Fatalf("order dependence or input mutation: %+v %+v", a, b)
	}
	if a.Ready || !a.GraphValid || len(a.Blockers) != 4 || !reflect.DeepEqual(a.Next, []KSLVerticalNext{{ID: "leaf", Action: "bounded_repair"}}) {
		t.Fatalf("unexpected report: %+v", a)
	}
}

func TestKSLVerticalBlockersInvalidGraphs(t *testing.T) {
	cases := []struct {
		name       string
		tasks      []KSLVerticalTask
		targets    []string
		id, reason string
	}{
		{"missing", []KSLVerticalTask{{ID: "a", Status: "ready", Dependencies: []string{"b"}}}, []string{"a"}, "b", "unknown_task_id"},
		{"unknown target", nil, []string{"missing"}, "missing", "unknown_task_id"},
		{"duplicate conflict", []KSLVerticalTask{{ID: "a", Status: "ready"}, {ID: "a", Status: "done", Verified: true}}, []string{"a"}, "a", "contradictory_duplicate_task"},
		{"cycle", []KSLVerticalTask{{ID: "a", Status: "done", Verified: true, Dependencies: []string{"b"}}, {ID: "b", Status: "done", Verified: true, Dependencies: []string{"a"}}}, []string{"a"}, "b", "dependency_cycle"},
		{"empty targets", nil, nil, "", "no_targets"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := KSLVerticalBlockers(tc.tasks, tc.targets)
			if r.Ready || r.GraphValid || len(r.Next) != 0 {
				t.Fatalf("invalid graph not blocked: %+v", r)
			}
			for _, b := range r.Blockers {
				if b.ID == tc.id {
					for _, c := range b.Reasons {
						if c == tc.reason {
							return
						}
					}
				}
			}
			t.Fatalf("missing %s/%s: %+v", tc.id, tc.reason, r)
		})
	}
}

func TestKSLVerticalBlockersRequiresIndependentEvidenceAndOwner(t *testing.T) {
	cases := []struct {
		status string
		owner  bool
		action string
	}{
		{"reported", false, "independent_review"}, {"done", false, "independent_review"}, {"reviewed", false, "independent_review"},
		{"running", false, "wait"}, {"backlog", false, "review_for_dispatch"}, {"ready", true, "owner_action"}, {"owner-maintenance", false, "owner_action"}, {"nonsense", false, "inspect"},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			r := KSLVerticalBlockers([]KSLVerticalTask{{ID: "a", Status: tc.status, OwnerGate: tc.owner}}, []string{"a"})
			if r.Ready || !r.GraphValid || !reflect.DeepEqual(r.Next, []KSLVerticalNext{{ID: "a", Action: tc.action}}) {
				t.Fatalf("unexpected next: %+v", r)
			}
		})
	}
}

func TestKSLVerticalBlockersEquivalentDuplicate(t *testing.T) {
	tasks := []KSLVerticalTask{{ID: "a", Status: "done", Verified: true, Dependencies: []string{"c", "b"}}, {ID: "a", Status: "done", Verified: true, Dependencies: []string{"b", "c", "b"}}, {ID: "b", Status: "done", Verified: true}, {ID: "c", Status: "reported", Verified: true}}
	r := KSLVerticalBlockers(tasks, []string{"a"})
	if !r.Ready || !r.GraphValid {
		t.Fatalf("equivalent repeated records: %+v", r)
	}
}
