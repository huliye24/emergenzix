"""Sparse long-term opportunity radar (observation only, no orders).

A radar shows a target only when one is present; absence of targets is a normal
state. This scanner emits a candidate on the transition from no-target to target,
does not re-fire while the same target persists, and re-arms after the target
disappears. No risk sizing, no orders, no model.
"""
from __future__ import annotations

from bisect import bisect_right
from dataclasses import dataclass
from typing import Any

from .research import LongTermConfig, H4_MS, D1_MS, _trends, atr
from .radar_policy import RadarPolicy, RadarState, next_radar_state


@dataclass(frozen=True)
class RadarResult:
    candidates: tuple[dict[str, Any], ...]
    stats: dict[str, Any]


@dataclass(frozen=True)
class MultiRadarResult:
    targets: tuple[dict[str, Any], ...]
    micro: tuple[dict[str, Any], ...]
    stats: dict[str, Any]


def scan_radar_multi(d1: list[dict], h4: list[dict], m15: list[dict], m5: list[dict], *,
                     config: LongTermConfig | None = None,
                     policy: RadarPolicy | None = None,
                     symbol: str = "BTCUSDT") -> MultiRadarResult:
    """Multi-timeframe radar with adaptive WIDE/NORMAL/CLOSE views.

    Target detection is 1D/4h. 15m/5m observations are execution-only and never
    carry independent risk. All frames are closed bars; no orders.
    """
    c = config or LongTermConfig()
    p = policy or RadarPolicy()
    d1 = sorted(d1, key=lambda r: int(r["t"]))
    h4 = sorted(h4, key=lambda r: int(r["t"]))
    m15 = sorted(m15, key=lambda r: int(r["t"]))
    m5 = sorted(m5, key=lambda r: int(r["t"]))
    h_closes = [float(r["close"]) for r in h4]
    h_tr = _trends(h_closes, c)
    d_tr = _trends([float(r["close"]) for r in d1], c)
    d_close_times = [int(r["t"]) + D1_MS for r in d1]
    m15_closes = [float(r["close"]) for r in m15]
    m5_closes = [float(r["close"]) for r in m5]
    m15_tr = _trends(m15_closes, c) if m15 else []
    m5_tr = _trends(m5_closes, c) if m5 else []
    m15_atr = atr(m15, c.atr_period) if m15 else []
    m5_atr = atr(m5, c.atr_period) if m5 else []
    h_atr = atr(h4, c.atr_period)

    events = []
    for i, r in enumerate(h4):
        events.append((int(r["t"]) + H4_MS, 0, "4H", i, r))
    for i, r in enumerate(m15):
        events.append((int(r["t"]) + 900000, 1, "15M", i, r))
    for i, r in enumerate(m5):
        events.append((int(r["t"]) + 300000, 2, "5M", i, r))
    events.sort(key=lambda x: (x[0], x[1]))

    active_side = None
    target_side = None
    radar = RadarState()
    targets: list[dict] = []
    micro: list[dict] = []
    view_counts: dict[str, int] = {}
    frame_scans: dict[str, int] = {}

    def micro_scan(frame: str, idx: int, row: dict, ts: int) -> None:
        nonlocal radar
        if target_side is None or radar.view == "WIDE":
            return
        if radar.view == "NORMAL" and frame == "5M":
            return
        if ts < radar.next_scan_ts:
            return
        closes = m15_closes if frame == "15M" else m5_closes
        trs = m15_tr if frame == "15M" else m5_tr
        atr_v = m15_atr if frame == "15M" else m5_atr
        if idx < c.donchian or not trs:
            return
        trend = trs[idx]
        want = "up" if target_side == "LONG" else "down"
        if trend != want:
            return
        prior = closes[idx - c.donchian:idx]
        breakout = closes[idx] > max(prior) if want == "up" else closes[idx] < min(prior)
        if not breakout:
            return
        stop_dist = c.stop_atr * atr_v[idx] if atr_v[idx] > 0 else 0.0
        micro.append({
            "symbol": symbol, "kind": "MICRO_OBSERVATION", "frame": frame,
            "signal_ts": ts, "side": target_side,
            "reference_price": closes[idx], "stop_distance": stop_dist,
            "target_side": target_side, "view": radar.view,
            "frames_used": list(p.frames(radar.view)),
            "risk_bearing": False, "execution_only": True,
        })
        frame_scans[frame] = frame_scans.get(frame, 0) + 1
        radar = next_radar_state(radar, ts, target_present=True, target_side=target_side, policy=p)

    for ts, prio, frame, idx, row in events:
        if frame == "4H":
            j = bisect_right(d_close_times, ts) - 1
            dtr = d_tr[j] if j >= 0 else "unknown"
            htr = h_tr[idx]
            # Target state persists while the 1D/4h alignment persists. A
            # missing breakout does not end the target; loss of alignment does.
            aligned = dtr == htr and dtr in ("up", "down")
            regime_side = ("LONG" if dtr == "up" else "SHORT") if aligned else None
            if not aligned:
                active_side = None
            if aligned and regime_side is not None:
                prior = h_closes[idx - c.donchian:idx]
                breakout = (h_closes[idx] > max(prior) if regime_side == "LONG"
                            else h_closes[idx] < min(prior))
                if breakout and active_side != regime_side:
                    stop_dist = c.stop_atr * h_atr[idx]
                    if stop_dist > 0:
                        cid = f"R-{symbol}-{regime_side}-{ts}"
                        targets.append({
                            "symbol": symbol, "signal_ts": ts, "side": regime_side,
                            "reference_price": h_closes[idx], "stop_distance": stop_dist,
                            "setup": "1D_4H_TREND_DONCHIAN_RADAR",
                            "trend_1d": dtr, "trend_4h": htr, "candidate_id": cid,
                        })
                        active_side = regime_side
            target_side = active_side
            radar = next_radar_state(radar, ts, target_present=active_side is not None,
                                     target_side=active_side, policy=p)
            view_counts[radar.view] = view_counts.get(radar.view, 0) + 1
        else:
            micro_scan(frame, idx, row, ts)
    years = max(1e-9, (int(h4[-1]["t"]) - int(h4[0]["t"])) / (365.0 * D1_MS)) if h4 else 0.0
    return MultiRadarResult(tuple(targets), tuple(micro), {
        "symbol": symbol, "years": round(years, 3), "targets": len(targets),
        "micro_observations": len(micro), "view_counts": view_counts,
        "frame_scans": frame_scans, "analysis_only": True,
        "micro_risk_bearing": False,
    })


