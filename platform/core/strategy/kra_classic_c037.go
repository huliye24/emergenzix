package strategy

import "math"

const maxLag = 2

// LeadLagAnalysis scans lags from -maxLag to +maxLag to find the lag that maximizes the absolute Pearson correlation between the two series.
// It returns the lag value and the correlation coefficient. A negative lag indicates that x leads y; a positive lag indicates y leads x.
// The series are expected to be evenly sampled; when the lag produces no overlapping elements, that lag is skipped.
func LeadLagAnalysis(x, y []float64) (int, float64) {
    var bestLag int
    var bestCorr float64
    var bestAbs float64
    for lag := -maxLag; lag <= maxLag; lag++ {
        var xs, ys []float64
        for i := 0; i < len(x); i++ {
            j := i + lag
            if j < 0 || j >= len(y) {
                continue
            }
            xs = append(xs, x[i])
            ys = append(ys, y[j])
        }
        if len(xs) == 0 {
            continue
        }
        corr := pearsonCorr(xs, ys)
        abs := math.Abs(corr)
        if abs > bestAbs {
            bestLag = lag
            bestCorr = corr
            bestAbs = abs
        }
    }
    return bestLag, bestCorr
}

// pearsonCorr computes the Pearson correlation coefficient between two equal-length slices.
func pearsonCorr(x, y []float64) float64 {
    n := len(x)
    if n == 0 {
        return 0
    }
    var sx, sy float64
    for i := 0; i < n; i++ {
        sx += x[i]
        sy += y[i]
    }
    meanX := sx / float64(n)
    meanY := sy / float64(n)
    var cov, denX, denY float64
    for i := 0; i < n; i++ {
        dx := x[i] - meanX
        dy := y[i] - meanY
        cov += dx * dy
        denX += dx * dx
        denY += dy * dy
    }
    if denX == 0 || denY == 0 {
        return 0
    }
    return cov / math.Sqrt(denX*denY)
}
