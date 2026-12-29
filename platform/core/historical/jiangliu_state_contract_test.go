package historical

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"
)

func jlm01TimePtr(t time.Time) *time.Time { return &t }
func jlm01FloatPtr(v float64) *float64    { return &v }

func jlm01Fixture() JLM01Snapshot {
	closeAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	i := JLM01Identity{
		Symbol: "BTCUSDT", Timeframe: "1h", BarCloseAt: closeAt,
		DataID: "frozen-data-01", FeatureSetID: "measured-proxies", FeatureVersion: "v1",
	}
	return JLM01Snapshot{
		Schema: JLM01Schema, Identity: i, DecisionAt: closeAt.Add(time.Second),
		MaxAge: 2 * time.Second, PreviousBarClose: jlm01TimePtr(closeAt.Add(-time.Hour)),
		Bull: JLM01Channel{
			Identity: i, Status: JLM01Candidate, AvailableAt: jlm01TimePtr(closeAt),
			Coverage: JLM01Coverage{Observed: 1, Expected: 3},
			ProxyID:  "synthetic-bull-proxy", ProxyValue: jlm01FloatPtr(0),
		},
		Bear: JLM01Channel{
			Identity: i, Status: JLM01Observe, AvailableAt: jlm01TimePtr(closeAt.Add(time.Second)),
			Coverage: JLM01Coverage{Observed: 2, Expected: 4},
			ProxyID:  "synthetic-bear-proxy", ProxyValue: jlm01FloatPtr(2),
		},
	}
}

func jlm01Missing(c JLM01Channel) JLM01Channel {
	c.Status = JLM01Unknown
	c.Coverage.Observed = 0
	c.AvailableAt = nil
	c.ProxyValue = nil
	return c
}

func TestJLM01IndependentChannels(t *testing.T) {
	cases := []struct {
		name     string
		bull     JLM01Status
		bear     JLM01Status
		missBull bool
		missBear bool
		conflict bool
	}{
		{"bull-only", JLM01Confirmed, JLM01Unknown, false, true, false},
		{"bear-only", JLM01Unknown, JLM01Confirmed, true, false, false},
		{"both-active", JLM01Candidate, JLM01Candidate, false, false, false},
		{"conflict", JLM01Confirmed, JLM01Confirmed, false, false, true},
		{"both-unknown", JLM01Unknown, JLM01Unknown, true, true, false},
		{"observed-but-unknown", JLM01Unknown, JLM01Unknown, false, false, false},
		{"one-invalidated", JLM01Invalidated, JLM01Confirmed, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := jlm01Fixture()
			s.Bull.Status, s.Bear.Status = tc.bull, tc.bear
			if tc.missBull {
				s.Bull = jlm01Missing(s.Bull)
			}
			if tc.missBear {
				s.Bear = jlm01Missing(s.Bear)
			}
			b, err := JLM01Encode(s)
			if err != nil {
				t.Fatal(err)
			}
			rt, err := JLM01Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			if rt.Bull.Status != tc.bull || rt.Bear.Status != tc.bear {
				t.Fatalf("states were altered: %s/%s", rt.Bull.Status, rt.Bear.Status)
			}
			conflict, err := JLM01Conflict(rt)
			if err != nil || conflict != tc.conflict {
				t.Fatalf("conflict=%v err=%v want=%v", conflict, err, tc.conflict)
			}
			if (rt.Bull.ProxyValue == nil) != tc.missBull ||
				(rt.Bear.ProxyValue == nil) != tc.missBear {
				t.Fatalf("presence lost: %+v %+v", rt.Bull, rt.Bear)
			}
			if !tc.missBull && *rt.Bull.ProxyValue != 0 {
				t.Fatal("measured zero altered")
			}
			if !tc.missBear && *rt.Bear.ProxyValue != 2 {
				t.Fatal("bear value inferred from bull")
			}
			if rt.Bull.Coverage.Expected != 3 || rt.Bear.Coverage.Expected != 4 {
				t.Fatal("coverage denominator lost")
			}
		})
	}
}

