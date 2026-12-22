package strategy

import (
	"testing"
)

func TestAnalyzeValidSource(t *testing.T) {
	src := []byte(`package main

func main() {}`)
	res, err := Analyze(src, "valid.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategoryUnknown {
		t.Fatalf("expected no errors, got %v", res.ErrCategory)
	}
}

func TestAnalyzeTrailingStar(t *testing.T) {
	src := []byte(`package main

func main() {}
*`)
	res, err := Analyze(src, "trailing.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategorySyntax {
		t.Fatalf("expected syntax error, got %v", res.ErrCategory)
	}
	if res.ErrPosition.Line <= 1 {
		t.Fatalf("unexpected error position: %+v", res.ErrPosition)
	}
}

func TestAnalyzeEmptyFile(t *testing.T) {
	src := []byte("")
	res, err := Analyze(src, "empty.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategoryEmpty {
		t.Fatalf("expected empty file error, got %v", res.ErrCategory)
	}
}

func TestAnalyzeInvalidPath(t *testing.T) {
	src := []byte(`package main`)
	res, err := Analyze(src, "../bad.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategoryInvalidPath {
		t.Fatalf("expected invalid path error, got %v", res.ErrCategory)
	}
}

// Ensure that comments containing asterisks do not produce errors.
func TestAnalyzeCommentStars(t *testing.T) {
	src := []byte(`package main

// This * comment * should not fail
func main() {}`)
	res, err := Analyze(src, "comment.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategoryUnknown {
		t.Fatalf("expected no errors, got %v", res.ErrCategory)
	}
}

// Test that a backtick string containing * does not error.
func TestAnalyzeBacktickString(t *testing.T) {
	src := []byte("package main\n\nfunc main() {\n\tvar s = `star * inside backtick`\n}\n")
	res, err := Analyze(src, "backtick.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategoryUnknown {
		t.Fatalf("expected no errors, got %v", res.ErrCategory)
	}
}

// Verify that a simple syntax error is surfaced correctly.
func TestAnalyzeSyntaxError(t *testing.T) {
	src := []byte(`package main

func main() {`)
	res, err := Analyze(src, "syntax.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ErrCategory != CategorySyntax {
		t.Fatalf("expected syntax error, got %v", res.ErrCategory)
	}
	if res.ErrPosition.Column == 0 {
		t.Fatalf("expected valid column position, got %+v", res.ErrPosition)
	}
}
