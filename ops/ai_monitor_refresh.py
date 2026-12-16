"""Refresh read-only inputs for the AI position monitor (no order endpoints).

* signed read-only GET: account, positions, open conditional (algo) orders;
* public GET: 4h klines for BTCUSDT / ETHUSDT.

Writes data/ai-monitor/account.json and data/klines-live/<SYMBOL>-4h.json.
Never prints secrets; only public market data and a sanitized account JSON.
"""

from __future__ import annotations

import hashlib
import hmac
import json
import os
import time
import urllib.parse
from datetime import UTC, datetime
from pathlib import Path

import httpx

PROXY = os.environ.get("IRON_HORIZON_PROXY", "http://127.0.0.1:7890")
FAPI = "https://fapi.binance.com"
ROOT = Path("/home/ubuntu/iron-horizon")
ACCOUNT_OUT = ROOT / "data" / "ai-monitor" / "account.json"
KLINE_OUT = ROOT / "data" / "klines-live"


def main() -> int:
    key = (ROOT / "secrets" / "api_key").read_text(encoding="utf-8").strip()
    secret = (ROOT / "secrets" / "api_secret").read_text(encoding="utf-8").strip()
    KLINE_OUT.mkdir(parents=True, exist_ok=True)
    ACCOUNT_OUT.parent.mkdir(parents=True, exist_ok=True)

    with httpx.Client(timeout=25.0, proxy=PROXY, trust_env=False) as client:
        def signed_get(path: str, params: dict | None = None):
            params = dict(params or {})
            params.update({"timestamp": str(int(time.time() * 1000)), "recvWindow": "10000"})
            query = urllib.parse.urlencode(params)
            signature = hmac.new(secret.encode(), query.encode(), hashlib.sha256).hexdigest()
            response = client.get(FAPI + path + "?" + query + "&signature=" + signature,
                                  headers={"X-MBX-APIKEY": key})
            response.raise_for_status()
            return response.json()

        account = signed_get("/fapi/v2/account")
        positions = signed_get("/fapi/v2/positionRisk")
        algo = signed_get("/fapi/v1/openAlgoOrders")
        algo_list = algo if isinstance(algo, list) else algo.get("orders", [])
        snapshot = {
            "collected_at": datetime.now(UTC).isoformat(),
            "wallet": account.get("totalWalletBalance"),
            "available": account.get("availableBalance"),
            "unrealized": account.get("totalUnrealizedProfit"),
            "positions": [
                {"symbol": p["symbol"], "amt": p["positionAmt"], "entry": p["entryPrice"],
                 "mark": p["markPrice"], "upnl": p["unRealizedProfit"], "lev": p["leverage"],
                 "liq": p["liquidationPrice"], "margin": p["marginType"]}
                for p in positions if float(p.get("positionAmt", 0)) != 0
            ],
            "algo_orders": [
                {"symbol": o.get("symbol"), "algoId": o.get("algoId"),
                 "type": o.get("orderType"), "side": o.get("side"),
                 "qty": o.get("quantity"), "trigger": o.get("triggerPrice"),
                 "price": o.get("price"), "reduceOnly": o.get("reduceOnly"),
                 "closePosition": o.get("closePosition"), "status": o.get("algoStatus"),
                 "workingType": o.get("workingType"), "createTime": o.get("createTime")}
                for o in algo_list
            ],
        }
        ACCOUNT_OUT.write_text(json.dumps(snapshot, indent=1, ensure_ascii=False), encoding="utf-8")

        for symbol in ("BTCUSDT", "ETHUSDT", "AMDUSDT"):
            response = client.get(FAPI + "/fapi/v1/klines",
                                  params={"symbol": symbol, "interval": "4h", "limit": "1500"})
            response.raise_for_status()
            bars = [[int(r[0]), float(r[1]), float(r[2]), float(r[3]), float(r[4]),
                     float(r[5]), int(r[6])] for r in response.json()]
            (KLINE_OUT / f"{symbol}-4h.json").write_text(
                json.dumps({"symbol": symbol, "interval": "4h", "bars": bars}), encoding="utf-8",
            )
        print(f"account positions={len(snapshot['positions'])} "
              f"algo_orders={len(snapshot['algo_orders'])} "
              f"wallet={snapshot['wallet']} available={snapshot['available']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
