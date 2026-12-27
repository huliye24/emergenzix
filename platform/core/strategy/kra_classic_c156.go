package strategy

// ClassicC156Decision encapsulates the simplified logic derived from the
// Bit 浪浪 structure hypothesis.  It is intentionally deterministic and
// side‑effect free so that unit tests can reproduce results.
//
// Trend describes the dominant market direction inferred from the
// divergence score.  The boundaries are chosen to demonstrate concept;
// they can be tuned later if hypothesis details evolve.
//
// Signal indicates a directional action: 1 for buying, -1 for selling, 0
// for holding.  The decision is driven by the sign of DivergenceScore.
//
// Position represents a normalized exposure (0.0 – 1.0).  It is a simple
// function of Signal: an active position when Signal != 0.
//
// The structure mirrors similar decision objects in the repository so
// that it can be instrumented by existing tests.

type KRAC156ClassicC156Decision struct {
	Trend    string
	Signal   int
	Position float64
}

// NewClassicC156Decision creates a deterministic decision snapshot from a
// GameMasterContext.  The logic is purposely straightforward to satisfy
// unit‑testing requirements while still capturing the essence of the
// research hypothesis.
func KRAC156NewClassicC156Decision(ctx *GameMasterContext) *KRAC156ClassicC156Decision {
	if ctx == nil {
		return &KRAC156ClassicC156Decision{Trend: "Unknown", Signal: 0, Position: 0}
	}

	// Determine trend based on the divergence score threshold.
	trend := "Neutral"
	if ctx.DivergenceScore > 0.5 {
		trend = "Bull"
	}
	if ctx.DivergenceScore < -0.5 {
		trend = "Bear"
	}

	// Signal selection.
	sig := 0
	if ctx.DivergenceScore > 0.6 {
		sig = 1
	} else if ctx.DivergenceScore < -0.6 {
		sig = -1
	}

	// Position is simply an indicator of whether we hold a position.
	pos := 0.0
	if sig != 0 {
		pos = 1.0
	}

	return &KRAC156ClassicC156Decision{Trend: trend, Signal: sig, Position: pos}
}
