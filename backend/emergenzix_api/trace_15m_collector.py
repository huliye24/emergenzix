"""15-minute market-trace collector for BTC/ETH (research only).

Collects the observable inputs of the market-trace / web methods:

* spot 15m klines: taker buy quote volume and its complement (sell);
* perpetual 15m klines: taker buy quote volume and its complement;
* open interest (15m);
* global / top-account / top-position long-short ratios (15m);
* funding rate history (8h settles, attached to the bar that contains them).

Writes only to its own root (default ``data/trace-15m``): per-symbol append-only
monthly JSONL, deduplicated by bar open time, plus a run report. The 4h kline
cache is never touched.

Causal notes: a bar is a completed 15m candle; derived ratios use only earlier
bars; ``available_ms`` is the bar close time. Binance keeps OI and ratio history
for about 30 days, so a first run backfills up to 29 days; after that the
collector's own files are the history.
"""

from __future__ import annotations

import argparse
import json
import math
import sys
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Sequence

import httpx

FAPI = "https://fapi.binance.com"
SPOT = "https://api.binance.com"
SYMBOLS = ("BTCUSDT", "ETHUSDT", "AMDUSDT")
PERIOD_MS = 900_000
MAX_BACKFILL_DAYS = 29
KLINES_LIMIT = 1000
METRIC_LIMIT = 500


class TraceSourceError(RuntimeError):
    """A provider endpoint failed; the run records it and continues."""


def _num(value: Any, default: float = 0.0) -> float:
    try:
        number = float(value)
    except (TypeError, ValueError):
        return default
    return number if math.isfinite(number) else default


def _fetch_json(client: httpx.Client, url: str, params: dict[str, Any]) -> Any:
    try:
        response = client.get(url, params=params, timeout=25.0)
    except httpx.HTTPError as error:
        raise TraceSourceError(f"{url}: {type(error).__name__}") from error
    if response.status_code != 200:
        body = response.text[:160].replace("\n", " ")
        raise TraceSourceError(f"{url}: HTTP {response.status_code} {body}")
    try:
        return response.json()
    except ValueError as error:
        raise TraceSourceError(f"{url}: invalid JSON") from error


def _paginate(client, url, base_params, start_ms, end_ms, limit, time_key=0) -> list[list]:
    rows: list[list] = []
    cursor = start_ms
    while cursor < end_ms:
        params = {**base_params, "startTime": cursor, "endTime": end_ms, "limit": limit}
        page = _fetch_json(client, url, params)
        if not isinstance(page, list) or not page:
            break
        rows.extend(page)
        last = int(page[-1][time_key] if isinstance(page[-1], list) else page[-1]["timestamp"])
        if last < cursor:
            break
        cursor = last + (PERIOD_MS if time_key == 0 and isinstance(page[-1], list) else 1)
        if len(page) < limit:
            break
    return rows


def _paginate_metric(client, path: str, symbol: str, start_ms: int, end_ms: int) -> list[dict]:
    """The endpoint returns the *latest* rows in [start, end]; page backwards."""
    rows: list[dict] = []
    cursor = end_ms
    while cursor > start_ms:
        params = {"symbol": symbol, "period": "15m", "startTime": start_ms,
                  "endTime": cursor, "limit": METRIC_LIMIT}
        page = _fetch_json(client, FAPI + path, params)
        if not isinstance(page, list) or not page:
            break
        rows.extend(page)
        first = int(page[0]["timestamp"])
        if first <= start_ms or first >= cursor:
            break
        cursor = first - 1
    by_time = {int(row["timestamp"]): row for row in rows}
    return [by_time[stamp] for stamp in sorted(by_time)]


def _funding(client, symbol: str, start_ms: int, end_ms: int) -> list[dict]:
    rows: list[dict] = []
    cursor = start_ms
    while cursor < end_ms:
        params = {"symbol": symbol, "startTime": cursor, "endTime": end_ms, "limit": "1000"}
        page = _fetch_json(client, FAPI + "/fapi/v1/fundingRate", params)
        if not isinstance(page, list) or not page:
            break
        rows.extend(page)
        last = int(page[-1]["fundingTime"])
        if last < cursor:
            break
        cursor = last + 1
        if len(page) < 1000:
            break
    return rows


