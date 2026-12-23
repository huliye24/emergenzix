package ktb

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// KILTrialKey defines a comparison key for running a trial.
// Its string representation is deterministic across runs that share the same parameters.
// Any required field missing yields an error on Key().
// All fields are required except Seed which may be zero.

type KILTrialKey struct {
	RunID       string // unique run identifier
	Fixture     string // fixture identifier
	CompileArgs string // compiler flags/args
	Concurrency int    // parallelism level
	Seed        int64  // random seed
	TestCase    string // test case name
}

// Key returns a stable JSON string of the key fields or an error if required fields are missing.
func (k *KILTrialKey) Key() (string, error) {
	if k.RunID == "" {
		return "", errors.New("RunID is required")
	}
	if k.Fixture == "" {
		return "", errors.New("Fixture is required")
	}
	if k.CompileArgs == "" {
		return "", errors.New("CompileArgs is required")
	}
	if k.Concurrency == 0 {
		return "", errors.New("Concurrency is required")
	}
	if k.TestCase == "" {
		return "", errors.New("TestCase is required")
	}

	// Build map and marshal with sorted keys.
	m := map[string]interface{}{
		"run_id":       k.RunID,
		"fixture":      k.Fixture,
		"compile_args": k.CompileArgs,
		"concurrency":  k.Concurrency,
		"seed":         k.Seed,
		"test_case":    k.TestCase,
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		b, _ := json.Marshal(key)
		buf.Write(b)
		buf.WriteByte(':')
		b, _ = json.Marshal(m[key])
		buf.Write(b)
	}
	buf.WriteByte('}')
	return buf.String(), nil
}

// String implements fmt.Stringer.
func (k *KILTrialKey) String() string {
	s, _ := k.Key()
	return s
}

// NewKILTrialKey constructs a key and validates it.
func NewKILTrialKey(runID, fixture, compileArgs string, concurrency int, seed int64, testCase string) (*KILTrialKey, error) {
	k := &KILTrialKey{RunID: runID, Fixture: fixture, CompileArgs: compileArgs, Concurrency: concurrency, Seed: seed, TestCase: testCase}
	if _, err := k.Key(); err != nil {
		return nil, fmt.Errorf("invalid key: %w", err)
	}
	return k, nil
}
