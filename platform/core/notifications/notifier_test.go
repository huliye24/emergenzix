package notifications

import (
    "encoding/json"
    "os"
    "strings"
    "testing"
)

// testEntry mirrors the private entry struct for decoding.
type testEntry struct {
    Timestamp string `json:"timestamp"`
    Channel   string `json:"channel"`
    Message   string `json:"message"`
    Error     string `json:"error"`
}

func TestNotifierSuccess(t *testing.T) {
    tempDir := t.TempDir()
    outbox := tempDir + "/outbox.log"
    os.Setenv("ALERT_OUTBOX_PATH", outbox)
    defer os.Unsetenv("ALERT_OUTBOX_PATH")

    primary := NewDummyTransport(false)
    fallback := NewFallbackNotifier()
    n, err := NewNotifier(primary, fallback, "")
    if err != nil {
        t.Fatalf("NewNotifier error: %v", err)
    }

    err = n.Notify("testChannel", "This is a test message")
    if err != nil {
        t.Fatalf("Notify returned error on success: %v", err)
    }
    if _, err := os.Stat(outbox); !os.IsNotExist(err) {
        t.Fatalf("outbox file should not exist on success")
    }
}

func TestNotifierPrimaryFailure(t *testing.T) {
    tempDir := t.TempDir()
    outbox := tempDir + "/outbox.log"
    os.Setenv("ALERT_OUTBOX_PATH", outbox)
    defer os.Unsetenv("ALERT_OUTBOX_PATH")

    primary := NewDummyTransport(true)
    fallback := NewFallbackNotifier()
    n, err := NewNotifier(primary, fallback, "")
    if err != nil {
        t.Fatalf("NewNotifier error: %v", err)
    }

    err = n.Notify("failChannel", "Failure test message")
    if err == nil {
        t.Fatalf("expected error from primary failure, got nil")
    }
    data, err := os.ReadFile(outbox)
    if err != nil {
        t.Fatalf("failed to read outbox: %v", err)
    }
    lines := strings.Split(strings.TrimSpace(string(data)), "\n")
    if len(lines) == 0 {
        t.Fatalf("outbox is empty")
    }
    var ent testEntry
    if err := json.Unmarshal([]byte(lines[0]), &ent); err != nil {
        t.Fatalf("failed to unmarshal JSON: %v", err)
    }
    if ent.Channel != "failChannel" || ent.Message != "Failure test message" {
        t.Fatalf("outbox entry mismatch: %+v", ent)
    }
}
