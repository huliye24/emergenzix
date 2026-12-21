#!/usr/bin/env bash
set -e
# Run Go tests
go test -count=1 ./...
# Run TLC (test linter checker) if available
if command -v tlc > /dev/null; then
    tlc
else
    echo "tlc not found, skipping"
fi
