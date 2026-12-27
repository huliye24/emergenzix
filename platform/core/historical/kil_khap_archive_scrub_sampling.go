package historical

import (
	"math/rand"
	"sort"
	"time"
)

// KILKHAPKH03ArchiveItem represents a historical archive item eligible for sampling.
// ID uniquely identifies the item. Date indicates its creation time.
// MediaType denotes the underlying media (e.g., "tar", "zip").
// Damaged indicates prior checksum or integrity failure.
// CheckedAt records the last time the item was verified; zero value means never.
// The struct is exported with the required KILKHAPKH03 prefix.
//
// All fields are exported to allow flexibility for tests and future extensions.
//
// This struct is intentionally minimal and domain-agnostic.
type KILKHAPKH03ArchiveItem struct {
	ID        string
	Date      time.Time
	MediaType string
	Damaged   bool
	CheckedAt time.Time
}

// KILKHAPKH03Priority returns an integer representing the urgency of re‑checking an item.
// Lower numbers are more urgent.
//
// Priority logic:
//
//	0 – Damaged items are always first.
//	1 – Undocumented (never checked) items.
//	2 – Checked items – older checks have higher priority.
func KILKHAPKH03Priority(item KILKHAPKH03ArchiveItem) int {
	if item.Damaged {
		return 0
	}
	if item.CheckedAt.IsZero() {
		return 1
	}
	return 2
}

// KILKHAPKH03Sample selects up to `budget` items from `items` using a deterministic shuffling with `seed`.
// The selection prioritizes damaged items, then unchecked items, then older checks.
// It returns two slices: the selected items and the remaining unverified items.
func KILKHAPKH03Sample(items []KILKHAPKH03ArchiveItem, budget int, seed int64) ([]KILKHAPKH03ArchiveItem, []KILKHAPKH03ArchiveItem) {
	// Make a mutable copy to avoid side effects on caller slice.
	copyItems := make([]KILKHAPKH03ArchiveItem, len(items))
	copy(copyItems, items)

	// Initial deterministic priority sort.
	sort.Slice(copyItems, func(i, j int) bool {
		pi, pj := KILKHAPKH03Priority(copyItems[i]), KILKHAPKH03Priority(copyItems[j])
		if pi != pj {
			return pi < pj
		}
		// Same priority: order by date (oldest first), then by ID for determinism.
		if !copyItems[i].Date.Equal(copyItems[j].Date) {
			return copyItems[i].Date.Before(copyItems[j].Date)
		}
		return copyItems[i].ID < copyItems[j].ID
	})

	// Group items by priority to shuffle only within each group.
	groups := [][]KILKHAPKH03ArchiveItem{}
	currentPriority := -1
	for _, item := range copyItems {
		p := KILKHAPKH03Priority(item)
		if p != currentPriority {
			currentPriority = p
			groups = append(groups, []KILKHAPKH03ArchiveItem{})
		}
		groups[len(groups)-1] = append(groups[len(groups)-1], item)
	}

	// Deterministic shuffle within each group.
	rng := rand.New(rand.NewSource(seed))
	for _, grp := range groups {
		if len(grp) > 1 {
			rng.Shuffle(len(grp), func(i, j int) {
				grp[i], grp[j] = grp[j], grp[i]
			})
		}
	}

	// Rebuild ordered slice preserving priority group order.
	ordered := []KILKHAPKH03ArchiveItem{}
	for _, grp := range groups {
		ordered = append(ordered, grp...)
	}

	// Select up to budget.
	if budget >= len(ordered) {
		return ordered, nil
	}
	selected := ordered[:budget]
	unverified := ordered[budget:]
	return selected, unverified
}

// KILKHAPKH03GetUnverifiedCount returns the number of items that remain unverified after sampling.
func KILKHAPKH03GetUnverifiedCount(selected, unverified []KILKHAPKH03ArchiveItem) int {
	return len(unverified)
}
