package historical

import (
	"strings"
	"testing"
)

func TestData239(t *testing.T) {
	h := strings.Repeat("a", 64)
	v := []DataIdentity{{"x", h}, {"x", h}, {"y", h}, {"x", strings.Repeat("b", 64)}}
	r, ok := AuditIdentities(v)
	if ok || r != (IdentityAudit{1, 1, 1, 1}) {
		t.Fatal(r)
	}
	if _, ok := AuditIdentities([]DataIdentity{{"x", "bad"}}); ok {
		t.Fatal("hash")
	}
}
