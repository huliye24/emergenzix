package strategy

// KRAFABIOC328DetectReversionSequence analyzes a slice of event identifiers representing
// a replay of an auction. It determines whether the observed sequence
// contains the canonical pattern of:
//   - leaving the value area ("LEAVE")
//   - a failure/ rejection ("FAIL")
//   - a return to the original value area ("REENTER")
//
// Order is respected; the events may be interleaved with other actions.
// The function returns three booleans corresponding to the presence of
// each phase, and an error if the input is malformed.
func KRAFABIOC328DetectReversionSequence(events []string) (leaving, failure, reenter bool, err error) {
	if events == nil {
		return false, false, false, nil
	}
	var idxLeave, idxFail, idxReenter int
	idxLeave, idxFail, idxReenter = -1, -1, -1
	for i, e := range events {
		switch e {
		case "LEAVE":
			if idxLeave < 0 {
				idxLeave = i
			}
		case "FAIL":
			if idxFail < 0 {
				idxFail = i
			}
		case "REENTER":
			if idxReenter < 0 {
				idxReenter = i
			}
		}
	}
	// Determine presence
	leaving = idxLeave >= 0
	failure = idxFail >= 0
	reenter = idxReenter >= 0
	// Verify order if present
	if leaving && failure && reenter {
		if !(idxLeave < idxFail && idxFail < idxReenter) {
			// Order wrong
			return false, false, false, nil
		}
	}
	return leaving, failure, reenter, nil
}
