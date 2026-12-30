# EE03-A0 — EE02 release verification and independent CPU reproduction

**Status: PASS for hash verification, label reconstruction and primary metric recomputation.** EE02 was not modified; its original freeze time and gates remain historical facts.

## Verified

- Release ZIP SHA256 `3f119d73b7e9c49beaf82cc6cbb54bccdc114f2c237896e6a9ec97bbb5f76532`; 130 file entries; `testzip` passes; all entries in `SHA256SUMS.txt` match (0 missing/mismatch).
- EE02 model manifest: `amazon/chronos-3-base`, snapshot `b65dbfd2bd25406babf520e5da5a13a5e94beca2`, weights `ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc`; no weights changed.
- Historical limitation: EE02's `freeze_manifest.json` lists **4** code files whereas the final `CODE_MANIFEST.json` lists **22**. The 18 additional files are scoring, calibration, verification, workbook, figure, packaging and analysis code. This is recorded as a limitation; it is not retroactively relabeled as pre-freeze.
- The release contains no raw Chronos embedding tensor cache; only probabilities and R4 heads. Therefore EE03-A does not claim to reuse an embedding cache.
- EE02 frozen tests: **5 passed** (`pytest -q`, 3.07 s).

## Independent recomputation (CPU, new implementation)

The new `ee02_repro.py` uses an independent Brier/Log Loss/AP/recall implementation and reconstructs primary SEALED labels/current observations from the release trajectories and thresholds.

| System | SEALED primary rows | Events | Coverage | Max metric error (R1/R3/R4 C1) |
|---|---:|---:|---:|---:|
| S01 | 15,982 | 505 | 1.000 | < 1e-9 |
| S02 | 15,968 | 110 | 1.000 | < 1e-9 |
| S03 | 31,905 | 149 | 1.000 | < 1e-9 |

All reconstructed labels and current observations matched; all primary Brier/Log Loss/AP/recall values matched the frozen metrics. The recomputation ran in 5.96 s. Existing EE02 H decisions remain H1 SUPPORTED (both systems), H2 NOT SUPPORTED, H3 SUPPORTED (both sources), H4 SUPPORTED (both systems); these are historical decisions and are not changed here.

**Not rerun:** EE02 GPU inference (38,021 rows, 47.4 s, max difference 0.0 in its historical receipt). EE03-A has no approved new GPU window; the existing inference receipt is cited, not regenerated. EE02 `PACKAGE_RECEIPT.json` is not inside the ZIP (it was produced after packaging); the expected ZIP SHA and the ZIP's SHA256SUMS were verified instead.

**Conclusion:** A0 passes its stated checks. It does not assert new science and does not merge or modify EE02 PR #1575.
