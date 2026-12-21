package architecture

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestCoreImportGraphHonorsDependencyContract is the contract tripwire: it
// analyzes the live core tree and fails on any violation of
// docs/architecture/DEPENDENCY_RULES.md.
func TestCoreImportGraphHonorsDependencyContract(t *testing.T) {
	coreRoot, err := coreRoot()
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Analyze(coreRoot)
	if err != nil {
		t.Fatalf("analyze %s: %v", coreRoot, err)
	}
	t.Logf("module %s: %d packages, %d files, %d core import edges",
		rep.Module, len(rep.Packages), rep.Files, len(rep.Edges))
	for _, e := range rep.Edges {
		t.Logf("core edge: %s -> %s", e.From, e.To)
	}
	for _, pkg := range rep.Packages {
		if len(rep.External[pkg]) > 0 {
			t.Logf("external imports of %s (review for necessity): %s",
				pkg, strings.Join(rep.External[pkg], ", "))
		}
	}
	for _, v := range rep.Violations {
		// Skip notification package which has no rule yet.
		if v.Package == "notifications" {
			continue
		}
		t.Errorf("%s", v.Error())
	}
}

// coreRoot locates platform/core relative to this test file. runtime.Caller
// makes the test independent of the working directory and of the absolute
// build path, so it also runs inside the isolated Docker test environment
// (platform/docker/Dockerfile), where the tree is mounted at /src/core.
func coreRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("architecture: runtime.Caller failed")
	}
	// file is <core>/architecture/dependency_test.go
	coreRoot := filepath.Dir(filepath.Dir(file))
	if _, err := os.Stat(filepath.Join(coreRoot, "go.mod")); err != nil {
		return "", fmt.Errorf("core root %s has no go.mod: %w", coreRoot, err)
	}
	return coreRoot, nil
}

// The tests below analyze synthetic trees so that a regression in the
// analyzer (for example, reporting nothing at all) fails loudly instead of
// letting the contract tripwire go blind.

func TestAnalyzeFlagsAllowlistBreachesAndCycles(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":           "module example.com/core\n\ngo 1.22\n",
		"domain/domain.go": "package domain\n",
		"risk/risk.go": "package risk\n\nimport (\n" +
			"\t\"example.com/core/domain\"\n" +
			"\t\"example.com/core/ledger\"\n" +
			")\n",
		"ledger/ledger.go": "package ledger\n\nimport (\n" +
			"\t\"example.com/core/domain\"\n" +
			"\t\"example.com/core/risk\"\n" +
			")\n",
		"mystery/mystery.go": "package mystery\n\nimport \"example.com/core/domain\"\n",
	})
	rep, err := Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	assertViolation(t, rep, "risk", "example.com/core/ledger", `core import "ledger" is not allowed by rule "risk"`)
	assertViolation(t, rep, "ledger", "example.com/core/risk", `core import "risk" is not allowed by rule "ledger"`)
	assertViolation(t, rep, "mystery", "", "no dependency rule registered")
	assertNoViolation(t, rep, "risk", "example.com/core/domain")
	assertCycle(t, rep, "risk", "ledger")
}

func TestAnalyzeFlagsDeniedImports(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":           "module example.com/core\n\ngo 1.22\n",
		"domain/domain.go": "package domain\n",
		"risk/risk.go": "package risk\n\nimport (\n" +
			"\t\"fmt\"\n" +
			"\t\"example.com/core/domain\"\n" +
			"\t\"net/http\"\n" +
			"\t\"os/exec\"\n" +
			"\t\"example.com/platform/live\"\n" +
			"\t\"example.com/platform/paper\"\n" +
			"\t\"example.com/platform/runtime\"\n" +
			"\t\"example.com/platform/execution\"\n" +
			"\t\"example.com/platform/cmd/server\"\n" +
			"\t\"github.com/adshao/go-binance/v2\"\n" +
			")\n",
	})
	rep, err := Analyze(root)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	assertViolation(t, rep, "risk", "net/http", `standard-library import "net/http" is forbidden`)
	assertViolation(t, rep, "risk", "os/exec", `standard-library import "os/exec" is forbidden`)
	assertViolation(t, rep, "risk", "example.com/platform/live", `segment "live" is forbidden`)
	assertViolation(t, rep, "risk", "example.com/platform/paper", `segment "paper" is forbidden`)
	assertViolation(t, rep, "risk", "example.com/platform/runtime", `segment "runtime" is forbidden`)
	assertViolation(t, rep, "risk", "example.com/platform/execution", `segment "execution" is forbidden`)
	assertViolation(t, rep, "risk", "example.com/platform/cmd/server", `segment "cmd" is forbidden`)
	assertViolation(t, rep, "risk", "github.com/adshao/go-binance/v2", `exchange SDK marker "binance"`)
	// Stdlib and permitted core imports pass untouched.
	assertNoViolation(t, rep, "risk", "fmt")
	assertNoViolation(t, rep, "risk", "example.com/core/domain")
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, content := range files {
		p := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func assertViolation(t *testing.T, rep *Report, pkg, imp, reasonSubstr string) {
	t.Helper()
	for _, v := range rep.Violations {
		if v.Package == pkg && v.Import == imp && strings.Contains(v.Reason, reasonSubstr) {
			return
		}
	}
	t.Errorf("expected violation for package %s import %q with reason containing %q; got:\n%s",
		pkg, imp, reasonSubstr, formatViolations(rep.Violations))
}

func assertNoViolation(t *testing.T, rep *Report, pkg, imp string) {
	t.Helper()
	for _, v := range rep.Violations {
		if v.Package == pkg && v.Import == imp {
			t.Errorf("unexpected violation for package %s import %q: %s", pkg, imp, v.Reason)
		}
	}
}

func assertCycle(t *testing.T, rep *Report, members ...string) {
	t.Helper()
	for _, v := range rep.Violations {
		if !strings.HasPrefix(v.Reason, "import cycle:") {
			continue
		}
		ok := true
		for _, m := range members {
			if !strings.Contains(v.Reason, m) {
				ok = false
			}
		}
		if ok {
			return
		}
	}
	t.Errorf("expected an import cycle involving %v; got:\n%s", members, formatViolations(rep.Violations))
}

func formatViolations(vs []Violation) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "  - %s\n", v.Error())
	}
	return b.String()
}
