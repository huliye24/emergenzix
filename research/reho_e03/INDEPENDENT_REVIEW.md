# Reho E03 independent code-path verification

Date: 2026-12-29. Verification script: `verify_e03.py` (separate implementation from `run_e03.py`; same researcher/machine, not external KTB or human review).

## Checked

- Frozen manifest hashes, preregistration hash, code hash, and sealed artifact hashes: **all pass**.
- Counts: experiment 1 sealed metrics 17920 rows (3584 origins x 5 arms); experiment 2 sealed metrics 64 rows (1792 origins x 4 arms); all status PASS; no missing rows.
- Independent Energy Score recomputation for all sealed experiment-1 origins/arms at h=4/16/32: max absolute difference 3.535e-08 / 9.354e-08 / 2.126e-07.
- Event formulas: brute-force enumeration (zero/one/two-switch-return) matches `1 - sum pi_s P_ss^h` (any switch) and `1 - sum pi_s (P^h)_ss` (endpoint different); 10752 saved C/D/REF transition-event predictions at h=16 rechecked.
- Experiment-2 fallback/adaptation path reuse: 1792 sealed origins checked; M0 fallback 1488; M2 fallback 1692; selected paths are exactly the frozen or adaptive paths.
- Decision consistency: H1 base/support true; H1 systematic decline true; H1 practical disappearance false; negative controls no false advantage; H2 false; H3 false.

## Limits

This is a same-machine, same-researcher independent numerical check, not an external KTB cross-host review and not a retraining. It does not replace independent human scientific review. H2 failure is substantive (G1/G2 timely identification 0/16 and 0/16), not a row-count failure; H3 failure includes the stable wrong-adaptation guard (2/16) and structural gains below 5%/12-of-16 thresholds.
