# Reho S64-H02 v0.1 — Negative Results and Negative Controls

This file preserves failures, null results and negative controls; it is not pruned to a favorable subset.

1. **SN50 feature increment not confirmed.** VALID selected mask 3 (State64 + consensus divergence). On SEALED, mask 3 Brier was 0.6368 daily / 0.6604 4h versus mask 0 0.6370 / 0.6383; 4h worsened and daily was not a meaningful improvement. Masks 1/3/5/7 (State64 included) all had 4h Brier 0.6604 / higher ECE. Mask 0 retained.
2. **SN50 ECE weirdly low for simple masks** because those predictions are near-constant/underconfident; accuracy stayed near 47%; this is not evidence of useful calibration. ECE is retained as reported, not cherry-picked.
3. **Negative controls:** time shuffle, delayed feature and label permutation all had similar Brier/logloss to the selected mask; no control separation supports information gain.
4. **SN8 synthetic survival is low.** A0/A1 25%, B 26.56%, E 0%; incomplete 31–41%, eliminated 36–61%. E had highest drawdown and lowest survival. Cost stress 0–20 bps had little effect on these synthetic paths.
5. **SN8 real evidence absent.** H02 SN8 paths were reconstructed from H01 final aggregate metrics; no actual fine-grained H01 trajectory existed. Missing day-open and 240s gap returned incomplete; no interpolation/forward fill. Real complete SN8 survival HOLD.
6. **H01 final sealed economic result is mixed.** B vs A1 Brier improves, net wealth small positive, tail loss slightly worse; E best Brier but worse net wealth and turnover. No joint C/D; no real-cost evidence; NOT_SUPPORTED.
7. **C/D HOLD.** Chronos-3-base cache/hash exists but E08/E09 active and no H02 GPU authorization; Reho E08 model is a different task; JL 0.2 is a synthetic simulator; B is H01 proxy, not official Reho.
8. **No real BTC.** D01-A rights and D01-D same-hash verification remain HOLD; no real BTC-F01..F04.
9. **No promotion.** No new live whitelist, approval, leverage or production configuration; retain simpler A1/E references.
