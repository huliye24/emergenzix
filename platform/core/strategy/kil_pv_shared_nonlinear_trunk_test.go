package strategy

import (
	"math"
	"reflect"
	"testing"
)

func kilPV03fixture() *KILPV03Network {
	return &KILPV03Network{W1: [][]float64{{.2, -.3}, {-.1, .4}}, B1: []float64{.01, -.02}, Wpol: [][]float64{{.3, -.4}, {.5, .6}}, Bpol: []float64{.05, -.05}, Wval: []float64{.6, -.3}, Bval: .02}
}
func kilPV03close(a, b float64) bool { return math.Abs(a-b) < 1e-8 }
func TestKILPV03ForwardAndRawGradient(t *testing.T) {
	n := &KILPV03Network{W1: [][]float64{{1}}, B1: []float64{0}, Wpol: [][]float64{{1}, {2}}, Bpol: []float64{0, 0}, Wval: []float64{3}, Bval: 0}
	x := []float64{0}
	l, v, e := n.KILPV03Forward(x)
	if e != nil || !reflect.DeepEqual(l, []float64{0, 0}) || v != 0 {
		t.Fatal(l, v, e)
	}
	g, e := n.KILPV03Backward(x, []bool{false, true}, []float64{2, 0}, 3)
	if e != nil || g.DBpol[0] != 2 || g.DBpol[1] != 0 || g.DBval != 3 || g.DB1[0] != 11 || g.DX[0] != 11 || g.DWpol[1][0] != 0 {
		t.Fatal(g, e)
	}
	n = kilPV03fixture()
	x = []float64{1, -1}
	l, v, e = n.KILPV03Forward(x)
	a, b := math.Tanh(.51), math.Tanh(-.52)
	if e != nil || !kilPV03close(l[0], .05+.3*a-.4*b) || !kilPV03close(l[1], -.05+.5*a+.6*b) || !kilPV03close(v, .02+.6*a-.3*b) {
		t.Fatal(l, v, e)
	}
}
func TestKILPV03FiniteDifferenceAllParametersAndInput(t *testing.T) {
	n := kilPV03fixture()
	x := []float64{.7, -.2}
	g, e := n.KILPV03Backward(x, []bool{false, false}, []float64{.4, -.3}, .7)
	if e != nil {
		t.Fatal(e)
	}
	loss := func() float64 {
		l, v, e := n.KILPV03Forward(x)
		if e != nil {
			t.Fatal(e)
		}
		return .4*l[0] - .3*l[1] + .7*v
	}
	check := func(p *float64, want float64) {
		v := *p
		const h = 1e-6
		*p = v + h
		a := loss()
		*p = v - h
		b := loss()
		*p = v
		if math.Abs((a-b)/(2*h)-want) > 1e-7 {
			t.Fatal(v, want, (a-b)/(2*h))
		}
	}
	for j := range n.W1 {
		for k := range n.W1[j] {
			check(&n.W1[j][k], g.DW1[j][k])
		}
		check(&n.B1[j], g.DB1[j])
		check(&n.Wval[j], g.DWval[j])
	}
	for j := range n.Wpol {
		for k := range n.Wpol[j] {
			check(&n.Wpol[j][k], g.DWpol[j][k])
		}
		check(&n.Bpol[j], g.DBpol[j])
	}
	check(&n.Bval, g.DBval)
	for j := range x {
		check(&x[j], g.DX[j])
	}
}
func TestKILPV03CombinedMaskAndImmutable(t *testing.T) {
	n := kilPV03fixture()
	before := kilPV03fixture()
	x := []float64{1, -1}
	mask := []bool{false, true}
	dl := []float64{2, 0}
	p, e := n.KILPV03Backward(x, mask, dl, 0)
	v, e2 := n.KILPV03Backward(x, []bool{true, true}, []float64{0, 0}, 3)
	g, e3 := n.KILPV03Backward(x, mask, dl, 3)
	if e != nil || e2 != nil || e3 != nil {
		t.Fatal(e, e2, e3)
	}
	for j := range g.DB1 {
		if !kilPV03close(g.DB1[j], p.DB1[j]+v.DB1[j]) || g.DWpol[1][j] != 0 || v.DWpol[0][j] != 0 {
			t.Fatal(g, p, v)
		}
	}
	for j := range g.DX {
		if !kilPV03close(g.DX[j], p.DX[j]+v.DX[j]) {
			t.Fatal(g, p, v)
		}
	}
	g.DW1[0][0] = 99
	g.DX[0] = 99
	if !reflect.DeepEqual(n, before) || !reflect.DeepEqual(x, []float64{1, -1}) || !reflect.DeepEqual(mask, []bool{false, true}) || !reflect.DeepEqual(dl, []float64{2, 0}) {
		t.Fatal("mutated input")
	}
	if q, e := n.KILPV03Backward(x, mask, []float64{2, 1}, 0); e == nil || q != nil {
		t.Fatal(q, e)
	}
}
func TestKILPV03SaturationAndExtreme(t *testing.T) {
	n := &KILPV03Network{W1: [][]float64{{1}}, B1: []float64{20}, Wpol: [][]float64{{1}}, Bpol: []float64{0}, Wval: []float64{1}, Bval: 0}
	g, e := n.KILPV03Backward([]float64{0}, []bool{false}, []float64{1}, 0)
	want := 4 * math.Exp(-40) / math.Pow(1+math.Exp(-40), 2)
	if e != nil || g.DB1[0] <= 0 || math.Abs(g.DB1[0]-want) > want*1e-13 {
		t.Fatal(g, e, want)
	}
	n.B1[0] = 1000
	if q, e := n.KILPV03Backward([]float64{0}, []bool{false}, []float64{1}, 0); e == nil || q != nil {
		t.Fatal("unrepresentable nonzero derivative", q, e)
	}
	n = &KILPV03Network{W1: [][]float64{{math.MaxFloat64, math.MaxFloat64, -math.MaxFloat64}}, B1: []float64{0}, Wpol: [][]float64{{1}}, Bpol: []float64{0}, Wval: []float64{1}, Bval: 0}
	l, v, e := n.KILPV03Forward([]float64{1, 1, 1})
	if e != nil || l[0] != 1 || v != 1 {
		t.Fatal(l, v, e)
	}
	n.W1[0][2] = 0
	if l, v, e = n.KILPV03Forward([]float64{1, 1, 1}); e == nil || l != nil || v != 0 {
		t.Fatal(l, v, e)
	}
}
func TestKILPV03InvalidInputsAtomic(t *testing.T) {
	n := kilPV03fixture()
	for _, x := range [][]float64{nil, {math.NaN(), 0}, {math.Inf(1), 0}} {
		if l, v, e := n.KILPV03Forward(x); e == nil || l != nil || v != 0 {
			t.Fatal(l, v, e)
		}
	}
	for _, mask := range [][]bool{nil, {true}} {
		if g, e := n.KILPV03Backward([]float64{0, 0}, mask, []float64{0, 0}, 0); e == nil || g != nil {
			t.Fatal(g, e)
		}
	}
	n.Wpol[1] = nil
	if l, v, e := n.KILPV03Forward([]float64{0, 0}); e == nil || l != nil || v != 0 {
		t.Fatal(l, v, e)
	}
	n = kilPV03fixture()
	n.W1 = make([][]float64, KILPV03MaxDimension+1)
	if l, _, e := n.KILPV03Forward([]float64{0, 0}); e == nil || l != nil {
		t.Fatal(l, e)
	}
}

func TestKILPV03ReviewerSubnormalLocalDerivative(t *testing.T) {
	n := &KILPV03Network{W1: [][]float64{{1}}, B1: []float64{373}, Wpol: [][]float64{{1}}, Bpol: []float64{0}, Wval: []float64{1}, Bval: 0}
	if q, e := n.KILPV03Backward([]float64{0}, []bool{false}, []float64{1e300}, 0); e == nil || q != nil {
		t.Fatal("subnormal derivative rounded before rescaling", q, e)
	}
	q, e := n.KILPV03Backward([]float64{0}, []bool{true}, []float64{0}, 0)
	if e != nil || q.DB1[0] != 0 || q.DX[0] != 0 {
		t.Fatal("zero upstream must remain zero", q, e)
	}
}
