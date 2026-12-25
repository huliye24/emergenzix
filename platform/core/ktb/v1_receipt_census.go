package ktb

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
)

// TestEvent represents a single line of the go test -json output.
// Only the fields we care about are defined; unknown fields are ignored.
// Some fields may be omitted if they are not relevant to parsing.
// Source: go tool test -json for reference.
type TestEvent struct {
	Time    string `json:"Time"`
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
	ID      string `json:"ID"`
	Elapsed string `json:"Elapsed"`
}

// TestStatus holds the aggregated information for a single test.
type TestStatus struct {
	RunCount int
	Passed   bool
	Skipped  bool
	Direct   bool
}

// PackageStatus aggregates all tests for a package and the overall result.
type PackageStatus struct {
	Tests      map[string]*TestStatus
	LastAction string
}

// ReceiptCensus is the top-level container for multiple packages.
type ReceiptCensus struct {
	Packages map[string]*PackageStatus
}

// NewReceiptCensus constructs an empty census.
func NewReceiptCensus() *ReceiptCensus {
	return &ReceiptCensus{Packages: make(map[string]*PackageStatus)}
}

// Parse reads a go test -json stream from r and populates the census.
func (rc *ReceiptCensus) Parse(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var ev TestEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		if ev.Package == "" {
			continue
		}
		pkg, ok := rc.Packages[ev.Package]
		if !ok {
			pkg = &PackageStatus{Tests: make(map[string]*TestStatus)}
			rc.Packages[ev.Package] = pkg
		}
		if ev.Test == "" && ev.Action != "" {
			pkg.LastAction = ev.Action
		}
		if ev.Test != "" {
			status, ok := pkg.Tests[ev.Test]
			if !ok {
				status = &TestStatus{}
				pkg.Tests[ev.Test] = status
			}
			if ev.Action == "run" {
				status.RunCount++
				status.Direct = !strings.Contains(ev.ID, ".")
			}
			if ev.Action == "pass" {
				status.Passed = true
				status.Skipped = false
			}
			if ev.Action == "skip" {
				status.Skipped = true
			}
			if ev.Action == "fail" {
				status.Passed = false
			}
		}
	}
	return scanner.Err()
}

// PackagePassed returns true if the package has no tests and the last action was pass.
func (ps *PackageStatus) PackagePassed() bool {
	// Require explicit package-level pass.
	if ps == nil || ps.LastAction != "pass" {
		return false
	}
	if len(ps.Tests) == 0 {
		return true
	}
	for _, s := range ps.Tests {
		if s == nil || (s.Direct && !s.Passed && !s.Skipped) {
			return false
		}
	}
	return true
}

// SummaryReport generates a simple textual summary of the census.
func (rc *ReceiptCensus) SummaryReport() string {
	var sb string
	for pkgName, pkg := range rc.Packages {
		passes, fails, skips := 0, 0, 0
		for _, st := range pkg.Tests {
			if st.Skipped {
				skips++
			} else if st.Passed {
				passes++
			} else {
				fails++
			}
		}
		if len(pkg.Tests) == 0 {
			if pkg.LastAction == "pass" {
				passes++
			} else if pkg.LastAction == "fail" {
				fails++
			}
		}
		if passes+fails+skips > 0 {
			sb += pkgName + ": P=" + itoa(passes) + " F=" + itoa(fails) + " S=" + itoa(skips) + "\n"
		}
	}
	return sb
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	buf := make([]byte, 0, 20)
	for i > 0 {
		buf = append(buf, byte('0'+i%10))
		i /= 10
	}
	if neg {
		buf = append(buf, '-')
	}
	for l, r := 0, len(buf)-1; l < r; l, r = l+1, r-1 {
		buf[l], buf[r] = buf[r], buf[l]
	}
	return string(buf)
}