def _kline_row(raw: Sequence[Any]) -> dict[str, Any]:
    buy_quote = _num(raw[10])
    quote = _num(raw[7])
    return {
        "open_ms": int(raw[0]),
        "close_ms": int(raw[6]),
        "open": _num(raw[1]),
        "high": _num(raw[2]),
        "low": _num(raw[3]),
        "close": _num(raw[4]),
        "volume": _num(raw[5]),
        "quote_volume": quote,
        "trades": int(_num(raw[8])),
        "taker_buy_quote": buy_quote,
        "taker_sell_quote": max(0.0, quote - buy_quote),
        "taker_buy_share": buy_quote / quote if quote > 0 else None,
    }


def assemble_bars(
    symbol: str,
    spot_rows: Sequence[dict[str, Any]],
    perp_rows: Sequence[dict[str, Any]],
    oi_rows: Sequence[dict[str, Any]],
    global_ls: Sequence[dict[str, Any]],
    top_account_ls: Sequence[dict[str, Any]],
    top_position_ls: Sequence[dict[str, Any]],
    funding_rows: Sequence[dict[str, Any]],
    *,
    collected_at: datetime | None = None,
) -> list[dict[str, Any]]:
    """Join the per-15m sources into one row per completed perp bar."""
    collected = (collected_at or datetime.now(UTC)).isoformat()
    oi_by = {int(row["timestamp"]): row for row in oi_rows}
    gl_by = {int(row["timestamp"]): row for row in global_ls}
    ta_by = {int(row["timestamp"]): row for row in top_account_ls}
    tp_by = {int(row["timestamp"]): row for row in top_position_ls}
    spot_by = {row["open_ms"]: row for row in spot_rows}
    funding_sorted = sorted(funding_rows, key=lambda row: int(row["fundingTime"]))
    funding_index = 0
    current_funding: dict[str, Any] | None = None

    bars: list[dict[str, Any]] = []
    for perp in sorted(perp_rows, key=lambda row: row["open_ms"]):
        open_ms = perp["open_ms"]
        oi = oi_by.get(open_ms)
        if oi is None:
            continue
        while funding_index < len(funding_sorted) and int(
            funding_sorted[funding_index]["fundingTime"]
        ) <= open_ms + PERIOD_MS:
            current_funding = funding_sorted[funding_index]
            funding_index += 1
        spot = spot_by.get(open_ms)
        gl = gl_by.get(open_ms)
        ta = ta_by.get(open_ms)
        tp = tp_by.get(open_ms)
        bars.append({
            "symbol": symbol,
            "open_ms": open_ms,
            "close_ms": perp["close_ms"],
            "available_ms": perp["close_ms"],
            "open": perp["open"], "high": perp["high"], "low": perp["low"],
            "close": perp["close"], "volume": perp["volume"],
            "quote_volume": perp["quote_volume"],
            "perp_taker_buy_quote": perp["taker_buy_quote"],
            "perp_taker_sell_quote": perp["taker_sell_quote"],
            "perp_taker_buy_share": perp["taker_buy_share"],
            "spot_open": None if spot is None else spot["open"],
            "spot_high": None if spot is None else spot["high"],
            "spot_low": None if spot is None else spot["low"],
            "spot_close": None if spot is None else spot["close"],
            "spot_volume": None if spot is None else spot["volume"],
            "spot_quote_volume": None if spot is None else spot["quote_volume"],
            "spot_taker_buy_quote": None if spot is None else spot["taker_buy_quote"],
            "spot_taker_sell_quote": None if spot is None else spot["taker_sell_quote"],
            "spot_taker_buy_share": None if spot is None else spot["taker_buy_share"],
            "open_interest": _num(oi.get("sumOpenInterest")),
            "open_interest_value": _num(oi.get("sumOpenInterestValue")),
            "funding_rate": None if current_funding is None else _num(current_funding.get("fundingRate")),
            "funding_time": None if current_funding is None else int(current_funding["fundingTime"]),
            "funding_mark_price": None if current_funding is None else _num(current_funding.get("markPrice")),
            "global_long_account": None if gl is None else _num(gl.get("longAccount")),
            "global_short_account": None if gl is None else _num(gl.get("shortAccount")),
            "global_long_short_ratio": None if gl is None else _num(gl.get("longShortRatio")),
            "top_account_long_short_ratio": None if ta is None else _num(ta.get("longShortRatio")),
            "top_position_long_short_ratio": None if tp is None else _num(tp.get("longShortRatio")),
            "complete": spot is not None and gl is not None and ta is not None and tp is not None,
            "collected_at": collected,
        })
    return bars


