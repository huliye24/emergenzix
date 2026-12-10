"""Binance tokenized-equity print capture.

Tokenized equity pairs (``AMDBUSDT``, ``MUBUSDT`` ...) are **venue prints**, not the
underlying share price. They trade 24x7, carry a moving basis against the underlying,
and have a fraction of the history. This module therefore stores them under their own
root prefix and stamps every manifest with the underlying it must never substitute
for, so no research path can silently splice the two together.

Nothing here grants strategy, promotion, or order permission.
"""

from __future__ import annotations

import hashlib
import json
import urllib.parse
import urllib.request
from dataclasses import dataclass
from datetime import UTC, datetime, time, timedelta
from pathlib import Path
from typing import Any, Callable, Mapping, Sequence


ROOT_PREFIX = "market-data/tokenized-equity/v1"
SCHEMA_VERSION = "binance-equity-token-v1"
BASE_INTERVAL = "15m"
DEFAULT_ENDPOINT = "https://api.binance.com/api/v3/klines"
INTERVAL_MINUTES = {"1m": 1, "5m": 5, "15m": 15, "1h": 60, "4h": 240, "1d": 1440}

# Reference US regular-trading-hours window expressed in UTC while the US is on
# standard time. Daylight saving is intentionally not modelled; the derived
# ``us_session_volume_share`` is a coarse liquidity split, not a session clock.
US_SESSION_START = time(14, 30)
US_SESSION_END = time(21, 0)


@dataclass(frozen=True)
class TokenInstrument:
    """A Binance tokenized-equity pair and the underlying it tracks."""

    instrument_id: str
    underlying_instrument_id: str
    symbol: str
    venue: str = "binance_spot_tokenized_equity"
    price_currency: str = "USDT"

    @property
    def slug(self) -> str:
        return self.instrument_id.lower()


TOKENS: tuple[TokenInstrument, ...] = (
    TokenInstrument("AMD", "AMD", "AMDBUSDT"),
    TokenInstrument("MU", "MU", "MUBUSDT"),
    TokenInstrument("WDC", "WDC", "WDCBUSDT"),
    TokenInstrument("STX", "STX", "STXBUSDT"),
    TokenInstrument("AMAT", "AMAT", "AMATBUSDT"),
    TokenInstrument("SHAZ", "SHAZ", "SHAZBUSDT"),
)


class TokenProviderError(RuntimeError):
    """Sanitized provider failure suitable for operator output."""


def is_us_session(timestamp: datetime) -> bool:
    """True inside the coarse 14:30-21:00 UTC reference window."""
    clock = timestamp.astimezone(UTC).timetz().replace(tzinfo=None)
    return US_SESSION_START <= clock < US_SESSION_END


def fetch_klines(
    symbol: str, *, interval: str = BASE_INTERVAL, limit: int = 1000,
    endpoint: str = DEFAULT_ENDPOINT, timeout: float = 30.0,
) -> list[list[Any]]:
    """Fetch raw Binance spot klines. Honours HTTP(S)_PROXY from the environment."""
    query = urllib.parse.urlencode({
        "symbol": symbol, "interval": interval, "limit": limit,
    })
    request = urllib.request.Request(f"{endpoint}?{query}")
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            payload = json.loads(response.read())
    except Exception as exc:  # noqa: BLE001 - sanitized below
        raise TokenProviderError(
            f"binance kline request failed ({type(exc).__name__})"
        ) from exc
    if not isinstance(payload, list):
        raise TokenProviderError("binance kline response was not a list")
    return payload


def parse_klines(
    rows: Sequence[Sequence[Any]], *, interval: str = BASE_INTERVAL,
    now: datetime | None = None,
) -> tuple[list[dict[str, Any]], int]:
    """Normalize klines, dropping the still-forming bar at the tail."""
    observed = (now or datetime.now(UTC)).astimezone(UTC)
    bars: list[dict[str, Any]] = []
    dropped = 0
    for row in rows:
        try:
            opened_ms, closed_ms = int(row[0]), int(row[6])
            bar = {
                "timestamp": datetime.fromtimestamp(opened_ms / 1000, UTC),
                "close_time": datetime.fromtimestamp(closed_ms / 1000, UTC),
                "open": float(row[1]),
                "high": float(row[2]),
                "low": float(row[3]),
                "close": float(row[4]),
                "volume": float(row[5]),
                "quote_volume": float(row[7]),
                "trades": int(row[8]),
            }
        except (TypeError, ValueError, IndexError) as exc:
            raise TokenProviderError("binance kline row schema was not recognized") from exc
        if bar["close_time"] > observed:
            dropped += 1
            continue
        if bar["timestamp"] > observed:
            dropped += 1
            continue
        bars.append({**bar, "is_closed": True, "is_imputed": False})
    return bars, dropped


