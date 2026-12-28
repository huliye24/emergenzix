package historical

// TransferAuditInput defines the conditions needed to evaluate cross‑asset transfer.
// Only the assessed properties are considered – all other contextual data
// (e.g. timestamps, versions, hashes) is assumed to be validated upstream.
//
// The fields are purposely minimal to keep the unit tests simple while
// exercising the required logic of the task.
//
//   SrcSymbol, DstSymbol
//       Identifiers of the training and target assets.  They must differ;
//       otherwise the strategy cannot be considered transferable.
//   SameBaseline
//       Indicates that the underlying strategy baseline – e.g. the
//       market‑moment baseline – is identical between source and target.
//   SameCost
//       Indicates that the cost metrics (transaction cost or slippage)
//       used during evaluation are comparable.
//   EvidenceMatches
//       Simple boolean that checks if the frozen evidence of the
//       source matches the evidence required for the target.  In a
//       production system this would compare hashes.
//
// If any condition is false the transfer is considered non‑transferable.
// A human‑readable reason is provided to aid diagnostics.
//
// The design mirrors the acceptance expectations: deterministic, non‑mutable
// inputs that can be created cheaply in a test harness.

type ME15TransferAuditInput struct {
	SrcSymbol       string
	DstSymbol       string
	SameBaseline    bool
	SameCost        bool
	EvidenceMatches bool
}

// TransferAuditResult expresses whether the audited transfer is
// considered transferable.  The Reason field holds a concise
// diagnostic message; it is empty when the transfer is accepted.
//
// The function is pure – it does not mutate the input and does not
// perform any I/O.
//
// Example usage:
//
//	res := AuditTransfer(TransferAuditInput{
//	    SrcSymbol:       "BTC",
//	    DstSymbol:       "ETH",
//	    SameBaseline:    true,
//	    SameCost:        true,
//	    EvidenceMatches: true,
//	})
//	// res.Transferable == true
//
// The function intentionally returns only the TransferAuditResult
// without an error; the rules are deterministic and exhaustive.
func ME15AuditTransfer(in ME15TransferAuditInput) ME15TransferAuditResult {
	if in.SrcSymbol == "" || in.DstSymbol == "" {
		return ME15TransferAuditResult{
			Transferable: false,
			Reason:       "missing symbol specification",
		}
	}
	if in.SrcSymbol == in.DstSymbol {
		return ME15TransferAuditResult{
			Transferable: false,
			Reason:       "source and target are the same asset",
		}
	}
	if !in.SameBaseline {
		return ME15TransferAuditResult{
			Transferable: false,
			Reason:       "baseline mismatch",
		}
	}
	if !in.SameCost {
		return ME15TransferAuditResult{
			Transferable: false,
			Reason:       "cost/cost‑metric mismatch",
		}
	}
	if !in.EvidenceMatches {
		return ME15TransferAuditResult{
			Transferable: false,
			Reason:       "evidence mismatch for target validation",
		}
	}
	return ME15TransferAuditResult{Transferable: true}
}

// TransferAuditResult holds the result of the audit.
// The struct is intentionally simple to aid JSON serialisation and
// potential future logging.
//
// In the future a more elaborate structure could record which
// property caused the failure; for now the Reason string serves that
// purpose.
//
// This type is exported because unit tests and downstream code may
// need to inspect its fields.

type ME15TransferAuditResult struct {
	Transferable bool
	Reason       string
}
