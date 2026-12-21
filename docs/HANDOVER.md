# Host Handover

This file outlines the fallback notification strategy used when primary alerts (e.g., via WeChat) fail.

- The primary notifier is expected to be a WeChat webhook or similar service.
- When the primary call errors, this package logs the incident and can be extended to send a secondary alert.
- The fallback implementation is intentionally lightweight and safe to run in restricted environments.

For further details refer to the `notifications` package.
