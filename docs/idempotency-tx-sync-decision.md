# Idempotency tx sync decision (karcisdotcom)

Status: implemented (post-insert port; see §8).
Source: template `golang-clean-architecture` `32ebda1`, fix `f2792fa`, e2e fix `54640af`.
Branch: `sync/idempotency-tx-karcis`.

## 1. Verified karcis scope

- Only wrapped consumers: `EmailConsumer.SendVerificationEmail` via
  `IdempotencyHandlerSingle` on `ConsumeEventSingle` + `ConsumeEventRetry`
  (`route/route_messaging.go:19,26`). Groups: `email.verification.send`,
  `email.verification.send.retry`; topic: `email.verification`.
- No batch consumer route. `IdempotencyHandlerBatch` exists but has no caller.
- Handler path is external-only: `userusecase.SendEmailVerification`
  (`user_usecase_impl.go:302`) validates and calls `email.Sender` (SMTP).
  No DB write, no `Publish`, no repository call.
- Stable `Message-ID` present: `sha256(To + "\x00" + Token) + "@verify"`
  (`email_sender_impl.go:53-55`); derives only from `To`+`Token`, both carried
  in the event, so redelivery re-sends with the identical ID.
- Booking/seat: no Kafka consumer, no wrapped handler. Not touched.
- No `notifusecase`/`imageusecase` in karcis. No S3/storage consumer.

## 2. Decision

**Port only `RunDedupePostInsert` pattern. Do not port `RunDedupeTx`.**

- `RunDedupeTx` is not needed. It makes dedupe insert + handler DB writes
  atomic. Email handler has no DB writes, so a tx wraps nothing.
  Tx + autocommit insert has the same loss window as today.
- Post-insert removes the loss window:
  - Hard crash (SIGKILL/OOM) after pre-insert, before send: today the row
    blocks redelivery for 7 days (cleaner) and the mail is lost.
    Post-insert writes no row before send, so redelivery sends.
  - Delete failure: today `clearIdempotencyKey` logs and swallows the error;
    the row blocks redelivery and the mail is lost. Post-insert has no delete.
  - Panic path is already safe today (`callHandler`, `consumer.go:43`,
    converts panic to a *non-retryable* error -> DLQ, then delete runs).
    Post-insert keeps that outcome: the panic propagates out of the handler
    call before any insert, so the same DLQ routing applies.
- Accepted cost: template post-insert always runs the handler first, so a
  duplicate delivery after success re-sends. This loses today's dup-skip.
  Accepted because: same token/link, verify is idempotent, and stable
  `Message-ID` lets providers that dedupe drop the copy. Provider dedupe
  is optional, so do not claim skip. Document with a test.
  Revisit trigger: send cost or complaints -> add an exists pre-check.
- Benefit beyond the window: `Delete` removal in 4 layers, and code matches
  upstream main, so future syncs merge cleanly.

## 3. Fail-open, retry, cleaner

- Fail-open preserved: missing key -> handler bare. Insert error after send
  -> Error log, return nil (offset commits; mail already sent).
  Handler error -> no row -> normal retry/DLQ path (`consumer.go` unchanged).
- Retry groups: primary + retry both switch to post-insert.
  Dedupe scope stays per consumer group, as today.
- Cleaner unchanged: `DeleteOlderThan(7d)` only
  (`cmd/workeridempotencycleaner`). No pre-send rows means no crash orphans.

## 4. Per-file table (`f2792fa` diff vs karcis)

