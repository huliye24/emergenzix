package strategy

// KRAClassicC273 implements a simple news‑volume cross‑validation strategy.
// It checks that a news event coincides with a sudden increase in trading
// volume above a configured threshold.
//
// The strategy is intentionally minimal: it accepts a timestamp for the
// news event and two volume measurements – one immediately before the
// event and one immediately after – and returns true if the post
// volume exceeds the pre‑volume by more than Threshold.
//
// The Threshold value is deliberately expressed in absolute terms (units
// of volume) rather than a relative percentage to keep the logic
// deterministic for unit‑testing.
// In a real deployment, the method would incorporate more sophisticated
// buffering, time windows, and market‑data alignment.

type KRAClassicC273 struct {
	// Threshold defines the minimum absolute increase in volume that
	// qualifies a news‑volume cross. Values in the test are small
	// (e.g., 30) and represent units of traded contracts or shares.
	Threshold int64
}

// Validate returns true if the volume after the event exceeds the
// volume before the event by more than the configured Threshold.
// It purposely ignores the event timestamp; in practice this field
// would be used to align volumes to the correct market time.
func (k *KRAClassicC273) Validate(eventTime int64, preVolume, postVolume int64) bool {
	// Guard against negative increments – a drop in volume cannot
	// trigger a positive signal.
	if postVolume <= preVolume {
		return false
	}
	return postVolume-preVolume > k.Threshold
}
