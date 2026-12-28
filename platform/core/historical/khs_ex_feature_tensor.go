// Package historical provides data structures and utilities for historical data analysis.
//
// This file defines an immutable, typed experiment tensor descriptor and a checked
// flat index providing safe access to a 3‑D feature tensor X_t[n asset × m feature × τ lag].
// The tensor is read‑only after construction and enforces bounds checks on all
// indices. It also detects duplicate IDs and protects against dimension overflow.
//
// The tensor holds a numeric data slice along with a mask indicating whether a
// particular slice point is observed.  The mask is used to differentiate
// between zeros caused by missing data (missing flag) and zeros that are
// experimentally “observed”.
package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	// maxTensorSize limits the allowed number of elements in a tensor to
	// protect against accidental allocation of massive amounts of memory.
	maxTensorSize = 1000
)

// FeatureTensor describes an immutable 3‑dimensional array of numeric
// observations for a collection of assets, features, and lags.  It also keeps
// axis identifiers, timestamps, units, a source hash, and an availability
// mask.
//
// The struct is intentionally not exported; the exported NewFeatureTensor
// constructor enforces invariants, making the tensor immutable thereafter.
//
// Field order is chosen so that the struct is cache friendly – data and mask
// are contiguous.
//
// The tensor supports both numeric axis indexes and name‑based lookups.
//
// All methods perform bounds checks and return errors where appropriate.
// The Get method returns (value, observed, nil) or an error.  Observed is
// true if the availability mask indicates the value is present.
//
// The legacy constructor is ordinal only; it does not establish PIT.
// KHSEx678NewFrozenTensor binds actual availability and frozen metadata.
//
// Deprecated: The tensors are immutable but this comment exists because the
// internal representation may evolve.
//
// Example use:
//
//	tensor, err := NewFeatureTensor(assetIDs, featureIDs, timestamps, data, mask, units, hash)
//	if err != nil { ... }
//	val, obs, _ := tensor.Get(0, 1, 2)
//
//	// Walk the slice:
//	for a := 0; a < tensor.AssetCount(); a++ {
//	    for f := 0; f < tensor.FeatureCount(); f++ {
//	        for t := 0; t < tensor.TimeCount(); t++ {
//	            val, obs, _ := tensor.Get(a, f, t)
//	            if obs { ... }
//	        }
//	    }
//	}
//
// The tensor is safe for concurrent read access.
type FeatureTensor struct {
	assetIDs             []string
	featureIDs           []string
	timestamps           []time.Time
	units                map[string]string
	sourceHash           string
	data                 []float64
	mask                 []bool
	assetCount           int
	featureCount         int
	timeCount            int
	strideAsset          int
	strideFeature        int
	khsEx678SnapshotSHA  string
	khsEx678Spec         KHSEx678TensorSpec
	khsEx678Availability []time.Time
	khsEx678PIT          bool
}

