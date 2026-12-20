#!/usr/bin/env bash
# Focused end-to-end run for the story-views feature: rebuild the stack, then
# only the story e2e tests. Use scripts/dev/e2e.sh for the full suite from a
# clean slate.
#
# Usage:
#   scripts/dev/e2e-story-views.sh           # rebuild and restart the stack
#   scripts/dev/e2e-story-views.sh --clean   # down -v first, then rebuild
#
# TEST_PATTERN overrides the go test -run regex (default: the story tests).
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
TEST_PATTERN=${TEST_PATTERN:-'TestStory'}
CLEAN=0
[[ ${1:-} == "--clean" ]] && CLEAN=1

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

if [[ $CLEAN -eq 1 ]]; then
	log "recreating the stack (compose down -v + up --build)"
	make docker-compose-up-clean >/dev/null 2>&1 || true
else
	log "rebuilding and restarting the stack"
fi

# Rebuild so a leftover server from an earlier run cannot serve an old binary.
make run-all
log "waiting for the API"
# A cold collector start can make the servers panic on their first span export.
if ! wait_http "${BASE}/swagger/index.html" "webserver" 60; then
	log "webserver not ready; restarting the servers once"
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
fi

# A webserver left over from an older run holds a stale JWT secret and would
# answer on the same port, which surfaces much later as "invalid signature".

log "running story-views e2e (pattern: ${TEST_PATTERN})"
set +e
go test -count=1 -v ./test/e2etest/ -run "${TEST_PATTERN}" > logs/go_e2e_story_views.jsonl 2>&1
test_status=$?
set -e

if [[ $test_status -ne 0 ]]; then
	log "E2E FAILED — see logs/go_e2e_story_views.jsonl"
	grep -E -- '--- FAIL|^FAIL|Error Trace|Error:' logs/go_e2e_story_views.jsonl | head -30 || true
	exit "$test_status"
fi

log "E2E PASSED"
grep -c -- '--- PASS' logs/go_e2e_story_views.jsonl || true
