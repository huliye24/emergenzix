package historical

import (
    "errors"
    "fmt"
    "math"
)

// JSDis returns the Jensen-Shannon divergence of two empirical distributions
// represented by count arrays for the same categorical vocabulary. The
// distributions are normalized by their respective total counts.
//
// It validates that:
//   * both arrays have the same non‑empty length
//   * no count is negative
//   * total counts are positive (non‑zero)
//   * total counts do not overflow int64 when summed
//   * arrays do not contain values that would cause arithmetic overflow
//
// The function returns the JSD in base‑2 bits, the sample denominators of each
// distribution, and an error if validation fails.
//
// The calculation follows the definition from Lin (1991):
//   D_JS(p∥q) = (KL(p∥m) + KL(q∥m)) / 2  ,  m = (p + q)/2
// Zero terms are defined as 0 without smoothing.
const MaxJSVocabularySize = 256

func JSDis(pCounts, qCounts []int) (jsd float64, pTotal, qTotal int64, err error) {
    if len(pCounts) == 0 || len(qCounts) == 0 {
        return 0, 0, 0, errors.New("count arrays must be non‑empty")
    }
    if len(pCounts) != len(qCounts) {
        return 0, 0, 0, errors.New("count arrays must have the same length")
    }
    if len(pCounts) > MaxJSVocabularySize {
        return 0, 0, 0, errors.New("vocabulary exceeds allowed maximum")
    }

    var pSum, qSum int64 = 0, 0
    nv := len(pCounts)
    pProb := make([]float64, nv)
    qProb := make([]float64, nv)

    const maxInt64 = int64(^uint64(0) >> 1)
    for i := 0; i < nv; i++ {
        pc := int64(pCounts[i])
        qc := int64(qCounts[i])
        if pc < 0 {
            return 0, 0, 0, fmt.Errorf("negative count in pCounts at index %d", i)
        }
        if qc < 0 {
            return 0, 0, 0, fmt.Errorf("negative count in qCounts at index %d", i)
        }
        if pc > maxInt64-pSum || qc > maxInt64-qSum {
            return 0, 0, 0, errors.New("integer total overflow")
        }
        pSum += pc
        qSum += qc
    }

    if pSum == 0 || qSum == 0 {
        return 0, 0, 0, errors.New("total count for either distribution is zero")
    }

    // Normalize
    for i := 0; i < nv; i++ {
        pProb[i] = float64(pCounts[i]) / float64(pSum)
        qProb[i] = float64(qCounts[i]) / float64(qSum)
    }

    const ln2 = math.Ln2 // natural log of 2
    var klPQ, klQP float64
    for i := 0; i < nv; i++ {
        m := (pProb[i] + qProb[i]) / 2
        // Skip zero components: if p==0, term is 0
        if pProb[i] > 0 {
            klPQ += pProb[i] * math.Log(pProb[i]/m)
        }
        if qProb[i] > 0 {
            klQP += qProb[i] * math.Log(qProb[i]/m)
        }
    }
    jsd = (klPQ + klQP) / (2 * ln2)
    return jsd, pSum, qSum, nil
}
