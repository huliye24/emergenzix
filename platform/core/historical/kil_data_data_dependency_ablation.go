package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
)

const (
	KILDA24INVALID = "INVALID"
	KILDA24UNKNOWN = "UNKNOWN"
)

// KILDA24Dataset represents a synthetic dataset with immutable data.
type KILDA24Dataset struct {
	ID   string   // deterministic canonical ID
	Data []string // frozen content
}

// KILDA24CreateDataset returns a new immutable dataset with deterministic ID
// computed from the provided data slice (sorted, deduped). The id argument
// is the name of the dataset for documentation purposes and is not used in the
// hash to keep the ID purely data‑based.
func KILDA24CreateDataset(name string, data []string) *KILDA24Dataset {
	if name == "" {
		name = KILDA24UNKNOWN
	}
	// make a copy and deduplicate
	uniq := kilda24UniqueSorted(data)
	id := kilda24GenerateDeterministicID(uniq)
	return &KILDA24Dataset{
		ID:   id,
		Data: uniq,
	}
}

func kilda24UniqueSorted(input []string) []string {
	m := map[string]bool{}
	for _, v := range input {
		m[v] = true
	}
	uniq := make([]string, 0, len(m))
	for k := range m {
		uniq = append(uniq, k)
	}
	sort.Strings(uniq)
	return uniq
}

func kilda24GenerateDeterministicID(data []string) string {
	h := sha256.New()
	for _, v := range data {
		h.Write([]byte(v))
		h.Write([]byte{0}) // separator
	}
	return hex.EncodeToString(h.Sum(nil))
}

// KILDA24ModelMetric holds a simple numeric score and a flag indicating
// whether the gain was positive relative to baseline.
type KILDA24ModelMetric struct {
	BaselineScore   float64
	EnrichedScore   float64
	Gain            float64
	GainPositive    bool
	DataSizeRatio   float64
	ComputationCost float64 // mock cost proportional to enriched size
}

// KILDA24ComputeModelPerformance returns a deterministic score for a dataset
// based purely on the number of unique data entries. The formula is simple:
// score = len(Data) * 1.0 . This is a stand‑in for a complex ML evaluation.
func KILDA24ComputeModelPerformance(d *KILDA24Dataset) (float64, error) {
	if d == nil || len(d.Data) == 0 {
		return 0, errors.New(KILDA24INVALID)
	}
	return float64(len(d.Data)), nil
}

// KILDA24CompareBaselineEnriched calculates performance metrics,
// data size ratio and a mock computation cost (set to enriched size).
func KILDA24CompareBaselineEnriched(baseline, enriched *KILDA24Dataset) (*KILDA24ModelMetric, error) {
	if baseline == nil || enriched == nil {
		return nil, errors.New(KILDA24INVALID)
	}
	bScore, err := KILDA24ComputeModelPerformance(baseline)
	if err != nil {
		return nil, err
	}
	eScore, err := KILDA24ComputeModelPerformance(enriched)
	if err != nil {
		return nil, err
	}
	gain := eScore - bScore
	metric := &KILDA24ModelMetric{
		BaselineScore:   bScore,
		EnrichedScore:   eScore,
		Gain:            gain,
		GainPositive:    gain > 0,
		DataSizeRatio:   float64(len(enriched.Data)) / float64(len(baseline.Data)),
		ComputationCost: float64(len(enriched.Data)),
	}
	return metric, nil
}

// KILDA24Validate returns nil if the dataset is non‑nil and contains data.
func KILDA24Validate(d *KILDA24Dataset) error {
	if d == nil || len(d.Data) == 0 {
		return errors.New(KILDA24INVALID)
	}
	return nil
}
