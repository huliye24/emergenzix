package historical

import (
    "errors"
    "math"
)

// LagCorrelation holds the lag value and the Pearson correlation coefficient
// between two aligned time series x and y for that lag.
// A positive lag k means x leads y (compare x[t] with y[t+k]).
// The lag range is [-maxLag, maxLag] where maxLag is the maximum lag requested.
// When the overlap length for a lag is less than 2 or if the variance of
// either series in the overlapping window is zero, the correlation is NaN.
//
// Eg. lag 0 compares x[0:] with y[0:] with full overlap.
// For lag +1 compares x[0:n-1] with y[1:n]; for lag -1 compares x[1:n] with y[0:n-1].
//
// The function does not modify the input slices.
func CorrelationLags(x, y []float64, maxLag int, minOverlap ...int) ([]LagCorrelation, error) {
    if len(x) == 0 || len(y) == 0 {
        return nil, errors.New("input slices must be non-empty")
    }
    if len(x) != len(y) {
        return nil, errors.New("input slices must have equal length")
    }
    if maxLag < 0 {
        return nil, errors.New("maxLag must be non-negative")
    }
    minOverlapN := 2
    if len(minOverlap) > 1 {
        return nil, errors.New("at most one minOverlap may be supplied")
    }
    if len(minOverlap) == 1 {
        if minOverlap[0] < 2 {
            return nil, errors.New("minOverlap must be at least 2")
        }
        minOverlapN = minOverlap[0]
    }
    const maxCrossLagWork = int64(10_000_000)
    if int64(maxLag) > (1<<40) || int64(2*maxLag+1) > maxCrossLagWork/int64(len(x)) {
        return nil, errors.New("cross-lag work exceeds bounded maximum")
    }
    for i := range x {
        if math.IsNaN(x[i]) || math.IsInf(x[i], 0) || math.IsNaN(y[i]) || math.IsInf(y[i], 0) {
            return nil, errors.New("input contains non-finite value")
        }
    }

    result := make([]LagCorrelation, 0, 2*maxLag+1)
    n := len(x)
    for lag := -maxLag; lag <= maxLag; lag++ {
        var startX, endX, startY, endY int
        if lag >= 0 {
            startX = 0
            endX = n - lag
            startY = lag
            endY = n
        } else {
            startX = -lag
            endX = n
            startY = 0
            endY = n + lag
        }
        if startX >= endX || startY >= endY {
            result = append(result, LagCorrelation{Lag: lag, Corr: math.NaN()})
            continue
        }
        lenOverlap := endX - startX
        if lenOverlap < minOverlapN {
            result = append(result, LagCorrelation{Lag: lag, Corr: math.NaN()})
            continue
        }
        sumX, sumY, sumXY, sumX2, sumY2 := 0.0, 0.0, 0.0, 0.0, 0.0
        for i := 0; i < lenOverlap; i++ {
            xi := x[startX+i]
            yi := y[startY+i]
            sumX += xi
            sumY += yi
            sumXY += xi * yi
            sumX2 += xi * xi
            sumY2 += yi * yi
        }
        if math.IsNaN(sumX) || math.IsInf(sumX, 0) || math.IsNaN(sumY) || math.IsInf(sumY, 0) ||
            math.IsNaN(sumXY) || math.IsInf(sumXY, 0) || math.IsNaN(sumX2) || math.IsInf(sumX2, 0) ||
            math.IsNaN(sumY2) || math.IsInf(sumY2, 0) {
            return nil, errors.New("non-finite correlation arithmetic")
        }
        ns := float64(lenOverlap)
        meanX := sumX / ns
        meanY := sumY / ns
        varX := sumX2/ns - meanX*meanX
        varY := sumY2/ns - meanY*meanY
        stdX := math.Sqrt(varX)
        stdY := math.Sqrt(varY)
        var corr float64
        if stdX == 0 || stdY == 0 {
            corr = math.NaN()
        } else {
            cov := sumXY/ns - meanX*meanY
            corr = cov / (stdX * stdY)
            if math.IsNaN(corr) || math.IsInf(corr, 0) {
                return nil, errors.New("non-finite correlation result")
            }
        }
        // Clamp numerical noise to exact ±1 for perfect linear relations
        if !math.IsNaN(corr) {
            if math.Abs(corr-1) < 1e-12 {
                corr = 1
            } else if math.Abs(corr+1) < 1e-12 {
                corr = -1
            }
        }
        result = append(result, LagCorrelation{Lag: lag, Corr: corr})
    }
    return result, nil
}

// LagCorrelation represents the correlation at a specific lag.
// Corr will be NaN if the correlation is undefined.
type LagCorrelation struct {
    Lag  int
    Corr float64
}
