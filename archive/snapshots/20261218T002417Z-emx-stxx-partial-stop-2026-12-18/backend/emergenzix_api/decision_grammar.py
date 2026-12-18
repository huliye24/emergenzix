"""Canonical decision grammar for Emergenzix.

Separates:
- REGIME: market state (descriptive, not actionable)
- PERMISSION: side allowed by the major (4h) trend (not an entry)
- MODULE: which strategy owns the decision (4h swing / 15m scalp)
- SETUP: technical entry setup inside an allowed side (not a trade signal)
- SIGNAL: setup + risk/model gates (still not an order)
- INTENT: action after risk sizing/checks (order intent)
- POSITION: actual filled state
"""
from __future__ import annotations

from enum import Enum


class Permission(str, Enum):
    LONG_ONLY = "LONG_ONLY"
    SHORT_ONLY = "SHORT_ONLY"
    NO_TRADE = "NO_TRADE"


class Module(str, Enum):
    SWING_4H = "4H_V3"
    SCALP_15M = "15M_SCALP"
    SCALP_5M = "5M_SCALP"
    NONE = "NONE"


class Setup(str, Enum):
    NONE = "NONE"
    LONG_ENTRY_SETUP = "LONG_ENTRY_SETUP"
    SHORT_ENTRY_SETUP = "SHORT_ENTRY_SETUP"


class Signal(str, Enum):
    NO_SIGNAL = "NO_SIGNAL"
    LONG_ENTRY_SIGNAL = "LONG_ENTRY_SIGNAL"
    SHORT_ENTRY_SIGNAL = "SHORT_ENTRY_SIGNAL"


class Intent(str, Enum):
    NO_ORDER = "NO_ORDER"
    HOLD = "HOLD"
    ENTER_LONG = "ENTER_LONG"
    ENTER_SHORT = "ENTER_SHORT"
    ADD = "ADD"
    REDUCE = "REDUCE"
    EXIT = "EXIT"


def permission_for_trend(trend_4h: str | None) -> Permission:
    """Map the closed 4h major trend to side permission (never an entry)."""
    if trend_4h == "up":
        return Permission.LONG_ONLY
    if trend_4h == "down":
        return Permission.SHORT_ONLY
    return Permission.NO_TRADE


def setup_state(permission: Permission, *, long_setup: bool = False, short_setup: bool = False) -> Setup:
    """Technical setup is valid only in the allowed direction."""
    if permission == Permission.LONG_ONLY and long_setup:
        return Setup.LONG_ENTRY_SETUP
    if permission == Permission.SHORT_ONLY and short_setup:
        return Setup.SHORT_ENTRY_SETUP
    return Setup.NONE


def signal_state(setup: Setup, *, risk_ok: bool, model_ok: bool) -> Signal:
    """A trade signal requires setup AND risk/model gates; invalid model blocks."""
    if setup == Setup.NONE or not risk_ok or not model_ok:
        return Signal.NO_SIGNAL
    if setup == Setup.LONG_ENTRY_SETUP:
        return Signal.LONG_ENTRY_SIGNAL
    if setup == Setup.SHORT_ENTRY_SETUP:
        return Signal.SHORT_ENTRY_SIGNAL
    return Signal.NO_SIGNAL


def grammar_state(*, trend_4h: str | None, module: Module, long_setup: bool = False,
                  short_setup: bool = False, risk_ok: bool = False, model_ok: bool = False,
                  position: str = "FLAT") -> dict:
    """Build a canonical, human-readable decision state for logs/reports."""
    perm = permission_for_trend(trend_4h)
    setup = setup_state(perm, long_setup=long_setup, short_setup=short_setup)
    sig = signal_state(setup, risk_ok=risk_ok, model_ok=model_ok)
    intent = Intent.NO_ORDER if sig == Signal.NO_SIGNAL else (
        Intent.ENTER_LONG if sig == Signal.LONG_ENTRY_SIGNAL else Intent.ENTER_SHORT)
    if position in ("LONG", "SHORT") and sig == Signal.NO_SIGNAL:
        intent = Intent.HOLD
    return {
        "regime": {"trend_4h": trend_4h},
        "permission": perm.value,
        "module": module.value,
        "setup": setup.value,
        "signal": sig.value,
        "intent": intent.value,
        "position": position,
    }
