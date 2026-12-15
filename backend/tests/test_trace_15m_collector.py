"""Tests for the 15m market-trace collector."""

from __future__ import annotations

from datetime import UTC, datetime
from pathlib import Path

import pytest

from emergenzix_api import trace_15m_collector as trace

NOW = datetime(2026, 12, 15, 18, 0, tzinfo=UTC)


def _kline(open_ms: int, quote: float, buy_quote: float, close: float = 100.0):
    return [
        open_ms, "100", "101", "99", str(close), "10", open_ms + 899999,
        str(quote), 5, "0", str(buy_quote), "0",
    ]


def _metric(ts: int, **fields):
    return {"timestamp": ts, **fields}


def _bars(count: int = 12):
    start = 1797000000000 - (1797000000000 % 900000)
    spot, perp, oi, gl, ta, tp, funding = [], [], [], [], [], [], []
    for index in range(count):
        open_ms = start + index * 900000
        spot.append(trace._kline_row(_kline(open_ms, 1000 + index * 10, 600 + index * 3)))
        perp.append(trace._kline_row(_kline(open_ms, 5000, 2500, close=100 + index * 0.2)))
        oi.append(_metric(open_ms, sumOpenInterest=str(1000 + index * 5),
                          sumOpenInterestValue=str((1000 + index * 5) * 100)))
        gl.append(_metric(open_ms, longAccount="0.6", shortAccount="0.4",
                          longShortRatio="1.5"))
        ta.append(_metric(open_ms, longShortRatio="1.2"))
        tp.append(_metric(open_ms, longShortRatio="1.1"))
    funding.append({"fundingTime": start + 1000, "fundingRate": "0.0001",
                    "markPrice": "100"})
    return spot, perp, oi, gl, ta, tp, funding


def test_kline_row_splits_taker_buy_and_sell() -> None:
    row = trace._kline_row(_kline(1797000000000, 1000.0, 620.0, close=105.0))
    assert row["open_ms"] == 1797000000000
    assert row["taker_buy_quote"] == pytest.approx(620.0)
    assert row["taker_sell_quote"] == pytest.approx(380.0)
    assert row["taker_buy_share"] == pytest.approx(0.62)
    assert row["close"] == pytest.approx(105.0)


def test_assemble_joins_sources_and_requires_open_interest() -> None:
    spot, perp, oi, gl, ta, tp, funding = _bars()
    bars = trace.assemble_bars(
        "BTCUSDT", spot, perp, oi, gl, ta, tp, funding, collected_at=NOW,
    )
    assert len(bars) == len(perp)
    first = bars[0]
    assert first["symbol"] == "BTCUSDT"
    assert first["complete"] is True
    assert first["spot_quote_volume"] == 1000.0
    assert first["open_interest"] == 1000.0
    assert first["funding_rate"] == pytest.approx(0.0001)
    assert first["global_long_short_ratio"] == pytest.approx(1.5)
    assert first["collected_at"] == NOW.isoformat()

    partial = trace.assemble_bars(
        "BTCUSDT", [], perp, oi, [], [], [], [],
    )
    assert partial[0]["complete"] is False
    assert partial[0]["spot_taker_buy_share"] is None

    no_oi = trace.assemble_bars("BTCUSDT", spot, perp, oi[:-2], gl, ta, tp, funding)
    assert len(no_oi) == len(perp) - 2


def test_enrich_derives_turnover_oi_change_and_regime() -> None:
    spot, perp, oi, gl, ta, tp, funding = _bars()
    bars = trace.assemble_bars("BTCUSDT", spot, perp, oi, gl, ta, tp, funding)
    enriched = trace.enrich(bars)
    assert enriched[0]["oi_change_pct"] is None
    assert enriched[1]["oi_change_pct"] == pytest.approx((1005 / 1000 - 1) * 100)
    assert enriched[6]["spot_turnover_ratio"] is not None
    assert enriched[7]["trace_regime"] is None  # quiet bars are not events
    assert enriched[7]["event_kinds"] == []

    # Force a synchronous spike on the last bar: OI up ~4.7%, turnover and buy share high.
    state = dict(trace.enrich(trace.assemble_bars(
        "BTCUSDT", spot, perp,
        oi[:-1] + [_metric(oi[-1]["timestamp"], sumOpenInterest="1100",
                           sumOpenInterestValue="110000")],
        gl, ta, tp, funding,
    ))[-1])
    state["spot_turnover_ratio"] = 2.0
    state["perp_turnover_ratio"] = 2.5
    state["return_pct"] = 1.0
    state["spot_taker_buy_share"] = 0.62
    regime, kinds, strength = trace._trace_state(state)
    assert "SYNCHRONOUS_SPOT_OI" in kinds
    assert regime == "LEVERAGED_RISE"
    assert strength >= 4
    state["trace_regime"], state["event_kinds"], state["strength_score"] = (
        regime, kinds, strength
    )

    impulse = dict(state)
    impulse["oi_change_pct"] = 0.1
    impulse["return_pct"] = 0.8
    impulse["spot_taker_buy_share"] = 0.7
    impulse["spot_turnover_ratio"] = 2.2
    impulse["perp_turnover_ratio"] = 1.0
    regime, kinds, _ = trace._trace_state(impulse)
    assert regime == "SPOT_BUY_IMPULSE" and "SPOT_TURNOVER" in kinds


