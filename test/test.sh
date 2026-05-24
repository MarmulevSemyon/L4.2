#!/usr/bin/env bash

set -euo pipefail

BIN="./bin/mygrep"
DATA="./test/testdata.txt"

EXPECTED="$(mktemp)"
ACTUAL="$(mktemp)"
ERR_LOG="$(mktemp)"

PIDS=()

cleanup() {
	for pid in "${PIDS[@]:-}"; do
		kill "$pid" 2>/dev/null || true
	done

	rm -f "$EXPECTED" "$ACTUAL" "$ERR_LOG"
}

trap cleanup EXIT

echo "[INFO] starting workers..."

"$BIN" --serve --addr :9001 > /tmp/mygrep-worker-9001.log 2>&1 &
PIDS+=("$!")

"$BIN" --serve --addr :9002 > /tmp/mygrep-worker-9002.log 2>&1 &
PIDS+=("$!")

"$BIN" --serve --addr :9003 > /tmp/mygrep-worker-9003.log 2>&1 &
PIDS+=("$!")

sleep 1

echo "[INFO] comparing distributed mygrep with system grep..."

grep -i -n "error" "$DATA" > "$EXPECTED" || true

"$BIN" \
	--peers localhost:9001,localhost:9002,localhost:9003 \
	-i -n "error" "$DATA" > "$ACTUAL" 2> "$ERR_LOG"

diff -u "$EXPECTED" "$ACTUAL"

echo "[OK] distributed mygrep output equals system grep"