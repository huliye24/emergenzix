package ktb

import (
    "bytes"
    "context"
    "os"
    "path/filepath"
    "testing"
)

func TestRunBridge_MonitorReport(t *testing.T) {
    ctx := context.Background()
    taskID := "monitor-test"
    commit := "def"
    commands := []string{"echo hi", "echo lo"}

    res, err := RunBridge(ctx, taskID, commit, commands)
    if err != nil {
        t.Fatalf("RunBridge returned error: %v", err)
    }
    if len(res.Artifacts) < 2 {
        t.Fatalf("expected at least 2 artifacts, got %d", len(res.Artifacts))
    }
    var reportPath string
    for _, a := range res.Artifacts {
        if filepath.Ext(a) == ".md" {
            reportPath = a
            break
        }
    }
    if reportPath == "" {
        t.Fatalf("monitor report not found in artifacts")
    }
    data, err := os.ReadFile(reportPath)
    if err != nil {
        t.Fatalf("reading report: %v", err)
    }
    content := string(data)
    if !bytes.Contains(data, []byte(res.RunID)) {
        t.Errorf("report missing runID")
    }
    if !bytes.Contains(data, []byte(taskID)) {
        t.Errorf("report missing taskID")
    }
    if !bytes.Contains(data, []byte(commit)) {
        t.Errorf("report missing commit")
    }
    if !bytes.Contains(data, []byte("Start Time:")) || !bytes.Contains(data, []byte("End Time:")) {
        t.Errorf("report missing timestamps")
    }
    if !bytes.Contains(data, []byte("Duration:")) {
        t.Errorf("report missing duration")
    }
    // cleanup
    dir := filepath.Dir(res.Artifacts[0])
    os.RemoveAll(dir)
}
