#!/usr/bin/env bash
# Run just the comment-like e2e tests (TestCommentLike*) against a full stack.
#
# Rebuilds the stack; runs `go test -run CommentLike ./test/e2etest/...`.
# Clean-slate full e2e is `make e2e-full`.
set -euo pipefail

cd "$(dirname "$0")/../.."

export COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-karcisdotcom}"
export COMPOSE_FILES="${COMPOSE_FILES:-docker-compose.yml -f docker-compose.dev.yml}"
export COMPOSE_PROFILES="${COMPOSE_PROFILES:---profile dev-ui}"
export E2E_DATABASE_PORT="${E2E_DATABASE_PORT:-${DB_HOST_PORT:-25432}}"
export E2E_REDIS_PORT="${E2E_REDIS_PORT:-${REDIS_HOST_PORT:-26379}}"
export E2E_KAFKA_BOOTSTRAP="${E2E_KAFKA_BOOTSTRAP:-127.0.0.1:${KAFKA_HOST_PORT:-29093}}"
# The reason a wrapper builds the Compose args is because make, e2e scripts, and trace-logs must all select the same project, files, and profiles.
compose() {
	local args=(compose -p "$COMPOSE_PROJECT_NAME")
	local file profile
	for file in $COMPOSE_FILES; do
		[[ "$file" != "-f" ]] && args+=(-f "$file")
	done
	for profile in $COMPOSE_PROFILES; do
		[[ "$profile" != "--profile" ]] && args+=(--profile "$profile")
	done
	docker "${args[@]}" "$@"
}
export APP_PORT="${APP_PORT:-23001}"
BASE="http://127.0.0.1:${APP_PORT}"
export E2E_BASE_URL="${BASE}"
export E2E_MAILPIT_URL="http://127.0.0.1:${MAILPIT_UI_PORT:-28025}/api/v1"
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

log "rebuilding and restarting the stack"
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