| File | Action | Reason |
|---|---|---|
| `docs/idempotency-tx-decision.md` | Skip | Template record; this doc is the karcis record |
| `internal/inbound/messaging/idempotency.go` | Adapt | Add `IdempotencyHandlerSinglePostInsert`; delete `Single`(tx form)/`Batch`/`clearIdempotencyKey` (no Tx handler, no batch route) |
| `internal/inbound/messaging/idempotency_crash_test.go` | New | Absent in karcis (no such file). RED test lives in `idempotency_test.go`: panic-before-insert -> insert not called, panic propagates to `callHandler` (DLQ) |
| `internal/inbound/messaging/idempotency_test.go` | Adapt | Rewrite to post-insert contract; drop delete-asserting and batch tests |
| `internal/inbound/messaging/route/route_messaging.go` | Adapt | Both email groups -> `IdempotencyHandlerSinglePostInsert`. No S3 unwrap (none here) |
| `internal/mock/MockRepositoryIdempotency.go` | Regen | `make generate` after `Delete` removal. Never hand-edit |
| `internal/mock/MockUsecaseIdempotency.go` | Regen | `make generate` after `Delete` removal. No `RunDedupeTx*` added |
| `internal/outbound/repository/idempotency_repository.go` | Adapt | Remove `Delete` only. Keep `InsertIfNotExists`, `DeleteOlderThan` |
| `internal/outbound/repository/idempotency_repository_impl.go` | Adapt | Remove `Delete` impl only |
| `internal/outbound/repository/idempotency_repository_mw_logger.go` | Adapt | Remove `Delete` method only |
| `internal/outbound/storage/s3_absent_key_probe_test.go` | Skip | No S3/storage consumer in karcis |
| `internal/usecase/idempotencyusecase/idempotency_tx_integration_test.go` | Skip | Tests tx rollback invisibility. No tx to test; unit contract suffices |
| `internal/usecase/idempotencyusecase/idempotency_usecase.go` | Adapt | Remove `Delete` only. No `Meta`, no `RunDedupeTx*` |
| `internal/usecase/idempotencyusecase/idempotency_usecase_impl.go` | Adapt | Remove `Delete` only |
| `internal/usecase/idempotencyusecase/idempotency_usecase_impl_test.go` | Adapt | Remove `Delete` tests; keep insert/cleaner tests |
| `internal/usecase/idempotencyusecase/idempotency_usecase_mw_logger.go` | Adapt | Remove `Delete` method only |
| `internal/usecase/idempotencyusecase/idempotency_usecase_mw_logger_test.go` | Adapt | Remove `Delete` tests |
| `internal/usecase/imageusecase/celebrity_fanout_test.go` | Skip | No `imageusecase` in karcis |
| `internal/usecase/imageusecase/image_usecase_impl.go` | Skip | Absent in karcis |
| `internal/usecase/notifusecase/notif_usecase_impl.go` | Skip | Absent in karcis; no `Publish`/`AfterCommit` site |
| `internal/usecase/notifusecase/notif_usecase_impl_test.go` | Skip | Absent in karcis |
| `internal/usecase/userusecase/user_usecase_impl.go` | Skip | Template change was `reconcileFollowStats` via `ctxtx.DB`. No such method here; `SendEmailVerification` unchanged |
| `pkg/ctx/ctxtx/ctxtx.go` | Skip | Needed only for `RunDedupeTx`/`AfterCommit`. No converted method |
| `pkg/ctx/ctxtx/ctxtx_test.go` | Skip | With above |
| `scripts/checkrules/main.go` | Adapt (partial) | Exact change at `checkrules/main.go:722-724`: `isIdempotencyWrapperName` must accept `IdempotencyHandlerSinglePostInsert` — it is a hardcoded name *equality* list, so without this both email routes fail as "unwrapped". Also update the violation/error text (`:654`) and doc comment (`:610-618`) names. Do NOT add the email groups to `idempotencyAllowlist` (`:596-601`, ES-sync groups only) — that would silently drop coverage. Skip `checkTxScopedDB`: port only for converted methods, and there are none. Skip S3 allowlist entries |
| `test/e2etest/idempotency_tx_test.go` (+`54640af`) | Adapt (scoped) | Template e2e proves DB-handler tx rollback (notifications). No equivalent here. Karcis version: same key twice on `email.verification`, assert one dedupe row scoped to group `email.verification.send` (the `54640af` lesson) |

## 5. Tests to add/change

- Post-insert unit: handler error -> no insert, redelivery runs;
  success -> one insert; duplicate after success -> handler runs again
  (documented semantics); insert failure -> nil (fail-open);
  missing key -> bare handler, no insert.
- Crash RED (adapted): handler panics before insert -> insert not called
  -> redelivery executes. No real-Postgres integration test: post-insert
  makes no atomicity claim, so there is no tx invisibility to prove.
- Remove: delete-on-error tests (inbound, usecase, mw_logger), batch tests.
- E2E (optional, scoped above): extend email verification e2e helpers
  (`test/e2etest/email_helper_test.go`) rather than port the template file.

## 6. Agent B critique/revision (verified vs karcis code)

Verdict: **A upheld with amendments.** Core decision stands; corrections below.