def scan_radar(h4: list[dict], d1: list[dict], *, config: LongTermConfig | None = None,
               symbol: str = "BTCUSDT") -> RadarResult:
    c = config or LongTermConfig()
    h4 = sorted(h4, key=lambda r: int(r["t"]))
    d1 = sorted(d1, key=lambda r: int(r["t"]))
    if len(h4) < c.donchian + c.atr_period + 2:
        raise ValueError("not enough 4h history")
    h_closes = [float(r["close"]) for r in h4]
    h_tr = _trends(h_closes, c)
    d_tr = _trends([float(r["close"]) for r in d1], c)
    d_close_times = [int(r["t"]) + D1_MS for r in d1]
    h_atr = atr(h4, c.atr_period)

    active_side: str | None = None
    candidates: list[dict[str, Any]] = []
    for i, bar in enumerate(h4):
        t_close = int(bar["t"]) + H4_MS
        j = bisect_right(d_close_times, t_close) - 1
        dtr = d_tr[j] if j >= 0 else "unknown"
        htr = h_tr[i]
        target_side = None
        if i >= c.donchian and dtr == htr and dtr in ("up", "down"):
            prior = h_closes[i - c.donchian:i]
            if dtr == "up" and h_closes[i] > max(prior):
                target_side = "LONG"
            elif dtr == "down" and h_closes[i] < min(prior):
                target_side = "SHORT"
        # The radar tracks a trend target until the 1D/4h alignment that
        # created it is gone. A pullback without a breakout does not re-arm
        # the radar; only loss of alignment re-arms it.
        aligned = dtr == htr and dtr in ("up", "down")
        if not aligned:
            active_side = None
        if target_side is not None and active_side != target_side:
            stop_dist = c.stop_atr * h_atr[i]
            if stop_dist > 0:
                candidates.append({
                    "symbol": symbol, "signal_ts": t_close, "side": target_side,
                    "reference_price": h_closes[i], "stop_distance": stop_dist,
                    "setup": "1D_4H_TREND_DONCHIAN_RADAR",
                    "trend_1d": dtr, "trend_4h": htr,
                    "candidate_id": f"R-{symbol}-{target_side}-{t_close}",
                })
                active_side = target_side
    years = max(1e-9, (int(h4[-1]["t"]) - int(h4[0]["t"])) / (365.0 * D1_MS))
    stats = {
        "symbol": symbol, "bars": len(h4), "years": round(years, 3),
        "candidates": len(candidates),
        "candidates_per_year": round(len(candidates) / years, 3),
        "long": sum(1 for x in candidates if x["side"] == "LONG"),
        "short": sum(1 for x in candidates if x["side"] == "SHORT"),
        "analysis_only": True,
    }
    return RadarResult(tuple(candidates), stats)
