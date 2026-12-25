package ktb

import (
	"bytes"
	"testing"
)

// TestV1T155_1_ReceiptCensusSimple verifies a single test case passes.
func TestV1T155_1_ReceiptCensusSimple(t *testing.T) {
	// Construct a simple go test -json stream with one package and one test
	jsonLines :=
		"{\"Time\":\"2026-12-22T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkg1\",\"Test\":\"TestFoo\",\"ID\":\"1\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:01Z\",\"Action\":\"pass\",\"Package\":\"pkg1\",\"Test\":\"TestFoo\",\"ID\":\"1\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:02Z\",\"Action\":\"pass\",\"Package\":\"pkg1\",\"Test\":\"\",\"ID\":\"pkg1\"}\n"
	reader := bytes.NewBufferString(jsonLines)
	census := NewReceiptCensus()
	if err := census.Parse(reader); err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	pkg, ok := census.Packages["pkg1"]
	if !ok {
		t.Fatalf("package not found")
	}
	if !pkg.PackagePassed() {
		t.Fatalf("package expected to have passed")
	}
	testStatus, ok := pkg.Tests["TestFoo"]
	if !ok {
		t.Fatalf("test not found")
	}
	if !testStatus.Passed {
		t.Fatalf("test should be marked passed")
	}
	if testStatus.RunCount != 1 {
		t.Fatalf("expected run count 1, got %d", testStatus.RunCount)
	}
}

// TestV1T155_1_ReceiptCensusSkip verifies a single test case is skipped.
func TestV1T155_1_ReceiptCensusSkip(t *testing.T) {
	jsonLines :=
		"{\"Time\":\"2026-12-22T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkg2\",\"Test\":\"TestBar\",\"ID\":\"2\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:01Z\",\"Action\":\"skip\",\"Package\":\"pkg2\",\"Test\":\"TestBar\",\"ID\":\"2\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:02Z\",\"Action\":\"pass\",\"Package\":\"pkg2\",\"Test\":\"\",\"ID\":\"pkg2\"}\n"
	reader := bytes.NewBufferString(jsonLines)
	census := NewReceiptCensus()
	if err := census.Parse(reader); err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	pkg, ok := census.Packages["pkg2"]
	if !ok {
		t.Fatalf("package not found")
	}
	if pkg.PackagePassed() == false {
		t.Fatalf("package expected to have passed")
	}
	testStatus, ok := pkg.Tests["TestBar"]
	if !ok {
		t.Fatalf("test not found")
	}
	if testStatus.Skipped == false {
		t.Fatalf("test should be marked skipped")
	}
}

// TestV1T155_1_ReceiptCensusTruncated verifies a test that starts but never completes is considered failing.
func TestV1T155_1_ReceiptCensusTruncated(t *testing.T) {
	jsonLines :=
		"{\"Time\":\"2026-12-22T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkg3\",\"Test\":\"TestTrunc\",\"ID\":\"3\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:01Z\",\"Action\":\"run\",\"Package\":\"pkg3\",\"Test\":\"SubTest1\",\"ID\":\"3.Sub1\"}\n"
	// Note: no pass or skip for TestTrunc else. Only run events.
	reader := bytes.NewBufferString(jsonLines)
	census := NewReceiptCensus()
	if err := census.Parse(reader); err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	pkg, ok := census.Packages["pkg3"]
	if !ok {
		t.Fatalf("package not found")
	}
	// Package should not be considered passed because TestTrunc not finished
	if pkg.PackagePassed() {
		t.Fatalf("package incorrectly marked as passed for truncated test")
	}
	trc, ok := pkg.Tests["TestTrunc"]
	if !ok {
		t.Fatalf("test record missing for truncated test")
	}
	if trc.RunCount == 0 || trc.Passed {
		t.Fatalf("truncated test should not be marked as passed")
	}
}

// TestV1T155_1_ReceiptCensusOnlyParentPass verifies that subtest failures do not affect parent pass.
func TestV1T155_1_ReceiptCensusOnlyParentPass(t *testing.T) {
	jsonLines :=
		"{\"Time\":\"2026-12-22T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkg4\",\"Test\":\"Parent\",\"ID\":\"4\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:01Z\",\"Action\":\"run\",\"Package\":\"pkg4\",\"Test\":\"SubFail\",\"ID\":\"4.Sub1\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:02Z\",\"Action\":\"fail\",\"Package\":\"pkg4\",\"Test\":\"SubFail\",\"ID\":\"4.Sub1\"}\n" +
			"{\"Time\":\"2026-12-22T00:00:03Z\",\"Action\":\"pass\",\"Package\":\"pkg4\",\"Test\":\"Parent\",\"ID\":\"4\"}\n" +
			"{\"Time\":\"2026-12-22T0\",\"Action\":\"pass\",\"Package\":\"pkg4\",\"Test\":\"\",\"ID\":\"pkg4\"}\n"
	reader := bytes.NewBufferString(jsonLines)
	census := NewReceiptCensus()
	if err := census.Parse(reader); err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	pkg, ok := census.Packages["pkg4"]
	if !ok {
		t.Fatalf("package not found")
	}
	// Expect parent test passed, subtest failed but still package passes because only parent considered
	if !pkg.PackagePassed() {
		t.Fatalf("package expected to have passed despite subtest failure")
	}
	parentStatus, ok := pkg.Tests["Parent"]
	if !ok || !parentStatus.Passed {
		t.Fatalf("parent test should be marked passed")
	}
}

