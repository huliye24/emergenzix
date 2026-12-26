package strategy

// C251Strategy implements a simple deterministic over‑fitting detection
// mechanism used for offline research diagnostics.  It is intentionally
// minimal and deterministic to keep the unit test deterministic as
// required by the task.
//
// The strategy trains a linear regression model on the provided training
// points and then evaluates the model against a validation set.  An
// over‑fitting is flagged when the training mean‑squared error is near
// zero (indicating a perfect fit) but the validation error exceeds a
// modest threshold.
//
// The implementation deliberately keeps all state in the struct to
// make the behaviour explicit and testable.

// Removed unused import "math"

type C251Strategy struct {
	a, b     float64 // linear model coefficients: y = a + b*x
	trainMSE float64
	trained  bool
}

// Train fits a linear regression model to the training data.  It stores
// the regression coefficients and the training mean‑squared error.
func (s *C251Strategy) Train(xs, ys []float64) {
	n := float64(len(xs))
	if n == 0 {
		s.trained = false
		return
	}
	// Compute means
	var sumX, sumY float64
	for i := 0; i < len(xs); i++ {
		sumX += xs[i]
		sumY += ys[i]
	}
	meanX := sumX / n
	meanY := sumY / n

	var sxx, sxy float64
	for i := 0; i < len(xs); i++ {
		dx := xs[i] - meanX
		dy := ys[i] - meanY
		sxx += dx * dx
		sxy += dx * dy
	}

	if sxx == 0 {
		// All xs are equal; fall back to constant model
		s.a = meanY
		s.b = 0
	} else {
		s.b = sxy / sxx
		s.a = meanY - s.b*meanX
	}

	// Compute training MSE
	var sumErr float64
	for i := 0; i < len(xs); i++ {
		pred := s.a + s.b*xs[i]
		err := pred - ys[i]
		sumErr += err * err
	}
	s.trainMSE = sumErr / n
	s.trained = true
}

// Overfitted reports whether the model is over‑fitted according to the
// criterion described in the task.  It returns true when the training MSE
// is extremely small (≤ 1e‑9) and the validation MSE exceeds 0.1.
func (s *C251Strategy) Overfitted(xs, ys []float64) bool {
	if !s.trained {
		return false
	}
	n := float64(len(xs))
	var sumErr float64
	for i := 0; i < len(xs); i++ {
		pred := s.a + s.b*xs[i]
		err := pred - ys[i]
		sumErr += err * err
	}
	valMSE := sumErr / n
	const trainingThreshold = 1e-9
	const validationThreshold = 0.1
	return s.trainMSE <= trainingThreshold && valMSE >= validationThreshold
}

// Helper function to compute mean‑squared error.  Not used directly in the
// tests but useful for manual inspection.
func meanSquaredError(xs, ys []float64, a, b float64) float64 {
	n := float64(len(xs))
	var sumErr float64
	for i := 0; i < len(xs); i++ {
		pred := a + b*xs[i]
		err := pred - ys[i]
		sumErr += err * err
	}
	return sumErr / n
}

// The following *small* helper function assists in debugging by
// computing a simple linear model from data.  It is exported for
// consistency with existing style where helper functions are in the same
// file.
func simpleLinearRegression(xs, ys []float64) (a, b float64) {
	var s C251Strategy
	s.Train(xs, ys)
	return s.a, s.b
}
