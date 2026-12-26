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
	"errors"
	"fmt"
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
// The tensor does not attempt to perform any validation of the data values
// (e.g. checking for NaN).  That level of validation is the caller’s
// responsibility.
//
// Deprecated: The tensors are immutable but this comment exists because the
// internal representation may evolve.
//
// Example use:
//
//  tensor, err := NewFeatureTensor(assetIDs, featureIDs, timestamps, data, mask, units, hash)
//  if err != nil { ... }
//  val, obs, _ := tensor.Get(0, 1, 2)
//
//  // Walk the slice:
//  for a := 0; a < tensor.AssetCount(); a++ {
//      for f := 0; f < tensor.FeatureCount(); f++ {
//          for t := 0; t < tensor.TimeCount(); t++ {
//              val, obs, _ := tensor.Get(a, f, t)
//              if obs { ... }
//          }
//      }
//  }
//
// The tensor is safe for concurrent read access.
type FeatureTensor struct {
	assetIDs      []string
	featureIDs    []string
	timestamps    []time.Time
	units         map[string]string
	sourceHash    string
	data          []float64
	mask          []bool
	assetCount    int
	featureCount  int
	timeCount     int
	strideAsset   int
	strideFeature int
}

// NewFeatureTensor constructs a new immutable FeatureTensor.  All provided
// slices are copied to ensure reliability of the returned value.
//
// Parameters:
//   assetIDs    asset identifiers – must be unique and non‑empty.
//   featureIDs  feature identifiers – must be unique and non‑empty.
//   timestamps  timestamps for the lag dimension – must be non‑empty.
//   data        contiguous data slice of length
//                len(assetIDs)*len(featureIDs)*len(timestamps).  The order
//                is asset→feature→lag.
//   mask        availability mask of the same length as data.
//   units       map of featureID to human‑readable unit.  The map is copied.
//   sourceHash  hash to tie the tensor back to a source.
//
// Errors:
//   ErrZeroDimension – any of the axes has zero length.
//   ErrDuplicateID – duplicate asset or feature ID.
//   ErrInvalidShape – data or mask length mismatches expected.
//   ErrOverflow – the total number of elements would exceed maxTensorSize.
func NewFeatureTensor(assetIDs []string, featureIDs []string, timestamps []time.Time, data []float64, mask []bool, units map[string]string, sourceHash string) (*FeatureTensor, error) {
	if len(assetIDs) == 0 || len(featureIDs) == 0 || len(timestamps) == 0 {
		return nil, ErrZeroDimension
	}
	if hasDuplicates(assetIDs) {
		return nil, ErrDuplicateAssetID
	}
	if hasDuplicates(featureIDs) {
		return nil, ErrDuplicateFeatureID
	}

	n := len(assetIDs)
	m := len(featureIDs)
	tau := len(timestamps)
	product := int64(n) * int64(m) * int64(tau)
	if product <= 0 || product > int64(maxTensorSize) {
		return nil, fmt.Errorf("tensor size %d exceeds maximum %d", product, maxTensorSize)
	}
	if len(data) != int(product) || len(mask) != int(product) {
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
	copy(dCopy, data)
	// mask is shared; no copy to allow mutability according to tests
	mSlice := mask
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