def validate_token_bars(
    bars: Sequence[Mapping[str, Any]], *, interval: str = BASE_INTERVAL
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    if interval not in INTERVAL_MINUTES:
        raise ValueError(f"unsupported interval: {interval}")
    step = timedelta(minutes=INTERVAL_MINUTES[interval])
    normalized = sorted((dict(item) for item in bars), key=lambda item: item["timestamp"])
    if not normalized:
        raise ValueError("provider returned no closed token bars")
    duplicates = len(normalized) - len({item["timestamp"] for item in normalized})
    misaligned = sum(
        bool(item["timestamp"].minute % INTERVAL_MINUTES[interval])
        or bool(item["timestamp"].second)
        or bool(item["timestamp"].microsecond)
        for item in normalized
    )
    invalid_ohlc = sum(
        not (
            item["low"] <= item["open"] <= item["high"]
            and item["low"] <= item["close"] <= item["high"]
        )
        for item in normalized
    )
    negative_volume = sum(item["volume"] < 0 or item["quote_volume"] < 0 for item in normalized)
    imputed = sum(bool(item.get("is_imputed")) for item in normalized)
    if duplicates or misaligned or invalid_ohlc or negative_volume or imputed:
        raise ValueError(
            f"quality gate failed: duplicates={duplicates}, misaligned={misaligned}, "
            f"invalid_ohlc={invalid_ohlc}, negative_volume={negative_volume}, "
            f"imputed={imputed}"
        )
    expected = int((normalized[-1]["timestamp"] - normalized[0]["timestamp"]) / step) + 1
    missing = expected - len(normalized)
    zero_volume = sum(item["volume"] == 0 for item in normalized)
    intraday = interval != "1d"
    quote_total = sum(item["quote_volume"] for item in normalized)
    session_quote = sum(
        item["quote_volume"] for item in normalized if is_us_session(item["timestamp"])
    )
    return normalized, {
        "rows": len(normalized),
        "duplicates": duplicates,
        "misaligned": misaligned,
        "invalid_ohlc": invalid_ohlc,
        "negative_volume": negative_volume,
        "expected_24x7_slots": expected,
        "missing_24x7_slots": missing,
        "zero_volume_bars": zero_volume,
        "zero_volume_share": round(zero_volume / len(normalized), 6),
        # A daily bar opens at 00:00 UTC, so the session split is meaningless there.
        "session_metrics": "applied" if intraday else "not_applicable_for_daily_bars",
        "us_session_bars": (
            sum(is_us_session(item["timestamp"]) for item in normalized)
            if intraday else None
        ),
        "us_session_volume_share": (
            round(session_quote / quote_total, 6)
            if intraday and quote_total else (0.0 if intraday else None)
        ),
        "trading_calendar": "24x7",
        "session_window_utc": "14:30-21:00 (US standard time; DST not modelled)",
    }


def _payload_bytes(bars: Sequence[Mapping[str, Any]], metadata: Mapping[str, str]) -> bytes:
    return json.dumps({
        "metadata": dict(metadata),
        "bars": [
            {
                **{key: value for key, value in item.items() if key not in ("timestamp", "close_time")},
                "timestamp": item["timestamp"].isoformat(),
                "close_time": item["close_time"].isoformat(),
            }
            for item in bars
        ],
    }, sort_keys=True).encode()


def build_token_bundle(
    *, instrument: TokenInstrument, raw: bytes, bars: Sequence[Mapping[str, Any]],
    code_version: str, interval: str = BASE_INTERVAL, minimum_rows: int = 1,
) -> dict[str, Any]:
    normalized, quality = validate_token_bars(bars, interval=interval)
    if len(normalized) < minimum_rows:
        raise ValueError(
            f"history coverage gate failed: rows={len(normalized)}, minimum={minimum_rows}"
        )
    quality["minimum_required_rows"] = minimum_rows
    raw_sha = hashlib.sha256(raw).hexdigest()
    payload = _payload_bytes(normalized, {
        "schema_version": SCHEMA_VERSION,
        "venue": instrument.venue,
        "instrument_id": instrument.instrument_id,
        "symbol": instrument.symbol,
        "timeframe": interval,
        "research_only": "true",
    })
    payload_sha = hashlib.sha256(payload).hexdigest()
    prefix = (
        f"{ROOT_PREFIX}/venue={instrument.venue}/asset_class=equity/"
        f"instrument={instrument.slug}/timeframe={interval}"
    )
    raw_key = f"{prefix}/raw-{raw_sha}.json"
    bars_key = f"{prefix}/part-{payload_sha}.json"
    manifest = {
        "schema_version": SCHEMA_VERSION,
        "venue": instrument.venue,
        "instrument_id": instrument.instrument_id,
        "underlying_instrument_id": instrument.underlying_instrument_id,
        "symbol": instrument.symbol,
        "asset_class": "equity",
        "instrument_type": "tokenized_equity",
        "price_currency": instrument.price_currency,
        "timeframe": interval,
        "first_at": normalized[0]["timestamp"].isoformat(),
        "last_at": normalized[-1]["timestamp"].isoformat(),
        "research_only": True,
        "promotion_permission": "none",
        "cross_provider_imputation": False,
        "not_a_substitute_for": instrument.underlying_instrument_id,
        "basis_caveat": (
            "token prints carry a moving premium or discount against "
            f"{instrument.underlying_instrument_id} and must not be used as its price"
        ),
        "quality": quality,
        "objects": [
            {"zone": "bronze", "key": raw_key, "sha256": raw_sha, "bytes": len(raw)},
            {"zone": "silver", "key": bars_key, "sha256": payload_sha,
             "bytes": len(payload), "rows": len(normalized)},
        ],
        "code_version": code_version,
    }
    canonical = json.dumps(manifest, sort_keys=True, separators=(",", ":")).encode()
    snapshot_id = hashlib.sha256(canonical).hexdigest()
    manifest_key = f"{ROOT_PREFIX}/manifests/snapshot={snapshot_id}/manifest.json"
    manifest = {**manifest, "snapshot_id": snapshot_id}
    return {
        "snapshot_id": snapshot_id,
        "manifest_key": manifest_key,
        "manifest": manifest,
        "objects": {
            raw_key: raw,
            bars_key: payload,
            manifest_key: json.dumps(manifest, sort_keys=True, indent=2).encode(),
        },
    }


def export_bundle(*, root: Path, bundle: Mapping[str, Any]) -> None:
    """Write content-addressed objects below ``root`` using their exact object keys."""
    for key, payload in bundle["objects"].items():
        target = root.joinpath(*key.split("/"))
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(payload)


def capture(
    *, instrument: TokenInstrument, interval: str = BASE_INTERVAL, limit: int = 1000,
    code_version: str = "working-tree", minimum_rows: int = 1,
    fetcher: Callable[..., list[list[Any]]] = fetch_klines,
    now: datetime | None = None,
) -> dict[str, Any]:
    """Fetch, validate, and bundle one tokenized pair."""
    rows = fetcher(instrument.symbol, interval=interval, limit=limit)
    raw = json.dumps(rows, separators=(",", ":")).encode()
    bars, dropped = parse_klines(rows, interval=interval, now=now)
    bundle = build_token_bundle(
        instrument=instrument, raw=raw, bars=bars, code_version=code_version,
        interval=interval, minimum_rows=minimum_rows,
    )
    return {**bundle, "dropped_incomplete_bars": dropped}


def main() -> int:
    import argparse

    parser = argparse.ArgumentParser(
        description="Capture Binance tokenized-equity prints into their own cohort"
    )
    parser.add_argument("--interval", default=BASE_INTERVAL, choices=sorted(INTERVAL_MINUTES))
    parser.add_argument("--limit", type=int, default=1000)
    parser.add_argument("--instrument", action="append", dest="instruments",
                        choices=[item.instrument_id for item in TOKENS])
    parser.add_argument("--output-dir", type=Path)
    parser.add_argument("--bucket")
    parser.add_argument("--code-version", default="working-tree")
    args = parser.parse_args()

    s3 = None
    if args.bucket:
        import boto3
        s3 = boto3.client("s3")

    selected = [
        item for item in TOKENS
        if args.instruments is None or item.instrument_id in args.instruments
    ]
    results = []
    for instrument in selected:
        try:
            bundle = capture(
                instrument=instrument, interval=args.interval, limit=args.limit,
                code_version=args.code_version,
            )
            if s3 is not None:
                for key, payload in bundle["objects"].items():
                    s3.put_object(
                        Bucket=args.bucket, Key=key, Body=payload,
                        ContentType="application/json",
                        Metadata={
                            "sha256": hashlib.sha256(payload).hexdigest(),
                            "research-only": "true",
                        },
                        ServerSideEncryption="AES256",
                    )
            if args.output_dir is not None:
                export_bundle(root=args.output_dir, bundle=bundle)
            results.append({
                "instrument_id": instrument.instrument_id,
                "symbol": instrument.symbol,
                "status": (
                    "published" if s3 is not None
                    else "exported" if args.output_dir is not None
                    else "validated"
                ),
                "rows": bundle["manifest"]["quality"]["rows"],
                "missing_24x7_slots": bundle["manifest"]["quality"]["missing_24x7_slots"],
                "zero_volume_share": bundle["manifest"]["quality"]["zero_volume_share"],
                "us_session_volume_share": (
                    bundle["manifest"]["quality"]["us_session_volume_share"]
                ),
                "snapshot_id": bundle["snapshot_id"],
            })
        except (TokenProviderError, ValueError) as exc:
            results.append({
                "instrument_id": instrument.instrument_id,
                "symbol": instrument.symbol,
                "status": "failed",
                "error_type": type(exc).__name__,
                "error": str(exc)[:120],
            })
    print(json.dumps({
        "schema_version": SCHEMA_VERSION,
        "venue": "binance_spot_tokenized_equity",
        "research_only": True,
        "results": results,
    }, indent=2))
    return 0 if all(item["status"] != "failed" for item in results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
