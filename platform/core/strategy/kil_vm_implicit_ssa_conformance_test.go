package strategy

import "testing"

func TestKILVM06VerifySSA_Valid(t *testing.T) {
	entries := []KILVM06SSAEntry{
		{Dest: "reg0", Op: SSALit, Src: []string{}},
		{Dest: "reg1", Op: SSALit, Src: []string{}},
		{Dest: "a", Op: SSASub, Src: []string{"reg0", "reg1"}},
		{Dest: "b", Op: SSADiv, Src: []string{"a", "reg1"}},
	}
	if err := KILVM06VerifySSA(entries); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestKILVM06VerifySSA_DuplicateDef(t *testing.T) {
	entries := []KILVM06SSAEntry{
		{Dest: "reg0", Op: SSALit, Src: []string{}},
		{Dest: "reg0", Op: SSALit, Src: []string{}},
	}
	if err := KILVM06VerifySSA(entries); err == nil {
		t.Fatalf("expected error on duplicate dest, got nil")
	}
}

func TestKILVM06VerifySSA_ForwardRef(t *testing.T) {
	entries := []KILVM06SSAEntry{
		{Dest: "a", Op: SSASub, Src: []string{"reg0", "reg1"}},
		{Dest: "reg0", Op: SSALit, Src: []string{}},
		{Dest: "reg1", Op: SSALit, Src: []string{}},
	}
	if err := KILVM06VerifySSA(entries); err == nil {
		t.Fatalf("expected error on forward reference, got nil")
	}
}

func TestKILVM06VerifySSA_FrozenRedefinition(t *testing.T) {
	entries := []KILVM06SSAEntry{
		{Dest: "reg0", Op: SSALit, Src: []string{}},
		{Dest: "reg0", Op: SSALit, Src: []string{}},
	}
	if err := KILVM06VerifySSA(entries); err == nil {
		t.Fatalf("expected error on redefinition of frozen reg0, got nil")
	}
}
