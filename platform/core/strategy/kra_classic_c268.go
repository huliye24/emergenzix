package strategy

// KRAClassicC268 implements a simple “second acceleration breakthrough” rule.
// It decides whether the market should accelerate based on the change in
// momentum from one period to the next compared to a configurable threshold.
// The implementation follows the convention used by other strategy files
// such as Brain181C1 and Brain184C1.
//
// The decision logic is:
//   accelerate = currentMomentum > prevMomentum && currentMomentum - prevMomentum >= threshold
// When the threshold is 0, any upward move triggers acceleration.
//
// The struct is deliberately lightweight to avoid leaks of sensitive state.

type KRAClassicC268 struct{}

// NewKRAClassicC268 constructs a new instance. Currently there are no
// configuration parameters, but the constructor is provided for future
// extensibility and to match other strategy constructors.
func NewKRAClassicC268() *KRAClassicC268 {
	return &KRAClassicC268{}
}

// Decide returns true if the market should accelerate according to the
// rule described in the comments.
func (k *KRAClassicC268) Decide(prevMomentum, currMomentum, threshold float64) bool {
	if currMomentum <= prevMomentum {
		return false
	}
	return currMomentum-prevMomentum >= threshold
}
