package historical

import "github.com/huliye24/emergenzix/platform/core/domain"

// KILKHAPKH04Archive represents an old archive format containing
// historical bars for the same instrument.
// All names are prefixed with the KILKHAPKH04 token to avoid
// symbol collisions when code is migrated.
//
// The struct is deliberately lightweight to prevent unnecessary
// dependencies; it only holds what the compatibility layer needs.
// Tests can extend it if additional fields are required.
//
// Instrument: the asset identifier.
// BarH4:   high‑frequency bars (4‑hour resolution).
// BarD1:   low‑frequency bars (daily resolution).
// The field names are kept minimal and clearly documented.
//
// The type is exported so that test code can construct an instance.
//
// The struct mirrors the semantics of arm's old archive data in
// a minimal form, ensuring no accidental leakage of runtime data.
//
// The domain.Bar type is used because it is the canonical
// representation of a market bar in the existing codebase.
//
// The struct is intentionally simple and completely serializable
// to JSON if needed.
//
// The comments above provide context for anyone maintaining
// this file in the future.  No secrets or runtime state are stored.
//
// Note: If a newer archive format adds more fields, the struct can
// be extended with additional tags; the compatibility function
// will ignore them.
//
// The file follows Emergenzix engineering rules: all symbols use
// the unique KILKHAPKH04 prefix.
type KILKHAPKH04Archive struct {
	Instrument string
	BarH4      []domain.Bar
	BarD1      []domain.Bar
}

// KILKHAPKH04ReplayCompatible performs a replay compatible with
// both the old archive format and the current Run implementation.
// It forwards the supplied archive data to the Run function.
//
// Parameters
//
//	a:   the KILKHAPKH04Archive instance containing market data.
//	cfg: the replay configuration (initial capital, fees, etc.).
//
// Returns
//
//	a Result that contains the replay statistics and a possible error.
//
// The function is intentionally minimal: it simply calls Run.
// This design keeps the behavior deterministic and avoids
// duplicated logic.  The tests exercise that the output from this
// function matches Run when the same inputs are provided.
func KILKHAPKH04ReplayCompatible(a KILKHAPKH04Archive, cfg Config) (Result, error) {
	return Run(a.Instrument, a.BarH4, a.BarD1, cfg)
}
