package strategy

import (
	"errors"
	"strings"

	"go/parser"
	"go/scanner"
	"go/token"
)

// ErrorCategory represents the type of issue found during source analysis.
// The zero value indicates no error.
type ErrorCategory int

const (
	CategoryUnknown ErrorCategory = iota
	CategoryEmpty
	CategoryInvalidPath
	CategorySyntax
)

// SourceAnalysis holds information derived from analysing a Go source file.
// It is intentionally small to keep the API lightweight for callers.
type SourceAnalysis struct {
	Bytes       []byte
	Path        string
	ErrCategory ErrorCategory
	ErrPosition token.Position
	Err         error
}

// Analyze inspects Go source bytes for syntactic validity and basic path rules.
// It returns a SourceAnalysis description. The returned error is only non‑nil
// if the path itself is invalid; parsing errors are communicated via
// SourceAnalysis.ErrCategory and SourceAnalysis.ErrPosition.
func Analyze(src []byte, path string) (*SourceAnalysis, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("missing file path")
	}

	// Reject obvious path traversal.
	if strings.Contains(path, "../") || strings.HasPrefix(path, "../") {
		return &SourceAnalysis{Bytes: src, Path: path, ErrCategory: CategoryInvalidPath}, nil
	}

	if len(src) == 0 {
		return &SourceAnalysis{Bytes: src, Path: path, ErrCategory: CategoryEmpty}, nil
	}

	fs := token.NewFileSet()
	if _, err := parser.ParseFile(fs, path, src, parser.ParseComments); err != nil {
		// go/parser reports scanner.ErrorList (or *scanner.Error) rather than
		// parser.SyntaxError. Capture the first error position when available.
		pos := fs.Position(token.NoPos)
		if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
			pos = list[0].Pos
		} else if se, ok := err.(*scanner.Error); ok {
			pos = se.Pos
		}
		return &SourceAnalysis{Bytes: src, Path: path, ErrCategory: CategorySyntax, ErrPosition: pos, Err: err}, nil
	}

	// No syntax error.
	return &SourceAnalysis{Bytes: src, Path: path, ErrCategory: CategoryUnknown}, nil
}