- **Layering OK.** PostInsert keeps the inbound signature
  `(idempotencyusecase.IdempotencyUsecase, group, handler)` — same shape as
  today's `idempotency.go:21`. Inbound calls the usecase only; no
  repository/`*gorm.DB` crosses into inbound. `InsertIfNotExists` stays on both
  interfaces (post-success insert), so no signature break beyond `Delete`.
- **`Delete` removal safe.** Only non-test caller is `clearIdempotencyKey`
  (`idempotency.go:60-67`, used by Single+Batch). Cleaner uses only
  `DeleteOlderThan` (`cmd/workeridempotencycleaner/main.go`, 7d ticker).
  Remaining `Delete` refs are tests/mocks that the port deletes/regenerates.
  No other production caller (grep-verified).
- **Retry route correct.** `produceToRetry` (`consumer.go:151-164`) strips only
  `x-retry-count`; `x-idempotency-key` is preserved. Primary/retry groups are
  distinct, so dedupe scoping per group in post-insert matches today. Note:
  primary-success then retry-group delivery would re-send (already true today
  across groups) — unchanged, not a regression.
- **Fail-open preserved, one nuance amended.** Missing key -> bare handler
  (`idempotency.go:24-27` pattern kept). Post-insert insert-error after send ->
  log + `nil` (offset commits, mail sent): acceptable **because** Message-ID is
  `sha256(To+"\x00"+Token)` (`email_sender_impl.go:53-55`) — stable per
  recipient+token, both in the event — and verify is idempotent. A
  redelivery-after-insert-failure re-sends with the same ID; provider dedupe
  is optional, so claim is "no double effect", not "no double send".
- **Template consistency: skipping the tx infra is defensible.** Template email
  handler is external-only -> PostInsert; `RunDedupeTx`/`ctxtx` exist for DB
  handlers only. Karcis has zero DB-write consumers and zero such call sites,
  so porting `ctxtx` would be dead infra with no caller. A mandate to port
  "for consistency" would only apply if karcis had a DB handler to convert —
  it does not. Revisit when the first DB-write consumer lands.
- **Corrections to A:** (1) panic -> *non-retryable* -> DLQ (not a generic
  retry); post-insert still inserts nothing, outcome unchanged. (2)
  `idempotency_crash_test.go` does not exist here — RED test goes in
  `idempotency_test.go` (package `messaging_test`, moq fake, no sqlmock).
  (3) checkrules is a hardcoded equality list (`main.go:722-724`), not a
  prefix/allowlist — see table row as corrected.
- **RED test (old code must fail, new must pass), concrete cases:**
  - `TestIdempotencyHandlerSinglePostInsert_HandlerError_NoInsert_RedeliveryExecutes`
    — old: pre-insert creates row, handler errors, delete-fail stub leaves row,
    redelivery skips (mail lost). New: insert never called on error, redelivery
    runs. This is the loss window.
  - `TestIdempotencyHandlerSinglePostInsert_HandlerPanic_NoInsert`
    — handler panics; assert insert-not-called and panic propagates
    (`callHandler` turns it non-retryable -> DLQ).
  - `TestIdempotencyHandlerSinglePostInsert_Success_InsertsOnce`
  - `TestIdempotencyHandlerSinglePostInsert_DuplicateAfterSuccess_RerunsHandler`
    (documents accepted re-send semantics)
  - `TestIdempotencyHandlerSinglePostInsert_InsertFailsAfterSend_FailOpenNil`
  - `TestIdempotencyHandlerSinglePostInsert_MissingKey_BareHandler`
  Old-code demonstration: run the first case against
  `IdempotencyHandlerSingle` with a failing `DeleteFunc` — redelivery is
  skipped, proving the loss the port fixes.

## 7. Next step

Implementer: port post-insert + `Delete` removal per table, run
`make generate`, `make check-rules`, `make check-codegen`, inbound/usecase tests.
Do not add `ctxtx`, `RunDedupeTx`, or `checkTxScopedDB`.

## 8. Implementation note

RED was behavioral against the old `IdempotencyHandlerSingle` (delete-fails + panic-before-send stubs, redelivery skipped, runs=1) — not a compile-fail on the new API. Final contract tests use `IdempotencyHandlerSinglePostInsert` in `internal/inbound/messaging/idempotency_test.go`.
