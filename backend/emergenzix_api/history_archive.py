"""Append-only history archive for Emergenzix research/paper/system records.

Every archive event creates a timestamped snapshot containing key state, daily
artifacts, rule documents and a SHA256 manifest, and appends a JSONL event record.
It never copies secrets (.env, secrets/ keys) and never modifies existing snapshots.
"""
from __future__ import annotations

import hashlib
import json
import shutil
import subprocess
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

DEFAULT_PATTERNS = [
    "outputs/paper-account-btc-1117.json",
    "outputs/paper-account-btc-v4-restart-1117.json",
    "outputs/day*.json",
    "outputs/feedback-report*.md",
    "outputs/feedback-summary*.json",
    "outputs/model_15m_baseline.json",
    "outputs/decisions_4h.jsonl",
    "outputs/decisions_15m_btc.jsonl",
    "docs/manager-*.md",
    "docs/EMERGENZIX_TRADING_SYSTEM.md",
    "backend/emergenzix_api/decision_grammar.py",
    "backend/emergenzix_api/model_guard.py",
    "backend/emergenzix_api/model_brake.py",
    "backend/emergenzix_api/module_gate.py",
    "backend/emergenzix_api/pyramid.py",
    "backend/emergenzix_api/fourh_exit.py",
    "backend/emergenzix_api/risk_governor.py",
    "backend/emergenzix_api/tail_risk.py",
    "backend/emergenzix_api/risk_kernel.py",
    "backend/emergenzix_api/v4_signal.py",
    "backend/emx_kernel/*.py",
    "backend/emx_kernel/longterm/*.py",
    "scripts/emx_longtrend_h1.py",
    "scripts/emx_longtrend_h2.py",
    "scripts/emx_longtrend_radar.py",
    "scripts/emx_kernel_replay.py",
    "scripts/emx_kernel_15m_step.py",
    "scripts/emx_kernel_analyst.py",
    "scripts/emx_kernel_watch.py",
    "scripts/emx_kernel_forward_loop.py",
    "backend/emergenzix_api/feedback.py",
    "backend/emergenzix_api/wave_filter.py",
    "backend/emergenzix_api/duel_value_filter.py",
    "backend/emergenzix_api/history_archive.py",
    "scripts/archive_history.py",
]


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def git_commit(root: Path) -> str | None:
    try:
        out = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True, stderr=subprocess.DEVNULL).strip()
        return out or None
    except Exception:
        return None


def archive_event(root: str | Path, *, label: str, summary: str = "",
                  patterns: list[str] | None = None) -> dict[str, Any]:
    """Create a new immutable snapshot and append an event record."""
    root = Path(root).resolve()
    archive = root / "archive"
    snapshots = archive / "snapshots"
    snapshots.mkdir(parents=True, exist_ok=True)
    now = datetime.now(UTC)
    safe_label = "".join(c if c.isalnum() or c in "-_" else "_" for c in label)[:80] or "event"
    snap = snapshots / f"{now.strftime('%Y%m%dT%H%M%SZ')}-{safe_label}"
    if snap.exists():
        i = 1
        while (snapshots / f"{snap.name}-{i}").exists():
            i += 1
        snap = snapshots / f"{snap.name}-{i}"
    snap.mkdir(parents=True)
    files = []
    for pat in (patterns or DEFAULT_PATTERNS):
        for p in sorted(root.glob(pat)):
            if not p.is_file():
                continue
            rel = p.relative_to(root)
            # never copy secrets/credentials even if a bad pattern appears
            if any(part.lower() in ("secrets", ".env") or "api_key" in part.lower() or "api_secret" in part.lower() for part in rel.parts):
                continue
            dest = snap / rel
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(p, dest)
            files.append({"path": str(rel).replace("\\", "/"), "sha256": sha256_file(p), "bytes": p.stat().st_size})
    state = {}
    try:
        paper = root / "outputs/paper-account-btc-1117.json"
        if paper.exists():
            state["paper_account"] = json.loads(paper.read_text(encoding="utf-8"))
    except Exception as exc:
        state["paper_error"] = repr(exc)
    try:
        from emergenzix_api.module_gate import DEFAULT_MODULE_STATUS
        state["module_status"] = DEFAULT_MODULE_STATUS
    except Exception:
        pass
    commit = git_commit(root)
    manifest = {"event": label, "recorded_at": now.isoformat(), "git_commit": commit,
                "summary": summary, "root": str(root), "snapshot": str(snap.relative_to(root)).replace("\\", "/"),
                "files": files, "state": state}
    (snap / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=1), encoding="utf-8")
    event = {"recorded_at": now.isoformat(), "event": label, "git_commit": commit,
             "summary": summary, "snapshot": str(snap.relative_to(root)).replace("\\", "/"),
             "file_count": len(files), "files": [f["path"] for f in files]}
    (archive / "events.jsonl").parent.mkdir(parents=True, exist_ok=True)
    with (archive / "events.jsonl").open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")
    return manifest
