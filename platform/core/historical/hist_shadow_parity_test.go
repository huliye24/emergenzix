package historical

import "testing"

func histShadowFixture() []HistResultEnvelope {
	h, d := histEngineFixture()
	a := HistExperimentAttempt{"r", "1", "cpu", "code", 1}
	r, _ := HistResultV1("BTCUSDT", 1, "data", a, h, d)
	return []HistResultEnvelope{r}
}
func TestHistShadow(t *testing.T) {
	a, b := histShadowFixture(), histShadowFixture()
	a[0].Attempt.Worker = "a10"
	if e := HistShadowParity(a, b, false); e != nil {
		t.Fatal(e)
	}
	b[0].Business.Decisions[0].State = "other"
	b[0].Digest, _ = b[0].Business.Digest()
	if HistShadowParity(a, b, false) == nil || HistShadowParity(a, nil, false) == nil {
		t.Fatal("decision")
	}
}
