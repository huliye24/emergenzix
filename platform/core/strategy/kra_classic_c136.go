package strategy

// BuildMidlineSegments splits a target quantity into a series of midline order
// segments.  It repeatedly halves the remaining quantity, placing the larger
// half first, and then continues allocating half of the remainder until the
// target is reached.  The algorithm guarantees that the sum of returned
// segments equals the original target and that the segment sizes are
// monotonically non‑increasing.
func KRAC136BuildMidlineSegments(target int) []int {
	if target <= 0 {
		return []int{}
	}
	segments := []int{}
	remaining := target
	for remaining > 0 {
		seg := remaining / 2
		if seg == 0 {
			seg = 1
		}
		segments = append(segments, seg)
		remaining -= seg
	}
	return segments
}

// ValidateSegments checks that the provided segments sum to the given target
// and that the sequence is monotonically non‑increasing.  It returns true if
// all checks pass, otherwise false.
func KRAC136ValidateSegments(segments []int, target int) bool {
	if target == 0 {
		return len(segments) == 0
	}
	if len(segments) == 0 {
		return false
	}
	sum := 0
	prev := int(^uint(0) >> 1) // max int
	for _, seg := range segments {
		if seg <= 0 {
			return false
		}
		if seg > prev {
			return false
		}
		prev = seg
		sum += seg
	}
	return sum == target
}
