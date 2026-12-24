# T318 · Paper-Derived Formulaic Alpha Mining

Status: paper research batch, 2026-12-24. This adds ideas to KRA; it does
not turn paper results into crypto or live evidence.

## Papers

```text
AlphaGen (KDD 2023)
  Generating Synergistic Formulaic Alpha Collections via Reinforcement Learning
  arXiv 2306.12964v1; DOI 10.1145/3580305.3599831
  Core: RL generates a synergistic formulaic alpha set using downstream
  combination-model performance as reward; mutual-IC-only filtering is not
  equivalent to combined performance.

Alpha2 (arXiv 2024)
  Discovering Logical Formulaic Alphas using Deep Reinforcement Learning
  arXiv 2406.16505v2
  Core: alpha = incrementally assembled program; DRL+MCTS search with
  dimensional/arity validity, pruning and diversity-aware evaluation.

AlphaFormer (CPAL 2026)
  End-to-End Symbolic Regression of Alpha Factors with Transformers
  Core: encoder-decoder Transformer; synthetic pretraining from multiple
  time-series generators (GRU, Transformer, diffusion) with dynamic quality
  selection; fewer factors at inference (paper reports 33% of best baseline).
```

## What was added

- KRA catalog `assets.papers`: 3 paper records with source metadata and limits.
- KRA catalog `assets.methods`: 3 method records:
  `method_alphagen_synergy_rl`, `method_alpha2_program_search`,
  `method_alphaformer_pretrained_sr`.
- KRA catalog `assets.theories`: 3 new paper-derived theories:
  `theory_alpha_synergy_rl`, `theory_alpha2_logical_program`,
  `theory_alphaformer_pretrained_sr`.

Catalog path:

```text
/data/kairos-lab/arena/inputs/kra_existing_theory_strategy_catalog_20261223.json
```

Paper PDFs are stored read-only under:

```text
/data/kairos-lab/arena/inputs/papers/20261224/
```

## Safety and research boundaries

- Stock-market results are not crypto evidence; crypto adaptation requires
  independent OOS, costs, leakage and multiple-testing checks.
- Synthetic datasets must not contain real future bars; synthetic generators
  are pretraining inputs, not validation results.
- `source_kind=ai_generated` applies to generated alpha candidates; paper
  methods themselves are `manual` research methods.
- Manual/live and AI-generated sources stay in the same KRA tournament,
  historical validation and Paper loop; source-blind scoring; no live authority.
- No live key/order, no automatic promotion, no paper claim of live readiness.

## Cards

```text
T318.1  register paper methods and KRA mapping                 ready
T318.2  formulaic alpha IR, arity and dimensional validation   backlog
T318.3  synergistic set reward and combination model           backlog
T318.4  diversity, logical validity and search pruning        backlog
T318.5  synthetic stock-data pretraining and quality selection backlog
T318.6  alpha evaluation: IC/RankIC, costs, OOS, multiple tests backlog
T318.7  KRA candidate registration and same tournament/Paper   backlog
T318.8  replication and ablation report                        backlog
```
