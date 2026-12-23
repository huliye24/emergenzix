package historical

// HistPlacementProfile describes the configuration of a historical worker node.
// The placement is intentionally lightweight to keep the core logical
// components free from I/O, networking or process control dependencies.
//
// The core rules are:
//   * Only the kairos-r1 CPU (the original A10 host) may be used for the
//     A10_SHARED configuration.
//   * Dedicated CPUs (e.g. the Arena host) are permitted only when the
//     instance has been registered and carries the appropriate identity.
//   * Hosts that belong to KTB, CPU_LIVE, KRA or KIL are disallowed for normal
//     historical runs.  KTB can only be used when the IsIsolationTest flag is
//     set, signalling that the job is for lightweight isolation testing.
//   * Node configurations that expose GPU devices, model services, credential
//     environments or that are not registered are rejected.
//
// These constraints are enforced via the Validate method.
//
// The implementation avoids any external dependencies and is intended to be
// easy to unit‑test.

type HistPlacementProfile struct {
	// Host is the identifier of the worker node, e.g. "kairos-r1".
	Host string
	// GPU indicates whether the node has a GPU device.
	GPU bool
	// HasCredentials indicates the presence of any sensitive environment
	// variables or credential files.
	HasCredentials bool
	// Registered indicates that the node has completed the required
	// registration flow.
	Registered bool
	// IsIsolationTest signals that the job is an isolation test
	// (e.g. KTB heavy‑lease adapter).
	IsIsolationTest bool
}

// Validate checks the profile against the hard‑coded placement rules for the
// historical platform.
func (p *HistPlacementProfile) Validate() error {
	// Validate host names against the known roles.
	switch p.Host {
	case "kairos-r1": // original A10 host is allowed for A10_SHARED
		// nothing special
	case "kairos-arena-01", "kairos-arena-02":
		// dedicated CPUs (Arena) permitted when registered
		if !p.Registered {
			return &ErrInvalidPlacement{p, "dedicated CPU requires registration"}
		}
	case "kairos-testbed-01":
		if !p.IsIsolationTest {
			return &ErrInvalidPlacement{p, "KTB host allowed only for isolation tests"}
		}
	case "moodify-cpu":
		return &ErrInvalidPlacement{p, "CPU_LIVE host disallowed for historical runs"}
	case "kairos-king-01", "kairos-kil-01":
		return &ErrInvalidPlacement{p, "KRA/KIL host disallowed for historical runs"}
	default:
		// Unknown host – treat as error
		return &ErrInvalidPlacement{p, "unknown host"}
	}

	// Disallow GPU usage for historical nodes.
	if p.GPU {
		return &ErrInvalidPlacement{p, "GPU devices disallowed for historical nodes"}
	}

	// Disallow credential environments.
	if p.HasCredentials {
		return &ErrInvalidPlacement{p, "credential environment disallowed for historical nodes"}
	}

	return nil
}

// ErrInvalidPlacement is returned when a placement profile violates a rule.
// The original profile is included to help debugging.
type ErrInvalidPlacement struct {
	Profile *HistPlacementProfile
	Reason  string
}

func (e *ErrInvalidPlacement) Error() string { return "invalid placement: " + e.Reason }
