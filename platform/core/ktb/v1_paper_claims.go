package ktb

// PaperClaims represents a read‑only projection of evidence for a
// particular KTB run. The fields are intentionally simple and public so
// that test code can construct and inspect them without dependence on
// internal package state.
//
//   - OfflineVerification  holds identifiers of validations performed
//   - ActualObservation    records real‑time observations that occurred
//   - Materials            references any material provided for the run
//   - Dependencies         maps dependency names to their versions
//   - Outstanding          list of remaining items that have yet to be
//     satisfied.
//
// The struct is immutable after construction – mutation is performed
// through the NewPaperClaims helper which returns a fresh instance.
type PaperClaims struct {
	OfflineVerification []string
	ActualObservation   []string
	Materials           []string
	Dependencies        map[string]string
	Outstanding         []string
}

// NewPaperClaims constructs an empty PaperClaims.  All fields are set to
// zero values.
func NewPaperClaims() *PaperClaims {
	return &PaperClaims{
		Dependencies: map[string]string{},
	}
}

// WithOfflineVerification returns a new PaperClaims containing the
// supplied offline verification IDs.
func (pc *PaperClaims) WithOfflineVerification(ids ...string) *PaperClaims {
	out := *pc
	out.OfflineVerification = append([]string(nil), ids...)
	return &out
}

// WithActualObservation returns a new PaperClaims with the given observation
// identifiers.
func (pc *PaperClaims) WithActualObservation(ids ...string) *PaperClaims {
	out := *pc
	out.ActualObservation = append([]string(nil), ids...)
	return &out
}

// WithMaterial returns a new PaperClaims that includes the supplied
// material identifiers.
func (pc *PaperClaims) WithMaterial(ids ...string) *PaperClaims {
	out := *pc
	out.Materials = append([]string(nil), ids...)
	return &out
}

// WithDependency adds a dependency name‑to‑version mapping to the
// PaperClaims. It returns a new instance and leaves the original
// unchanged.
func (pc *PaperClaims) WithDependency(name, version string) *PaperClaims {
	out := *pc
	out.Dependencies = map[string]string{}
	for k, v := range pc.Dependencies {
		out.Dependencies[k] = v
	}
	out.Dependencies[name] = version
	return &out
}

// WithOutstanding adds items that have yet to be satisfied.
func (pc *PaperClaims) WithOutstanding(ids ...string) *PaperClaims {
	out := *pc
	out.Outstanding = append([]string(nil), ids...)
	return &out
}

// Merge combines two PaperClaims, concatenating slice fields and merging
// the dependencies map. The returned struct is a new value.
func (pc *PaperClaims) Merge(other *PaperClaims) *PaperClaims {
	res := *pc
	res.OfflineVerification = append(res.OfflineVerification, other.OfflineVerification...)
	res.ActualObservation = append(res.ActualObservation, other.ActualObservation...)
	res.Materials = append(res.Materials, other.Materials...)
	res.Outstanding = append(res.Outstanding, other.Outstanding...)
	res.Dependencies = make(map[string]string, len(res.Dependencies)+len(other.Dependencies))
	for k, v := range pc.Dependencies {
		res.Dependencies[k] = v
	}
	for k, v := range other.Dependencies {
		res.Dependencies[k] = v
	}
	return &res
}

// IsComplete reports whether the PaperClaims has no outstanding items.
func (pc *PaperClaims) IsComplete() bool {
	return len(pc.Outstanding) == 0
}

// Copy returns a deep copy of the PaperClaims.
func (pc *PaperClaims) Copy() *PaperClaims {
	out := *pc
	out.Dependencies = map[string]string{}
	for k, v := range pc.Dependencies {
		out.Dependencies[k] = v
	}
	out.OfflineVerification = append([]string(nil), pc.OfflineVerification...)
	out.ActualObservation = append([]string(nil), pc.ActualObservation...)
	out.Materials = append([]string(nil), pc.Materials...)
	out.Outstanding = append([]string(nil), pc.Outstanding...)
	return &out
}

// String implements fmt.Stringer for debugging purposes.
func (pc *PaperClaims) String() string {
	return "<PaperClaims>"
}
