package strategy

import (
	"os"
	"path/filepath"
	"testing"
)

// helper to write test files
func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	return path
}

func TestCheckConflicts(t *testing.T) {
	tmp := t.TempDir()
	// files for baseline
	b1 := writeTestFile(t, tmp, "a1.go", `package a

func Foo() {}
`)
	b2 := writeTestFile(t, tmp, "a2.go", `package a

type T struct{}
`)
	// files for candidate
	c1 := writeTestFile(t, tmp, "b1.go", `package a

func Foo() {}
`)
	c2 := writeTestFile(t, tmp, "b2.go", `package a

func (c *C) Foo() {}
`)
	c3 := writeTestFile(t, tmp, "c3.go", `package a

func init() {}`)
	c4 := writeTestFile(t, tmp, "c4.go", `package a

func Bar() {}`)
	c5 := writeTestFile(t, tmp, "a1.go", `package a

func Foo() {}
`) // same file replacement

	conflicts, err := CheckConflicts([]string{b1, b2}, []string{c1, c2, c3, c4, c5})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d: %+v", len(conflicts), conflicts)
	}
	if conflicts[0].Name != "Foo" || conflicts[0].BaselineFile != b1 || conflicts[0].CandidateFile != c1 {
		t.Fatalf("unexpected conflict: %+v", conflicts[0])
	}
}
