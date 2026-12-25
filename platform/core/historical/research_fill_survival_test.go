package historical

import (
    "testing"
)

func TestComputeKM_AllCensored(t *testing.T) {
    obs := []Observation{
        {ID: "a", Duration: 10, Event: false, Censor: CensorAdministrative},
        {ID: "b", Duration: 20, Event: false, Censor: CensorAdministrative},
    }
    res, err := ComputeKM(obs, 10)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res.Survival) != 2 {
        t.Fatalf("expected 2 time points, got %d", len(res.Survival))
    }
    if res.Survival[1] != 1.0 {
        t.Fatalf("survival after all censored should remain 1, got %v", res.Survival[1])
    }
    if res.Median != nil {
        t.Fatalf("median should be nil when survival never falls below 0.5")
    }
}

func TestComputeKM_EventAndCensorAtSameTime(t *testing.T) {
	obs := []Observation{
		{ID: "event", Duration: 5, Event: true, Censor: CensorAdministrative},
		{ID: "censor", Duration: 5, Event: false, Censor: CensorAdministrative},
	}
	res, err := ComputeKM(obs, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Survival) != 1 || res.Survival[0] < 0.5-1e-12 || res.Survival[0] > 0.5+1e-12 {
		t.Fatalf("same-time event and censor must have risk set 2 and survival 0.5: %v", res.Survival)
	}
	if len(res.AtRisk) != 1 || res.AtRisk[0] != 2 || res.Events[0] != 1 || res.Censored[0] != 1 {
		t.Fatalf("same-time counts incorrect: %+v", res)
	}
	if res.Median == nil || *res.Median != 5 {
		t.Fatalf("median expected 5, got %v", res.Median)
	}
}

func TestComputeKM_AllEvents(t *testing.T) {
    obs := []Observation{
        {ID: "a", Duration: 5, Event: true, Censor: CensorAdministrative},
        {ID: "b", Duration: 10, Event: true, Censor: CensorAdministrative},
    }
    res, err := ComputeKM(obs, 10)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    expected := []float64{1.0 * (1 - 1/2.0), 1.0 * (1-1/1.0)} // [0.5, 0]
    if len(res.Survival) != 2 || res.Survival[0]-expected[0] > 1e-12 || res.Survival[1]-expected[1] > 1e-12 {
        t.Fatalf("survivals incorrect: %v", res.Survival)
    }
    if res.Median == nil || *res.Median != 5 {
        t.Fatalf("median expected 5, got %v", res.Median)
    }
}

func TestComputeKM_ZerosAndTies(t *testing.T) {
    obs := []Observation{
        {ID: "a", Duration: 0, Event: true, Censor: CensorAdministrative},
        {ID: "b", Duration: 0, Event: false, Censor: CensorAdministrative},
        {ID: "c", Duration: 10, Event: true, Censor: CensorAdministrative},
    }
    res, err := ComputeKM(obs, 10)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res.Survival) != 2 {
        t.Fatalf("expected 2 time points, got %d", len(res.Survival))
    }
    if res.Survival[0]-0.6666666666666666 > 1e-12 || res.Survival[0]-0.6666666666666666 < -1e-12 {
        t.Fatalf("survival at 0 incorrect: %v", res.Survival[0])
    }
    if res.Survival[1] != 0 {
        t.Fatalf("survival at 10 should be 0: got %v", res.Survival[1])
    }
    if res.Median == nil || *res.Median != 10 {
        t.Fatalf("median expected 10, got %v", res.Median)
    }
}

func TestComputeKM_UnknownCensorFlag(t *testing.T) {
    obs := []Observation{
        {ID: "a", Duration: 5, Event: false, Censor: CensorCompeting},
    }
    res, err := ComputeKM(obs, 10)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !res.Unknown {
        t.Fatalf("Expected Unknown flag to be set for competing censoring")
    }
}

func TestComputeKM_DUPID(t *testing.T) {
    obs := []Observation{
        {ID: "id1", Duration: 5, Event: true, Censor: CensorAdministrative},
        {ID: "id1", Duration: 10, Event: false, Censor: CensorAdministrative},
    }
    _, err := ComputeKM(obs, 10)
    if err == nil {
        t.Fatalf("expected duplicate ID error")
    }
}