func TestJLM01RejectInvalid(t *testing.T) {
	cases := []struct {
		name   string
		change func(*JLM01Snapshot)
	}{
		{"schema", func(s *JLM01Snapshot) { s.Schema = "unknown" }},
		{"empty-symbol", func(s *JLM01Snapshot) { s.Identity.Symbol = "" }},
		{"padded-symbol", func(s *JLM01Snapshot) { s.Identity.Symbol = " BTCUSDT" }},
		{"invalid-control", func(s *JLM01Snapshot) { s.Identity.FeatureVersion = "v1\nfoo" }},
		{"oversized-id", func(s *JLM01Snapshot) { s.Identity.DataID = strings.Repeat("x", 129) }},
		{"symbol-mismatch", func(s *JLM01Snapshot) { s.Bear.Identity.Symbol = "ETHUSDT" }},
		{"frame-mismatch", func(s *JLM01Snapshot) { s.Bull.Identity.Timeframe = "4h" }},
		{"data-mismatch", func(s *JLM01Snapshot) { s.Bear.Identity.DataID = "different" }},
		{"feature-set-mismatch", func(s *JLM01Snapshot) { s.Bear.Identity.FeatureSetID = "different" }},
		{"version-mismatch", func(s *JLM01Snapshot) { s.Bear.Identity.FeatureVersion = "v2" }},
		{"bar-mismatch", func(s *JLM01Snapshot) { s.Bull.Identity.BarCloseAt = s.Identity.BarCloseAt.Add(-time.Hour) }},
		{"unknown-enum", func(s *JLM01Snapshot) { s.Bull.Status = "BULLISH" }},
		{"empty-enum", func(s *JLM01Snapshot) { s.Bear.Status = "" }},
		{"missing-active-proxy", func(s *JLM01Snapshot) { s.Bull.ProxyValue = nil }},
		{"missing-availability", func(s *JLM01Snapshot) { s.Bear.AvailableAt = nil }},
		{"false-zero-evidence", func(s *JLM01Snapshot) { s.Bull.Coverage.Observed = 0 }},
		{"unknown-but-imputed-zero", func(s *JLM01Snapshot) { s.Bull = jlm01Missing(s.Bull); s.Bull.ProxyValue = jlm01FloatPtr(0) }},
		{"unknown-but-fabricated-timestamp", func(s *JLM01Snapshot) { s.Bull = jlm01Missing(s.Bull); s.Bull.AvailableAt = jlm01TimePtr(s.DecisionAt) }},
		{"unknown-active-without-evidence", func(s *JLM01Snapshot) { s.Bull = jlm01Missing(s.Bull); s.Bull.Status = JLM01Observe }},
		{"zero-denominator", func(s *JLM01Snapshot) { s.Bear.Coverage.Expected = 0 }},
		{"overcovered", func(s *JLM01Snapshot) { s.Bear.Coverage.Observed = 5 }},
		{"missing-proxy-id", func(s *JLM01Snapshot) { s.Bear.ProxyID = "" }},
		{"nan", func(s *JLM01Snapshot) { s.Bull.ProxyValue = jlm01FloatPtr(math.NaN()) }},
		{"inf", func(s *JLM01Snapshot) { s.Bear.ProxyValue = jlm01FloatPtr(math.Inf(1)) }},
		{"nonfinite-unknown", func(s *JLM01Snapshot) { s.Bear.Status = JLM01Unknown; s.Bear.ProxyValue = jlm01FloatPtr(math.Inf(-1)) }},
		{"future-evidence", func(s *JLM01Snapshot) { s.Bear.AvailableAt = jlm01TimePtr(s.DecisionAt.Add(time.Nanosecond)) }},
		{"pre-close-evidence", func(s *JLM01Snapshot) { s.Bull.AvailableAt = jlm01TimePtr(s.Identity.BarCloseAt.Add(-time.Nanosecond)) }},
		{"future-bar", func(s *JLM01Snapshot) { s.DecisionAt = s.Identity.BarCloseAt.Add(-time.Nanosecond) }},
		{"stale", func(s *JLM01Snapshot) { s.DecisionAt = s.Identity.BarCloseAt.Add(s.MaxAge + time.Nanosecond) }},
		{"zero-max-age", func(s *JLM01Snapshot) { s.MaxAge = 0 }},
		{"prior-duplicate", func(s *JLM01Snapshot) { s.PreviousBarClose = jlm01TimePtr(s.Identity.BarCloseAt) }},
		{"prior-out-of-order", func(s *JLM01Snapshot) { s.PreviousBarClose = jlm01TimePtr(s.Identity.BarCloseAt.Add(time.Nanosecond)) }},
		{"nonutc", func(s *JLM01Snapshot) { s.DecisionAt = s.DecisionAt.In(time.FixedZone("offset", 8*3600)) }},
		{"zero-time", func(s *JLM01Snapshot) { s.Bear.AvailableAt = jlm01TimePtr(time.Time{}) }},
		{"unserializable-time", func(s *JLM01Snapshot) { s.DecisionAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := jlm01Fixture()
			tc.change(&s)
			if err := JLM01Validate(s); err == nil {
				t.Fatal("invalid input was accepted")
			}
			if b, err := JLM01Encode(s); err == nil || b != nil {
				t.Fatalf("invalid input had partial encoding: %q, %v", b, err)
			}
			if conflict, err := JLM01Conflict(s); err == nil || conflict {
				t.Fatalf("invalid input had valid conflict result: %v %v", conflict, err)
			}
		})
	}
}

