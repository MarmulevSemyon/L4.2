#!/usr/bin/env bash

set -euo pipefail

BIN="./bin/mygrep"
DATA="./test/testdata.txt"

PIDS=()

cleanup() {
	for pid in "${PIDS[@]:-}"; do
		kill "$pid" 2>/dev/null || true
	done
}

trap cleanup EXIT

run_compare() {
	name="$1"
	shift

	expected="$(mktemp)"
	actual="$(mktemp)"

	echo "[TEST] $name"

	grep "$@" "$DATA" > "$expected" || true

	"$BIN" \
		--peers :9001,:9002,:9003 \
		"$@" "$DATA" > "$actual"

	diff -u "$expected" "$actual"

	rm -f "$expected" "$actual"

	echo "[OK] $name"
}

sed -i 's/\r$//' ./test/testdata.txt
echo "[INFO] starting workers..."

"$BIN" --serve --addr :9001 > /tmp/mygrep-worker-9001.log 2>&1 &
PIDS+=("$!")

"$BIN" --serve --addr :9002 > /tmp/mygrep-worker-9002.log 2>&1 &
PIDS+=("$!")

"$BIN" --serve --addr :9003 > /tmp/mygrep-worker-9003.log 2>&1 &
PIDS+=("$!")

sleep 1

run_compare "ignore case + line numbers" -i -n "hello"
run_compare "fixed string" -F -n "a.c"
run_compare "regexp dot" -n "a.c"
run_compare "russian ignore case" -i -n "курс"
run_compare "count repeats" -c "repeat"
run_compare "invert match" -v "repeat"

echo "[OK] all distributed grep tests passed"