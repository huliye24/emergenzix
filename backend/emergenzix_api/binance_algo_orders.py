"""Minimal signed adapter for Binance USD-M conditional (algo) orders.

Scope is intentionally tiny: read positions / open conditional orders / mark
price, place a STOP_MARKET conditional order, cancel a conditional order.
No withdrawals, transfers, spot, leverage/margin changes or general orders.

Credentials come from EMERGENZIX_BINANCE_API_KEY / _FILE and
EMERGENZIX_BINANCE_API_SECRET / _FILE (never logged). The proxy is taken from
IRON_HORIZON_PROXY or EMERGENZIX_BINANCE_PROXY when set.
"""

from __future__ import annotations

import hashlib
import hmac
import os
import time
import urllib.parse
from pathlib import Path
from typing import Any

import httpx

BASE = "https://fapi.binance.com"


def _secret(value_env: str, file_env: str) -> str:
    value = os.environ.get(value_env)
    if value:
        return value.strip()
    path = os.environ.get(file_env)
    if path:
        file_path = Path(path)
        if file_path.exists():
            return file_path.read_text(encoding="utf-8").strip()
    raise RuntimeError(f"{value_env}/{file_env} is not configured")


class BinanceAlgoClient:
    def __init__(self, *, proxy: str | None = None, recv_window_ms: int = 10000,
                 client: httpx.Client | None = None) -> None:
        self.api_key = _secret("EMERGENZIX_BINANCE_API_KEY", "EMERGENZIX_BINANCE_API_KEY_FILE")
        self.api_secret = _secret("EMERGENZIX_BINANCE_API_SECRET",
                                  "EMERGENZIX_BINANCE_API_SECRET_FILE")
        self.recv_window_ms = int(recv_window_ms)
        proxy = proxy or os.environ.get("IRON_HORIZON_PROXY") or os.environ.get(
            "EMERGENZIX_BINANCE_PROXY"
        )
        self._client = client or httpx.Client(timeout=25.0, proxy=proxy, trust_env=False)

    def _request(self, method: str, path: str, params: dict[str, Any] | None = None,
                 signed: bool = True) -> tuple[int, Any]:
        params = {key: str(value) for key, value in (params or {}).items()}
        headers: dict[str, str] = {}
        if signed:
            params.update({"timestamp": str(int(time.time() * 1000)),
                           "recvWindow": str(self.recv_window_ms)})
        query = urllib.parse.urlencode(params)
        if signed:
            signature = hmac.new(self.api_secret.encode(), query.encode(),
                                 hashlib.sha256).hexdigest()
            query = query + "&signature=" + signature
            headers["X-MBX-APIKEY"] = self.api_key
        response = self._client.request(method, BASE + path + ("?" + query if query else ""),
                                        headers=headers)
        try:
            body = response.json()
        except ValueError:
            body = {"raw": response.text[:200]}
        return response.status_code, body

    def open_algo_orders(self, symbol: str) -> tuple[int, Any]:
        return self._request("GET", "/fapi/v1/openAlgoOrders", {"symbol": symbol})

    def position(self, symbol: str) -> tuple[int, Any]:
        return self._request("GET", "/fapi/v2/positionRisk", {"symbol": symbol})

    def mark_price(self, symbol: str) -> tuple[int, Any]:
        return self._request("GET", "/fapi/v1/ticker/price", {"symbol": symbol}, signed=False)

    def klines(self, symbol: str, interval: str = "15m", limit: int = 80) -> tuple[int, Any]:
        return self._request("GET", "/fapi/v1/klines",
                             {"symbol": symbol, "interval": interval,
                              "limit": str(limit)}, signed=False)

    def place_stop_market(self, *, symbol: str, side: str, quantity: str,
                          trigger_price: str, reduce_only: bool = True,
                          working_type: str = "MARK_PRICE",
                          client_algo_id: str | None = None,
                          position_side: str = "BOTH") -> tuple[int, Any]:
        params: dict[str, Any] = {
            "algoType": "CONDITIONAL", "symbol": symbol, "side": side,
            "positionSide": position_side, "type": "STOP_MARKET",
            "quantity": quantity, "triggerPrice": trigger_price,
            "reduceOnly": "true" if reduce_only else "false",
            "workingType": working_type,
        }
        if client_algo_id:
            params["clientAlgoId"] = client_algo_id
        return self._request("POST", "/fapi/v1/algoOrder", params)

    def cancel_algo_order(self, *, symbol: str, algo_id: str) -> tuple[int, Any]:
        return self._request("DELETE", "/fapi/v1/algoOrder",
                             {"symbol": symbol, "algoId": str(algo_id)})

    def place_market_order(self, *, symbol: str, side: str, quantity: str,
                           reduce_only: bool = True,
                           position_side: str = "BOTH",
                           new_client_order_id: str | None = None) -> tuple[int, Any]:
        params: dict[str, Any] = {
            "symbol": symbol, "side": side, "positionSide": position_side,
            "type": "MARKET", "quantity": quantity,
            "reduceOnly": "true" if reduce_only else "false",
            "newOrderRespType": "RESULT",
        }
        if new_client_order_id:
            params["newClientOrderId"] = new_client_order_id
        return self._request("POST", "/fapi/v1/order", params)
