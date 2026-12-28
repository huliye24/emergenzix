package historical

import "testing"

func TestDwell269(t *testing.T) {
	v := []DwellObservation{{"a", "A", 1, 1}, {"a", "B", 2, 2}, {"a", "B", 3, 3}, {"a", "A", 4, 4}, {"a", "B", 6, 6}, {"b", "A", 6, 6}}
	run := func(v []DwellObservation) (DwellReport, bool) {
		return StateDwell(v, []string{"a", "b"}, []string{"A", "B"}, []int{1, 2, 6}, 1, 1, 6)
	}
	r, ok := run(v)
	if !ok || r.Expected != 12 || len(r.Episodes) != 5 || r.Table["A"][0].Censored != 1 || r.Table["B"][1].ExitRate != 1 || r.Table["B"][2].Defined || !r.Episodes[3].Left {
		t.Fatal(r)
	}
	v[1] = v[0]
	if _, ok := run(v); ok {
		t.Fatal("duplicate")
	}
}
