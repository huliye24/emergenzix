package ktb

import (
    "bytes"
    "context"
    "fmt"
    "io/ioutil"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
)

// Result holds the outcome of a KTB run.
// Added monitoring metadata for duration and timestamps.
type Result struct {
    RunID     string            `json:"run_id"`
    Commit    string            `json:"commit"`
    Commands  []string          `json:"commands"`
    ExitCodes map[string]int    `json:"exit_codes"`
    Log       string            `json:"log"`
    Artifacts []string          `json:"artifacts"`
    // Monitoring fields
    StartTime string            `json:"start_time"`
    EndTime   string            `json:"end_time"`
    Duration  string            `json:"duration"`
}

// RunBridge executes the supplied test commands in a packaged copy of the repo.
// It copies tracked files (excluding .env, .git directories, caches) to a temp
// directory, runs commands there, and returns structured execution results.
func RunBridge(ctx context.Context, taskID string, commit string, commands []string) (*Result, error) {
    // Generate a run ID using timestamp.
    runID := fmt.Sprintf("%s-%d", taskID, time.Now().UnixNano())

    // Record start time
    start := time.Now()

    // Create temp directory for copy.
    tmpDir, err := ioutil.TempDir("", "ktb-bridge-")
    if err != nil {
        return nil, fmt.Errorf("creating temp dir: %w", err)
    }
    // Package repository contents.
    gitCmd := exec.CommandContext(ctx, "git", "ls-files")
    gitCmd.Dir = "."
    out, err := gitCmd.Output()
    if err != nil {
        return nil, fmt.Errorf("git ls-files failed: %w", err)
    }
    files := strings.Fields(string(out))
    for _, f := range files {
        if strings.Contains(f, ".env") {
            continue
        }
        srcPath := f
        destPath := filepath.Join(tmpDir, f)
        if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
            return nil, fmt.Errorf("mkdir %s: %w", filepath.Dir(destPath), err)
        }
        data, err := ioutil.ReadFile(srcPath)
        if err != nil {
            return nil, fmt.Errorf("reading %s: %w", srcPath, err)
        }
        if err := ioutil.WriteFile(destPath, data, 0o644); err != nil {
            return nil, fmt.Errorf("writing %s: %w", destPath, err)
        }
    }

    exitCodes := make(map[string]int)
    var combinedLog bytes.Buffer

    for _, cmdStr := range commands {
        args := strings.Split(cmdStr, " ")
        cmdName := args[0]
        cmdArgs := args[1:]
        cmd := exec.CommandContext(ctx, cmdName, cmdArgs...)
        cmd.Dir = tmpDir
        var outBuf, errBuf bytes.Buffer
        cmd.Stdout = &outBuf
        cmd.Stderr = &errBuf
        err := cmd.Run()
        exitCode := 0
        if err != nil {
            if ee, ok := err.(*exec.ExitError); ok {
                exitCode = ee.ExitCode()
            } else {
                exitCode = -1
            }
        }
        exitCodes[cmdStr] = exitCode
        combinedLog.WriteString(fmt.Sprintf("--- Command: %s ---\n", cmdStr))
        combinedLog.Write(outBuf.Bytes())
        combinedLog.Write(errBuf.Bytes())
    }

    // Record end time
    end := time.Now()
    duration := end.Sub(start)

    logPath := filepath.Join(tmpDir, "artifact_log.txt")
    if err := ioutil.WriteFile(logPath, combinedLog.Bytes(), 0o644); err != nil {
        return nil, fmt.Errorf("writing log: %w", err)
    }

    // Generate monitor report Markdown
    reportPath := filepath.Join(tmpDir, fmt.Sprintf("monitor-%s.md", runID))
    var report bytes.Buffer
    report.WriteString("# Monitor Report\n\n")
    report.WriteString(fmt.Sprintf("Run ID: %s\n", runID))
    report.WriteString(fmt.Sprintf("Task ID: %s\n", taskID))
    report.WriteString(fmt.Sprintf("Commit: %s\n", commit))
    report.WriteString(fmt.Sprintf("Start Time: %s\n", start.Format(time.RFC3339Nano)))
    report.WriteString(fmt.Sprintf("End Time: %s\n", end.Format(time.RFC3339Nano)))
    report.WriteString(fmt.Sprintf("Duration: %s\n", duration))
    report.WriteString("\nCommands and exit codes:\n")
    for cmd, code := range exitCodes {
        report.WriteString(fmt.Sprintf("- %s: %d\n", cmd, code))
    }
    if err := ioutil.WriteFile(reportPath, report.Bytes(), 0o644); err != nil {
        return nil, fmt.Errorf("writing monitor report: %w", err)
    }

    res := &Result{
        RunID:     runID,
        Commit:    commit,
        Commands:  commands,
        ExitCodes: exitCodes,
        Log:       combinedLog.String(),
        Artifacts: []string{logPath, reportPath},
        StartTime: start.Format(time.RFC3339Nano),
        EndTime:   end.Format(time.RFC3339Nano),
        Duration:  duration.String(),
    }
    return res, nil
}
