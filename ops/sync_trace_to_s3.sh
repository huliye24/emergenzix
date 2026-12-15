#!/usr/bin/env bash
set -euo pipefail
SRC=/home/ubuntu/iron-horizon/data/trace-15m
DEST=s3://emergenzix-research-382309211832-cn-northwest-1-an/trace-15m/
AWS=/usr/local/bin/aws
if [ ! -d "$SRC" ]; then
  echo "trace store missing: $SRC" >&2
  exit 2
fi
echo "syncing $SRC -> $DEST"
"$AWS" s3 sync "$SRC" "$DEST" --only-show-errors --cli-connect-timeout 15 --cli-read-timeout 120
count=$("$AWS" s3 ls "$DEST" --recursive | wc -l)
echo "done; objects under $DEST = $count"
