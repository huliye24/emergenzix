package strategy

import "testing"

func TestSwitchSuccess(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    if err := gm.Switch("writerB", 1); err != nil {
        t.Fatalf("expected switch to succeed, got %v", err)
    }
    if gm.CurrentWriter() != "writerB" {
        t.Fatalf("writer not updated, got %s", gm.CurrentWriter())
    }
}

func TestSwitchFailsWithPendingOrders(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    gm.SetPendingOrders(1)
    if err := gm.Switch("writerB", 1); err == nil {
        t.Fatal("expected error due to pending orders but got none")
    }
}

func TestSwitchFailsWithStaleCursor(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    if err := gm.Switch("writerB", 1); err != nil {
        t.Fatalf("first switch should succeed: %v", err)
    }
    if err := gm.Switch("writerC", 1); err == nil { // same cursor
        t.Fatal("expected error due to stale cursor but got none")
    }
}

func TestRollbackRestoresWriter(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    if err := gm.Switch("writerB", 1); err != nil {
        t.Fatalf("switch failed: %v", err)
    }
    if err := gm.Rollback("writerA"); err != nil {
        t.Fatalf("rollback failed: %v", err)
    }
    if gm.CurrentWriter() != "writerA" {
        t.Fatalf("rollback did not restore writer, got %s", gm.CurrentWriter())
    }
}

func TestDuplicateWriterError(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    if err := gm.Switch("writerA", 1); err == nil {
        t.Fatal("expected duplicate writer error but got none")
    }
}

func TestLostPositionPreventsSwitch(t *testing.T) {
    gm := NewGameMasterRotation("writerA")
    gm.SetProtection(true)
    gm.SetPositionOpen(true)
    if err := gm.Switch("writerB", 1); err == nil {
        t.Fatal("expected error due to open position but got none")
    }
}