def test_store_is_append_only_and_dedupes(tmp_path: Path) -> None:
    spot, perp, oi, gl, ta, tp, funding = _bars(count=4)
    bars = trace.assemble_bars("BTCUSDT", spot, perp, oi, gl, ta, tp, funding)
    store = trace.TraceStore(tmp_path)
    first = store.append("BTCUSDT", bars)
    second = store.append("BTCUSDT", bars + bars[:1])
    assert first["written"] == 4 and first["duplicates"] == 0
    assert second["written"] == 0 and second["duplicates"] == 5
    files = list((tmp_path / "BTCUSDT").glob("bars-*.jsonl"))
    assert len(files) == 1
    assert len(files[0].read_text(encoding="utf-8").strip().splitlines()) == 4

    (tmp_path / "state" / "seen-ETHUSDT.json").write_text("{broken", encoding="utf-8")
    with pytest.raises(ValueError, match="corrupt"):
        trace.TraceStore(tmp_path)._seen("ETHUSDT")


def test_collect_symbol_records_failed_source_but_keeps_others(monkeypatch) -> None:
    spot, perp, oi, gl, ta, tp, funding = _bars()
    by_url = {
        "/api/v3/klines": [[row["open_ms"], row["open"], row["high"], row["low"],
                            row["close"], row["volume"], row["close_ms"],
                            row["quote_volume"], row["trades"], 0,
                            row["taker_buy_quote"], 0] for row in spot],
        "/fapi/v1/klines": [[row["open_ms"], row["open"], row["high"], row["low"],
                             row["close"], row["volume"], row["close_ms"],
                             row["quote_volume"], row["trades"], 0,
                             row["taker_buy_quote"], 0] for row in perp],
        "/futures/data/openInterestHist": oi,
        "/futures/data/globalLongShortAccountRatio": gl,
        "/futures/data/topLongShortAccountRatio": ta,
        "/futures/data/topLongShortPositionRatio": tp,
        "/fapi/v1/fundingRate": funding,
    }

    def fake_fetch(client, url, params):
        if "globalLongShortAccountRatio" in url:
            raise trace.TraceSourceError("ratio source down")
        for suffix, rows in by_url.items():
            if url.endswith(suffix):
                start = int(params.get("startTime", 0))
                end = int(params.get("endTime", 0))
                kept = []
                for row in rows:
                    stamp = int(row[0]) if isinstance(row, list) else int(
                        row.get("timestamp", row.get("fundingTime", 0))
                    )
                    if start <= stamp <= end:
                        kept.append(row)
                return kept
        raise AssertionError(url)

    monkeypatch.setattr(trace, "_fetch_json", fake_fetch)
    bars, statuses = trace.collect_symbol(None, "BTCUSDT", start_ms=0,
                                          end_ms=2**62, collected_at=NOW)
    assert len(bars) == len(perp)
    assert bars[0]["complete"] is False  # ratio source failed
    failed = [status["source"] for status in statuses if not status["ok"]]
    assert failed == ["global_long_short"]


def test_run_collection_validates_window_and_fails_closed(tmp_path: Path) -> None:
    with pytest.raises(ValueError, match="days"):
        trace.run_collection(root=tmp_path, symbols=("BTCUSDT",), days=30)
    with pytest.raises(ValueError, match="hours"):
        trace.run_collection(root=tmp_path, symbols=("BTCUSDT",), hours=0)


def test_cli_exits_non_zero_when_every_source_fails(monkeypatch, tmp_path: Path) -> None:
    def broken(*args, **kwargs):
        return {"symbols": {"BTCUSDT": {"bars": 0, "complete": 0,
                                         "store": {"written": 0, "duplicates": 0},
                                         "sources": [{"source": "x", "ok": False}],
                                         "regimes": {}}},
                "failed_sources": 1, "research_only": True, "order_permission": False}

    monkeypatch.setattr(trace, "run_collection", broken)
    code = trace.main(["--root", str(tmp_path), "--symbols", "BTCUSDT"])
    assert code == 2
