"""Live read-only model watcher for Binance USD-M positions.

This watcher only uses signed GET endpoints and model advisory calls. It never
places, cancels, or modifies orders; exchange hard stops remain authoritative.
"""
from __future__ import annotations

import argparse
import csv
import json
import os
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.ai_watch_officer import _extract_json, call_brain  # noqa: E402
from emergenzix_api.binance_algo_orders import BinanceAlgoClient  # noqa: E402
from emergenzix_api.live_model_context import build_v3_live_context  # noqa: E402
from emergenzix_api.model_guard import ask_guarded  # noqa: E402
from emergenzix_api.state64_v3_current import current_state, rows_from_binance_klines  # noqa: E402

_PLAYBOOK: dict[str, dict[str, str]] | None = None
_ASSET_SUMMARY: dict[str, Any] | None = None


def _playbook() -> dict[str, dict[str, str]]:
    global _PLAYBOOK
    if _PLAYBOOK is None:
        _PLAYBOOK = {}
        path = ROOT / "data/research/emx-vessel-registry-v3/playbook_v3.csv"
        if path.exists():
            with path.open(encoding="utf-8") as f:
                _PLAYBOOK = {r["label"]: r for r in csv.DictReader(f)}
    return _PLAYBOOK


def _asset_summary() -> dict[str, Any]:
    global _ASSET_SUMMARY
    if _ASSET_SUMMARY is None:
        _ASSET_SUMMARY = {}
        path = ROOT / "data/research/emx-state64-v3-daily/summary.json"
        if path.exists():
            try:
                _ASSET_SUMMARY = json.loads(path.read_text(encoding="utf-8"))
            except Exception:
                _ASSET_SUMMARY = {}
    return _ASSET_SUMMARY


def _state64_context(client: BinanceAlgoClient, symbol: str) -> str | None:
    code, body = client._request("GET", "/fapi/v1/klines",
                                 {"symbol": symbol, "interval": "1d", "limit": 400})
    if code != 200 or not isinstance(body, list):
        return None
    st = current_state(rows_from_binance_klines(body))
    label = st["label"]
    row = _playbook().get(label, {})
    asset = _asset_summary().get(symbol, {})
    asset_row = next((x for x in asset.get("states", []) if x["label"] == label), {})
    return (f"v3_daily state={label} asset_n={asset_row.get('n', 0)} "
            f"asset_p6={asset_row.get('p_up_6')} tier={row.get('frequency_tier')} "
            f"signal={row.get('signal')} plan={row.get('plan')}; "
            f"v3-daily context only, not 4h, no order authority")


