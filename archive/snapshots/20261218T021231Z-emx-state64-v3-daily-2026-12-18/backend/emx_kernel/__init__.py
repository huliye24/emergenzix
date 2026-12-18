"""Clean-room event-sourced kernel for Emergenzix.

This is intentionally a separate package from the legacy day-script account flow.
First slice:
- append-only hash-chained event ledger;
- deterministic paper engine driven by bars + TradeSignal;
- RiskKernel gate before every entry;
- restart/replay reconstructs state;
- kill switch prevents new signals;
- no model call, no live order, no legacy paper-account writes.
"""
from .ledger import Event, EventLedger, LedgerError  # noqa: F401
from .engine import PaperEngine, PaperState, apply_event  # noqa: F401
from .data import Bar, read_bars, read_signals  # noqa: F401
from .replay import ReplayResult, replay, replay_files  # noqa: F401
from .scalp15 import Scalp15Engine, Scalp15State  # noqa: F401
from .portfolio import PortfolioPermit, PortfolioRiskConfig, PositionSnapshot, evaluate_portfolio_risk  # noqa: F401
from .mtf import (  # noqa: F401
    PortfolioLedger, PortfolioState, RouteDecision, SignalIntent, PRIORITY, route_entry,
)
from .mtf_context import (  # noqa: F401
    FrameRegime, analyze_frame, build_mtf_context, FRAMES, EXECUTION_PRIORITY,
)
