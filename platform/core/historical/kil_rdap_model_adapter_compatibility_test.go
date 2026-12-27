package historical

import (
	"testing"
)

// generateSyntheticData creates a representative KILRDAPRD04Data value.
func KILRDAPRD04generateSyntheticData() KILRDAPRD04Data {
	return KILRDAPRD04Data{
		ID:    "test-id-001",
		Name:  "Test Model",
		Units: "USD",
		Value: 12345.6789,
		Flags: []string{"flag1", "flag2"},
	}
}

func TestKILRDAPRD04JSONRoundtrip(t *testing.T) {
	original := KILRDAPRD04generateSyntheticData()
	adapter := KILRDAPRD04JSONAdapter{}
	encoded, err := adapter.EncodeData(original)
	if err != nil {
		t.Fatalf("JSON encode failed: %v", err)
	}
	decoded, err := adapter.DecodeData(encoded)
	if err != nil {
		t.Fatalf("JSON decode failed: %v", err)
	}
	if err := KILRDAPRD04Compare(original, decoded); err != nil {
		t.Fatalf("JSON roundtrip mismatch: %v", err)
	}
}

func TestKILRDAPRD04CustomRoundtrip(t *testing.T) {
	original := KILRDAPRD04generateSyntheticData()
	adapter := KILRDAPRD04CustomAdapter{}
	encoded, err := adapter.EncodeData(original)
	if err != nil {
		t.Fatalf("Custom encode failed: %v", err)
	}
	decoded, err := adapter.DecodeData(encoded)
	if err != nil {
		t.Fatalf("Custom decode failed: %v", err)
	}
	if err := KILRDAPRD04Compare(original, decoded); err != nil {
		t.Fatalf("Custom roundtrip mismatch: %v", err)
	}
}

func TestKILRDAPRD04CrossAdapter(t *testing.T) {
	original := KILRDAPRD04generateSyntheticData()
	jsonAdapter := KILRDAPRD04JSONAdapter{}
	customAdapter := KILRDAPRD04CustomAdapter{}

	jsonEncoded, err := jsonAdapter.EncodeData(original)
	if err != nil {
		t.Fatalf("JSON encode failed: %v", err)
	}
	_, err = customAdapter.DecodeData(jsonEncoded)
	if err == nil {
		// The custom adapter intentionally expects pipe delimiters; a JSON string should fail.
		t.Errorf("Cross adapter decode succeeded unexpectedly with JSON payload: %s", jsonEncoded)
	}

	customEncoded, err := customAdapter.EncodeData(original)
	if err != nil {
		t.Fatalf("Custom encode failed: %v", err)
	}
	_, err = jsonAdapter.DecodeData(customEncoded)
	if err == nil {
		// JSON decoder expects JSON; pipe string should fail.
		t.Errorf("Cross adapter decode succeeded unexpectedly with custom payload: %s", customEncoded)
	}
}

func TestKILRDAPRD04MissingField(t *testing.T) {
	// JSON adapter should error on missing required field
	adapter := KILRDAPRD04JSONAdapter{}
	badJSON := `{"Name":"NoID","Units":"USD","Value":123}`
	if _, err := adapter.DecodeData(badJSON); err == nil {
		t.Errorf("JSON decoder did not error on missing ID field")
	}
	// Custom adapter should error on malformed string
	customAdapter := KILRDAPRD04CustomAdapter{}
	badCustom := "|MissingID|USD|123|flag1"
	if _, err := customAdapter.DecodeData(badCustom); err == nil {
		t.Errorf("Custom decoder did not error on malformed payload")
	}
}

func TestKILRDAPRD04UnknownFieldMasking(t *testing.T) {
	// In this synthetic example, decode ignores unknown fields automatically.
	// The mask function is trivial; we just ensure it does not panic.
	var d *KILRDAPRD04Data
	KILRDAPRD04MaskUnknownMask(d)
}
