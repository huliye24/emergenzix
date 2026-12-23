package strategy

import "testing"

func TestBrain181C1Decide(t *testing.T) {
	tests := []struct {
		name                 string
		incumbent, candidate CandidateRecord
		want                 bool
	}{
		{"candidate stronger by 3", CandidateRecord{Score: 10, Qualified: true}, CandidateRecord{Score: 13, Qualified: true}, true},
		{"candidate stronger by 2", CandidateRecord{Score: 10, Qualified: true}, CandidateRecord{Score: 12, Qualified: true}, false},
		{"candidate equal score", CandidateRecord{Score: 10, Qualified: true}, CandidateRecord{Score: 10, Qualified: true}, false},
		{"candidate unqualified", CandidateRecord{Score: 10, Qualified: true}, CandidateRecord{Score: 12, Qualified: false}, false},
		{"incumbent unqualified, candidate qualified", CandidateRecord{Score: 8, Qualified: false}, CandidateRecord{Score: 10, Qualified: true}, true},
		{"incumbent unqualified, candidate unqualified", CandidateRecord{Score: 8, Qualified: false}, CandidateRecord{Score: 12, Qualified: false}, false},
		{"candidate lower score", CandidateRecord{Score: 10, Qualified: true}, CandidateRecord{Score: 8, Qualified: true}, false},
	}

	brain := &Brain181C1{}

	for _, tc := range tests {
		if got := brain.Decide(tc.incumbent, tc.candidate); got != tc.want {
			t.Errorf("%s: decide(%+v, %+v) = %v, want %v", tc.name, tc.incumbent, tc.candidate, got, tc.want)
		}
	}
}
