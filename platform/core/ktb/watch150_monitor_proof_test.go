package ktb

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestVerifyReceipts(t *testing.T) {
	instruments := []string{"ONE", "TWO", "THREE", "NONE", "PARTIAL"}
	receipts := []TypedReceipt{
		// ONE - complete set with exit intent transaction
		CloseSignalReceipt{instr: "ONE", closed: true},
		PositionReceipt{instr: "ONE", side: domain.Long, qty: 10},
		TxReceipt{instr: "ONE", side: domain.Flat, executed: true},
		MonitoringReceipt{instr: "ONE", data: "ok"},
		// TWO - missing close signal
		PositionReceipt{instr: "TWO", side: domain.Short, qty: 5},
		TxReceipt{instr: "TWO", side: domain.Flat, executed: true},
		MonitoringReceipt{instr: "TWO", data: "ok"},
		// THREE - missing monitoring
		CloseSignalReceipt{instr: "THREE", closed: true},
		PositionReceipt{instr: "THREE", side: domain.Long, qty: 3},
		TxReceipt{instr: "THREE", side: domain.Flat, executed: true},
		// PARTIAL - transaction without exit intent
		CloseSignalReceipt{instr: "PARTIAL", closed: true},
		PositionReceipt{instr: "PARTIAL", side: domain.Long, qty: 2},
		TxReceipt{instr: "PARTIAL", side: domain.Long, executed: true},
		MonitoringReceipt{instr: "PARTIAL", data: "ok"},
	}

	out := VerifyReceipts(instruments, receipts)

	if res, ok := out["ONE"]; !ok || res.Status != "connected" {
		t.Fatalf("expected ONE connected, got %+v", res)
	}
	if res, ok := out["TWO"]; !ok || res.Status != "unknown" {
		t.Fatalf("expected TWO unknown, got %+v", res)
	}
	if res, ok := out["THREE"]; !ok || res.Status != "unknown" {
		t.Fatalf("expected THREE unknown, got %+v", res)
	}
	if res, ok := out["NONE"]; !ok || res.Status != "not connected" {
		t.Fatalf("expected NONE not connected, got %+v", res)
	}
	if res, ok := out["PARTIAL"]; !ok || res.Status != "unknown" {
		t.Fatalf("expected PARTIAL unknown, got %+v", res)
	}
}
