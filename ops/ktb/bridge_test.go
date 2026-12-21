package ktb

import (
    "bytes"
    "context"
    "os"
    "path/filepath"
    "testing"
)

func TestRunBridge_SimpleCommands(t *testing.T) {
    ctx := context.Background()
    taskID := "task1"
    commit := "abc"
    commands := []string{"echo hi", "echo lo"}

    res, err := RunBridge(ctx, taskID, commit, commands)
    if err != nil {
        t.Fatalf("RunBridge returned error: %v", err)
    }
    if len(res.ExitCodes) != len(commands) {
        t.Fatalf("expected %d exit codes, got %d", len(commands), len(res.ExitCodes))
    }
    for _, cmd := range commands {
        if exit, ok := res.ExitCodes[cmd]; !ok || exit != 0 {
            t.Errorf("command %s exit code expected 0, got %d", cmd, exit)
        }
    }
    // Check that artifact log contains outputs
    if !bytes.Contains([]byte(res.Log), []byte("hi")) || !bytes.Contains([]byte(res.Log), []byte("lo")) {
        t.Errorf("log does not contain expected outputs: %s", res.Log)
    }
    // Verify artifact file exists
    if len(res.Artifacts) != 2 {
        t.Fatalf("expected 2 artifacts, got %d", len(res.Artifacts))
    }
    if _, err := os.Stat(res.Artifacts[0]); err != nil {
        t.Errorf("artifact file does not exist: %v", err)
    }
    // Clean up artifact file and dir
    dir := filepath.Dir(res.Artifacts[0])
    os.RemoveAll(dir)
}
