package historical

import "testing"

func TestKILDA01CatalogAddAndRetrieval(t *testing.T) {
	c := NewKILDA01Catalog()
	contentA := []byte("sample data for asset A")
	assetA := KILDA01Asset{
		Name:                 "assetA",
		Version:              "v1",
		Kind:                 KILDA01AssetKindRawObservation,
		ContentHash:          KILDA01ComputeHash(contentA),
		KILDA01Size:          KILDA01Size(contentA),
		Schema:               "schemaA",
		Owner:                "synthetic_host",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "public_domain",
	}
	if err := c.Add(assetA); err != nil {
		t.Fatalf("unexpected error adding assetA: %v", err)
	}
	// Same name different version
	contentB := []byte("different data for same asset")
	assetB := KILDA01Asset{
		Name:                 "assetA",
		Version:              "v2",
		Kind:                 KILDA01AssetKindDerivedFeature,
		ContentHash:          KILDA01ComputeHash(contentB),
		KILDA01Size:          KILDA01Size(contentB),
		Schema:               "schemaA2",
		Owner:                "synthetic_host",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "public_domain",
	}
	if err := c.Add(assetB); err != nil {
		t.Fatalf("unexpected error adding assetB: %v", err)
	}
	// Retrieve
	a, ok := c.Get("assetA", "v1")
	if !ok || a.ContentHash != assetA.ContentHash {
		t.Fatalf("failed to retrieve assetA v1: got %v ok %v", a, ok)
	}
	// Duplicate same name version same fields should be idempotent
	if err := c.Add(assetA); err != nil {
		t.Fatalf("unexpected error adding duplicate assetA: %v", err)
	}
	// Conflicting same name version different hash should error
	assetConflict := KILDA01Asset{
		Name:                 "assetA",
		Version:              "v1",
		Kind:                 KILDA01AssetKindRawObservation,
		ContentHash:          KILDA01ComputeHash([]byte("different content")),
		KILDA01Size:          KILDA01Size([]byte("different content")),
		Schema:               "schemaA",
		Owner:                "synthetic_host",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "public_domain",
	}
	if err := c.Add(assetConflict); err == nil {
		t.Fatalf("expected error when adding conflicting assetA v1, got nil")
	}
}

func TestKILDA01NegativeEvidenceRetention(t *testing.T) {
	c := NewKILDA01Catalog()
	content := []byte("negative evidence data")
	asset := KILDA01Asset{
		Name:                 "negativeAsset",
		Version:              "v1",
		Kind:                 KILDA01AssetKindNegativeEvidence,
		ContentHash:          KILDA01ComputeHash(content),
		KILDA01Size:          KILDA01Size(content),
		Schema:               "schemaNeg",
		Owner:                "host",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "unknown",
	}
	if err := c.Add(asset); err != nil {
		t.Fatalf("unexpected error adding negative evidence asset: %v", err)
	}
	a, ok := c.Get("negativeAsset", "v1")
	if !ok || a.Kind != KILDA01AssetKindNegativeEvidence {
		t.Fatalf("negative evidence asset not retrieved correctly")
	}
}

func TestKILDA01SyntheticVsRealReceipt(t *testing.T) {
	c := NewKILDA01Catalog()
	// synthetic: owner field set to "synthetic_user"
	synthContent := []byte("synthetic data")
	synthAsset := KILDA01Asset{
		Name:                 "assetSynthetic",
		Version:              "v1",
		Kind:                 KILDA01AssetKindDerivedFeature,
		ContentHash:          KILDA01ComputeHash(synthContent),
		KILDA01Size:          KILDA01Size(synthContent),
		Schema:               "schemaSyn",
		Owner:                "synthetic_user",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "public_domain",
	}
	if err := c.Add(synthAsset); err != nil {
		t.Fatalf("error adding synthetic asset: %v", err)
	}
	// real: owner field set to "real_user"
	realContent := []byte("real data")
	realAsset := KILDA01Asset{
		Name:                 "assetReal",
		Version:              "v1",
		Kind:                 KILDA01AssetKindRawObservation,
		ContentHash:          KILDA01ComputeHash(realContent),
		KILDA01Size:          KILDA01Size(realContent),
		Schema:               "schemaReal",
		Owner:                "real_user",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "public_domain",
	}
	if err := c.Add(realAsset); err != nil {
		t.Fatalf("error adding real asset: %v", err)
	}
	// Ensure both are present and distinguishable
	if _, ok := c.Get("assetSynthetic", "v1"); !ok {
		t.Fatalf("synthetic asset missing")
	}
	if _, ok := c.Get("assetReal", "v1"); !ok {
		t.Fatalf("real asset missing")
	}
}

func TestKILDA01UnknownRights(t *testing.T) {
	c := NewKILDA01Catalog()
	content := []byte("data unknown rights")
	asset := KILDA01Asset{
		Name:                 "unknownRightsAsset",
		Version:              "v1",
		Kind:                 KILDA01AssetKindSourceMetadata,
		ContentHash:          KILDA01ComputeHash(content),
		KILDA01Size:          KILDA01Size(content),
		Schema:               "schemaUR",
		Owner:                "host",
		RetentionCategory:    "short_term",
		ProvenanceVisibility: nil,
		Rights:               "", // unknown
	}
	if err := c.Add(asset); err != nil {
		t.Fatalf("adding asset with unknown rights error: %v", err)
	}
	a, ok := c.Get("unknownRightsAsset", "v1")
	if !ok || a.Rights != "" {
		t.Fatalf("asset with unknown rights not stored correctly")
	}
}

func TestKILDA01CatalogAllDeterministic(t *testing.T) {
	c := NewKILDA01Catalog()
	// Prepare assets with different names and versions
	assets := []KILDA01Asset{
		{Name: "b", Version: "v1"},
		{Name: "a", Version: "v2"},
		{Name: "a", Version: "v1"},
	}
	for _, a := range assets {
		// In loop a is a copy, modify fields
		content := []byte("content")
		a.ContentHash = KILDA01ComputeHash(content)
		a.KILDA01Size = KILDA01Size(content)
		a.Kind = KILDA01AssetKindRawObservation
		a.Schema = "schema"
		a.Owner = "host"
		a.RetentionCategory = "short_term"
		a.Rights = "public"
		if err := c.Add(a); err != nil {
			t.Fatalf("failed to add asset: %v", err)
		}
	}
	all := c.All()
	expectedOrder := []struct{ Name, Version string }{
		{Name: "a", Version: "v1"},
		{Name: "a", Version: "v2"},
		{Name: "b", Version: "v1"},
	}
	if len(all) != len(expectedOrder) {
		t.Fatalf("unexpected catalog size: %d", len(all))
	}
	for i, exp := range expectedOrder {
		if all[i].Name != exp.Name || all[i].Version != exp.Version {
			t.Fatalf("at index %d expected (%s,%s) got (%s,%s)", i, exp.Name, exp.Version, all[i].Name, all[i].Version)
		}
	}
}
