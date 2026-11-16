# ETH same-signal scaling rule — 2026-11-16

**Status: implemented and unit-tested for PAPER research; historical replay
has not yet been rerun. LIVE order placement remains disabled.**

This rule replaces the earlier mechanical half-ATR pyramiding trigger and the
later first-unit-loss add-on gate. A favorable price move is not permission to
increase exposure. The first unit and every additional 25%-of-equity margin
unit must each be supported by a separate reviewed stage-three market event,
using the same causal publication lag. The position remains capped at three
units / 75% account-equity margin.

For a short position, the first stop remains the detected structural
resistance plus one completed four-hour Wilder ATR(14). After a separately
qualified add-on fills, the proposed common stop is:

`new add-on fill price + one completed four-hour ATR(14)`

The common stop may move down but never up. ATR therefore controls stop
distance only; it does not generate an entry or add-on. The projected loss at
the common stop is retained as an audit metric, not an add-on rejection rule.

The older bounded-risk report remains historical evidence for the superseded
v3 rule and must not be read as the current v4 behavior.
