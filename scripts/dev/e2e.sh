#!/usr/bin/env bash
# Full e2e run from a clean slate: fresh infra, migrations, seed data, all
# servers, then the end-to-end suite. Use it when you want to prove the whole
# system works, not just the unit tests.
set -euo pipefail

cd "$(dirname "$0")/../.."

PORT=3000
BASE="http://127.0.0.1:${PORT}"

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

log "stopping any servers left over from a previous run"
make stop-all >/dev/null 2>&1 || true

log "recreating infrastructure (docker compose down -v + up -d)"
make docker-compose-up-clean

log "waiting for infrastructure"
wait_http "http://127.0.0.1:9100/minio/health/live" "minio" 180
wait_http "http://127.0.0.1:9200" "elasticsearch" 180
wait_http "http://127.0.0.1:8025/api/v1/messages" "mailpit" 120
# The servers probe the collector at startup and panic (killing the process)
# when it is not accepting spans yet, which happens on a cold compose up.
wait_http "http://127.0.0.1:4318/" "otel collector" 180

# Postgres has no HTTP endpoint; pg_isready runs inside the container.
for ((i = 1; i <= 120; i++)); do
	if docker compose exec -T postgres pg_isready -q 2>/dev/null; then
		echo "    postgres ready"
		break
	fi
	[[ $i -eq 120 ]] && {
		echo "    postgres did not become ready" >&2
		exit 1
	}
	sleep 1
done

log "applying migrations"
make migrate

log "seeding dev data"
make seed

log "starting app servers (webserver + 3 workers)"
make run-all

log "waiting for the API"
wait_http "${BASE}/swagger/index.html" "webserver" 180

# run-all reports success once the sessions start, even if one of them panics a
# moment later. The startup collector probe logs a success line only after the
# worker got past it, so that line is the real "worker is consuming" signal.
wait_startup_probe() {
	local logfile=$1 name=$2 tries=${3:-150}
	for ((i = 1; i <= tries; i++)); do
		if grep -q 'Successfully sent manual trace' "$logfile" 2>/dev/null; then
			echo "    ${name} ready"
			return 0
		fi
		if grep -q 'ValidateAbleToExportSpan' "$logfile" 2>/dev/null; then
			echo "    ${name} panicked during startup" >&2
			return 1
		fi
		sleep 1
	done
	echo "    ${name} did not finish startup" >&2
	return 1
}

if ! wait_startup_probe logs/workerconsumer_log.jsonl workerconsumer \
	|| ! wait_startup_probe logs/workerproducer_log.jsonl workerproducer; then
	log "a worker died during startup; restarting once"
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
	wait_startup_probe logs/workerconsumer_log.jsonl workerconsumer
	wait_startup_probe logs/workerproducer_log.jsonl workerproducer
fi

# A webserver left over from an older run keeps its own copy of the config (and
# its own JWT secret), and it would answer on the same port with a stale secret,
# which the suite reports as "token signature is invalid" much further down.
if ! docker compose exec -T minio sh -c 'mc alias set h http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc stat h/image' >/dev/null 2>&1; then
	echo "    the webserver did not create the 'image' bucket in the new minio — is a stale server holding the port?" >&2
	exit 1
fi
echo "    storage bucket ready"

log "running e2e suite"
set +e
make go-e2e-test
test_status=$?
set -e

if grep -q -- '--- FAIL' logs/go_e2e_test.jsonl 2>/dev/null; then
	test_status=1
fi

log "stopping app servers"
make stop-all >/dev/null 2>&1 || true

if [[ $test_status -ne 0 ]]; then
	log "E2E FAILED — see logs/go_e2e_test.jsonl"
	grep -E -- '--- FAIL|^FAIL' logs/go_e2e_test.jsonl | head -20 || true
	exit "$test_status"
fi

log "E2E PASSED"
grep -c -- '--- PASS' logs/go_e2e_test.jsonl || true
