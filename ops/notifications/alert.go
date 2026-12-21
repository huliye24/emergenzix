package notifications

import (
    "fmt"
    "log"
)

// Notifier defines an interface for sending alerts.
// Implementations may send notifications via different channels (WeChat, email, etc.).
// The fallback notifier logs the message and optionally triggers a secondary channel.
// This simple implementation logs to the standard logger.
// The purpose of this file is to provide a minimal, test‑friendly fallback
// in environments where the primary WeChat notifier might be unavailable.

type Notifier interface {
    // Notify sends a message. The channel argument indicates the primary channel.
    // If the primary fails, the implementation should fallback.
    Notify(channel string, message string) error
}

// FallbackNotifier implements a simple Notify that writes to the log.
// It returns nil to indicate that a notification was sent (logged).
// It accepts a channel name but does not actually use it.
// In real deployments, this would forward to email or SMS.
// The type exists solely to satisfy the Notifier interface for unit tests.

type FallbackNotifier struct{}

func (fn *FallbackNotifier) Notify(channel string, message string) error {
    log.Printf("[fallback %s] %s", channel, message)
    fmt.Printf("[fallback %s] %s\n", channel, message)
    return nil
}

// NewFallbackNotifier constructs a new FallbackNotifier.
func NewFallbackNotifier() *FallbackNotifier {
    return &FallbackNotifier{}
}
