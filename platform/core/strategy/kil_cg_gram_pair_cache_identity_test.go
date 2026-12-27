package strategy

import (
	"testing"
)

func TestKILCG09GramPairCacheIdentitySymmetry(t *testing.T) {
	row := "1 2"
	id1 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row)
	id2 := KILCG09NewGramPairCacheIdentity(2.0, 1.0, 0.6, 0.5, row)
	if !id1.KILCG09Equal(id2) {
		t.Fatalf("identities should be equal irrespective of order: %v vs %v", id1.KILCG09String(), id2.KILCG09String())
	}
}

func TestKILCG09GramPairCacheIdentityDifferentFactor(t *testing.T) {
	row := "1 2"
	id1 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row)
	id2 := KILCG09NewGramPairCacheIdentity(3.0, 2.0, 0.7, 0.6, row)
	if id1.KILCG09Equal(id2) {
		t.Fatalf("identities with different factor should not be equal: %v vs %v", id1.KILCG09String(), id2.KILCG09String())
	}
}

func TestKILCG09GramPairCacheIdentityRowReorderConflict(t *testing.T) {
	row1 := "1 2"
	row2 := "2 1"
	id1 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row1)
	id2 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row2)
	if id1.KILCG09Equal(id2) {
		t.Fatalf("identities with reordered rows should not be equal: %v vs %v", id1.KILCG09String(), id2.KILCG09String())
	}
	if !id1.KILCG09Conflicts(id2) {
		t.Fatalf("identities with reordered rows should be detected as conflict")
	}
}

func TestKILCG09GramPairCacheIdentityStaleNormalization(t *testing.T) {
	row := "1 2"
	id1 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row)
	id2 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.9, 0.6, row)
	if id1.KILCG09Equal(id2) {
		t.Fatalf("identities with stale normalization should not be equal: %v vs %v", id1.KILCG09String(), id2.KILCG09String())
	}
}

func TestKILCG09GramPairCacheIdentityDuplicateConflict(t *testing.T) {
	row1 := "1 2"
	row2 := "3 4"
	id1 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row1)
	id2 := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row2)
	if id1.KILCG09Equal(id2) {
		t.Fatalf("identities with same digests but different rows should not be equal")
	}
	if !id1.KILCG09Conflicts(id2) {
		t.Fatalf("identities with same digests but different rows should be conflict")
	}
}

func TestKILCG09GramPairCacheIdentitySizeLimit(t *testing.T) {
	row := string(make([]byte, KILCG09MaxIdentitySize))
	id := KILCG09NewGramPairCacheIdentity(1.0, 2.0, 0.5, 0.6, row)
	if id.KILCG09Size() > KILCG09MaxIdentitySize {
		t.Fatalf("identity size %d exceeds max %d", id.KILCG09Size(), KILCG09MaxIdentitySize)
	}
}
