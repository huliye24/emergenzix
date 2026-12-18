"""Scan first-party Python files for runtime/risk/order boundaries.

This is an inventory tool, not a trading runtime.
"""
from __future__ import annotations

import csv
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "outputs/emx-runtime-inventory"
ROOTS = [
    ("scripts", ROOT / "scripts"),
    ("backend_api", ROOT / "backend/emergenzix_api"),
    ("backend_kernel", ROOT / "backend/emx_kernel"),
    ("backend_tests", ROOT / "backend/tests"),
    ("ops", ROOT / "ops"),
    ("tmp", ROOT / "tmp"),
]
ORDER = re.compile(r"place_market_order\(|place_stop_market\(|/fapi/v1/order\b|/fapi/v1/algoOrder|create_order")
PRIVATE = re.compile(r"BinanceAlgoClient|api_key|api_secret|positionRisk|/fapi/v2/account|openAlgoOrders")
PAPER = re.compile(r"paper_orders|paper_positions|paper_account|paper_ledger|paper_order")
STATEWRITE = re.compile(r"write_text\(|\.replace\(|open\([^)]*['\"]a['\"]|json\.dump\(")
RESEARCH = re.compile(r"study|backtest|research|train|model|simulation|profile|state64|bazi|jiazi|vessel|summary")
WATCH = re.compile(r"watch|monitor|collector|scan|radar|refresh|sync")
RISK = re.compile(r"risk|stop|kill_switch|fail_closed|reduce_only|position|order")


def role(rel: str) -> str:
    if rel.startswith("backend/tests/"):
        return "test"
    if rel.startswith("tmp/"):
        return "ad_hoc_tmp"
    if rel.startswith("ops/"):
        return "ops_entrypoint"
    if rel.startswith("backend/emergenzix_api/"):
        return "product_backend"
    if rel.startswith("backend/emx_kernel/"):
        return "research_kernel"
    if rel.startswith("scripts/"):
        return "script"
    return "other"


def main() -> int:
    OUT.mkdir(parents=True, exist_ok=True)
    rows = []
    for top, root in ROOTS:
        if not root.exists():
            continue
        for path in sorted(root.rglob("*.py")):
            if "__pycache__" in path.parts:
                continue
            rel = path.relative_to(ROOT).as_posix()
            text = path.read_text(encoding="utf-8", errors="ignore")
            order = bool(ORDER.search(text))
            private = bool(PRIVATE.search(text))
            paper = bool(PAPER.search(text))
            state = bool(STATEWRITE.search(text))
            research = bool(RESEARCH.search(text))
            watch = bool(WATCH.search(text))
            risk = bool(RISK.search(text))
            r = role(rel)
            if r == "test":
                category = "test"
            elif order or private:
                category = "LIVE_ORDER_OR_PRIVATE_ACCESS"
            elif paper:
                category = "PAPER_LEDGER"
            elif state or watch:
                category = "STATE_OR_READ_OPERATION"
            elif research:
                category = "RESEARCH"
            else:
                category = "OTHER"
            rows.append({
                "path": rel, "top": top, "role": r, "category": category,
                "order_method": int(order), "private_exchange": int(private),
                "paper_ledger": int(paper), "state_write": int(state),
                "research": int(research), "watch": int(watch), "risk_words": int(risk),
            })
    with (OUT / "inventory.csv").open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0]))
        w.writeheader(); w.writerows(rows)
    from collections import Counter
    summary = {
        "total_files": len(rows),
        "by_role": dict(Counter(r["role"] for r in rows)),
        "by_category": dict(Counter(r["category"] for r in rows)),
        "order_method_files": [r["path"] for r in rows if r["order_method"] and r["role"] != "test"],
        "private_exchange_files": [r["path"] for r in rows if r["private_exchange"] and r["role"] != "test"],
        "live_order_files": [r["path"] for r in rows if r["category"] == "LIVE_ORDER_OR_PRIVATE_ACCESS" and r["role"] != "test"],
    }
    (OUT / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(summary, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
