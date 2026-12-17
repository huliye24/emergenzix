"""Pure forward-watch state helpers (no network, no model, no ledger mutation)."""
from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api.risk_governor import evaluate_risk_governor

from .engine import PaperEngine
from .ledger import EventLedger


def count_reviews(log_path: Path, day: str) -> int:
    if not log_path.exists():
        return 0
    n = 0
    for line in log_path.read_text(encoding="utf-8").splitlines():
        try:
            e = json.loads(line)
            if e.get("event") == "FORWARD_DEEP_REVIEW" and str(e.get("ts", "")).startswith(day):
                n += 1
        except Exception:
            continue
    return n


def state_and_risk(ledger_path: Path, symbol: str) -> tuple[dict, dict, dict]:
    engine = PaperEngine(EventLedger(ledger_path), symbol=symbol)
    s = engine.state
    state = {"equity": s.equity, "realized": s.realized, "unrealized": s.unrealized,
             "high_water": s.high_water, "side": s.side, "qty": s.qty, "avg": s.avg,
             "stop": s.stop, "tp1_done": s.tp1_done, "tp2_done": s.tp2_done,
             "tp4_done": s.tp4_done, "trailing_active": s.trailing_active,
             "batches": s.batches, "last_ts": s.last_ts}
    gov = evaluate_risk_governor(equity=s.equity, high_water_equity=s.high_water,
                                 consecutive_losses=s.consecutive_losses, base_risk_pct=8.0)
    position = {"side": s.side, "qty": s.qty, "avg": s.avg, "stop": s.stop}
    return state, position, gov


def open_ledger(ledger_path: Path, symbol: str, initial_equity: float) -> None:
    if ledger_path.exists() and ledger_path.stat().st_size > 0:
        return
    PaperEngine(EventLedger(ledger_path), symbol=symbol, initial_equity=initial_equity,
                start_ts=int(datetime.now(UTC).timestamp() * 1000))
