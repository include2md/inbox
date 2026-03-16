# Inbox Service Phase 1 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Deliver a runnable Phase 1 inbox service with NATS command/query, JetStream event ingestion, Mongo persistence, Redis unread cache, and frontend push subjects.

**Architecture:** A single Go binary handles JetStream consumer and request/reply commands. MongoDB remains source of truth while Redis stores rebuildable unread counters. Mutations publish user-scoped NATS events for nats.ws frontend subscribers.

**Tech Stack:** Go 1.22+, NATS/JetStream (`nats.go`), MongoDB (`mongo-driver`), Redis (`go-redis/v9`), Docker Compose, Go testing.

---

### Task 1: Bootstrap Go module and configuration

**Files:**
- Create: `go.mod`
- Create: `cmd/inbox/main.go`
- Create: `internal/config/config.go`
- Create: `.env.example`

**Step 1: Write the failing test**
- Create `internal/config/config_test.go` with env parse expectation for NATS/Mongo/Redis URLs.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/config -v`
- Expected: FAIL because config loader is missing.

**Step 3: Write minimal implementation**
- Add `Load()` in `internal/config/config.go` with defaults and env overrides.
- Add minimal `main.go` that loads config and logs startup.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/config -v`
- Expected: PASS.

**Step 5: Commit**
- `git add go.mod cmd/inbox/main.go internal/config/config.go internal/config/config_test.go .env.example`
- `git commit -m "chore: bootstrap inbox service config"`

### Task 2: Define domain models and command contracts

**Files:**
- Create: `internal/domain/message.go`
- Create: `internal/domain/events.go`
- Create: `internal/domain/commands.go`
- Create: `internal/domain/reply.go`
- Test: `internal/domain/contracts_test.go`

**Step 1: Write the failing test**
- Add marshal/unmarshal tests for event envelope and command payloads.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/domain -v`
- Expected: FAIL due to missing structs.

**Step 3: Write minimal implementation**
- Implement typed structs for message/event/command/reply with JSON tags.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/domain -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/domain/*.go internal/domain/contracts_test.go`
- `git commit -m "feat: add domain contracts for inbox phase1"`

### Task 3: Implement Mongo repository with idempotent mutations

**Files:**
- Create: `internal/repository/repository.go`
- Create: `internal/repository/mongo/repository.go`
- Create: `internal/repository/mongo/indexes.go`
- Test: `internal/repository/mongo/repository_test.go`

**Step 1: Write the failing test**
- Add repository unit tests using Mongo test container/integration tag for:
  - upsert inserted
  - list/get excludes soft-deleted
  - read idempotency
  - delete idempotency

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/repository/mongo -v`
- Expected: FAIL due to missing repository.

**Step 3: Write minimal implementation**
- Implement CRUD and state transitions with optimistic filters.
- Ensure indexes: unique `message_id`, query index `user_id + created_at`.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/repository/mongo -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/repository`
- `git commit -m "feat: implement mongo inbox repository"`

### Task 4: Implement Redis unread cache adapter

**Files:**
- Create: `internal/cache/cache.go`
- Create: `internal/cache/redis/unread.go`
- Test: `internal/cache/redis/unread_test.go`

**Step 1: Write the failing test**
- Add tests for incr/decr/get and rebuild behavior on key miss.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/cache/redis -v`
- Expected: FAIL due to missing adapter.

**Step 3: Write minimal implementation**
- Implement unread counter operations with graceful error returns.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/cache/redis -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/cache`
- `git commit -m "feat: add redis unread cache adapter"`

### Task 5: Implement frontend event publisher

**Files:**
- Create: `internal/natsx/publisher.go`
- Test: `internal/natsx/publisher_test.go`

