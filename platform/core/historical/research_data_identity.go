package historical

import (
	"encoding/hex"
	"strings"
)

// Only disjoint content counts as independent. A conflicting ID invalidates the batch.
type DataIdentity struct{ ID, SHA256 string }
type IdentityAudit struct{ Unique, Repeated, Aliases, Conflicts int }

func AuditIdentities(v []DataIdentity) (IdentityAudit, bool) {
	var r IdentityAudit
	if len(v) == 0 || len(v) > 100000 {
		return r, false
	}
	ids := map[string]string{}
	hashes := map[string]bool{}
	for _, x := range v {
		h := x.SHA256
		if strings.TrimSpace(x.ID) == "" || len(h) != 64 || strings.ToLower(h) != h {
			return IdentityAudit{}, false
		}
		if _, err := hex.DecodeString(h); err != nil {
			return IdentityAudit{}, false
		}
		if prior, ok := ids[x.ID]; ok {
			if prior != h {
				r.Conflicts++
			} else {
				r.Repeated++
			}
			continue
		}
		ids[x.ID] = h
		if hashes[h] {
			r.Aliases++
		} else {
			hashes[h] = true
			r.Unique++
		}
	}
	return r, r.Conflicts == 0
}