func TestJLM01TimeBoundariesAndPartialUnknown(t *testing.T) {
	s := jlm01Fixture()
	s.DecisionAt = s.Identity.BarCloseAt.Add(s.MaxAge)
	s.Bear.AvailableAt = jlm01TimePtr(s.DecisionAt)
	s.Bear.Status = JLM01Unknown
	s.Bear.ProxyValue = nil  // partial observed evidence; required proxy absent
	s.PreviousBarClose = nil // first snapshot in a stream
	if err := JLM01Validate(s); err != nil {
		t.Fatal(err)
	}
	b, err := JLM01Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := JLM01Decode(b)
	if err != nil || rt.Bear.ProxyValue != nil || rt.Bear.Coverage.Observed != 2 || rt.Bear.Status != JLM01Unknown {
		t.Fatalf("partial evidence lost: %+v %v", rt.Bear, err)
	}

	// Earliest possible decision: both nonmissing channels can be available
	// exactly at close. Max age is explicit; it is not a fitted threshold.
	s.DecisionAt = s.Identity.BarCloseAt
	s.Bear.AvailableAt = jlm01TimePtr(s.DecisionAt)
	if err := JLM01Validate(s); err != nil {
		t.Fatal(err)
	}
}

func TestJLM01DeterministicEncodingAndNoInputMutation(t *testing.T) {
	s := jlm01Fixture()
	s.Bull.ProxyValue = jlm01FloatPtr(math.Copysign(0, -1))
	first, err := JLM01Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 50; n++ {
		b, err := JLM01Encode(s)
		if err != nil || !bytes.Equal(b, first) {
			t.Fatalf("nondeterministic encoding: %v", err)
		}
		rt, err := JLM01Decode(b)
		if err != nil || rt.Bull.ProxyValue == nil || !math.Signbit(*rt.Bull.ProxyValue) {
			t.Fatalf("signed measured zero not preserved: %v", err)
		}
		reencoded, err := JLM01Encode(rt)
		if err != nil || !bytes.Equal(reencoded, first) {
			t.Fatal("canonical roundtrip differs")
		}
		*rt.Bull.ProxyValue = 7
		*rt.Bear.AvailableAt = s.DecisionAt.Add(time.Hour)
		if !math.Signbit(*s.Bull.ProxyValue) || !s.Bear.AvailableAt.Equal(s.DecisionAt) {
			t.Fatal("decoded data shares caller storage")
		}
	}
	if !bytes.Contains(first, []byte(`"proxy_value":-0`)) {
		t.Fatal("known signed zero must be encoded distinctly from null")
	}
}

