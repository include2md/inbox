# NATS WebSocket Demo Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a minimal browser demo that subscribes to user inbox events via nats.ws and displays realtime payloads.

**Architecture:** Keep backend unchanged except enabling NATS WebSocket listener in docker-compose. Add a static frontend under `web/natsws-demo` that connects with `nats.ws`, subscribes to `TW.XX.user.<user_id>.inbox.>`, and logs events in UI. Document local run and publish steps in README.

**Tech Stack:** NATS server WebSocket, plain HTML/CSS/JS, `nats.ws` browser client, Docker Compose.

---

### Task 1: Enable NATS WebSocket endpoint

**Files:**
- Modify: `docker-compose.yml`

**Step 1: Write the failing check**
- Confirm there is no websocket listener config in `nats` command.

**Step 2: Run check to verify it fails**
- Run: `docker compose up -d`
- Expected: Browser cannot connect to `ws://localhost:9222`.

**Step 3: Write minimal implementation**
- Add NATS WS flags (`-ws` and `-m`) and expose ws port `9222`.

**Step 4: Run check to verify it passes**
- Run: `docker compose up -d`
- Expected: `localhost:9222` is listening.

### Task 2: Add static nats.ws demo page

**Files:**
- Create: `web/natsws-demo/index.html`
- Create: `web/natsws-demo/app.js`
- Create: `web/natsws-demo/styles.css`

**Step 1: Write the failing check**
- Try serving `web/natsws-demo/` before files exist.

**Step 2: Run check to verify it fails**
- Run: `python3 -m http.server 8080 -d web/natsws-demo`
- Expected: 404 or missing file.

**Step 3: Write minimal implementation**
- Build page with inputs: ws url, namespace, user id.
- Add connect/disconnect button.
- Subscribe to `TW.XX.user.<user_id>.inbox.>` and append received JSON lines.

**Step 4: Run check to verify it passes**
- Open page and confirm status and logs render without JS errors.

### Task 3: Document how to run and test

**Files:**
- Modify: `README.md`

**Step 1: Write the failing check**
- Verify README has no nats.ws demo instructions.

**Step 2: Run check to verify it fails**
- Run: `grep -n "nats.ws" README.md`
- Expected: no matches.

**Step 3: Write minimal implementation**
- Add section for demo startup, local static serving, and a publish command to trigger events.

**Step 4: Run check to verify it passes**
- Run: `grep -n "nats.ws" README.md`
- Expected: section exists with commands.

### Task 4: Verify end-to-end demo workflow

**Files:**
- Modify: `deploy/scripts/smoke.sh`

**Step 1: Write failing check**
- Existing smoke does not validate ws port.

**Step 2: Run check to verify it fails**
- Run: `bash deploy/scripts/smoke.sh`
- Expected: does not include websocket check.

**Step 3: Write minimal implementation**
- Extend smoke script to check `localhost:9222` TCP reachability.

**Step 4: Run check to verify it passes**
- Run: `docker compose up -d --build && bash deploy/scripts/smoke.sh`
- Expected: includes ws port success.
