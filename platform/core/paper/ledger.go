package paper

// LedgerEntry records a significant event.
// Type can be "FILL", "REJECT", "HALT".
// Info contains a short human readable message.
// Data map not used currently but reserved for future.

type LedgerEntry struct {
    Type string
    Info string
    Data map[string]interface{}
}
