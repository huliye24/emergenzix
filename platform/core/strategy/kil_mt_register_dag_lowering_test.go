package strategy

import (
	"reflect"
	"testing"
)

func TestKILMT04LowerOverwrite(t *testing.T) {
	prog := KILMT04RegisterProgram{
		{Dest: "a", Op: "const", Srcs: []string{}},
		{Dest: "b", Op: "use", Srcs: []string{"a"}},
		{Dest: "a", Op: "const", Srcs: []string{}},
		{Dest: "c", Op: "use", Srcs: []string{"a"}},
	}
	dag, err := KILMT04LowerRegisterProgram(prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := KILMT04Dag{Nodes: []KILMT04DagNode{
		{Key: 0, Dest: "a", Op: "const", Srcs: []int{}},
		{Key: 1, Dest: "b", Op: "use", Srcs: []int{0}},
		{Key: 2, Dest: "a", Op: "const", Srcs: []int{}},
		{Key: 3, Dest: "c", Op: "use", Srcs: []int{2}},
	}}
	if !reflect.DeepEqual(dag, &expected) {
		t.Errorf("unexpected dag:\n%v\nexpected:\n%v", dag, expected)
	}
}

func TestKILMT04InvalidRef(t *testing.T) {
	prog := KILMT04RegisterProgram{
		{Dest: "a", Op: "use", Srcs: []string{"b"}},
	}
	if dag, err := KILMT04LowerRegisterProgram(prog); dag != nil || err == nil {
		t.Fatalf("expected error for undefined source, got dag=%v err=%v", dag, err)
	}
}

func TestKILMT04SameTextDiffVersion(t *testing.T) {
	prog1 := KILMT04RegisterProgram{
		{Dest: "x", Op: "const", Srcs: []string{}},
		{Dest: "y", Op: "const", Srcs: []string{}},
		{Dest: "z", Op: "add", Srcs: []string{"x", "y"}},
	}
	prog2 := KILMT04RegisterProgram{
		{Dest: "x", Op: "const", Srcs: []string{}},
		{Dest: "y", Op: "const", Srcs: []string{}},
		{Dest: "z", Op: "add", Srcs: []string{"x", "y"}},
	}
	dag1, err1 := KILMT04LowerRegisterProgram(prog1)
	dag2, err2 := KILMT04LowerRegisterProgram(prog2)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v %v", err1, err2)
	}
	if !reflect.DeepEqual(dag1, dag2) {
		t.Errorf("expected dags to be equal, got %v and %v", dag1, dag2)
	}
}
