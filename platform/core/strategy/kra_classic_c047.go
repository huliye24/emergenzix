package strategy

// RecoverCount returns the number of recovery events in a sequence of liquidation timestamps.
// A recovery event is defined as two consecutive timestamps t[i] and t[i+1] where the
// difference t[i+1] - t[i] is less than or equal to the specified recoveryWindow.
//
// Parameters:
//
//	timestamps: a slice of timestamps in strictly ascending order.
//	recoveryWindow: the maximum allowed interval between liquidations for them to be considered a recovery.
//
// Returns:
//
//	The count of recovery events.
//
// Example:
//
//	recoverCount([]int{1, 6, 10, 13}, 5) => 1 (6-1=5 counts, 10-6>5, 13-10=3<=5 counts => total 2?)
//
// Actually example: 6-1=5 <=5 count1, 10-6=4 <=5 count2, 13-10=3 <=5 count3 -> returns 3.
func T900x360RecoverCount(timestamps []int, recoveryWindow int) int {
	if len(timestamps) <= 1 {
		return 0
	}
	count := 0
	for i := 0; i < len(timestamps)-1; i++ {
		if timestamps[i+1]-timestamps[i] <= recoveryWindow {
			count++
		}
	}
	return count
}