// TestV1T155_1_ReceiptCensusFalsePositive tests package-level pass missing scenarios.
func TestV1T155_1_ReceiptCensusFalsePositive(t *testing.T) {
	tests := []struct {
		name       string
		pkg        string
		jsonLines  string
		shouldPass bool
	}{{
		name:       "no tests lastAction fail",
		pkg:        "pkgNoTestFail",
		jsonLines:  "{\"Time\":\"2021-01-01T00:00:00Z\",\"Action\":\"fail\",\"Package\":\"pkgNoTestFail\",\"Test\":\"\",\"ID\":\"pkgNoTestFail\"}\n",
		shouldPass: false,
	}, {
		name:       "no tests lastAction start",
		pkg:        "pkgNoTestStart",
		jsonLines:  "{\"Time\":\"2021-01-01T00:00:00Z\",\"Action\":\"start\",\"Package\":\"pkgNoTestStart\",\"Test\":\"\",\"ID\":\"pkgNoTestStart\"}\n",
		shouldPass: false,
	}, {
		name: "direct test passes missing package pass",
		pkg:  "pkgDirectMissing",
		jsonLines: "{\"Time\":\"2021-01-01T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkgDirectMissing\",\"Test\":\"Test1\",\"ID\":\"1\"}\n" +
			"{\"Time\":\"2021-01-01T00:00:01Z\",\"Action\":\"pass\",\"Package\":\"pkgDirectMissing\",\"Test\":\"Test1\",\"ID\":\"1\"}\n",
		shouldPass: false,
	}, {
		name: "direct test passes with package pass",
		pkg:  "pkgDirectFull",
		jsonLines: "{\"Time\":\"2021-01-01T00:00:00Z\",\"Action\":\"run\",\"Package\":\"pkgDirectFull\",\"Test\":\"Test1\",\"ID\":\"1\"}\n" +
			"{\"Time\":\"2021-01-01T00:00:01Z\",\"Action\":\"pass\",\"Package\":\"pkgDirectFull\",\"Test\":\"Test1\",\"ID\":\"1\"}\n" +
			"{\"Time\":\"2021-01-01T00:00:02Z\",\"Action\":\"pass\",\"Package\":\"pkgDirectFull\",\"Test\":\"\",\"ID\":\"pkgDirectFull\"}\n",
		shouldPass: true,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewBufferString(tt.jsonLines)
			census := NewReceiptCensus()
			if err := census.Parse(reader); err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			pkg, ok := census.Packages[tt.pkg]
			if !ok {
				t.Fatalf("package %s not found", tt.pkg)
			}
			passed := pkg.PackagePassed()
			if passed != tt.shouldPass {
				t.Fatalf("expected package pass %v, got %v", tt.shouldPass, passed)
			}
		})
	}
}

func TestPackagePassedTerminal(t *testing.T) {
	status := func(action string, test *TestStatus) *PackageStatus {
		return &PackageStatus{LastAction: action, Tests: map[string]*TestStatus{"TestX": test}}
	}
	passed := &TestStatus{Direct: true, Passed: true, RunCount: 1}
	for _, tc := range []struct {
		name string
		pkg  *PackageStatus
		want bool
	}{
		{"nil", nil, false},
		{"empty", &PackageStatus{}, false},
		{"started", &PackageStatus{LastAction: "start"}, false},
		{"output", &PackageStatus{LastAction: "output"}, false},
		{"failed", &PackageStatus{LastAction: "fail"}, false},
		{"truncated", status("start", passed), false},
		{"no package event", status("", passed), false},
		{"package failure", status("fail", passed), false},
		{"passed", status("pass", passed), true},
		{"no tests", &PackageStatus{LastAction: "pass"}, true},
		{"missing test", status("pass", nil), false},
		{"direct failure", status("pass", &TestStatus{Direct: true}), false},
		{"skip", status("pass", &TestStatus{Direct: true, Skipped: true}), true},
		{"indirect", status("pass", &TestStatus{}), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.pkg.PackagePassed(); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
