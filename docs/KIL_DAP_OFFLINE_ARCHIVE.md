# KIL-DAP v0 DA06: S3 and Offline Optical Asset Delivery Package

Status: v0 synthetic offline bundle tool, 2026-12-27. It reuses the KHAP
archive boundary; it does not contact S3, burn media or handle real keys.

## 1. Package

`ops/kil_dap/offline_bundle.py` builds:

- a deterministic tar.gz stream with sorted paths, mtime=0 and neutral
  ownership;
- fixed-size `partNNNN` volumes when `volume_bytes > 0` (DVD/BD-friendly split);
- a manifest with per-volume size/SHA-256, payload SHA-256, plain archive
  SHA-256 and manifest SHA-256;
- optional AES-256-CBC/PBKDF2 encryption via the operator's `openssl` binary;
  the passphrase is passed only through an environment variable and is never
  written into the manifest;
- `restore_bundle` verifies manifest, volume, content and plain hashes before
  extracting; unsafe absolute/`..` paths are rejected.

## 2. Operator process

1. Build a synthetic or approved bundle into a controlled directory.
2. Copy the volumes and manifest; keep the passphrase in a separate owner
   secret store.
3. Do a local restore drill and compare the restored files/hashes.
4. Only an operator burns DVD/BD media; S3 upload needs the owner-approved
   target and credential boundary from `docs/T317_S3_DATA_ARCHIVE.md`.
5. Never delete the source asset or bucket objects automatically.

## 3. What is not done

- Actual physical DVD/BD burning is manual by design.
- Real S3/optical delivery and KMS key custody require separate authorization.
- The encryption test is skipped when `openssl` is not installed; that is
  reported, not silently treated as encrypted delivery.

## 4. Verification

```bash
python3 -m unittest ops/kil_dap/test_offline_bundle.py
```

Tests cover deterministic splits, restore, tampered volume/manifest rejection
and (when openssl exists) encrypted roundtrip plus wrong-passphrase rejection.
