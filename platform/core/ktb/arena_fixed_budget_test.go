package ktb

import (
	"bytes"
	"os"
	"testing"
)

func TestArenaRivalBudget(t *testing.T) {
	// Ensure the test files exist before invoking go test.
	srcPath := "../../../research/game/arena/fixed_budget.go"
	testPath := "../../../research/game/arena/fixed_budget_test.go"
	if err := checkFileExists(srcPath); err != nil {
		t.Fatalf("source file missing: %v", err)
	}
	if err := checkFileExists(testPath); err != nil {
		t.Fatalf("test file missing: %v", err)
	}

	cmd := exec.Command("go", "test", "-count=1", srcPath, testPath)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("go test failed: %v\nOutput:\n%s", err, buf.String())
	}
}

func checkFileExists(path string) error {
	_, err := os.Stat(path)
	return err
}
