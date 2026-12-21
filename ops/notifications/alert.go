package notifications

import (
    "encoding/json"
    "fmt"
    "log"
    "os"
    "time"
)

// Transport defines a channel that can send messages.
// Implementations may push to WeChat, email, SMS, etc.
// The Transport should not reveal secrets. Config is driven by environment variables.
// Not used in tests except for dummy implementations.

type Transport interface {
    Send(channel string, message string) error
}

// Notifier attempts to send a message via the primary transport.
// On error it records a durable alert artifact to the outboxPath file
// and optionally falls back to a secondary transport.
// The outboxPath is configurable via environment variable ALERT_OUTBOX_PATH
// or can be provided directly.
// The Notifier does not expose any credentials and only logs errors.

type Notifier struct {
    primary   Transport
    fallback  Transport
    outboxMgr *outboxManager
}

// NewNotifier constructs a Notifier with the given transports and outbox path.
// If outboxPath is empty, look up ALERT_OUTBOX_PATH env var.
func NewNotifier(primary, fallback Transport, outboxPath string) (*Notifier, error) {
    if primary == nil {
        return nil, fmt.Errorf("primary transport is required")
    }
    if outboxPath == "" {
        outboxPath = os.Getenv("ALERT_OUTBOX_PATH")
        if outboxPath == "" {
            // default to current working directory
            cwd, err := os.Getwd()
            if err != nil {
                return nil, err
            }
            outboxPath = cwd + string(os.PathSeparator) + "alert_outbox.log"
        }
    }
    om := &outboxManager{path: outboxPath}
    return &Notifier{primary: primary, fallback: fallback, outboxMgr: om}, nil
}

// Notify attempts to send an alert via the primary transport.
// If it fails, writes an entry to the outbox and
// optionally uses the fallback transport. An error from the primary
// is always returned regardless of fallback outcome.
func (n *Notifier) Notify(channel, message string) error {
    err := n.primary.Send(channel, message)
    if err == nil {
        return nil
    }
    // Persist failure to outbox
    pErr := n.outboxMgr.persist(channel, message, err)
    if pErr != nil {
        log.Printf("failed to persist alert to outbox: %v", pErr)
    }
    // Attempt fallback if configured
    if n.fallback != nil {
        if fErr := n.fallback.Send(channel, message); fErr != nil {
            log.Printf("fallback transport failed: %v", fErr)
        }
    }
    return err
}

// outboxManager handles durable persistence of alert failures.
// It appends JSON lines to a log file.

type outboxManager struct {
    path string
}

// entry records minimal information for a failed alert.
// Error string is captured but truncated if too long.
type entry struct {
    Timestamp string `json:"timestamp"`
    Channel   string `json:"channel"`
    Message   string `json:"message"`
    Error     string `json:"error"`
}

func (om *outboxManager) persist(channel, message string, err error) error {
    ent := entry{
        Timestamp: time.Now().UTC().Format(time.RFC3339),
        Channel:   channel,
        Message:   message,
        Error:     err.Error(),
    }
    b, e := json.Marshal(ent)
    if e != nil {
        return e
    }
    f, e := os.OpenFile(om.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
    if e != nil {
        return e
    }
    defer f.Close()
    if _, e := f.Write(b); e != nil {
        return e
    }
    if _, e := f.Write([]byte("\n")); e != nil {
        return e
    }
    return nil
}

// FallbackNotifier implements a simple Transport that logs to the standard logger.
// It does not send actual messages and is safe for unit tests.
// It intentionally does not expose any secrets.

type FallbackNotifier struct{}

func (fn *FallbackNotifier) Send(channel string, message string) error {
    log.Printf("[fallback %s] %s", channel, message)
    return nil
}

// NewFallbackNotifier constructs a new FallbackNotifier.
func NewFallbackNotifier() *FallbackNotifier {
    return &FallbackNotifier{}
}

// DummyTransport is a test helper that can succeed or fail based on the fail flag.
// It is only used in tests.
// In production, replace with real implementations.

type DummyTransport struct {
    fail bool
}

// NewDummyTransport creates a DummyTransport.
func NewDummyTransport(fail bool) *DummyTransport {
    return &DummyTransport{fail: fail}
}

func (dt *DummyTransport) Send(channel string, message string) error {
    if dt.fail {
        return fmt.Errorf("dummy transport failed")
    }
    return nil
}

