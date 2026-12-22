# Core Market Language: Wyckoff and Naked-K Vocabulary

Date: 2026-12-21  
Status: **architecture design; not implemented**.

## Purpose

Define a shared, versioned language for describing market behavior across the
four systems:

```text
Trading Game Simulator -> Historical Simulation -> Kairos Paper -> Emergenzix Live
```

The language is descriptive. A term is not a strategy, an order, a prediction,
or permission to trade. Every event must be derivable from bars that were
closed and available by its observation cutoff. No term may use future data.

## Four layers

| Layer | Contents | Examples |
|---|---|---|
| 1. Bar anatomy | Single-bar geometry | body, upper/lower wick, pin bar, doji, engulfing, inside/outside bar |
| 2. Market structure | Multi-bar geometry | swing high/low, range, trend, pullback, breakout, retest, fakeout |
| 3. Wyckoff context | Event and phase vocabulary | SC, AR, ST, Spring, Test, SOS, LPS, BUEC, BC, UT, UTAD, SOW, LPSY, accumulation, distribution, markup, markdown, phase A-E |
| 4. Evidence and decision | Versioned occurrence + context | event ID, reference, cutoff, detection version, evidence hash, outcome later |

## Chinese core terms

- **多头回踩**: a documented bullish retest/backup event after a prior upward
  breakout or within an established markup context. It is not every dip and
  not a buy signal.
- **空头找补**: a documented bearish retest/backup event after a prior
  breakdown or within an established markdown context. It is not every rally
  and not a short signal.
- Both terms must keep their English identifiers and aliases in the glossary;
  slang and textbook Wyckoff labels must not be silently merged.

## Canonical event fields

Every occurrence should carry at least:

```text
language_version
event_id
symbol
timeframe
bar_close_utc
available_at_utc
event_type
side
context_phase
reference_event_or_range
parameters
evidence_hash
status
```

Unknown, stale, mixed-symbol, incomplete-bar, or out-of-order inputs must fail
closed. No event may be interpreted as an order or promotion.

## Non-goals

- No live keys, live orders, account access, or production changes.
- No AI-generated definition changes and no LLM trading authority.
- No single-term strategy, no profitability claim, no automatic promotion.
- No future bars, lookahead labels, or retroactive parameter fitting.
