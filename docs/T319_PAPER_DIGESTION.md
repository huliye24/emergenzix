# T319 · Digesting the Three Alpha-Mining Papers

Status: paper digestion batch, 2026-12-24. T318 implements methods; T319
extracts, verifies, adapts and decides what survives evidence.

## Papers

```text
AlphaGen   arXiv:2306.12964v1   KDD 2023
Alpha2     arXiv:2406.16505v2   2024
AlphaFormer   End-to-End Symbolic Regression of Alpha Factors (CPAL 2026)
```

Read-only PDFs:

```text
/data/kairos-lab/arena/inputs/papers/20261224/2306.12964v1.pdf
/data/kairos-lab/arena/inputs/papers/20261224/2406.16505v2.pdf
/data/kairos-lab/arena/inputs/papers/20261224/26_AlphaFormer_End_to_End_Symb.pdf
```

## Digestion ladder

```text
T319.1  claims/evidence/limits ledger                 ready
T319.2  method comparison matrix                      backlog -> T319.1
T319.3  replication protocol and baselines            backlog -> T319.1
T319.4  crypto data adaptation and dimensions         backlog -> T319.2
T319.5  synthetic data and pretraining leakage        backlog -> T319.2
T319.6  search/reward/diversity ablations             backlog -> T319.2,T319.3
T319.7  KRA decision registration and candidate gate  backlog -> T319.3,T319.4,T319.5,T319.6
T319.8  owner-readable digest, stop rule and next     backlog -> T319.7
```

## Digestion rules

- A paper claim is `supported | partial | unknown | unsupported` only with
  page/section/figure/table evidence and dataset/metric context.
- Stock-market IC, return or factor-count results are not crypto evidence.
- Missing KHS data must be `UNKNOWN`; never substitute another market silently.
- Synthetic pretraining data cannot contain real future windows; train/test
  and real/synthetic boundaries must be explicit.
- Ablations keep failed arms, seeds, compute budget and multiple-testing
  correction; no post-hoc winner selection.
- KRA candidates are source-blind and use `source_kind=ai_generated`; original
  papers/methods and evolution records are preserved. No live authority.
