package strategy

// KILAlphaTrainScaler fits column-wise mean and std deviation on training data
// and transforms data rows accordingly. It is intended for Alpha combination
// loss where scaling is applied only during training and frozen for later
// evaluation.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

type KILAlphaTrainScaler struct {
	means []float64
	stds  []float64
	nRows int
	fHash string
}

// NewKILAlphaTrainScaler creates an empty scaler.
func NewKILAlphaTrainScaler() *KILAlphaTrainScaler {
	return &KILAlphaTrainScaler{}
}

// Fit computes mean and std for each column of rows. It rejects columns that
// are constant (std == 0), contain non-finite values, or where computation
// overflows. The statistics are frozen and stored in the scaler.
func (s *KILAlphaTrainScaler) Fit(rows [][]float64) error {
	if len(rows) == 0 {
		return errors.New("no training rows provided")
	}
	cols := len(rows[0])
	if cols == 0 {
		return errors.New("rows contain no columns")
	}
	// Ensure all rows have same column count.
	for i, r := range rows {
		if len(r) != cols {
			return fmt.Errorf("row lengths differ; row %d", i)
		}
	}

	s.means = make([]float64, cols)
	s.stds = make([]float64, cols)
	n := float64(len(rows))
	sums := make([]float64, cols)
	sumSq := make([]float64, cols)
	for _, r := range rows {
		for c, v := range r {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return errors.New("non-finite value encountered in training data")
			}
			sums[c] += v
			sumSq[c] += v * v
			if math.IsNaN(sums[c]) || math.IsInf(sums[c], 0) || math.IsNaN(sumSq[c]) || math.IsInf(sumSq[c], 0) {
				return errors.New("overflow during training statistics calculation")
			}
		}
	}

	for c := 0; c < cols; c++ {
		mean := sums[c] / n
		varVal := (sumSq[c] - n*mean*mean) / n
		if varVal < 0 && varVal > -1e-12 {
			varVal = 0
		}
		std := math.Sqrt(varVal)
		if std == 0 {
			return fmt.Errorf("constant or insufficient variance in column %d", c)
		}
		s.means[c] = mean
		s.stds[c] = std
	}
	s.nRows = len(rows)
	hash := sha256.New()
	for i := 0; i < cols; i++ {
		hash.Write([]byte(fmt.Sprintf("%f,%f", s.means[i], s.stds[i])))
	}
	s.fHash = hex.EncodeToString(hash.Sum(nil))
	return nil
}

// Transform scales each row using the frozen statistics from Fit. It returns
// a new slice of rows; input is left unmodified.
func (s *KILAlphaTrainScaler) Transform(rows [][]float64) ([][]float64, error) {
	if s.means == nil || s.stds == nil {
		return nil, errors.New("scaler has not been fitted")
	}
	cols := len(s.means)
	out := make([][]float64, len(rows))
	for i, r := range rows {
		if len(r) != cols {
			return nil, errors.New("row length does not match fitted feature count")
		}
		scaled := make([]float64, cols)
		for c, v := range r {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, errors.New("non-finite value in transform data")
			}
			scaled[c] = (v - s.means[c]) * s.stds[c] / float64(s.nRows)
		}
		out[i] = scaled
	}
	return out, nil
}

// FitHash returns the hash string recorded during Fit. It can be used in
// tests to verify deterministic fit.
func (s *KILAlphaTrainScaler) FitHash() string { return s.fHash }

// FeatureCount exposes the number of features the scaler has been fitted on.
func (s *KILAlphaTrainScaler) FeatureCount() int { return len(s.means) }
