package historical

import (
	"testing"
	"time"
)

// helper builds a sequential data slice.
func sequentialData(total int) []float64 {
	d := make([]float64, total)
	for i := range d {
		d[i] = float64(i)
	}
	return d
}

func TestFeatureTensorBasic(t *testing.T) {
	assetIDs := []string{"A", "B"}
	featureIDs := []string{"f0", "f1", "f2"}
	// four time points
	ts := []time.Time{time.Now(), time.Now().Add(time.Minute), time.Now().Add(2 * time.Minute), time.Now().Add(3 * time.Minute)}
	n, m, tau := len(assetIDs), len(featureIDs), len(ts)
	data := sequentialData(n * m * tau)
	mask := make([]bool, n*m*tau)
	for i := range mask {
		mask[i] = true
	}
	units := map[string]string{"f0": "USD", "f1": "USD", "f2": "USD"}
	tns, err := NewFeatureTensor(assetIDs, featureIDs, ts, data, mask, units, "hash1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// check indices
	val, obs, err := tns.Get(0, 1, 2)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if !obs {
		t.Fatalf("expected observed flag true at [0,1,2]")
	}
	expected := float64(0*m*tau + 1*tau + 2) // =6
	if val != expected {
		t.Fatalf("expected %v got %v", expected, val)
	}

	// name based lookup
	val2, obs2, err := tns.GetByIDs("A", "f1", 2)
	if err != nil {
		t.Fatalf("GetByIDs error: %v", err)
	}
	if !obs2 {
		t.Fatalf("expected observed flag true for name lookup")
	}
	if val2 != expected {
		t.Fatalf("expected %v got %v", expected, val2)
	}

	// test mask false
	mask[5] = false // asset 0, feature 1, lag 1 -> index 0*12+1*4+1=5
	val3, obs3, _ := tns.Get(0, 1, 1)
	if obs3 {
		t.Fatalf("expected missing flag false for index 5 after mask change")
	}
	if val3 != 5 {
		t.Fatalf("value mismatch after mask change: %v", val3)
	}

	// test copy safety
	data[0] = 999
	val4, _, _ := tns.Get(0, 0, 0)
	if val4 == 999 {
		t.Fatalf("tensor data mutated after original slice change")
	}
}

func TestFeatureTensorErrors(t *testing.T) {
	assetIDs := []string{"A", "A"}
	featureIDs := []string{"f0", "f1"}
	ts := []time.Time{time.Now()}
	data := []float64{0}
	mask := []bool{true}
	units := map[string]string{}
	if _, err := NewFeatureTensor(assetIDs, featureIDs, ts, data, mask, units, "h"); err == nil {
		t.Fatalf("expected duplicate asset error")
	}

	// overflow test – use dimensions that trigger overflow relative to small maxTensorSize
	largeAssetIDs := make([]string, 10)
	for i := 0; i < 10; i++ {
		largeAssetIDs[i] = "A" + string(rune('0'+i))
	}
	largeFeatureIDs := make([]string, 10)
	for i := 0; i < 10; i++ {
		largeFeatureIDs[i] = "f" + string(rune('0'+i))
	}
	largeTimestamps := make([]time.Time, 20)
	for i := range largeTimestamps {
		largeTimestamps[i] = time.Now().Add(time.Duration(i) * time.Minute)
	}
	total := 10 * 10 * 20
	largeData := make([]float64, total)
	largeMask := make([]bool, total)
	if _, err := NewFeatureTensor(largeAssetIDs, largeFeatureIDs, largeTimestamps, largeData, largeMask, units, "h"); err == nil {
		t.Fatalf("expected overflow error")
	}
}