// NewFeatureTensor constructs a new immutable FeatureTensor.  All provided
// slices are copied to ensure reliability of the returned value.
//
// Parameters:
//
//	assetIDs    asset identifiers – must be unique and non‑empty.
//	featureIDs  feature identifiers – must be unique and non‑empty.
//	timestamps  timestamps for the lag dimension – must be non‑empty.
//	data        contiguous data slice of length
//	             len(assetIDs)*len(featureIDs)*len(timestamps).  The order
//	             is asset→feature→lag.
//	mask        availability mask of the same length as data.
//	units       map of featureID to human‑readable unit.  The map is copied.
//	sourceHash  hash to tie the tensor back to a source.
//
// Errors:
//
//	ErrZeroDimension – any of the axes has zero length.
//	ErrDuplicateID – duplicate asset or feature ID.
//	ErrInvalidShape – data or mask length mismatches expected.
//	ErrOverflow – the total number of elements would exceed maxTensorSize.
func NewFeatureTensor(assetIDs []string, featureIDs []string, timestamps []time.Time, data []float64, mask []bool, units map[string]string, sourceHash string) (*FeatureTensor, error) {
	if len(assetIDs) == 0 || len(featureIDs) == 0 || len(timestamps) == 0 {
		return nil, ErrZeroDimension
	}
	// Check cap before allocating duplicate maps or multiplying dimensions.
	n, m, tau := len(assetIDs), len(featureIDs), len(timestamps)
	if n > maxTensorSize || m > maxTensorSize/n || tau > maxTensorSize/(n*m) {
		return nil, fmt.Errorf("tensor size exceeds maximum %d", maxTensorSize)
	}
	if !KHSEx678ID(sourceHash) || len(units) != m {
		return nil, ErrInvalidShape
	}
	for _, ids := range [][]string{assetIDs, featureIDs} {
		for _, id := range ids {
			if !KHSEx678ID(id) {
				return nil, ErrInvalidShape
			}
		}
	}
	for _, id := range featureIDs {
		if !KHSEx678ID(units[id]) {
			return nil, ErrInvalidShape
		}
	}
	for i, at := range timestamps {
		if !KHSEx678Time(at) || i > 0 && !at.After(timestamps[i-1]) {
			return nil, ErrInvalidShape
		}
	}
	if hasDuplicates(assetIDs) {
		return nil, ErrDuplicateAssetID
	}
	if hasDuplicates(featureIDs) {
		return nil, ErrDuplicateFeatureID
	}

	product := n * m * tau
	if len(data) != product || len(mask) != product {
		return nil, ErrInvalidShape
	}

	// Copy slices to enforce immutability.
	aCopy := make([]string, n)
	copy(aCopy, assetIDs)
	fCopy := make([]string, m)
	copy(fCopy, featureIDs)
	tCopy := make([]time.Time, tau)
	copy(tCopy, timestamps)
	dCopy := make([]float64, len(data))
	for i, v := range data {
		if mask[i] {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, ErrInvalidShape
			}
			dCopy[i] = v
		}
	}
	// Masked payload is not observed and never exposed; normalize it to zero.
	mSlice := append([]bool(nil), mask...)
	uCopy := make(map[string]string, len(units))
	for k, v := range units {
		uCopy[k] = v
	}

	tensor := &FeatureTensor{
		assetIDs:      aCopy,
		featureIDs:    fCopy,
		timestamps:    tCopy,
		units:         uCopy,
		sourceHash:    sourceHash,
		data:          dCopy,
		mask:          mSlice,
		assetCount:    n,
		featureCount:  m,
		timeCount:     tau,
		strideAsset:   m * tau,
		strideFeature: tau,
	}
	return tensor, nil
}

// hasDuplicates reports whether a slice contains duplicate strings.
func hasDuplicates(arr []string) bool {
	seen := make(map[string]struct{}, len(arr))
	for _, v := range arr {
		if _, ok := seen[v]; ok {
			return true
		}
		seen[v] = struct{}{}
	}
	return false
}

// Error values used by the constructor.
var (
	ErrZeroDimension      = errors.New("zero dimension not allowed")
	ErrDuplicateAssetID   = errors.New("duplicate asset id")
	ErrDuplicateFeatureID = errors.New("duplicate feature id")
	ErrInvalidShape       = errors.New("data or mask length mismatch")
)

// AssetCount returns the number of assets.
func (t *FeatureTensor) AssetCount() int { return t.assetCount }

// FeatureCount returns the number of features.
func (t *FeatureTensor) FeatureCount() int { return t.featureCount }

// TimeCount returns the number of lags (time points).
func (t *FeatureTensor) TimeCount() int { return t.timeCount }

// AssetIDs returns an immutable copy of asset identifiers.
func (t *FeatureTensor) AssetIDs() []string {
	dst := make([]string, t.assetCount)
	copy(dst, t.assetIDs)
	return dst
}

// FeatureIDs returns an immutable copy of feature identifiers.
func (t *FeatureTensor) FeatureIDs() []string {
	dst := make([]string, t.featureCount)
	copy(dst, t.featureIDs)
	return dst
}