def _log(path: Path, event: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")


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


def _positions(client: BinanceAlgoClient) -> list[dict[str, Any]]:
    code, body = client._request("GET", "/fapi/v2/positionRisk", {})
    if code != 200 or not isinstance(body, list):
        raise RuntimeError(f"position endpoint HTTP {code}")
    out = []
    for p in body:
        qty = float(p.get("positionAmt", 0) or 0)
        if qty == 0:
            continue
        side = "LONG" if qty > 0 else "SHORT"
        out.append({
            "symbol": p.get("symbol"), "side": side, "qty": abs(qty),
            "entry": float(p.get("entryPrice", 0) or 0),
            "mark": float(p.get("markPrice", 0) or 0),
            "leverage": p.get("leverage"), "margin_type": p.get("marginType"),
            "liquidation_price": p.get("liquidationPrice"),
        })
    return out


def _stops(client: BinanceAlgoClient, symbols: list[str]) -> dict[str, dict[str, Any]]:
    out: dict[str, dict[str, Any]] = {}
    for symbol in symbols:
        try:
            code, body = client._request("GET", "/fapi/v1/openAlgoOrders", {"symbol": symbol})
            if code == 200 and isinstance(body, list):
                for order in body:
                    if order.get("orderType") == "STOP_MARKET" and order.get("algoStatus") == "NEW":
                        out[symbol] = {
                            "trigger": float(order.get("triggerPrice", 0) or 0),
                            "algo_id": order.get("algoId"),
                            "side": order.get("side"),
                            "reduce_only": bool(order.get("reduceOnly")),
                        }
        except Exception:
            continue
    return out


def _account(client: BinanceAlgoClient) -> dict[str, Any]:
    code, body = client._request("GET", "/fapi/v2/account", {})
    if code != 200:
        raise RuntimeError(f"account endpoint HTTP {code}")
    return {k: body.get(k) for k in ("totalWalletBalance", "totalMarginBalance",
                                     "totalUnrealizedProfit", "availableBalance",
                                     "totalInitialMargin", "totalMaintMargin")}


def run_once(client: BinanceAlgoClient, *, state: dict[str, Any], log: Path,
             state_path: Path, model_url: str, model_interval: int,
             near_interval: int, near_pct: float, snapshot_path: Path) -> None:
    now = datetime.now(UTC)
    try:
        snapshot = json.loads(snapshot_path.read_text(encoding="utf-8"))
    except Exception:
        snapshot = {}
    day = now.strftime("%Y-%m-%d")
    if state.get("date") != day:
        state = {"date": day, "calls": {}, "last_call_ts": {}}
    positions = _positions(client)
    stops = _stops(client, [p["symbol"] for p in positions])
    account = _account(client)
    for pos in positions:
        symbol = pos["symbol"]
        stop_info = stops.get(symbol, {})
        stop = float(stop_info.get("trigger", 0) or 0)
        side = pos["side"].lower()
        price = pos["mark"] or pos["entry"]
        breached = stop > 0 and ((side == "long" and price <= stop) or
                                 (side == "short" and price >= stop))
        near = stop > 0 and ((side == "long" and price <= stop * (1 + near_pct)) or
                             (side == "short" and price >= stop * (1 - near_pct)))
        if breached:
            _log(log, {"time": now.isoformat(), "event": "LIVE_STOP_BREACH_ALERT",
                       "symbol": symbol, "price": price, "stop": stop,
                       "note": "hard stop is authoritative; watcher does not place orders"})
        if near:
            _log(log, {"time": now.isoformat(), "event": "LIVE_NEAR_STOP",
                       "symbol": symbol, "price": price, "stop": stop,
                       "distance_pct": round(abs(price - stop) / price * 100, 3)})
        calls = int((state.get("calls") or {}).get(symbol, 0))
        last_ts = (state.get("last_call_ts") or {}).get(symbol)
        since = None
        if last_ts:
            try:
                since = (now - datetime.fromisoformat(last_ts)).total_seconds()
            except Exception:
                since = None
        interval = near_interval if near else model_interval
        due = since is None or since >= interval
        if calls < 96 and due:
            # One canonical context shared with the V3 shadow bridge.
            try:
                state64 = _state64_context(client, symbol)
            except Exception:
                state64 = None
            gstate = build_v3_live_context(
                snapshot, symbol, position_amt=pos["qty"] if side == "long" else -pos["qty"],
                stop=stop, wallet=float(account.get("totalWalletBalance") or 0.0), now=now,
                state64_v3=state64)
            position_payload = gstate["position"]
            res = ask_guarded(gstate, call_brain=call_brain, kind="watch",
                              setup=bool(gstate.get("setup")) and pos["qty"] == 0,
                              has_position=True, calls_today=calls, symbol_calls_today=calls,
                              position_side=side, price=price, stop=stop or None,
                              risk_allows_add=False, url=model_url, timeout=45,
                              extract_json=_extract_json)
            state["calls"][symbol] = calls + 1
            state["last_call_ts"][symbol] = now.isoformat()
            val = res.get("validation") or {}
            _log(log, {"time": now.isoformat(), "event": "LIVE_MODEL_WATCH",
                       "symbol": symbol, "price": price, "stop": stop,
                       "position": position_payload, "state64_v3": state64,
                       "model_action": val.get("model_action"),
                       "effective_action": val.get("effective_action"),
                       "confidence": (val.get("clean") or {}).get("confidence"),
                       "risk_flag": val.get("risk_flag"), "overridden": val.get("overridden"),
                       "advisory_only": True, "orders_changed": False,
                       "error": res.get("error")})
            print(json.dumps({"time": now.isoformat(), "symbol": symbol,
                              "effective_action": val.get("effective_action"),
                              "price": price, "stop": stop}, ensure_ascii=False), flush=True)
    _save_state(state_path, state)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--log", default=str(ROOT / "data/research/emx-live-model-watch.jsonl"))
    ap.add_argument("--state", default=str(ROOT / "data/research/emx-live-model-watch-state.json"))
    ap.add_argument("--snapshot", default=str(ROOT / "data/research/wave-filter-latest.json"))
    ap.add_argument("--interval", type=int, default=60)
    ap.add_argument("--model-interval", type=int, default=900)
    ap.add_argument("--near-interval", type=int, default=300)
    ap.add_argument("--near-pct", type=float, default=0.01)
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--once", action="store_true")
    args = ap.parse_args()
    # Same secret-file convention as the existing read-only live inspector.
    if not os.getenv("EMERGENZIX_BINANCE_API_KEY") and not os.getenv("EMERGENZIX_BINANCE_API_KEY_FILE"):
        key_file = ROOT / "secrets" / "api_key"
        if key_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_KEY_FILE", str(key_file))
    if not os.getenv("EMERGENZIX_BINANCE_API_SECRET") and not os.getenv("EMERGENZIX_BINANCE_API_SECRET_FILE"):
        secret_file = ROOT / "secrets" / "api_secret"
        if secret_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_SECRET_FILE", str(secret_file))
    client = BinanceAlgoClient(proxy=args.proxy)
    state = _load_state(Path(args.state))
    while True:
        try:
            run_once(client, state=state, log=Path(args.log), state_path=Path(args.state),
                     model_url=args.model_url, model_interval=args.model_interval,
                     near_interval=args.near_interval, near_pct=args.near_pct,
                     snapshot_path=Path(args.snapshot))
        except Exception as exc:
            _log(Path(args.log), {"time": datetime.now(UTC).isoformat(),
                                  "event": "LIVE_WATCH_ERROR", "error": repr(exc)[:300]})
            print("ERROR", repr(exc)[:200], flush=True)
        if args.once:
            return 0
        time.sleep(max(10, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())
