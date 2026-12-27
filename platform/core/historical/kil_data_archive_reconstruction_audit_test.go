package historical

import (
	"testing"
)

// kilda12FixtureData provides a deterministic, tiny archive for the test.
const kilda12FixtureData = `{
    "manifest_id": "test-manifest-0xABC",
    "decoder": "text/plain",
    "schema": "v1",
    "code_identity": "kilda12-verify",
    "files": [
        {"name": "file1.txt", "content": "Hello, world!"},
        {"name": "file2.bin", "content": "\\u0001\\u0002\\u0003"}
    ]
}`

// kilda12ExpectedHashes holds the pre‑computed SHA‑256 digests for each file.
var kilda12ExpectedHashes = map[string]string{
	"file1.txt": "315f5bdb76d078c43b8ac0064e4a0164612b1fce77c869345bfc94c75894edd3",
	"file2.bin": "47d74e41c15beda26211175bb3cd7ead2165374ae634a63e63c55bb9c16ac97f",
}

// TestAuditParsesAndAnalyzes verifies that the audit can be parsed
// and that the file hashes match the expected values.
func TestKILDA12AuditParsesAndAnalyzes(t *testing.T) {
	audit, err := KILDA12ParseAudit([]byte(kilda12FixtureData))
	if err != nil {
		t.Fatalf("parse audit failed: %v", err)
	}

	// Basic field checks
	if audit.ManifestID != "test-manifest-0xABC" {
		t.Errorf("manifest id mismatch: got %s", audit.ManifestID)
	}
	if audit.Decoder != "text/plain" || audit.Schema != "v1" || audit.CodeIdentity != "kilda12-verify" {
		t.Errorf("decoder/schema/code_identity values not as expected")
	}

	// Conduct analysis and compare hashes
	res := KILDA12Analyze(audit)
	if res.VolumeCount != 2 {
		t.Errorf("expected 2 files, got %d", res.VolumeCount)
	}
	if res.TotalSize != int64(len("Hello, world!")+18) { // 13 + 18 bytes
		t.Errorf("unexpected total size: %d", res.TotalSize)
	}

	for name, expHash := range kilda12ExpectedHashes {
		actHash, ok := res.FileHashes[name]
		if !ok {
			t.Fatalf("missing hash for %s", name)
		}
		if actHash != expHash {
			t.Errorf("hash mismatch for %s: got %s want %s", name, actHash, expHash)
		}
	}
}

// TestVerifyFunction tests the KILDA12Verify helper against the same fixture.
func TestKILDA12VerifyFunction(t *testing.T) {
	audit, err := KILDA12ParseAudit([]byte(kilda12FixtureData))
	if err != nil {
		t.Fatalf("parse audit failed: %v", err)
	}
	if err := KILDA12Verify(audit, kilda12ExpectedHashes); err != nil {
		t.Fatalf("verify failed: %v", err)
	}
}
