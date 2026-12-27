package historical

import (
	"testing"
	"time"
)

// helper to create an ArchiveItem with given parameters.
func kilkhapkh03NewItem(id string, damaged bool, checked bool, date time.Time) KILKHAPKH03ArchiveItem {
	var checkedAt time.Time
	if checked {
		checkedAt = date
	}
	return KILKHAPKH03ArchiveItem{
		ID:        id,
		Date:      date,
		MediaType: "zip",
		Damaged:   damaged,
		CheckedAt: checkedAt,
	}
}

func TestKILKHAPKH03PriorityDamagedFirst(t *testing.T) {
	// two items, one damaged
	items := []KILKHAPKH03ArchiveItem{
		kilkhapkh03NewItem("A", false, false, time.Unix(1000, 0)),
		kilkhapkh03NewItem("B", true, false, time.Unix(2000, 0)),
	}
	selected, _ := KILKHAPKH03Sample(items, 1, 42)
	if len(selected) != 1 {
		t.Fatalf("expected 1 selected, got %d", len(selected))
	}
	if selected[0].ID != "B" {
		t.Fatalf("expected damaged item B to be selected, got %s", selected[0].ID)
	}
}

func TestKILKHAPKH03DeterministicSelection(t *testing.T) {
	// three items all unchecked
	items := []KILKHAPKH03ArchiveItem{
		kilkhapkh03NewItem("A", false, false, time.Unix(3000, 0)),
		kilkhapkh03NewItem("B", false, false, time.Unix(2000, 0)),
		kilkhapkh03NewItem("C", false, false, time.Unix(1000, 0)),
	}
	sel1, _ := KILKHAPKH03Sample(items, 2, 123)
	sel2, _ := KILKHAPKH03Sample(items, 2, 123)
	if len(sel1) != len(sel2) {
		t.Fatalf("sample size mismatch")
	}
	for i := range sel1 {
		if sel1[i].ID != sel2[i].ID {
			t.Fatalf("selection differs between runs: %s vs %s", sel1[i].ID, sel2[i].ID)
		}
	}
}

func TestKILKHAPKH03BudgetLimit(t *testing.T) {
	items := []KILKHAPKH03ArchiveItem{
		kilkhapkh03NewItem("A", false, false, time.Unix(1, 0)),
		kilkhapkh03NewItem("B", false, false, time.Unix(2, 0)),
		kilkhapkh03NewItem("C", false, false, time.Unix(3, 0)),
	}
	selected, unverified := KILKHAPKH03Sample(items, 2, 7)
	if len(selected) != 2 || len(unverified) != 1 {
		t.Fatalf("expected 2 selected, 1 unverified, got %d selected, %d unverified", len(selected), len(unverified))
	}
}

func TestKILKHAPKH03UnverifiedReturn(t *testing.T) {
	items := []KILKHAPKH03ArchiveItem{
		kilkhapkh03NewItem("A", false, false, time.Unix(1, 0)),
		kilkhapkh03NewItem("B", false, false, time.Unix(2, 0)),
	}
	_, unverified := KILKHAPKH03Sample(items, 1, 9)
	if len(unverified) != 1 {
		t.Fatalf("expected 1 unverified, got %d", len(unverified))
	}
}
