package historical

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

// KILDA09BenchmarkResult holds synthetic benchmark metrics
type KILDA09BenchmarkResult struct {
	DataSize        int
	CurationQuality bool
	UniqueSamples   int
	EvidenceGrades  float64
	MissingCount    int
	InvalidCount    int
	NegativeCount   int
	DataVersion     string
	FitVersion      string
	Seed            int64
	QualityScore    float64
	Signature       string
}

// KILDA09RunBenchmark generates deterministic synthetic result for given size and curation flag.
// It uses a seeded hash to generate predictable values.
func KILDA09RunBenchmark(dataSize int, curation bool, seed int64) KILDA09BenchmarkResult {
	// Compute base values deterministically
	seedVal := int64(dataSize*1000) ^ seed
	hash := md5.New()
	fmt.Fprintf(hash, "%d-%t-%d", seedVal, curation, dataSize)
	sum := hash.Sum(nil)
	sign := hex.EncodeToString(sum[:4])

	// Unique samples: proportional to dataSize
	unique := dataSize / 2
	if curation {
		unique += dataSize / 10 // curated adds more unique ratio
	}

	// Evidence grades: between 0.5 and 1.0
	evidence := 0.5 + (float64(dataSize%100) / 200.0)
	if curation {
		evidence += 0.2
		if evidence > 1.0 {
			evidence = 1.0
		}
	}

	// counts scaled
	missing := dataSize / 20
	if curation {
		missing = missing / 2
	}
	invalid := dataSize / 50
	if curation {
		invalid = invalid / 2
	}
	negative := dataSize / 40
	if curation {
		negative = negative / 3
	}

	// versions
	dataVer := fmt.Sprintf("D%04d", dataSize%1000)
	fitVer := fmt.Sprintf("F%04d", (dataSize+int(seedVal))%1000)

	// quality score: base + curation bonus
	baseScore := float64(dataSize) * 0.4
	if curation {
		baseScore *= 1.2
	}
	if baseScore > float64(dataSize)*0.9 {
		baseScore = float64(dataSize) * 0.9
	}

	return KILDA09BenchmarkResult{
		DataSize:        dataSize,
		CurationQuality: curation,
		UniqueSamples:   unique,
		EvidenceGrades:  evidence,
		MissingCount:    missing,
		InvalidCount:    invalid,
		NegativeCount:   negative,
		DataVersion:     dataVer,
		FitVersion:      fitVer,
		Seed:            seedVal,
		QualityScore:    baseScore,
		Signature:       sign,
	}
}
