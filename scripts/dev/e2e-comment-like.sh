#!/usr/bin/env bash
# Run just the comment-like e2e tests (TestCommentLike*) against a full stack.
#
# Reuses running infra if present; applies migrations; starts app servers;
# runs `go test -run CommentLike ./test/e2etest/...`. Clean-slate full e2e is
# `make e2e-full`.
set -euo pipefail

cd "$(dirname "$0")/../.."

PORT=3000
BASE="http://127.0.0.1:${PORT}"
LOG=logs/e2e_comment_like.jsonl

log() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }

wait_http() {
	local url=$1 name=$2 tries=${3:-120}
	for ((i = 1; i <= tries; i++)); do
		code=$(curl -s -o /dev/null --max-time 2 -w '%{http_code}' "$url" || true)
		if [[ -n $code && $code != "000" ]]; then
			echo "    ${name} ready (HTTP ${code})"
			return 0
		fi
		sleep 1
	done
	echo "    ${name} did not become ready at ${url}" >&2
	return 1
}

log "starting infrastructure"
make docker-compose-up

# The servers probe the collector at startup and panic when it is not ready.
wait_http "http://127.0.0.1:4318/" "otel collector" 180
wait_http "http://127.0.0.1:9200" "elasticsearch" 180

log "applying migrations"
make migrate

log "starting app servers (webserver + 3 workers)"
make run-all

log "waiting for the API"
if ! wait_http "${BASE}/swagger/index.html" "webserver" 180; then
	log "a server died during startup; restarting once"
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
fi

mkdir -p logs

log "running comment-like e2e tests"
set +e
go test -count=1 -v -run 'CommentLike' ./test/e2etest/... > "$LOG" 2>&1
status=$?
set -e

if grep -q -- '--- FAIL' "$LOG" 2>/dev/null; then
	status=1
fi

log "stopping app servers"
make stop-all >/dev/null 2>&1 || true

if [[ $status -ne 0 ]]; then
	log "E2E FAILED — see ${LOG}"
	grep -E -- '--- FAIL|^FAIL' "$LOG" | head -20 || true
	exit "$status"
fi

log "E2E PASSED"
grep -c -- '--- PASS' "$LOG" || true