// Timestamps returns an immutable copy of timestamps.
func (t *FeatureTensor) Timestamps() []time.Time {
	dst := make([]time.Time, t.timeCount)
	copy(dst, t.timestamps)
	return dst
}

// Unit returns the unit for a given feature.  Empty string if not defined.
func (t *FeatureTensor) Unit(featureID string) string { return t.units[featureID] }

// SourceHash returns the source hash that tied this tensor to its provenance.
func (t *FeatureTensor) SourceHash() string { return t.sourceHash }

// Get returns the value and whether it was observed at a specific 3‑dim index.
// Indices are zero‑based.
func (t *FeatureTensor) Get(assetIdx, featureIdx, timeIdx int) (float64, bool, error) {
	if assetIdx < 0 || assetIdx >= t.assetCount {
		return 0, false, fmt.Errorf("asset index %d out of bounds", assetIdx)
	}
	if featureIdx < 0 || featureIdx >= t.featureCount {
		return 0, false, fmt.Errorf("feature index %d out of bounds", featureIdx)
	}
	if timeIdx < 0 || timeIdx >= t.timeCount {
		return 0, false, fmt.Errorf("time index %d out of bounds", timeIdx)
	}
	off := assetIdx*t.strideAsset + featureIdx*t.strideFeature + timeIdx
	return t.data[off], t.mask[off], nil
}

// GetByIDs returns the value and observation flag for asset and feature names.
func (t *FeatureTensor) GetByIDs(assetID, featureID string, timeIdx int) (float64, bool, error) {
	ai := indexOf(t.assetIDs, assetID)
	if ai == -1 {
		return 0, false, fmt.Errorf("asset id %s not found", assetID)
	}
	fi := indexOf(t.featureIDs, featureID)
	if fi == -1 {
		return 0, false, fmt.Errorf("feature id %s not found", featureID)
	}
	return t.Get(ai, fi, timeIdx)
}

// indexOf finds the index of a string in a slice or returns -1.
func indexOf(slice []string, val string) int {
	for i, v := range slice {
		if v == val {
			return i
		}
	}
	return -1
}

// FlattenIndex returns the linear index for the given coordinates.
// It validates bounds and returns an error if invalid.
func (t *FeatureTensor) FlattenIndex(assetIdx, featureIdx, timeIdx int) (int, error) {
	_, _, err := t.Get(assetIdx, featureIdx, timeIdx)
	if err != nil {
		return 0, err
	}
	return assetIdx*t.strideAsset + featureIdx*t.strideFeature + timeIdx, nil
}

// SliceAsset returns a 2‑D view [feature][time] for a given asset index.
// The returned data is a copy into a new slice of slices.  Mutating it does
// not affect the original tensor.
func (t *FeatureTensor) SliceAsset(assetIdx int) ([][]float64, [][]bool, error) {
	if assetIdx < 0 || assetIdx >= t.assetCount {
		return nil, nil, fmt.Errorf("asset index %d out of bounds", assetIdx)
	}
	resData := make([][]float64, t.featureCount)
	resMask := make([][]bool, t.featureCount)
	for f := 0; f < t.featureCount; f++ {
		base := assetIdx*t.strideAsset + f*t.strideFeature
		seg := make([]float64, t.timeCount)
		maskSeg := make([]bool, t.timeCount)
		copy(seg, t.data[base:base+t.timeCount])
		copy(maskSeg, t.mask[base:base+t.timeCount])
		resData[f] = seg
		resMask[f] = maskSeg
	}
	return resData, resMask, nil
}

// String returns a debug representation of the tensor.
func (t *FeatureTensor) String() string {
	return fmt.Sprintf("FeatureTensor: %d assets × %d features × %d time points", t.assetCount, t.featureCount, t.timeCount)
}

