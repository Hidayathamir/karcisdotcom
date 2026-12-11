# Flight OTA — Feature Queue

Goal: tiket.com-style OTA. MVP: flights only. Mock data and mock payment only.
No real flight provider, no real payment gateway, no hotels/trains.

## Rules for every feature

- Work ONLY inside this project directory. Never read or write files
  outside it. Never ask the user anything — this queue is fully AI-driven.
  If blocked, stop and report the blocker in your final message.
- Work on your feature branch (`feat/f<N>-<slug>`), created by the runner
  from `main`. Never commit directly to `main`.
- Implement exactly one unchecked feature, then stop.
- Follow `AGENTS.md` and the `architecture` skill: entity → DTO → usecase →
  outbound (+ `_mw_logger` decorators) → controller → route → DI wiring.
- Use `pkg/constant/table` and `pkg/constant/column`; never hardcode names.
- Wrap handled errors with `errkit.AddFuncName` in impl files.
- Run `make generate && make swag` after interface/route changes.
- Add/extend e2e test(s) in `test/e2etest/` for this feature's acceptance
  criteria. Run `make go-e2e-test` (needs infra + `make run-all`) and make
  sure they pass before ticking the box. A feature without a passing e2e
  test for its acceptance criteria is not done.
- Pass `make go-test` and `make check-rules`.
- Review (mandatory, by subagent — not the user): before committing, spawn
  a reviewer subagent (general) to review your full diff against this
  feature's acceptance criteria and `AGENTS.md`. Fix every finding, then
  have it re-review. Max 2 rounds; if it still fails, do not commit — stop
  and report the findings.
- State: you own `todo/queue-state.json` — read it, preserve other
  entries, set `attempts.<F>` to the attempt number in your prompt, and
  append your history entry. Include it in your one feature commit. If
  you stop without landing, commit ONLY that file on your branch
  (`chore(queue): record <F> attempt`) with a `landed:false` entry.
- Finish (only after review PASS): tick the box for this feature in this
  file and make exactly one Conventional Commit on your feature branch.
  Then land it yourself, in this order: checkout `main`; merge `--ff-only`
  your feature branch; push `main` (SSH URL below — the https remote has
  no credential unattended); delete your feature branch
  (`git branch -d <branch>`).
- Git hooks run on commit/merge/push. If any hook or git step fails, FIX
  the cause in-session (fix code/message, amend the feature commit if
  needed, re-run checks) and retry the failed step. Max 3 fix attempts
  per failing step; after that stop and report the exact error. Never
  bypass hooks (`--no-verify`), never force-push. If landing ultimately
  fails, amend your commit: state entry `landed:false` + `land_error`.
- Push URL: `git@github.com:Hidayathamir/karcisdotcom.git`.

## Features (dependency order)

- [x] **F1 — Delete demo domain**
  - Remove story, image, comment, chat, repost, follow, like, hashtag,
    saved-post, and notification demo code: entities, DTOs, usecases,
    outbound layers, controllers, routes, seeds, and e2e tests.
  - Keep users, auth, email verification, outbox, and idempotency code.
  - Drop demo tables with a new migration. Never edit applied migrations.
  - Acceptance: `go build ./...`, `make go-test`, `make check-rules` pass;
    no demo route remains in the regenerated swagger docs.
  - E2E: kept suites (user/email verification) still pass via
    `make go-e2e-test`; no demo e2e file remains.

- [x] **F2 — Flight catalog schema and mock seed**
  - Add migrations and entities for airports, airlines, flight schedules
    (legs with departure/arrival times), and fare classes.
  - Add table/column constants, repositories with `_mw_logger` decorators,
    and DI wiring in the correct containers.
  - Seed mock airports, airlines, and schedules in `db/seeds/`.
  - No external flight provider API. Data comes from the database only.
  - E2E (`flight_catalog_test.go`): after migrate+seed, seeded airport and
    schedule rows are queryable via the repositories (direct DB check is
    acceptable here; no HTTP endpoint exists yet).

- [x] **F3 — Flight search API**
  - Add `GET /api/flights/search` with origin, destination, departure date,
    optional return date, passenger count, and cabin class.
  - Support one-way and round-trip search from the seeded schedules.
  - Support sort by price, duration, and departure time; add pagination.
  - Acceptance: valid seeded route returns flights; unknown route returns
    an empty list, not an error.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [x] **F4 — Fare detail API**
  - Add `GET /api/flights/{schedule_id}/fare` with date and passenger count.
  - Return price breakdown: base fare, taxes, fees, and total per passenger.
  - Return baggage allowance, refundable flag, and mock seats left.
  - Acceptance: totals equal base + taxes + fees times passenger count.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [x] **F5 — Booking create with price hold**
  - Add `POST /api/bookings` for an authenticated user.
  - Create an order in `PENDING_PAYMENT` status with a generated booking
    code and a mock hold expiry (15 minutes).
  - Snapshot fare, flight, and passenger count in one transaction.
  - Acceptance: booking fails if the fare or schedule does not exist.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [x] **F6 — Passenger details**
  - Add `POST /api/bookings/{code}/passengers` and a list endpoint.
  - Support adult, child, and infant passenger types with validation.
  - Reject payment when passenger count does not match the booking.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [x] **F7 — Mock payment**
  - Add `POST /api/bookings/{code}/payment/mock`.
  - Mock result field (`success`/`failed`, default `success`) simulates
    the gateway. No real payment keys or external calls.
  - Set payment status to `PAID` or `FAILED`; allow retry while the hold
    is valid. Repeat calls must be idempotent.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [x] **F8 — E-ticket with QR**
  - Issue the e-ticket only after payment status is `PAID`.
  - Return booking code/PNR, passenger names, and flight summary.
  - Generate a QR code that encodes the booking reference
    (payload text or URL; use existing dependencies only).
  - Acceptance: unpaid booking cannot get a ticket or QR.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [ ] **F9 — Order list and detail**
  - Add `GET /api/orders` (own orders only, paginated, status filter).
  - Add `GET /api/orders/{code}` with flight, passengers, payment,
    and ticket status.
  - Acceptance: user A cannot read user B's order (404).
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [ ] **F10 — Cancel and mock refund**
  - Add `POST /api/orders/{code}/cancel` with a reason.
  - Unpaid order becomes `CANCELLED`; paid order becomes refund mock:
    `REFUND_PENDING` then `REFUNDED` with a mock refund amount.
  - Invalidate the e-ticket/QR on cancel. Second cancel returns an error.
  - E2E: add/extend `test/e2etest/` test for this feature's acceptance
    criteria; `make go-e2e-test` must pass (infra + `make run-all`).

- [ ] **F11 — Tests for the flight flow**
  - Add unit tests for usecases and repositories added in F2–F10.
  - Add an e2e test: search → fare → booking → passengers → mock
    payment → e-ticket QR → cancel/refund.
  - Acceptance: `make go-test` passes; `make go-e2e-test` passes with
    infra and `make run-all` running.

- [ ] **F12 — Docs**
  - Document the flight flow, mock payment rules, and endpoints in
    `README.md`.
  - Confirm swagger is regenerated and serves the flight endpoints.
  - Note that all flight and payment data is mock.
