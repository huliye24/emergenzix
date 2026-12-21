#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
cd "$ROOT"

echo "== Go/TLC gate =="
bash ops/ci/test.sh

echo "== Python gates =="
export PYTHONPATH="$ROOT${PYTHONPATH:+:$PYTHONPATH}"
python3 -m unittest discover -s research/paper -p 'test_*.py'
python3 -m unittest discover -s research/ktb -p 'test_*.py'
python3 -m unittest discover -s ops/ktb -p 'test_*.py'

echo "== Docker package =="
if command -v docker >/dev/null 2>&1; then
  COMMIT_SHORT=$(git rev-parse --short HEAD)
  docker build -f platform/docker/Dockerfile -t "emx-platform:${COMMIT_SHORT}" platform
else
  echo "DOCKER_UNAVAILABLE: Docker is not installed; image build was not verified"
fi

echo "== Release archive =="
mkdir -p dist
COMMIT=$(git rev-parse HEAD)
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
ARCHIVE="dist/emx-v1-${COMMIT}-${STAMP}.tar.gz"
git archive --format=tar.gz --prefix=emx-v1/ -o "$ARCHIVE" HEAD
SHA=$(sha256sum "$ARCHIVE" | awk '{print $1}')
printf '%s  %s\n' "$SHA" "$(basename "$ARCHIVE")" > "${ARCHIVE}.sha256"
python3 - "$ARCHIVE" "$COMMIT" "$SHA" <<'PY'
import json, sys, datetime, pathlib
archive, commit, sha = sys.argv[1:4]
manifest = {
    "archive": pathlib.Path(archive).name,
    "commit": commit,
    "sha256": sha,
    "created_at": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    "notes": "git archive of tracked files; no .git, env files, keys or runtime caches",
}
path = pathlib.Path(archive).with_suffix(".manifest.json")
path.write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
print(path)
PY
echo "RELEASE_ARCHIVE=${ARCHIVE}"
