package historical

import "testing"

func TestME15AuditTransfer_Success(t *testing.T) {
	res := ME15AuditTransfer(ME15TransferAuditInput{
		SrcSymbol:       "BTC",
		DstSymbol:       "ETH",
		SameBaseline:    true,
		SameCost:        true,
		EvidenceMatches: true,
	})
	if !res.Transferable {
		t.Fatalf("expected transfer to be transferable, got reason: %s", res.Reason)
	}
}

func TestME15AuditTransfer_SameAsset(t *testing.T) {
	res := ME15AuditTransfer(ME15TransferAuditInput{
		SrcSymbol:       "BTC",
		DstSymbol:       "BTC",
		SameBaseline:    true,
		SameCost:        true,
		EvidenceMatches: true,
	})
	if res.Transferable {
		t.Fatalf("expected transfer not transferable due to same asset")
	}
	if res.Reason != "source and target are the same asset" {
		t.Fatalf("unexpected reason: %s", res.Reason)
	}
}

func TestME15AuditTransfer_BaselineMismatch(t *testing.T) {
	res := ME15AuditTransfer(ME15TransferAuditInput{
		SrcSymbol:       "BTC",
		DstSymbol:       "ETH",
		SameBaseline:    false,
		SameCost:        true,
		EvidenceMatches: true,
	})
	if res.Transferable {
		t.Fatalf("expected transfer not transferable due to baseline mismatch")
	}
	if res.Reason != "baseline mismatch" {
		t.Fatalf("unexpected reason: %s", res.Reason)
	}
}

func TestME15AuditTransfer_CostMismatch(t *testing.T) {
	res := ME15AuditTransfer(ME15TransferAuditInput{
		SrcSymbol:       "BTC",
		DstSymbol:       "ETH",
		SameBaseline:    true,
		SameCost:        false,
		EvidenceMatches: true,
	})
	if res.Transferable {
		t.Fatalf("expected transfer not transferable due to cost mismatch")
	}
	if res.Reason != "cost/cost‑metric mismatch" {
		t.Fatalf("unexpected reason: %s", res.Reason)
	}
}

func TestME15AuditTransfer_EvidenceMismatch(t *testing.T) {
	res := ME15AuditTransfer(ME15TransferAuditInput{
		SrcSymbol:       "BTC",
		DstSymbol:       "ETH",
		SameBaseline:    true,
		SameCost:        true,
		EvidenceMatches: false,
	})
	if res.Transferable {
		t.Fatalf("expected transfer not transferable due to evidence mismatch")
	}
	if res.Reason != "evidence mismatch for target validation" {
		t.Fatalf("unexpected reason: %s", res.Reason)
	}
}