**Step 1: Write the failing test**
- Verify subjects rendered as `TW.XX.user.<user_id>.inbox.*` and payload shape.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/natsx -run TestPublisher -v`
- Expected: FAIL.

**Step 3: Write minimal implementation**
- Implement publish methods: inserted/updated/deleted/unread changed.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/natsx -run TestPublisher -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/natsx/publisher.go internal/natsx/publisher_test.go`
- `git commit -m "feat: add user inbox event publisher"`

### Task 6: Implement command handlers (list/get/read/delete)

**Files:**
- Create: `internal/natsx/commands.go`
- Test: `internal/natsx/commands_test.go`

**Step 1: Write the failing test**
- Add handler tests for all command subjects and reply envelope.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/natsx -run TestCommands -v`
- Expected: FAIL.

**Step 3: Write minimal implementation**
- Implement request handlers wired to repository/cache/publisher.
- Ensure idempotent mutation responses.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/natsx -run TestCommands -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/natsx/commands.go internal/natsx/commands_test.go`
- `git commit -m "feat: implement inbox command handlers"`

### Task 7: Implement JetStream consumer for domain events

**Files:**
- Create: `internal/natsx/consumer.go`
- Create: `internal/natsx/jetstream.go`
- Test: `internal/natsx/consumer_test.go`

**Step 1: Write the failing test**
- Add tests for inserted/read/deleted routing and ack behavior.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/natsx -run TestConsumer -v`
- Expected: FAIL.

**Step 3: Write minimal implementation**
- Configure stream/consumer and process events.
- Ack on success and unrecoverable schema errors; nack/skip ack on transient errors.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/natsx -run TestConsumer -v`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/natsx/consumer.go internal/natsx/jetstream.go internal/natsx/consumer_test.go`
- `git commit -m "feat: add jetstream inbox consumer"`

### Task 8: Wire application startup and dependency graph

**Files:**
- Modify: `cmd/inbox/main.go`
- Create: `internal/app/app.go`
- Test: `internal/app/app_test.go`

**Step 1: Write the failing test**
- Add startup test validating all required dependencies initialize.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/app -v`
- Expected: FAIL.

**Step 3: Write minimal implementation**
- Build app container and register NATS subscribers.
- Add graceful shutdown.

**Step 4: Run test to verify it passes**
- Run: `go test ./internal/app -v`
- Expected: PASS.

**Step 5: Commit**
- `git add cmd/inbox/main.go internal/app`
- `git commit -m "feat: wire inbox service runtime"`

### Task 9: Add local infrastructure and smoke scripts

**Files:**
- Create: `docker-compose.yml`
- Create: `deploy/nats/inbox-stream.conf`
- Create: `deploy/scripts/smoke.sh`
- Create: `README.md`

**Step 1: Write the failing test/check**
- Add smoke script expecting running containers and command responses.

**Step 2: Run check to verify it fails**
- Run: `bash deploy/scripts/smoke.sh`
- Expected: FAIL before infra/config exists.

**Step 3: Write minimal implementation**
- Define compose services and environment.
- Add README runbook and smoke flow.

**Step 4: Run check to verify it passes**
- Run: `docker compose up -d --build && bash deploy/scripts/smoke.sh`
- Expected: PASS.

**Step 5: Commit**
- `git add docker-compose.yml deploy README.md`
- `git commit -m "chore: add local infra and smoke verification"`

### Task 10: End-to-end verification and hardening

**Files:**
- Create: `internal/integration/phase1_e2e_test.go`
- Modify: `README.md`

**Step 1: Write the failing test**
- Add e2e test: publish inserted -> list/get -> read -> delete -> verify user events.

**Step 2: Run test to verify it fails**
- Run: `go test ./internal/integration -v`
- Expected: FAIL initially.

**Step 3: Write minimal implementation adjustments**
- Patch edge cases surfaced by e2e test.

**Step 4: Run full verification**
- Run: `go test ./... -v`
- Run: `bash deploy/scripts/smoke.sh`
- Expected: PASS.

**Step 5: Commit**
- `git add internal/integration README.md`
- `git commit -m "test: add phase1 e2e verification"`
