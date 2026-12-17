"""CLI: archive a snapshot of current Emergenzix state.

Usage:
    python scripts/archive_history.py --label day-30-2026-12-17 --summary "day30 result"
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.history_archive import archive_event  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--label", default="manual-snapshot")
    ap.add_argument("--summary", default="")
    args = ap.parse_args()
    m = archive_event(ROOT, label=args.label, summary=args.summary)
    print(json.dumps({"event": m["event"], "recorded_at": m["recorded_at"],
                      "git_commit": m["git_commit"], "files": len(m["files"]),
                      "snapshot": f"archive/snapshots/{m['recorded_at'].replace(':','').replace('-','')}-{m['event']}"},
                     ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
