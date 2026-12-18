"""Execute the WDC partial-stop ladder on 4h closes (reduce-only).

Hard stop verification is mandatory. This script never opens/adds, never widens
or cancels a stop, and never trades STXX or other symbols.
"""
from __future__ import annotations

import argparse
import json
import os
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.binance_algo_orders import BinanceAlgoClient  # noqa: E402
from emergenzix_api.wdc_partial_stop import next_reduction  # noqa: E402

SYMBOL = "WDCUSDT"
HARD_STOP = 295.50


def _log(path: Path, event: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")


def _get(client: BinanceAlgoClient, path: str, params: dict | None = None) -> Any:
    code, body = client._request("GET", path, params or {})
    if code != 200:
        raise RuntimeError(f"GET {path} HTTP {code}")
    return body


def _wdc_position(client: BinanceAlgoClient) -> float:
    body = _get(client, "/fapi/v2/positionRisk", {"symbol": SYMBOL})
    for p in body if isinstance(body, list) else []:
        if p.get("symbol") == SYMBOL:
            return float(p.get("positionAmt", 0) or 0)
    return 0.0


def _hard_stop_ok(client: BinanceAlgoClient, qty: float) -> bool:
    orders = _get(client, "/fapi/v1/openAlgoOrders", {"symbol": SYMBOL})
    for o in orders if isinstance(orders, list) else []:
        try:
            if (o.get("orderType") == "STOP_MARKET" and o.get("algoStatus") == "NEW"
                    and o.get("side") == "SELL" and abs(float(o.get("triggerPrice", 0)) - HARD_STOP) < 0.02
                    and float(o.get("quantity", 0)) >= qty - 1e-9
                    and bool(o.get("reduceOnly"))):
                return True
        except (TypeError, ValueError):
            continue
    return False


def _last_closed_4h(client: BinanceAlgoClient) -> dict[str, Any] | None:
    raw = _get(client, "/fapi/v1/klines", {"symbol": SYMBOL, "interval": "4h", "limit": 3})
    now_ms = int(datetime.now(UTC).timestamp() * 1000)
    closed = [x for x in raw if int(x[6]) < now_ms]
    if not closed:
        return None
    x = closed[-1]
    return {"close": float(x[4]), "close_time": int(x[6]), "open_time": int(x[0])}


def _load_state(path: Path) -> dict[str, Any]:
    if path.exists():
        try:
            return json.loads(path.read_text(encoding="utf-8"))
        except Exception:
            pass
    return {}


def _save_state(path: Path, state: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(state, ensure_ascii=False, indent=1), encoding="utf-8")


def run_once(client: BinanceAlgoClient, *, state_path: Path, log: Path, execute: bool) -> None:
    now = datetime.now(UTC)
    qty = _wdc_position(client)
    if qty <= 0:
        _log(log, {"time": now.isoformat(), "event": "WDC_FLAT", "action": "noop"})
        return
    if not _hard_stop_ok(client, qty):
        _log(log, {"time": now.isoformat(), "event": "WDC_HARD_STOP_MISSING_OR_QTY_MISMATCH",
                   "qty": qty, "hard_stop": HARD_STOP, "action": "fail_closed_no_reduction"})
        return
    closed = _last_closed_4h(client)
    if closed is None:
        _log(log, {"time": now.isoformat(), "event": "WDC_NO_CLOSED_4H", "action": "noop"})
        return
    state = _load_state(state_path)
    if not state or state.get("entry") is None:
        # seed the ladder from the current position on first run
        pos = _get(client, "/fapi/v2/positionRisk", {"symbol": SYMBOL})
        entry = next((float(p.get("entryPrice", 0) or 0) for p in pos if p.get("symbol") == SYMBOL), 0.0)
        state = {"symbol": SYMBOL, "entry": entry, "hard_stop": HARD_STOP,
                 "base_qty": qty, "reduced_qty": 0.0, "last_close_time": None}
    base_qty = float(state.get("base_qty", qty))
    reduced = float(state.get("reduced_qty", 0.0))
    close = closed["close"]
    delta = next_reduction(close, base_qty, reduced, qty)
    event = {"time": now.isoformat(), "event": "WDC_4H_CHECK", "close": close,
             "close_time": closed["close_time"], "qty": qty, "base_qty": base_qty,
             "reduced_qty": reduced, "target_delta": delta, "execute": execute}
    if delta > 0:
        if not execute:
            _log(log, {**event, "action": "DRY_RUN_would_reduce"})
            print(json.dumps({**event, "action": "DRY_RUN"}, ensure_ascii=False), flush=True)
            return
        cid = f"wdc_partial_{closed['close_time']}_{int(round(delta * 100))}"
        code, body = client.place_market_order(
            symbol=SYMBOL, side="SELL", quantity=f"{delta:.2f}",
            reduce_only=True, new_client_order_id=cid)
        _log(log, {**event, "action": "REDUCE_ORDER", "http": code,
                   "order": {k: body.get(k) for k in ("orderId", "clientOrderId", "status", "executedQty", "avgPrice")}
                   if isinstance(body, dict) else body})
        after = _wdc_position(client)
        if after >= 0:
            state["reduced_qty"] = round(max(reduced, base_qty - after), 8)
        state["last_close_time"] = closed["close_time"]
        _save_state(state_path, state)
        print(json.dumps({**event, "action": "REDUCE_ORDER", "http": code,
                          "qty_after": after, "reduced_after": state["reduced_qty"]}, ensure_ascii=False), flush=True)
    else:
        state["last_close_time"] = closed["close_time"]
        _save_state(state_path, state)
        _log(log, {**event, "action": "HOLD"})
        print(json.dumps({**event, "action": "HOLD"}, ensure_ascii=False), flush=True)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--state", default=str(ROOT / "data/research/emx-wdc-partial-stop-state.json"))
    ap.add_argument("--log", default=str(ROOT / "data/research/emx-wdc-partial-stop.jsonl"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--interval", type=int, default=60)
    ap.add_argument("--execute", action="store_true")
    ap.add_argument("--once", action="store_true")
    args = ap.parse_args()
    if not os.getenv("EMERGENZIX_BINANCE_API_KEY") and not os.getenv("EMERGENZIX_BINANCE_API_KEY_FILE"):
        key_file = ROOT / "secrets" / "api_key"
        if key_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_KEY_FILE", str(key_file))
    if not os.getenv("EMERGENZIX_BINANCE_API_SECRET") and not os.getenv("EMERGENZIX_BINANCE_API_SECRET_FILE"):
        secret_file = ROOT / "secrets" / "api_secret"
        if secret_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_SECRET_FILE", str(secret_file))
    client = BinanceAlgoClient(proxy=args.proxy)
    while True:
        try:
            run_once(client, state_path=Path(args.state), log=Path(args.log), execute=args.execute)
        except Exception as exc:
            _log(Path(args.log), {"time": datetime.now(UTC).isoformat(),
                                  "event": "WDC_PARTIAL_STOP_ERROR", "error": repr(exc)[:300]})
            print("ERROR", repr(exc)[:200], flush=True)
        if args.once:
            return 0
        time.sleep(max(30, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())
