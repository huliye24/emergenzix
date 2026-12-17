"""Binance USD-M derivatives / order-flow snapshot collector (no orders).

Uses official public endpoints. Data is appended to an EventLedger (hash chain);
missing endpoints are recorded explicitly, never synthesized. Forward-only depth
and ratio data are marked as such; this module does not pretend they have a long
historical backfill.
"""
from __future__ import annotations

import json
from typing import Any, Mapping

from ..ledger import EventLedger

BASE = "https://fapi.binance.com"
DEPTH_LIMIT_DEFAULT = 100


def _last_ratio(payload: Any) -> dict[str, Any] | None:
    if isinstance(payload, list) and payload:
        item = payload[-1]
        return item if isinstance(item, dict) else None
    return payload if isinstance(payload, dict) else None


def _depth_metrics(depth: Mapping[str, Any] | None) -> dict[str, float | None]:
    if not depth:
        return {"bid_notional": None, "ask_notional": None, "spread": None,
                "imbalance": None}
    bids, asks = depth.get("bids") or [], depth.get("asks") or []
    bid_n = sum(float(p) * float(q) for p, q in bids) if bids else 0.0
    ask_n = sum(float(p) * float(q) for p, q in asks) if asks else 0.0
    best_bid = float(bids[0][0]) if bids else None
    best_ask = float(asks[0][0]) if asks else None
    spread = (best_ask - best_bid) if (best_ask is not None and best_bid is not None) else None
    total = bid_n + ask_n
    imbalance = ((bid_n - ask_n) / total) if total else None
    return {"bid_notional": round(bid_n, 8), "ask_notional": round(ask_n, 8),
            "spread": round(spread, 8) if spread is not None else None,
            "imbalance": round(imbalance, 8) if imbalance is not None else None}


def build_snapshot(*, symbol: str, ts: int, premium: Mapping[str, Any] | None,
                   open_interest: Mapping[str, Any] | None,
                   ratios: Mapping[str, Any] | None,
                   taker_ratio: Any, depth: Mapping[str, Any] | None,
                   kline_5m: Any, errors: list[str] | None = None) -> dict[str, Any]:
    premium = premium or {}
    open_interest = open_interest or {}
    mark = premium.get("markPrice")
    index = premium.get("indexPrice")
    try:
        mark_f = float(mark)
        index_f = float(index)
        basis = mark_f - index_f
        basis_pct = basis / index_f * 100.0 if index_f else None
    except (TypeError, ValueError):
        mark_f = index_f = None
        basis = basis_pct = None
    oi = open_interest.get("openInterest")
    try:
        oi_f = float(oi)
        oi_value = oi_f * mark_f if mark_f is not None else None
    except (TypeError, ValueError):
        oi_f = oi_value = None
    ratios_out = {}
    for name, payload in (ratios or {}).items():
        ratios_out[name] = _last_ratio(payload)
    k = None
    if isinstance(kline_5m, list) and kline_5m:
        x = kline_5m[-1]
        if isinstance(x, list) and len(x) >= 10:
            k = {"open_time": int(x[0]), "open": float(x[1]), "high": float(x[2]),
                 "low": float(x[3]), "close": float(x[4]), "volume": float(x[5]),
                 "quote_volume": float(x[7]), "taker_buy_base": float(x[9]),
                 "taker_buy_quote": float(x[10]) if len(x) > 10 else None,
                 "close_time": int(x[6])}
    return {
        "symbol": symbol, "ts": int(ts), "source": "binance_usdm_public",
        "premium": {k: premium.get(k) for k in (
            "markPrice", "indexPrice", "lastFundingRate", "nextFundingTime",
            "time", "interestRate")},
        "open_interest": {"openInterest": oi_f, "time": open_interest.get("time"),
                          "notional_estimate": round(oi_value, 8) if oi_value is not None else None},
        "basis": round(basis, 8) if basis is not None else None,
        "basis_pct": round(basis_pct, 8) if basis_pct is not None else None,
        "long_short": ratios_out,
        "taker_buy_sell_ratio": _last_ratio(taker_ratio),
        "depth": depth, "depth_metrics": _depth_metrics(depth),
        "kline_5m": k, "errors": errors or [], "forward_only_metrics": True,
    }


def fetch_snapshot(client: Any, symbol: str, *, ts: int,
                   depth_limit: int = DEPTH_LIMIT_DEFAULT) -> dict[str, Any]:
    """Fetch current public Binance USD-M snapshot. Endpoint errors are recorded."""
    errors: list[str] = []

    def get(path: str, params: dict[str, Any]):
        try:
            r = client.get(BASE + path, params=params, timeout=15.0)
            r.raise_for_status()
            return r.json()
        except Exception as exc:
            errors.append(f"{path}: {type(exc).__name__}: {str(exc)[:120]}")
            return None

    premium = get("/fapi/v1/premiumIndex", {"symbol": symbol})
    oi = get("/fapi/v1/openInterest", {"symbol": symbol})
    ratio_paths = ("globalLongShortAccountRatio", "topLongShortAccountRatio",
                   "topLongShortPositionRatio")
    ratios = {}
    for name in ratio_paths:
        ratios[name] = get("/futures/data/" + name,
                           {"symbol": symbol, "period": "5m", "limit": 1})
    taker = get("/futures/data/takerlongshortRatio",
                {"symbol": symbol, "period": "5m", "limit": 1})
    depth = get("/fapi/v1/depth", {"symbol": symbol, "limit": depth_limit})
    kline = get("/fapi/v1/klines", {"symbol": symbol, "interval": "5m",
                                    "limit": 2})
    return build_snapshot(symbol=symbol, ts=ts, premium=premium, open_interest=oi,
                          ratios=ratios, taker_ratio=taker, depth=depth,
                          kline_5m=kline, errors=errors)


def backfill_history(client: Any, symbol: str, *, period: str = "5m",
                     limit: int = 500) -> list[dict[str, Any]]:
    """Best-effort official history backfill; returns only what the endpoints give."""
    out = []
    endpoints = ("openInterestHist", "globalLongShortAccountRatio",
                 "topLongShortAccountRatio", "topLongShortPositionRatio",
                 "takerlongshortRatio")
    for name in endpoints:
        try:
            r = client.get(BASE + "/futures/data/" + name,
                           params={"symbol": symbol, "period": period, "limit": limit},
                           timeout=15.0)
            r.raise_for_status()
            out.append({"kind": "BACKFILL", "endpoint": name, "symbol": symbol,
                        "period": period, "rows": r.json()})
        except Exception as exc:
            out.append({"kind": "BACKFILL_ERROR", "endpoint": name, "symbol": symbol,
                        "period": period, "error": type(exc).__name__})
    return out


def append_snapshot(ledger: EventLedger, snapshot: dict[str, Any]) -> None:
    ledger.append(ts=int(snapshot["ts"]), kind="DERIVATIVE_SNAPSHOT",
                  payload=snapshot)


def append_backfill(ledger: EventLedger, rows: list[dict[str, Any]], ts: int) -> None:
    for row in rows:
        ledger.append(ts=ts, kind="DERIVATIVE_BACKFILL", payload=row)
