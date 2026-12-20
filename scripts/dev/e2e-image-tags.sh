#!/usr/bin/env bash
# Focused e2e run for image tagging. Use it against an already-running stack
# (make run-all); `make e2e-full`
# remains the clean-slate, all-tests variant.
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

APP_PORT=${APP_PORT:-23001}
BASE="http://127.0.0.1:${APP_PORT}"
export E2E_BASE_URL="${BASE}"
export E2E_MAILPIT_URL="http://127.0.0.1:${MAILPIT_UI_PORT:-28025}/api/v1"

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