def enrich(bars: Sequence[dict[str, Any]]) -> list[dict[str, Any]]:
    """Derived fields, strictly from earlier bars (the repository trace rules)."""
    enriched: list[dict[str, Any]] = []
    for index, source in enumerate(bars):
        row = dict(source)
        row["return_pct"] = (
            (row["close"] / row["open"] - 1) * 100 if row["open"] else None
        )
        previous = bars[index - 1] if index >= 1 else None
        if previous and previous.get("open_interest"):
            row["oi_change_pct"] = (
                (row["open_interest"] / previous["open_interest"] - 1) * 100
            )
        else:
            row["oi_change_pct"] = None
        spot_quote = row.get("spot_quote_volume") or 0.0
        perp_quote = row.get("quote_volume") or 0.0
        prior_spot = [b["spot_quote_volume"] for b in bars[index - 6:index]
                      if b.get("spot_quote_volume")]
        prior_perp = [b["quote_volume"] for b in bars[index - 6:index]
                      if b.get("quote_volume")]
        if len(prior_spot) == 6 and sum(prior_spot) > 0:
            row["spot_turnover_ratio"] = spot_quote / (sum(prior_spot) / 6)
        else:
            row["spot_turnover_ratio"] = None
        if len(prior_perp) == 6 and sum(prior_perp) > 0:
            row["perp_turnover_ratio"] = perp_quote / (sum(prior_perp) / 6)
        else:
            row["perp_turnover_ratio"] = None
        row["trace_regime"], row["event_kinds"], row["strength_score"] = _trace_state(row)
        enriched.append(row)
    return enriched


def _trace_state(row: dict[str, Any]) -> tuple[str | None, list[str], int]:
    spot_on = row["spot_turnover_ratio"] is not None and row["spot_turnover_ratio"] >= 1.8
    perp_on = row["perp_turnover_ratio"] is not None and row["perp_turnover_ratio"] >= 1.8
    oi_on = (
        row["oi_change_pct"] is not None
        and perp_on
        and abs(row["oi_change_pct"]) >= 0.5
    )
    if not (spot_on or oi_on):
        return None, [], 0
    kinds = []
    if spot_on:
        kinds.append("SPOT_TURNOVER")
    if oi_on:
        kinds.append("OI_OPEN_CANDIDATE" if row["oi_change_pct"] > 0 else "OI_CLOSE_CANDIDATE")
    if spot_on and oi_on:
        kinds.append("SYNCHRONOUS_SPOT_OI")
    return_pct = row.get("return_pct") or 0.0
    share = row.get("spot_taker_buy_share")
    if oi_on and row["oi_change_pct"] > 0:
        regime = "LEVERAGED_RISE" if return_pct >= 0 else "BEARISH_BUILD_CANDIDATE"
    elif oi_on:
        regime = (
            "DELEVERAGING_RISE_CANDIDATE" if return_pct >= 0
            else "LONG_LIQUIDATION_CANDIDATE"
        )
    elif return_pct > 0 and share is not None and share >= 0.55:
        regime = "SPOT_BUY_IMPULSE"
    elif return_pct < 0 and share is not None and share <= 0.45:
        regime = "SPOT_SELL_IMPULSE"
    else:
        regime = "HIGH_TURNOVER_MIXED"
    strength = 0
    if spot_on and oi_on:
        strength += 2
    if row["spot_turnover_ratio"] is not None and row["spot_turnover_ratio"] >= 3:
        strength += 1
    if row["perp_turnover_ratio"] is not None and row["perp_turnover_ratio"] >= 3:
        strength += 1
    if row["oi_change_pct"] is not None and abs(row["oi_change_pct"]) >= 1:
        strength += 1
    if share is not None and abs(share - 0.5) >= 0.1:
        strength += 1
    return regime, kinds, strength


