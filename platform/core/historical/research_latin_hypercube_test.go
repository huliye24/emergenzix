package historical

import (
	"reflect"
	"testing"
)

func TestLatinHypercube(t *testing.T) {
	for _, n := range []int{1, 19, 10000} {
		a, e := LatinHypercube(17, n, 8)
		if e != nil {
			t.Fatal(e)
		}
		b, _ := LatinHypercube(17, n, 8)
		c, _ := LatinHypercube(18, n, 8)
		if !reflect.DeepEqual(a, b) || reflect.DeepEqual(a.Points, c.Points) {
			t.Fatal("seed")
		}
		for j := 0; j < a.D; j++ {
			seen := make([]bool, n)
			for _, row := range a.Points {
				x := row[j]
				k := int(x * float64(n))
				if x < 0 || x >= 1 || seen[k] {
					t.Fatal(x, j)
				}
				seen[k] = true
			}
		}
		a.Points[0][0] = -1
		if n > 1 && a.Points[1][0] < 0 {
			t.Fatal("alias")
		}
	}
	for _, p := range [][2]int{{0, 1}, {1, 0}, {1, 33}, {10001, 1}, {int(^uint(0) >> 1), 2}} {
		if _, e := LatinHypercube(0, p[0], p[1]); e == nil {
			t.Fatal(p)
		}
	}
}
func BenchmarkLatin1000x8(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, e := LatinHypercube(17, 1000, 8); e != nil {
			b.Fatal(e)
		}
	}
}
