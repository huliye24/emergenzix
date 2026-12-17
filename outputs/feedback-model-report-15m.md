# 15m Feedback + ML Baseline Report

Rows: 2864; short-context rows: 2849; short signals: 70

## Pre-registered filter snapshot (all short signals, descriptive only)

| Filter | n | 1R hit | 2R hit |
|---|---:|---:|---:|
| all_short_signals | 70 | 0.614 | 0.4 |
| atr_high | 34 | 0.559 | 0.382 |
| atr_low | 36 | 0.667 | 0.417 |
| wave_extreme_cold | 13 | 0.538 | 0.308 |
| exclude_extreme_cold | 57 | 0.632 | 0.421 |
| wave_cold | 11 | 0.636 | 0.545 |
| price_inside_value | 61 | 0.607 | 0.377 |
| price_below_value | 9 | 0.667 | 0.556 |

## ML baseline (time-split, no live use)

- Target: short_labels.hit_2R (4h horizon)
- Train: 1994 rows; Test: 855 rows
- Test positive rate: 0.333
- Test AUC: 0.492
- Train-selected threshold: 0.3 (train F1 0.502)
- Test precision/recall/accuracy: 0.332/0.649/0.447
- Test confusion: {'tp': 185, 'fp': 373, 'fn': 100, 'tn': 197}
- Test short-signal subset: {'n': 15, 'model_threshold': 0.3, 'signal_2R_baseline': 0.267, 'signal_2R_model_filtered': 0.231, 'signals_kept': 13}

## Limitations

- small 15m OI/E history
- all sample 4h trend was down/range; no long samples
- 70 short signals; split signal subset tiny