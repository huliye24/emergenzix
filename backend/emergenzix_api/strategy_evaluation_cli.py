"""Submit, run, and inspect detached strategy evaluation jobs."""

from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import subprocess
import sys

from .strategy_evaluation_pipeline import drain_queue, prepare_job, run_job


def main() -> int:
    parser = argparse.ArgumentParser(prog="strategy-evaluate")
    subparsers = parser.add_subparsers(dest="action", required=True)
    submit = subparsers.add_parser("submit")
    submit.add_argument("--manifest", type=Path, required=True)
    submit.add_argument("--jobs-root", type=Path, required=True)
    submit.add_argument("--with-ai-report", action="store_true")
    submit.add_argument("--force-new", action="store_true")
    run = subparsers.add_parser("run")
    run.add_argument("--job-dir", type=Path, required=True)
    run.add_argument("--with-ai-report", action="store_true")
    status = subparsers.add_parser("status")
    status.add_argument("--job-dir", type=Path, required=True)
    drain = subparsers.add_parser("drain")
    drain.add_argument("--jobs-root", type=Path, required=True)
    args = parser.parse_args()

    if args.action == "submit":
        submitted = prepare_job(
            manifest_path=args.manifest, jobs_root=args.jobs_root,
            with_ai_report=args.with_ai_report, force_new=args.force_new,
        )
        job_dir = Path(submitted["job_dir"])
        if submitted["reused"] and submitted["status"] == "COMPLETED":
            print(json.dumps(submitted, ensure_ascii=False))
            return 0
        worker_log = (job_dir / "worker.log").open("ab", buffering=0)
        command = [
            sys.executable, "-m", "emergenzix_api.strategy_evaluation_cli",
            "drain", "--jobs-root", str(args.jobs_root.resolve()),
        ]
        environment = os.environ.copy()
        package_root = str(Path(__file__).resolve().parents[1])
        environment["PYTHONPATH"] = package_root + os.pathsep + environment.get("PYTHONPATH", "")
        subprocess.Popen(
            command, stdin=subprocess.DEVNULL, stdout=worker_log,
            stderr=subprocess.STDOUT, start_new_session=True, close_fds=True,
            env=environment,
        )
        worker_log.close()
        print(json.dumps(submitted, ensure_ascii=False))
        return 0
    if args.action == "run":
        result = run_job(args.job_dir, with_ai_report=args.with_ai_report)
        print(json.dumps({"job_id": result["job_id"], "state": result["state"]}))
        return 0
    if args.action == "drain":
        result = drain_queue(args.jobs_root)
        print(json.dumps({"drained": result}))
        return 0
    payload = json.loads((args.job_dir / "status.json").read_text(encoding="utf-8"))
    print(json.dumps(payload, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
