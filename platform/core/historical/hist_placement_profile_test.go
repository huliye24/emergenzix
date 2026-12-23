package historical

import "testing"

func TestHistPlacementProfile_Validate(t *testing.T) {
	tests := []struct {
		name    string
		profile *HistPlacementProfile
		wantErr bool
		errMsg  string
	}{
		{"A10_SHARED valid", &HistPlacementProfile{Host: "kairos-r1", Registered: true}, false, ""},
		{"DEDICATED_CPU valid", &HistPlacementProfile{Host: "kairos-arena-01", Registered: true}, false, ""},
		{"KTB isolation test valid", &HistPlacementProfile{Host: "kairos-testbed-01", Registered: true, IsIsolationTest: true}, false, ""},
		{"KTB disallowed", &HistPlacementProfile{Host: "kairos-testbed-01", Registered: true}, true, "KTB host allowed only for isolation tests"},
		{"CPU_LIVE disallowed", &HistPlacementProfile{Host: "moodify-cpu", Registered: true}, true, "CPU_LIVE host disallowed for historical runs"},
		{"Unregistered host", &HistPlacementProfile{Host: "kairos-unknown", Registered: false}, true, "unknown host"},
		{"GPU disallowed", &HistPlacementProfile{Host: "kairos-r1", Registered: true, GPU: true}, true, "GPU devices disallowed for historical nodes"},
		{"Credentials disallowed", &HistPlacementProfile{Host: "kairos-r1", Registered: true, HasCredentials: true}, true, "credential environment disallowed for historical nodes"},
		{"Unknown host registered", &HistPlacementProfile{Host: "kairos-unknown", Registered: true}, true, "unknown host"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.profile.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("expected error %q, got nil", tt.errMsg)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr && err != nil && err.Error() != "invalid placement: "+tt.errMsg {
				t.Fatalf("expected error %q, got %q", tt.errMsg, err.Error())
			}
		})
	}
}
