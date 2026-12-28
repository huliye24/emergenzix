#!/usr/bin/env python3
"""KIL-DAP DA08: bounded synthetic fixture portability, not model evaluation."""
from __future__ import annotations

import argparse
import copy
import datetime
import hashlib
import json
import math
import platform
import sys
import time

LIMIT = 64 * 1024
SCHEMA = "kil-dap.migration-fixture.v0"
DATASET = "synthetic-open-sample-v0"
LICENSE = "CC0-1.0-synthetic"
EXPECTED_SHA256 = "00fbcc45835801550042b2148e83db2dab3b64d28d72ab484e5df7fd4032f473"


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode("utf-8")


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def unique_object(pairs):
    obj = {}
    for key, value in pairs:
        if key in obj:
            raise ValueError("duplicate JSON key")
        obj[key] = value
    return obj


def invalid_constant(_):
    raise ValueError("nonfinite JSON value")


def read_fixture(raw):
    if len(raw) > LIMIT:
        raise ValueError("fixture byte budget exceeded")
    payload = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_object, parse_constant=invalid_constant)
    if not isinstance(payload, dict) or set(payload) != {"schema_version", "dataset_id", "license", "records"}:
        raise ValueError("fixture manifest mismatch")
    if (payload["schema_version"], payload["dataset_id"], payload["license"]) != (SCHEMA, DATASET, LICENSE):
        raise ValueError("only the declared synthetic fixture is supported")
    rows = payload["records"]
    if not isinstance(rows, list) or not 1 <= len(rows) <= 1000:
        raise ValueError("invalid record count")
    ids = set()
    for row in rows:
        if not isinstance(row, dict) or set(row) != {"id", "timestamp", "symbol", "value"}:
            raise ValueError("record schema mismatch")
        key = row["id"]
        if not isinstance(key, str) or not 1 <= len(key) <= 64 or not key.isascii() or not key.isalnum() or key in ids:
            raise ValueError("invalid or duplicate reference ID")
        ids.add(key)
        stamp = row["timestamp"]
        if not isinstance(stamp, str):
            raise ValueError("invalid timestamp")
        parsed = datetime.datetime.strptime(stamp, "%Y-%m-%dT%H:%M:%SZ")
        if parsed.strftime("%Y-%m-%dT%H:%M:%SZ") != stamp:
            raise ValueError("noncanonical UTC timestamp")
        if row["symbol"] not in ("BTC", "ETH"):
            raise ValueError("unexpected fixture symbol")
        value = row["value"]
        if type(value) not in (int, float) or not math.isfinite(value) or abs(value) > 1e6:
            raise ValueError("invalid fixture value")
    return payload


def evaluate(payload):
    """Fixed synthetic checks; expected values are independent of the input."""
    rows = payload["records"]
    by_id = {r["id"]: r for r in rows}
    btc = sorted((r for r in rows if r["symbol"] == "BTC"), key=lambda r: r["id"])
    ordered = sorted(rows, key=lambda r: r["id"])
    ref = by_id.get("r2")
    checks = [
        {"id": "reference_r2", "references": [ref["id"]] if ref else [],
         "observed": ref["value"] if ref else None, "expected": 2.0,
         "passed": ref is not None and ref["value"] == 2.0},
        {"id": "btc_references", "references": [r["id"] for r in btc],
         "observed": [r["value"] for r in btc], "expected": [1.0, 2.0],
         "passed": [r["id"] for r in btc] == ["r1", "r2"] and [r["value"] for r in btc] == [1.0, 2.0]},
        {"id": "fixture_mean", "references": [r["id"] for r in ordered],
         "observed": math.fsum(r["value"] for r in ordered) / len(ordered), "expected": 2.0,
         "passed": [r["id"] for r in ordered] == ["r1", "r2", "r3"] and math.fsum(r["value"] for r in ordered) / len(ordered) == 2.0},
    ]
    # Identity of the unchanged frozen sample is part of acceptance, not a
    # substitute for the actual read/reference/evaluation checks above.
    digest = sha256(canonical(payload))
    passed = sum(check["passed"] for check in checks)
    return {
        "dataset_id": DATASET, "fixture_schema": SCHEMA, "license_marker": LICENSE,
        "records": len(rows), "canonical_sha256": digest,
        "fixture_identity_passed": digest == EXPECTED_SHA256,
        "evaluation": checks, "checks_passed": passed, "checks_total": len(checks),
        "portable_fixture_passed": digest == EXPECTED_SHA256 and passed == len(checks),
        "model_specific_evaluation": "HOLD_NO_SECOND_MODEL",
        "training": False,
    }


def self_test(raw):
    fixture = read_fixture(raw)
    report = evaluate(fixture)
    if not report["portable_fixture_passed"]:
        raise ValueError("unchanged fixture failed fixed evaluation")
    changed = copy.deepcopy(fixture)
    changed["records"][1]["value"] = 99.0
    if evaluate(changed)["portable_fixture_passed"] or evaluate(changed)["checks_passed"] >= 3:
        raise ValueError("wrong referenced value accepted")
    changed = copy.deepcopy(fixture)
    changed["records"][1]["id"] = "renamed"
    if evaluate(changed)["portable_fixture_passed"]:
        raise ValueError("wrong referenced identity accepted")
    invalid = []
    changed = copy.deepcopy(fixture)
    changed["records"][1]["id"] = changed["records"][0]["id"]
    invalid.append(canonical(changed))
    changed = copy.deepcopy(fixture)
    changed["records"][0]["timestamp"] = "2026-1-1T00:00:00Z"
    invalid.append(canonical(changed))
    changed = copy.deepcopy(fixture)
    changed["records"][0]["value"] = True
    invalid.append(canonical(changed))
    invalid.extend([b'{"schema_version":"a","schema_version":"b"}',
                    b'{"records":[NaN]}', b" " * (LIMIT + 1)])
    for item in invalid:
        try:
            read_fixture(item)
        except (ValueError, OverflowError):
            continue
        raise ValueError("invalid synthetic mutation accepted")
    return {"tests": 9, "passed": 9}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("path")
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    start = time.perf_counter_ns()
    try:
        with open(args.path, "rb") as handle:
            raw = handle.read(LIMIT + 1)
        payload = read_fixture(raw)
        result = evaluate(payload)
        tests = self_test(raw) if args.self_test else None
        output = {
            **result,
            "evaluation_sha256": sha256(canonical(result)),
            "raw_sha256": sha256(raw),
            "platform": platform.platform(),
            "python": sys.version.split()[0],
            "dependencies": "Python standard library only",
            "migration_cost": {
                "input_bytes": len(raw),
                "canonical_bytes": len(canonical(payload)),
                "third_party_packages": 0,
                "model_calls": 0,
                "local_processing_ns": time.perf_counter_ns() - start,
                "includes_self_test": args.self_test,
            },
            "self_test": tests,
        }
        print(json.dumps(output, sort_keys=True, allow_nan=False))
        return 0 if result["portable_fixture_passed"] else 1
    except (OSError, ValueError, OverflowError, TypeError) as exc:
        print(json.dumps({"status": "INVALID_SYNTHETIC_FIXTURE", "reason": str(exc)}, sort_keys=True))
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
