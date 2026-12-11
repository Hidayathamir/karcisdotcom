#!/usr/bin/env bash
# Focused e2e run for image tagging. Use it against an already-running stack
# (make docker-compose-up && make migrate && make run-all); `make e2e-full`
# remains the clean-slate, all-tests variant.
set -euo pipefail

cd "$(dirname "$0")/../.."

BASE="http://127.0.0.1:3000"

if ! curl -s -o /dev/null --max-time 2 "${BASE}/swagger/index.html"; then
	echo "API is not reachable at ${BASE}" >&2
	echo "Start the stack first: make docker-compose-up && make migrate && make run-all" >&2
	exit 1
fi

mkdir -p logs
set +e
go test -count=1 -v -run 'TestImageTags' ./test/e2etest/ >logs/go_e2e_image_tags_test.jsonl 2>&1
status=$?
set -e

cat logs/go_e2e_image_tags_test.jsonl

if [[ $status -ne 0 ]] || grep -q -- '--- FAIL' logs/go_e2e_image_tags_test.jsonl; then
	echo "Image tags e2e FAILED — see logs/go_e2e_image_tags_test.jsonl" >&2
	exit 1
fi

echo "Image tags e2e PASSED"