class TraceStore:
    """Append-only per-symbol monthly JSONL with dedupe by bar open time."""

    def __init__(self, root: Path) -> None:
        self.root = Path(root)
        self.state_dir = self.root / "state"
        self.state_dir.mkdir(parents=True, exist_ok=True)

    def _seen(self, symbol: str) -> set[int]:
        path = self.state_dir / f"seen-{symbol}.json"
        if not path.exists():
            return set()
        try:
            payload = json.loads(path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise ValueError(f"seen index corrupt for {symbol}") from error
        return {int(item) for item in payload.get("open_ms", [])}

    def append(self, symbol: str, bars: Sequence[dict[str, Any]]) -> dict[str, int]:
        seen = self._seen(symbol)
        written = duplicates = 0
        by_month: dict[str, list[dict[str, Any]]] = {}
        for bar in sorted(bars, key=lambda item: item["open_ms"]):
            open_ms = int(bar["open_ms"])
            if open_ms in seen:
                duplicates += 1
                continue
            seen.add(open_ms)
            month = datetime.fromtimestamp(open_ms / 1000, tz=UTC).strftime("%Y-%m")
            by_month.setdefault(month, []).append(bar)
            written += 1
        symbol_dir = self.root / symbol
        symbol_dir.mkdir(parents=True, exist_ok=True)
        for month, rows in by_month.items():
            path = symbol_dir / f"bars-{month}.jsonl"
            with path.open("a", encoding="utf-8") as handle:
                for row in rows:
                    handle.write(json.dumps(row, sort_keys=True) + "\n")
        (self.state_dir / f"seen-{symbol}.json").write_text(
            json.dumps({"open_ms": sorted(seen)}), encoding="utf-8",
        )
        return {"written": written, "duplicates": duplicates}


def collect_symbol(
    client: httpx.Client, symbol: str, *, start_ms: int, end_ms: int,
    collected_at: datetime | None = None,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """Fetch all sources for one symbol and return (bars, source statuses)."""
    statuses: list[dict[str, Any]] = []
    sources: dict[str, list[dict[str, Any]]] = {}
    try:
        spot_raw = _paginate(client, SPOT + "/api/v3/klines",
                             {"symbol": symbol, "interval": "15m"},
                             start_ms, end_ms, KLINES_LIMIT)
        sources["spot_klines"] = [_kline_row(row) for row in spot_raw]
        statuses.append({"source": "spot_klines", "ok": True, "rows": len(spot_raw)})
    except TraceSourceError as error:
        statuses.append({"source": "spot_klines", "ok": False, "error": str(error)})
        sources["spot_klines"] = []
    try:
        perp_raw = _paginate(client, FAPI + "/fapi/v1/klines",
                             {"symbol": symbol, "interval": "15m"},
                             start_ms, end_ms, KLINES_LIMIT)
        sources["perp_klines"] = [_kline_row(row) for row in perp_raw]
        statuses.append({"source": "perp_klines", "ok": True, "rows": len(perp_raw)})
    except TraceSourceError as error:
        statuses.append({"source": "perp_klines", "ok": False, "error": str(error)})
        sources["perp_klines"] = []
    for name, path in (
        ("open_interest", "/futures/data/openInterestHist"),
        ("global_long_short", "/futures/data/globalLongShortAccountRatio"),
        ("top_account_long_short", "/futures/data/topLongShortAccountRatio"),
        ("top_position_long_short", "/futures/data/topLongShortPositionRatio"),
    ):
        try:
            rows = _paginate_metric(client, path, symbol, start_ms, end_ms)
            sources[name] = rows
            statuses.append({"source": name, "ok": True, "rows": len(rows)})
        except TraceSourceError as error:
            statuses.append({"source": name, "ok": False, "error": str(error)})
            sources[name] = []
    try:
        funding = _funding(client, symbol, start_ms - 8 * 3600 * 1000, end_ms)
        sources["funding"] = funding
        statuses.append({"source": "funding", "ok": True, "rows": len(funding)})
    except TraceSourceError as error:
        statuses.append({"source": "funding", "ok": False, "error": str(error)})
        sources["funding"] = []
    bars = assemble_bars(
        symbol,
        sources["spot_klines"], sources["perp_klines"], sources["open_interest"],
        sources["global_long_short"], sources["top_account_long_short"],
        sources["top_position_long_short"], sources["funding"],
        collected_at=collected_at,
    )
    return enrich(bars), statuses


def run_collection(
    *, root: Path, symbols: Sequence[str] = SYMBOLS, days: int | None = None,
    hours: int = 24, proxy: str | None = None, dry_run: bool = False,
    collected_at: datetime | None = None,
) -> dict[str, Any]:
    if days is not None and not 1 <= days <= MAX_BACKFILL_DAYS:
        raise ValueError(f"days must sit in [1, {MAX_BACKFILL_DAYS}]")
    if hours < 1 or hours > 24 * 30:
        raise ValueError("hours must sit in [1, 720]")
    now_ms = int((collected_at or datetime.now(UTC)).timestamp() * 1000)
    lookback_ms = (days * 86400000) if days is not None else hours * 3600000
    start_ms = now_ms - lookback_ms
    client_kwargs: dict[str, Any] = {"trust_env": False}
    if proxy:
        client_kwargs["proxy"] = proxy
    store = TraceStore(root)
    report: dict[str, Any] = {
        "collected_at": (collected_at or datetime.now(UTC)).isoformat(),
        "lookback_ms": lookback_ms,
        "dry_run": dry_run,
        "proxy": proxy,
        "symbols": {},
        "research_only": True,
        "order_permission": False,
    }
    with httpx.Client(**client_kwargs) as client:
        for symbol in symbols:
            bars, statuses = collect_symbol(
                client, symbol, start_ms=start_ms, end_ms=now_ms,
                collected_at=collected_at,
            )
            stored = (
                {"written": 0, "duplicates": 0} if dry_run
                else store.append(symbol, bars)
            )
            report["symbols"][symbol] = {
                "bars": len(bars),
                "complete": sum(1 for bar in bars if bar["complete"]),
                "store": stored,
                "sources": statuses,
                "first_open_ms": bars[0]["open_ms"] if bars else None,
                "last_open_ms": bars[-1]["open_ms"] if bars else None,
                "regimes": _regime_counts(bars),
            }
    report["failed_sources"] = sum(
        1 for block in report["symbols"].values()
        for status in block["sources"] if not status["ok"]
    )
    if not dry_run:
        (store.state_dir / f"run-{report['collected_at'][:19].replace(':', '')}.json").write_text(
            json.dumps(report, indent=1, sort_keys=True), encoding="utf-8",
        )
    return report


def _regime_counts(bars: Sequence[dict[str, Any]]) -> dict[str, int]:
    counts: dict[str, int] = {}
    for bar in bars:
        regime = bar.get("trace_regime")
        if regime:
            counts[regime] = counts.get(regime, 0) + 1
    return counts


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path("data/trace-15m"))
    parser.add_argument("--symbols", default=",".join(SYMBOLS))
    parser.add_argument("--days", type=int, default=None, help="backfill window (max 29)")
    parser.add_argument("--hours", type=int, default=24, help="incremental window")
    parser.add_argument("--proxy", default=None)
    parser.add_argument("--dry-run", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    symbols = [item.strip().upper() for item in args.symbols.split(",") if item.strip()]
    try:
        report = run_collection(
            root=args.root, symbols=symbols, days=args.days, hours=args.hours,
            proxy=args.proxy, dry_run=args.dry_run,
        )
    except (ValueError, TraceSourceError) as error:
        print(f"trace collection failed: {error}", file=sys.stderr)
        return 2
    for symbol, block in report["symbols"].items():
        print(f"{symbol}: bars={block['bars']} complete={block['complete']} "
              f"written={block['store']['written']} duplicates={block['store']['duplicates']} "
              f"failed_sources={sum(1 for s in block['sources'] if not s['ok'])} "
              f"regimes={block['regimes']}")
    if report["failed_sources"] and all(
        not block["bars"] for block in report["symbols"].values()
    ):
        print("all sources failed; nothing written", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
