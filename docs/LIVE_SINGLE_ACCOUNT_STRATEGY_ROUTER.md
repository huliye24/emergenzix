# Single‑Account Multi‑Strategy Strategy Router

This module implements a **strategy registry** and a deterministic **strategy router** for single‑account trading.

* **Registry** – Stores immutable strategy variants (id, version, family). A new variant is added as a new version; existing entries are never mutated.
* **Router** – Given a symbol and market context selects the best enabled strategy:
  * Prefer the highest enabled version
  * Ties are broken by lexicographic ID order
  * If no enabled strategy exists the result is `HOLD`
  * If the symbol is unknown the result is `UNKNOWN`

The router does not create orders and does not perform risk checks; it outputs a strategy spec that can be passed to other components (e.g. the account risk governor).
