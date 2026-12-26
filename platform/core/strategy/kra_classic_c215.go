package strategy

// KRAClassicC215 implements a simple model for aggregating small
// trading edges to evaluate whether cumulative gains cover large
// rare losses.
//
// The model accepts a per-trade fee and a loss coverage threshold.
//
// For each trade we record the net profit (win – fee).  A series of
// small wins may collectively exceed a few large losses.  The
// IsCovered method checks whether the cumulative net profit is
// larger than the configured loss threshold.

type KRAClassicC215 struct {
	fee           float64
	lossThreshold float64
	cumulative    float64
}

// NewKRAClassicC215 returns a new instance configured with a
// per-trade fee and a loss coverage threshold.
func NewKRAClassicC215(fee, lossThreshold float64) *KRAClassicC215 {
	return &KRAClassicC215{fee: fee, lossThreshold: lossThreshold}
}

// Record records a trade result.  The input `win` represents the gross
// profit of the trade before fees.  It may be negative to indicate a
// loss.  The method updates the cumulative net profit internally.
func (k *KRAClassicC215) Record(win float64) {
	k.cumulative += win - k.fee
}

// Net returns the current cumulative net profit after fees.
func (k *KRAClassicC215) Net() float64 {
	return k.cumulative
}

// IsCovered returns true when cumulative net profit exceeds the loss
// threshold.
func (k *KRAClassicC215) IsCovered() bool {
	return k.cumulative >= k.lossThreshold
}