// KHSEx678Spec declares independent frozen descriptor identity. Every feature
// has its own cadence and lookback on the common ordered UTC lag axis. The
// newest slots are at the end; shorter lookbacks are padded only as missing.
type KHSEx678FeatureSpec struct {
	ID, Unit   string
	Resolution time.Duration
	Lookback   int
}
type KHSEx678TensorSpec struct {
	UniverseID, SchemaSHA, SourceSHA string
	Cutoff                           time.Time
	Features                         []KHSEx678FeatureSpec
}

func KHSEx678ID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range []byte(s) {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}
func KHSEx678SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KHSEx678Time(t time.Time) bool {
	return t.Location() == time.UTC && !t.IsZero() && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func KHSEx678Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// KHSEx678NewFrozenTensor uses actual cell arrival at or before cutoff. It
// verifies caller synthetic metadata consistency, not source authenticity.
// It never places unavailable values into an observed slot.
func KHSEx678NewFrozenTensor(spec KHSEx678TensorSpec, assetIDs []string, timestamps []time.Time, data []float64, mask []bool, availability []time.Time) (*FeatureTensor, error) {
	if !KHSEx678ID(spec.UniverseID) || !KHSEx678SHA(spec.SchemaSHA) || !KHSEx678SHA(spec.SourceSHA) || !KHSEx678Time(spec.Cutoff) || len(spec.Features) == 0 || len(spec.Features) > maxTensorSize || len(data) > maxTensorSize || len(availability) != len(data) {
		return nil, ErrInvalidShape
	}
	ids := make([]string, len(spec.Features))
	units := map[string]string{}
	for i, f := range spec.Features {
		if !KHSEx678ID(f.ID) || !KHSEx678ID(f.Unit) || f.Resolution <= 0 || f.Lookback <= 0 || f.Lookback > len(timestamps) {
			return nil, ErrInvalidShape
		}
		ids[i] = f.ID
		units[f.ID] = f.Unit
	}
	t, e := NewFeatureTensor(assetIDs, ids, timestamps, data, mask, units, spec.SourceSHA)
	if e != nil {
		return nil, e
	}
	for _, at := range timestamps {
		if at.After(spec.Cutoff) {
			return nil, ErrInvalidShape
		}
	}
	for a := range assetIDs {
		for f, meta := range spec.Features {
			for k, at := range timestamps {
				i := a*t.strideAsset + f*t.strideFeature + k
				if !mask[i] {
					if !availability[i].IsZero() {
						return nil, ErrInvalidShape
					}
					continue
				}
				if k < len(timestamps)-meta.Lookback || at.UnixNano()%int64(meta.Resolution) != 0 || !KHSEx678Time(availability[i]) || availability[i].Before(at) || availability[i].After(spec.Cutoff) {
					return nil, ErrInvalidShape
				}
			}
		}
	}
	t.khsEx678SnapshotSHA = KHSEx678Hash(struct {
		Domain       string
		Spec         KHSEx678TensorSpec
		Assets       []string
		Times        []time.Time
		Data         []float64
		Mask         []bool
		Availability []time.Time
	}{"KHSEx678/tensor/v1", spec, t.assetIDs, t.timestamps, t.data, t.mask, availability})
	if t.khsEx678SnapshotSHA == "" {
		return nil, ErrInvalidShape
	}
	t.khsEx678PIT = true
	t.khsEx678Spec = spec
	t.khsEx678Spec.Features = append([]KHSEx678FeatureSpec(nil), spec.Features...)
	t.khsEx678Availability = append([]time.Time(nil), availability...)
	return t, nil
}

func (t *FeatureTensor) KHSEx678FrozenDescriptor() (KHSEx678TensorSpec, []time.Time, string, bool) {
	if t == nil || !t.khsEx678PIT {
		return KHSEx678TensorSpec{}, nil, "", false
	}
	spec := t.khsEx678Spec
	spec.Features = append([]KHSEx678FeatureSpec(nil), spec.Features...)
	return spec, append([]time.Time(nil), t.khsEx678Availability...), t.khsEx678SnapshotSHA, true
}
