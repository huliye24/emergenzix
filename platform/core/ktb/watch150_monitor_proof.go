package ktb

import "github.com/huliye24/emergenzix/platform/core/domain"

// TypedReceipt represents an input payload used by the monitor proof.
// Tests provide synthetic fixtures; production code never uses this type.
// The read side is deliberately simple to keep the crate lightweight.
type TypedReceipt interface {
	Instrument() string
	// ReceiptKind returns a string identifying the kind of input.
	// Expected values are the constants below.
	ReceiptKind() string
}

// Constants for receipt kinds.
const (
	KindCloseSignal = "close_signal"
	KindPosition    = "position"
	KindTx          = "transaction"
	KindMonitoring  = "monitoring"
)

// CloseSignalReceipt represents a closure signal for an instrument.
// The boolean indicates whether a close signal has been issued.
type CloseSignalReceipt struct {
	instr  string
	closed bool
}

func (c CloseSignalReceipt) Instrument() string  { return c.instr }
func (c CloseSignalReceipt) ReceiptKind() string { return KindCloseSignal }

// PositionReceipt represents an actual position for an instrument.
// For the proof only the existence matters.
type PositionReceipt struct {
	instr string
	side  domain.Side
	qty   float64
}

func (p PositionReceipt) Instrument() string  { return p.instr }
func (p PositionReceipt) ReceiptKind() string { return KindPosition }

// TxReceipt represents a transaction record.
// The bool indicates whether the transaction has an exit intent.
// In this simplified implementation exit intent is represented by
// side == domain.Flat. A true execution without an exit intent
// causes the result to be considered incomplete.
// The tests will set side to Flat only when the transaction
// is an exit. Otherwise the proof marks the instrument incomplete.

type TxReceipt struct {
	instr    string
	side     domain.Side
	executed bool
}

func (t TxReceipt) Instrument() string  { return t.instr }
func (t TxReceipt) ReceiptKind() string { return KindTx }

// MonitoringReceipt represents a monitoring path input.
// The actual monitoring data is irrelevant for the proof.
// It merely signals that monitoring input exists.

type MonitoringReceipt struct {
	instr string
	data  string
}

func (m MonitoringReceipt) Instrument() string  { return m.instr }
func (m MonitoringReceipt) ReceiptKind() string { return KindMonitoring }

// ProofOutcome holds the derived status for an instrument.
// Status may be "connected", "unknown", or "not connected".
// Reason provides an explanation if status is not "connected".
// The struct is intentionally minimal.
type ProofOutcome struct {
	Status string
	Reason string
}

// VerifyReceipts processes a list of TypedReceipts and returns a map
// from instrument symbol to ProofOutcome. The rules implemented are:
//  1. If no receipt is provided for an instrument, status is "not connected".
//  2. For instruments that have at least one of each required receipt kind
//     (close_signal, position, transaction, monitoring) the status is
//     "connected".
//  3. If any required receipt kind is missing, status is "unknown" with a
//     brief reason explaining the missing type.
//  4. Transaction receipts (KindTx) that do not represent an exit intent
//     (side != domain.Flat) cause status "unknown" with reason
//     "partial transaction without exit intent".
func VerifyReceipts(instruments []string, receipts []TypedReceipt) map[string]ProofOutcome {
	// Build a mapping from instrument to kind presence and transaction behaviors.
	type tmpl struct {
		received map[string]bool
		txConf   *bool // nil if no tx, true if exit intent, false for non-exit
	}
	m := make(map[string]*tmpl)
	for _, instr := range instruments {
		m[instr] = &tmpl{received: make(map[string]bool)}
	}
	// Process receipts
	for _, r := range receipts {
		instr := r.Instrument()
		t, ok := m[instr]
		if !ok {
			// ignore receipts for instruments we are not checking
			continue
		}
		t.received[r.ReceiptKind()] = true
		if r.ReceiptKind() == KindTx {
			// Determine exit intent: side == domain.Flat indicates an exit
			if tx, ok := r.(TxReceipt); ok {
				isExit := tx.side == domain.Flat
				if t.txConf == nil {
					t.txConf = new(bool)
				}
				*t.txConf = isExit
			}
		}
	}
	// Determine outcomes
	out := make(map[string]ProofOutcome)
	required := []string{KindCloseSignal, KindPosition, KindTx, KindMonitoring}
	for instr, data := range m {
		// If the instrument received absolutely no receipts, not connected
		if len(data.received) == 0 {
			out[instr] = ProofOutcome{Status: "not connected", Reason: "no receipts"}
			continue
		}
		// Check for missing receipt kinds
		missing := []string{}
		for _, k := range required {
			if !data.received[k] {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			out[instr] = ProofOutcome{Status: "unknown", Reason: "missing " + joinKinds(missing)}
			continue
		}
		// Transaction exit intent check
		if data.txConf != nil && !*data.txConf {
			out[instr] = ProofOutcome{Status: "unknown", Reason: "partial transaction without exit intent"}
			continue
		}
		// All good
		out[instr] = ProofOutcome{Status: "connected", Reason: ""}
	}
	return out
}

func joinKinds(arr []string) string {
	if len(arr) == 0 {
		return ""
	}
	if len(arr) == 1 {
		return arr[0]
	}
	s := ""
	for i, v := range arr {
		if i > 0 && i == len(arr)-1 {
			s += " and " + v
		} else if i > 0 {
			s += ", " + v
		} else {
			s += v
		}
	}
	return s
}
