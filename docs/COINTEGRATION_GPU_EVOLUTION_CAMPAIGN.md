# Cointegration pair GPU evolution campaign

Status: implemented research runner. No strategy promotion or order capability.

`cointegration-generation-1` evolves the parameters supported by the existing
residual-z-score strategy: rolling regression length, entry z-score, and exit
z-score. The A10G evaluates 32 candidates per generation for five generations
against nine generated pair mechanisms, then trains a CUDA MLP surrogate to
propose the next generation.

The development mechanisms include stable and weak mean reversion, random
walk spread, structural break, volatility shock, trend divergence, fast
reversion, common crash, and disorder. They are development data only and are
not the CPU hidden historical test.

Before a final candidate can enter the CPU queue it must satisfy all fixed
qualification gates:

- median of at least two rebalances per path;
- at least 25% of paths are active;
- positive median return in at least two of nine mechanisms;
- improvement over the frozen parent in at least two objectives;
- P05 return is no worse than the parent.

If no final candidate passes, the queue status is
`NO_QUALIFIED_CANDIDATES`; the GPU is not allowed to weaken the gate. Eligible
Pareto candidates are frozen with lineage, diagnostics, code/config hashes,
and CUDA provenance for a separate CPU blind-validation run.