func TestJLM01RejectMalformedJSON(t *testing.T) {
	b, err := JLM01Encode(jlm01Fixture())
	if err != nil {
		t.Fatal(err)
	}
	in := string(b)
	cases := []struct {
		name string
		data string
	}{
		{"trailing", in + "{}"},
		{"unknown-root", strings.Replace(in, `"schema":`, `"additional":1,"schema":`, 1)},
		{"duplicate-root", strings.Replace(in, `"schema":`, `"schema":"bad","schema":`, 1)},
		{"alias-root", strings.Replace(in, `"schema":`, `"Schema":`, 1)},
		{"missing-field", strings.Replace(in, `"max_age_ns":2000000000,`, "", 1)},
		{"null-field", strings.Replace(in, `"max_age_ns":2000000000`, `"max_age_ns":null`, 1)},
		{"unknown-enum", strings.Replace(in, `"CANDIDATE"`, `"NOT_A_STATE"`, 1)},
		{"missing-identity-key", strings.Replace(in, `"symbol":"BTCUSDT",`, "", 1)},
		{"duplicate-identity-key", strings.Replace(in, `"symbol":`, `"symbol":"ETHUSDT","symbol":`, 1)},
		{"duplicate-channel-status", strings.Replace(in, `"status":`, `"status":"UNKNOWN","status":`, 1)},
		{"unknown-coverage-key", strings.Replace(in, `"expected":`, `"fraction":0.5,"expected":`, 1)},
		{"null-coverage-count", strings.Replace(in, `"observed":1`, `"observed":null`, 1)},
		{"missing-coverage-count", strings.Replace(in, `"observed":1,`, "", 1)},
		{"negative-coverage", strings.Replace(in, `"observed":1`, `"observed":-1`, 1)},
		{"decimal-coverage", strings.Replace(in, `"observed":1`, `"observed":1.5`, 1)},
		{"nonfinite-proxy", strings.Replace(in, `"proxy_value":0`, `"proxy_value":1e9999`, 1)},
		{"absent-active-proxy", strings.Replace(in, `"proxy_value":0`, `"proxy_value":null`, 1)},
		{"oversize", in + strings.Repeat(" ", JLM01MaxJSONBytes)},
		{"bad-utf8", in + "\xff"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.data == in {
				t.Fatalf("test did not alter the fixture")
			}
			rt, err := JLM01Decode([]byte(tc.data))
			if err == nil || rt.Schema != "" || rt.Bull.ProxyValue != nil || rt.Bear.ProxyValue != nil {
				t.Fatalf("malformed input not rejected atomically: %+v %v", rt, err)
			}
		})
	}
}

func TestJLM01RejectSurrogateIdentityCollision(t *testing.T) {
	s := jlm01Fixture()
	b, err := JLM01Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	// Distinct malformed UTF-16 lone surrogate escapes are distinct input
	// identifiers but a permissive JSON decoder substitutes the same U+FFFD.
	// Neither a mismatched channel nor matching replacement-rune IDs qualify.
	in := string(b)
	parts := strings.Split(in, `"data_id":"frozen-data-01"`)
	if len(parts) != 4 {
		t.Fatal("fixture no longer has exactly three identity fields")
	}
	collision := parts[0] + `"data_id":"\ud800"` + parts[1] +
		`"data_id":"\ud801"` + parts[2] + `"data_id":"\ud802"` + parts[3]
	if rt, err := JLM01Decode([]byte(collision)); err == nil || rt.Schema != "" {
		t.Fatal("distinct malformed UTF-16 identifiers collapsed into a valid snapshot")
	}
	s.Identity.DataID = "\uFFFD"
	s.Bull.Identity.DataID = s.Identity.DataID
	s.Bear.Identity.DataID = s.Identity.DataID
	if err := JLM01Validate(s); err == nil {
		t.Fatal("literal replacement-rune identity was accepted")
	}
	// A legitimate non-BMP Unicode identifier remains roundtrippable.
	s.Identity.DataID = "fixture-\U0001F680"
	s.Bull.Identity.DataID = s.Identity.DataID
	s.Bear.Identity.DataID = s.Identity.DataID
	encoded, err := JLM01Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	escaped := strings.ReplaceAll(string(encoded), "\U0001F680", `\ud83d\ude80`)
	if escaped == string(encoded) {
		t.Fatal("fixture did not replace the valid non-BMP scalar")
	}
	rt, err := JLM01Decode([]byte(escaped))
	if err != nil || rt.Identity.DataID != s.Identity.DataID {
		t.Fatalf("valid surrogate pair was not preserved: %+v %v", rt.Identity, err)
	}
}
