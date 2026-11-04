"""Discover a reproducible liquid Binance USD-M perpetual universe."""

from __future__ import annotations

import asyncio
import re
from datetime import datetime, timezone
from typing import Any

import httpx

from .eami_derivatives_collector import REST_BASE


SAFE_SYMBOL = re.compile(r"^[A-Z0-9]+$")
SELECTION_METHOD = "BINANCE_USDT_PERPETUAL_24H_QUOTE_VOLUME_DESC_V1"


def rank_usdt_perpetuals(
    exchange_info: dict[str, Any],
    tickers: list[dict[str, Any]],
    *,
    limit: int = 100,
) -> dict[str, Any]:
    if not 1 <= limit <= 100:
        raise ValueError("universe limit must be between 1 and 100")
    eligible = {
        item["symbol"]: item
        for item in exchange_info.get("symbols", [])
        if item.get("contractType") == "PERPETUAL"
        and item.get("status") == "TRADING"
        and item.get("quoteAsset") == "USDT"
        and item.get("marginAsset") == "USDT"
        and SAFE_SYMBOL.fullmatch(str(item.get("symbol", "")))
    }
    ranked = sorted(
        (
            {
                "symbol": item["symbol"],
                "quote_volume_24h": float(item.get("quoteVolume", 0.0)),
                "trade_count_24h": int(item.get("count", 0)),
                "onboard_date_ms": int(eligible[item["symbol"]]["onboardDate"]),
            }
            for item in tickers
            if item.get("symbol") in eligible
        ),
        key=lambda item: (-item["quote_volume_24h"], item["symbol"]),
    )
    selected = ranked[:limit]
    if len(selected) != limit:
        raise ValueError(f"only {len(selected)} eligible contracts have ticker data")
    return {
        "selection_method": SELECTION_METHOD,
        "eligible_contracts": len(eligible),
        "selected_count": len(selected),
        "contracts": selected,
        "total_quote_volume_24h": sum(
            item["quote_volume_24h"] for item in selected
        ),
    }


async def discover_top_usdt_perpetuals(
    client: httpx.AsyncClient,
    *,
    limit: int = 100,
) -> dict[str, Any]:
    info_response, ticker_response = await asyncio.gather(
        client.get(f"{REST_BASE}/fapi/v1/exchangeInfo"),
        client.get(f"{REST_BASE}/fapi/v1/ticker/24hr"),
    )
    info_response.raise_for_status()
    ticker_response.raise_for_status()
    result = rank_usdt_perpetuals(
        info_response.json(), ticker_response.json(), limit=limit
    )
    return {
        **result,
        "observed_at": datetime.now(timezone.utc).isoformat(),
        "source": "BINANCE_PUBLIC_USD_M_REST",
        "order_permission": False,
    }
