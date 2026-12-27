#!/usr/bin/env python3
"""KIL-DAP DA08: read one open-format fixture and emit a reproducible digest."""
from __future__ import annotations

import hashlib
import json
import platform
import sys


def main(path: str) -> int:
    with open(path, encoding="utf-8") as handle:
        payload = json.load(handle)
    canonical = json.dumps(payload, sort_keys=True, separators=(",", ":")).encode()
    print(json.dumps({
        "platform": platform.platform(),
        "python": sys.version.split()[0],
        "fixture_schema": payload.get("schema_version"),
        "records": len(payload.get("records") or []),
        "canonical_sha256": hashlib.sha256(canonical).hexdigest(),
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1]))
