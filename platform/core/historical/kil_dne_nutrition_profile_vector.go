package historical

import (
	"errors"
	"fmt"
	"time"
)

// KILDNEDN01Status represents the validation status of a KIL profile.
//
// StatusUnknown is the zero value, used when no validation has been performed.
// StatusValid indicates the profile passed all checks.
// StatusInvalid indicates the profile failed validation.
//
// The constants are exported so test code can check status values.
//
//go:generate stringer -type=KILDNEDN01Status

type KILDNEDN01Status int

const (
	KILDNEDN01StatusUnknown KILDNEDN01Status = iota
	KILDNEDN01StatusValid
	KILDNEDN01StatusInvalid
)

// KILDNEDN01Profile holds the quality profile reported for a data set.
//
// The JSON structure of the incoming evidence is assumed to
// provide fields with the following names and types:
//   "provenance"        string
//   "extentTimestamp"   string | time.Time (RFC3339 format)
//   "coverage"           float64
//   "denominator"        int
//   "rightsCost"         float64
//   "rareEventCount"     int
//
// If any field is missing or invalid the profile is marked StatusInvalid.
//
// All numeric fields are validated against the rules specified in the
// task acceptance criteria.
//
//go:generate unpacker -out unpacked_ %+v

type KILDNEDN01Profile struct {
	Provenance      string
	ExtentTimestamp time.Time
	Coverage        float64
	Denominator     int
	RightsCost      float64
	RareEventCount  int
	Status          KILDNEDN01Status
}

// NewKILProfile validates the evidence map and returns a profile.
func KILDNEDN01NewKILProfile(evidence map[string]interface{}) (*KILDNEDN01Profile, error) {
	profile := &KILDNEDN01Profile{Status: KILDNEDN01StatusUnknown}

	// provenance
	prov, ok := evidence["provenance"].(string)
	if !ok || prov == "" {
		profile.Status = KILDNEDN01StatusInvalid
		return profile, errors.New("missing or empty provenance")
	}
	profile.Provenance = prov

	// extentTimestamp
	var ts time.Time
	switch tt := evidence["extentTimestamp"].(type) {
	case time.Time:
		ts = tt
	case string:
		var err error
		ts, err = time.Parse(time.RFC3339, tt)
		if err != nil {
			profile.Status = KILDNEDN01StatusInvalid
			return profile, fmt.Errorf("invalid extentTimestamp format: %v", err)
		}
	default:
		profile.Status = KILDNEDN01StatusInvalid
		return profile, errors.New("extentTimestamp missing or wrong type")
	}
	profile.ExtentTimestamp = ts
	if time.Since(ts) > 365*24*time.Hour {
		profile.Status = KILDNEDN01StatusInvalid
		return profile, errors.New("extentTimestamp older than 365 days")
	}

	// coverage
	cov, ok := evidence["coverage"].(float64)
	if !ok {
		switch v := evidence["coverage"].(type) {
		case int:
			cov = float64(v)
		case int8:
			cov = float64(v)
		case int16:
			cov = float64(v)
		case int32:
			cov = float64(v)
		case int64:
			cov = float64(v)
		case uint:
			cov = float64(v)
		case uint8:
			cov = float64(v)
		case uint16:
			cov = float64(v)
		case uint32:
			cov = float64(v)
		case uint64:
			cov = float64(v)
		default:
			profile.Status = KILDNEDN01StatusInvalid
			return profile, errors.New("coverage missing or not numeric")
		}
	}
	if cov < 0.0 || cov > 1.0 {
		profile.Status = KILDNEDN01StatusInvalid
		return profile, fmt.Errorf("coverage %.4f out of bounds [0,1]", cov)
	}
	profile.Coverage = cov

	// denominator
	denom, ok := evidence["denominator"].(int)
	if !ok {
		switch v := evidence["denominator"].(type) {
		case int8:
			denom = int(v)
		case int16:
			denom = int(v)
		case int32:
			denom = int(v)
		case int64:
			denom = int(v)
		case uint:
			denom = int(v)
		case uint8:
			denom = int(v)
		case uint16:
			denom = int(v)
		case uint32:
			denom = int(v)
		case uint64:
			denom = int(v)
		default:
			profile.Status = KILDNEDN01StatusInvalid
			return profile, errors.New("denominator missing or not integer")
		}
	}
	if denom <= 0 {
		profile.Status = KILDNEDN01StatusInvalid
		return profile, fmt.Errorf("denominator %d must > 0", denom)
	}
	profile.Denominator = denom

	// rightsCost (optional)
	rc, ok := evidence["rightsCost"].(float64)
	if ok {
		if rc < 0 {
			profile.Status = KILDNEDN01StatusInvalid
			return profile, fmt.Errorf("rightsCost negative: %.4f", rc)
		}
		profile.RightsCost = rc
	}

	// rareEventCount
	rare, ok := evidence["rareEventCount"].(int)
	if !ok {
		switch v := evidence["rareEventCount"].(type) {
		case int8:
			rare = int(v)
		case int16:
			rare = int(v)
		case int32:
			rare = int(v)
		case int64:
			rare = int(v)
		case uint:
			rare = int(v)
		case uint8:
			rare = int(v)
		case uint16:
			rare = int(v)
		case uint32:
			rare = int(v)
		case uint64:
			rare = int(v)
		default:
			profile.Status = KILDNEDN01StatusInvalid
			return profile, errors.New("rareEventCount missing or not integer")
		}
	}
	if rare < 0 {
		profile.Status = KILDNEDN01StatusInvalid
		return profile, fmt.Errorf("rareEventCount negative: %d", rare)
	}
	profile.RareEventCount = rare

	profile.Status = KILDNEDN01StatusValid
	return profile, nil
}

// Validate returns error if profile status is not valid.
func (p *KILDNEDN01Profile) Validate() error {
	if p.Status == KILDNEDN01StatusValid {
		return nil
	}
	return errors.New("profile validation failed")
}
