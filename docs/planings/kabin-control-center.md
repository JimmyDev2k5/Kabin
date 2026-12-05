# Kabin — Multi-Agent Subscription Control Center

*   **Author:** QUANG221222
*   **Status:** Proposed
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

Kabin is a Windows desktop application built with Wails (Go backend and React/TypeScript frontend) for orchestrating multiple local AI coding agents in parallel. Instead of requiring raw API keys, Kabin connects to subscription-backed CLIs already installed on the user's machine over the Agent Client Protocol (ACP, newline-delimited JSON-RPC 2.0 over `stdio`). In v1-alpha, Kabin targets initial ACP-compatible CLIs (`gemini --acp`, `claude`), with subsequent expansion to `codex`, `opencode`, and Antigravity (`agy`) after CLI flag verification. Concurrent edits are isolated inside per-agent `git worktree` sandboxes.

A single Go coordinator and SQLite event store drive three synchronized frontend views:
1. **Pipeline Status View:** DOM-based React Flex/Grid + SVG view showing the fixed `Fan-Out -> Parallel Workers -> Fan-In` execution stages.
2. **Audit Dashboard:** Per-chat and global timeline of file diffs, shell commands, exit codes, and ACP permission decisions, plus per-worker diff apply controls.
3. **3D AI Office (Three.js / React Three Fiber):** Low-poly spatial telemetry view showing each agent's live state, blocked permission beacons, and completed work.

## The Problem

Developers running multiple AI coding CLIs in parallel across separate terminal windows face three operational failures:
1. **Loss of Visibility:** There is no unified view of which agents are thinking, running shell commands, blocked on interactive permission prompts, or finished.
2. **Untracked Side Effects:** File modifications and shell commands executed across multiple agents are scattered across terminal scrollback, making post-run auditing and diff review slow and error-prone.
3. **Concurrent File Collisions:** Running multiple agents in the same working directory causes concurrent overwrites and broken git state.

Kabin addresses these failures by:
* Wrapping local subscription CLIs behind a Go ACP client.
* Isolating each parallel worker in a short-path `git worktree` branched from a pinned snapshot of the current working tree.
* Persisting ACP events and post-turn `git diff` snapshots in SQLite.
* Streaming segmented telemetry and incremental audit logs into synchronized Pipeline, Audit, and 3D AI Office views.

## Goals

*   **Zero-API-Key Subscription Execution:** Verify end-to-end ACP execution with initial target CLIs (`gemini --acp`, `claude`) first, then expand to a pinned `adapters.json` manifest with user-confirmed provisioning into `%LOCALAPPDATA%\Kabin\adapters`.
*   **Safe Windows Process Control:** Spawn CLI/adapter processes without flashing console windows (`CREATE_NO_WINDOW`) and bind every agent process tree atomically at launch (`CREATE_SUSPENDED` + Windows Job Object `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) so cancellations and app exits terminate `cmd.exe`, `node.exe`, and nested MCP (Model Context Protocol) / shell subprocesses without parsing `.cmd` shims.
*   **Isolated Parallel Fan-Out & Manual Fan-In:** Snapshot tracked and untracked working-tree state via a temporary `GIT_INDEX_FILE` pinned to `refs/kabin/base/<run-id>`, spawn isolated worker worktrees under `%LOCALAPPDATA%\Kabin\wt\<8-char-id>`, compute overlapping-file warnings deterministically in Go, and present per-worker diffs for explicit **Apply** to the target branch.
*   **Authoritative Audit & Permission Control:** Surface a persistent global queue for ACP `session/request_permission` requests, enforce canonicalized path boundaries on worktree-scoped edit presets, and reconcile ACP tool events with post-turn `git status` and `git diff` ground truth in SQLite.
*   **Segmented 3-View Observability:** Keep `selectedAgentId` and `agentsById` synchronized across Pipeline Status, Audit Dashboard, and the 3D AI Office by separating change-driven throttled telemetry (max 10Hz) from incremental stream deltas, and running Three.js with `frameloop="demand"`.

## Non-Goals

*   **Editable / Cyclic Workflow Graphs in v1:** No `@xyflow/react` graph editor, arbitrary loops, custom JavaScript workflow nodes, or conditional branching DSLs in v1 (fixed `Fan-Out -> Parallel Workers -> Fan-In` layout only).
*   **Automated 3-Way AI Conflict Merging & LLM Synthesizer in v1:** No automatic 3-way merge of conflicting parallel worker branches and no extra LLM Synthesizer session in v1; overlapping files are detected deterministically in Go and users review/apply per-worker diffs explicitly.
*   **Silent Background Adapter Auto-Updates:** No unprompted `npm install -g` or background auto-update daemons.
*   **Full 3D Game Mechanics:** No custom avatar editors, physics engines, walk-around FPS controls, or complex rigged GLTF animations.
*   **Multi-Repo or Remote Execution:** No distributed multi-repo orchestration, SSH/WSL2 remote agents, or automatic GitHub PR creation in v1.
*   **API Billing Estimation:** No dollar cost estimation; rely on CLI-reported metrics, wall-clock duration, and tool-call counts.

## Open Questions

*   **Question 1 (Antigravity `agy` ACP Capability):** Does the installed `agy` CLI expose native `--acp` / JSON-stream flags, or does it require a thin adapter wrapper? (To be verified against local `agy --help` before adding `agy` to `adapters.json` in Phase 2.)

## Critical User Journeys (CUJs)

### CUJ 1: First-Run CLI Discovery & Auth Verification

*   **Given:** The user launches Kabin on Windows with one or more subscription CLIs installed and logged in.
*   **When:** Kabin scans `PATH` and checks auth readiness for supported CLIs.
*   **Then:** Kabin displays the detected subscriptions (`Ready` / `Auth Required` / `Missing Adapter` / `Not Installed`) and, where an external adapter is needed in Phase 2, offers a confirmation checklist to install pinned adapters into `%LOCALAPPDATA%\Kabin\adapters` without modifying global npm packages.

### CUJ 2: Parallel Fan-Out Run with Permission Approval & 3D Observability

*   **Given:** The user opens a git repository (possibly with uncommitted or untracked changes) and enters either a shared prompt or per-worker prompts across 2–4 selected agents.
*   **When:** The user starts the run; Go snapshots the working tree into `refs/kabin/base/<run-id>`, creates isolated worktrees under `%LOCALAPPDATA%\Kabin\wt\<8-char-id>`, and spawns the ACP sessions.
*   **Then:** The 3D AI Office agent workstations reflect live agent states (`Thinking`, `Coding`) via change-driven telemetry, any `session/request_permission` triggers an amber beacon in 3D and a global approval banner, and clicking any agent workstation syncs the Audit Dashboard and Pipeline view to that agent's incremental diffs and shell logs.

### CUJ 3: Safe Fan-In Review & Cleanup

*   **Given:** All parallel worker agents have completed their tasks in isolated worktrees.
*   **When:** The run enters the Fan-In stage.
*   **Then:** Go flags any overlapping modified files across workers, the Audit Dashboard presents per-worker diffs for the user to apply to the target branch with conflict preflight checks, and temporary worktrees are removed cleanly after completion or cancellation.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### System Architecture & Data Flow

Kabin uses a unidirectional state architecture where Go owns process execution, git worktrees, and SQLite persistence, while React renders three synchronized views from a segmented Zustand store.

```text
+-----------------------------------------------------------------------------+
|                        React + TypeScript (WebView2)                        |
|                                                                             |
|  +------------------+   +--------------------+   +-----------------------+  |
|  |  3D AI Office    |   |  Pipeline Status   |   |  Chat & Audit         |  |
|  |  (Three.js/R3F)  |   |  (Flex/Grid + SVG) |   |  Dashboard            |  |
|  |  frameloop=demand|   |  Fan-Out / Fan-In  |   |  Diffs / Shell Logs   |  |
|  +--------+---------+   +---------+----------+   +-----------+-----------+  |
|           |                       |                          |              |
|           +-----------------------+--------------------------+              |
|                                   |                                         |
|                        +----------v-----------+                             |
|                        |   Zustand Store      | <--- Global Permission      |
|                        | (hot telemetry vs.   |      Queue Banner           |
|                        |  cursor-pulled logs) |                             |
|                        +----------+-----------+                             |
+-----------------------------------|-----------------------------------------+
                                    ^
             Wails Bindings (cmds)  |  kabin:telemetry (max 10Hz on delta)
             + cursor pull          |  kabin:stream (event-driven deltas)
                                    |  kabin:permission (immediate)
                                    v
+-----------------------------------------------------------------------------+
|                              Go Backend (Wails)                             |
|                                                                             |
|  +------------------------+   +--------------------+   +-----------------+  |
|  | internal/orchestrator  |   | internal/store     |   | internal/       |  |
|  | - RunCoordinator (DAG) |-->| - SQLite (WAL)     |   | worktree        |  |
|  | - Overlap Detector     |   | - 5-table Audit DB |   | - GIT_INDEX_FILE|  |
|  +-----------+------------+   +--------------------+   | - %LOCALAPPDATA%|  |
|              |                                         +-----------------+  |
|  +-----------v------------+   +--------------------+                        |
|  | internal/drivers       |-->| internal/acp       |                        |
|  | - CLI & Auth Preflight |   | - JSON-RPC 2.0     |                        |
|  | - Pinned Manifest      |   | - stdio framing    |                        |
|  |   (Phase 2 expansion)  |   | - PermissionBroker |                        |
|  +------------------------+   +---------+----------+                        |
|                                         |                                   |
|                               +---------v----------+                        |
|                               | internal/winproc   |                        |
|                               | - CREATE_SUSPENDED |                        |
|                               | - CREATE_NO_WINDOW |                        |
|                               | - Win Job Objects  |                        |
|                               +---------+----------+                        |
+-----------------------------------------|-----------------------------------+
                                          ^  stdio (NDJSON / JSON-RPC 2.0)
                                          v
+-----------------------------------------------------------------------------+
|                    Local Subscription CLIs & ACP Adapters                   |
|        Phase 1: [gemini --acp]  [claude]   |   Phase 2: [codex] [agy]       |
+-----------------------------------------------------------------------------+
```

### Core Backend Components (`internal/`)

1. **`internal/winproc` (Windows Process & Job Object Sandbox)**
   * Spawns CLI/adapter processes with `CreationFlags: CREATE_NO_WINDOW | CREATE_SUSPENDED` (`0x08000004`) and normalized environment variables (`NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`).
   * Assigns the suspended process to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) before calling `ResumeThread`, guaranteeing no grandchild process (`cmd.exe`, `node.exe`, MCP servers, or shell subprocesses) can escape the Job Object on launch, cancellation, or app exit.

2. **`internal/drivers` (CLI Discovery, Auth Preflight & Adapter Manifest)**
   * **Phase 1:** Probes `gemini` (`--acp` native ACP) and `claude` via `exec.LookPath` and non-ACP auth preflight commands (`5s` timeout) to classify each subscription as `Ready`, `AuthRequired`, `MissingAdapter`, or `NotInstalled`.
   * **Phase 2:** Expands via an embedded `adapters.json` (`//go:embed`) manifest (no remote manifest refresh in v1) for additional CLIs (`codex`, `opencode`, `agy`), installing pinned adapters into `%LOCALAPPDATA%\Kabin\adapters` on explicit user confirmation.

3. **`internal/acp` (ACP Client & Global Permission Broker)**
   * Implements newline-delimited JSON-RPC 2.0 over `stdin`/`stdout` (`initialize`, `session/new`, `session/prompt`, `session/cancel`) using `bufio.Reader.ReadBytes('\n')` (avoiding `bufio.Scanner`'s 64KB token limit).
   * Strips `\r` and routes non-JSON startup banners or framing errors to the diagnostic log stream without crashing the parser.
   * Decouples `stdout` reading from `PermissionBroker` blocking waits using `context.Context` cancellation so `CancelRun` unblocks pending permissions cleanly.
   * Emits `kabin:permission` immediately to the global permission banner. `AllowSession` is scoped strictly per tool class (e.g., `read_file` vs. `shell_exec`). Worktree-scoped auto-approval presets apply **only** to ACP file-write/edit calls whose canonicalized paths (`filepath.EvalSymlinks` + `filepath.Abs`) resolve inside the worker's worktree root, explicitly blocking `.git`, `.gitmodules`, and external symlink targets, and never auto-approving shell commands.

4. **`internal/worktree` (Isolated Parallel Sandboxes)**
   * **Pre-Run Snapshot:** Uses a temporary `GIT_INDEX_FILE` (`git add -A` respecting `.gitignore`, `git write-tree`, `git commit-tree`) pinned to `refs/kabin/base/<run-id>` so both tracked and untracked working-tree files are captured without mutating the user's index/working tree (falling back to `git hash-object`/initial tree if `HEAD` is unborn).
   * **Short-Path Provisioning & Dependency Isolation:** Creates worker worktrees at `%LOCALAPPDATA%\Kabin\wt\<8-char-id>` with `-c core.longpaths=true`. Never shares mutable host `node_modules` via `mklink /J` when workers can execute package-manager or build commands; copies allowlisted config files from `.kabin.json` (`untrackedAllowlist`) and runs isolated per-worktree `npm ci` on demand if tests require dependencies.
   * **Event-Driven Diff Extraction:** Runs `git status --porcelain` and `git diff` post-turn and on ACP file-tool completion (without timer-based polling), with adaptive backoff on `.git/index.lock` or `EBUSY`.
   * **Fan-In Apply & Orphan Cleanup:** Applies selected worker patches using `git apply --check` preflight, `--3way` fallback, and atomic rollback on partial failure. Wraps `git worktree remove --force` in a 5x retry loop (300ms–1s backoff) + `git worktree prune`, and runs startup orphan GC reconciling `%LOCALAPPDATA%\Kabin\wt\*` against active SQLite runs.

5. **`internal/orchestrator` (Fan-Out / Fan-In Coordinator)**
   * Executes a fixed DAG: `Snapshotting -> FanOut (shared or per-worker prompts) -> WaitingWorkers -> OverlapCheck -> ReadyForApply / Done / Cancelled / Failed`.
   * Computes overlapping modified file paths across workers deterministically (`git diff --name-only` intersection) so the Audit Dashboard warns before sequential diff application.

6. **`internal/store` (SQLite Persistence & Segmented Event Dispatch)**
   * Persists 5 tables (`runs`, `agent_sessions`, `audit_events`, `file_diffs`, `permission_decisions`) in `%LOCALAPPDATA%\Kabin\kabin.db` using `modernc.org/sqlite` with `PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=5000`, and `SetMaxOpenConns(1)` to prevent `SQLITE_BUSY`. Scrubs common secret patterns (tokens, keys) before persisting logs/diffs.
   * **Segmented IPC:** Pushes small, fixed-size telemetry (`kabin:telemetry`) coalesced at max 10Hz **only when agent state changes**, emits `kabin:stream` deltas with monotonic sequence IDs, and serves cursor-paginated history via `GetRunAudit(runID, cursor, limit)`.

### Core Frontend Architecture (`frontend/src/`)

1. **`stores/useKabinStore.ts` (Zustand Segmented Store)**
   * Separates hot telemetry (`agentsById`, `pendingPermissions`) from cursor-paginated bulk logs/diffs (`auditEventsByAgent`).
   * Subscribes to Wails `kabin:telemetry`, `kabin:stream`, and `kabin:permission` events and synchronizes `selectedAgentId` across all three views.

2. **`features/office3d/` (Three.js / `@react-three/fiber`)**
   * Renders an isometric low-poly 3D AI Office with one agent workstation per active agent.
   * Uses `frameloop="demand"`, calling `invalidate()` only on `kabin:telemetry` state deltas, camera orbit, or active beacon animations, and sets `frameloop="never"` when the `3D Office` navigation tab or WebView2 window (`document.hidden`) is inactive.

3. **`features/workflow/` (Pipeline Status View)**
   * Renders the fixed `Fan-Out -> Parallel Workers -> Fan-In` execution flow using React Flex/Grid + SVG connectors synchronized to `useKabinStore`.

4. **`features/chat/` & `features/dashboard/`**
   * `features/chat/`: Streaming agent conversation view and per-agent prompt controls.
   * `features/dashboard/`: Virtualized (`@tanstack/react-virtual`) shell/tool audit timeline, overlapping-file warnings, and per-worker unified diff viewer with **Apply** controls.
   * `components/`: Persistent **Global Permission Banner** across all views and **CLI Setup Modal**.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Tauri (Rust + React) Instead of Wails (Go + React)

*   **Pros:** Single Rust toolchain for both desktop shell and process harness; avoids Go-to-Rust IPC if Rust libraries are needed later.
*   **Cons:** Requires managing Rust async/tokio FFI and Cargo build times alongside WebView2/React, whereas Go's standard library (`os/exec`, goroutines, channels) and `modernc.org/sqlite` handle `stdio` ACP orchestration directly without a separate sidecar binary.
*   **Reason for Rejection:** Technical and scope trade-off: Go + Wails provides a single-binary backend with built-in process/channel primitives and pure-Go SQLite, avoiding multi-language IPC complexity in v1.

### Alternative B: Silent Background Auto-Install / Auto-Update of ACP Adapters

*   **Pros:** Zero user clicks on first launch when npm and network access work as expected.
*   **Cons:** Causes non-deterministic version drift, corporate proxy failures, Windows Defender/SmartScreen quarantine delays, and modifies global npm packages.
*   **Reason for Rejection:** Reliability trade-off: replaced with a pinned embedded manifest and explicit user confirmation installing into `%LOCALAPPDATA%\Kabin\adapters` in Phase 2 after the Phase 1 ACP loop is verified.

### Alternative C: Shared Working Directory for Parallel Agents

*   **Pros:** Zero worktree setup overhead; `.env` and `node_modules` are immediately present.
*   **Cons:** Parallel agents overwrite each other's files, corrupt `git diff` attribution in the Audit Dashboard, and create unrecoverable merge states.
*   **Reason for Rejection:** Isolation trade-off: parallel runs require `git worktree` isolation from a pinned snapshot ref so each agent's diffs and shell commands remain attributable.

### Alternative D: Deferring the 3D AI Office to v2

*   **Pros:** Reduces v1 frontend surface area and WebView2 GPU/memory usage.
*   **Cons:** Leaves developers with only text logs/tables when monitoring 2–4 parallel agents, making blocked permission states and multi-agent progress harder to scan at a glance.
*   **Reason for Rejection:** Observability trade-off: spatial status monitoring is a core v1 goal, and its WebView2 cost is bounded by dropping `@xyflow/react`, using low-poly primitives, `frameloop="demand"`, and delta-driven telemetry.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy:** Kabin never collects, stores, or transmits raw API keys; all model authentication stays inside locally logged-in subscription CLIs. Untrusted ACP `session/request_permission` requests default to explicit user approval; worktree-scoped edit presets enforce canonicalized path confinement and never auto-approve shell commands.
*   **Performance & Latency (WebView2 Budget):** `kabin:telemetry` pushes are coalesced at max 10Hz only on state changes; bulk logs/diffs stream incrementally or load via cursor pull; Three.js runs with `frameloop="demand"` (and `frameloop="never"` when hidden); Audit/Shell logs use DOM virtualization (`@tanstack/react-virtual`).
*   **Process Reliability on Windows:** Every spawned CLI/adapter process tree is attached atomically (`CREATE_SUSPENDED`) to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) with `CREATE_NO_WINDOW`, and worktree cleanup uses 5x retry-with-backoff + startup orphan GC to handle Windows Defender `EBUSY` locks.

--------------------------------------------------------------------------------

## Risks & Mitigations

*   **Concurrency & Disk Footprint (Max Parallel Workers):** Default cap of **4 parallel workers** per run to bound RAM, WebView2 rendering, and per-worktree disk usage (`%LOCALAPPDATA%\Kabin\wt\`).
*   **SQLite Growth & Write Contention:** Enforce `SetMaxOpenConns(1)`, `PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=5000`, delta batching for token streams, and cap oversized diff blobs in `file_diffs` (truncating previews above 512KB with full-diff view via `git diff` on demand).
*   **ACP Protocol & CLI Version Drift:** Pin `adapters.json` versions in Phase 2 and quarantine malformed `stdout` framing lines into diagnostic logs instead of crashing active sessions.
*   **Secret Exposure in Worktrees & Logs:** Require explicit `untrackedAllowlist` in `.kabin.json` instead of blanket `.env*` copying, and scrub common secret patterns (API keys, bearer tokens) before SQLite persistence.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Go Core Foundation (`winproc`, `store`, `acp`)
*Checkpoint: `go vet ./internal/winproc/... ./internal/store/... ./internal/acp/...` and `go test ./internal/winproc/... ./internal/store/... ./internal/acp/...` pass.*

1. **`go.mod` (Modify):** Add `github.com/wailsapp/wails/v2` (`v2.9.x`), `golang.org/x/sys` (Windows Job Objects), and `modernc.org/sqlite` (`v1.33.x`).
2. **`internal/winproc/job_windows.go` (Create):** Wrap `CreateJobObjectW`, `SetInformationJobObject` (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), and `AssignProcessToJobObject` with `Close() error`.
3. **`internal/winproc/exec_windows.go` (Create):** Implement `SpawnAttached(ctx, cmd, args, dir, env, job)` using `CREATE_NO_WINDOW | CREATE_SUSPENDED`, assigning to `job`, calling `ResumeThread`, and setting `NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`.
4. **`internal/winproc/exec_test.go` (Create):** Test hidden spawn exit codes and verify child/grandchild process termination when `job.Close()` runs.
5. **`internal/store/schema.sql` (Create):**
   ```sql
   CREATE TABLE IF NOT EXISTS runs (
     id TEXT PRIMARY KEY,
     repo_dir TEXT NOT NULL,
     base_ref TEXT NOT NULL,
     status TEXT NOT NULL,
     created_at INTEGER NOT NULL,
     ended_at INTEGER
   );
   CREATE TABLE IF NOT EXISTS agent_sessions (
     id TEXT PRIMARY KEY,
     run_id TEXT NOT NULL REFERENCES runs(id),
     cli_id TEXT NOT NULL,
     worktree_path TEXT NOT NULL,
     branch_name TEXT NOT NULL,
     status TEXT NOT NULL,
     prompt TEXT NOT NULL,
     created_at INTEGER NOT NULL
   );
   CREATE TABLE IF NOT EXISTS audit_events (
     id INTEGER PRIMARY KEY AUTOINCREMENT,
     run_id TEXT NOT NULL REFERENCES runs(id),
     agent_id TEXT NOT NULL,
     kind TEXT NOT NULL,
     payload_json TEXT NOT NULL,
     created_at INTEGER NOT NULL
   );
   CREATE INDEX IF NOT EXISTS idx_audit_run_id ON audit_events(run_id, id);
   CREATE TABLE IF NOT EXISTS file_diffs (
     id INTEGER PRIMARY KEY AUTOINCREMENT,
     run_id TEXT NOT NULL REFERENCES runs(id),
     agent_id TEXT NOT NULL,
     file_path TEXT NOT NULL,
     status TEXT NOT NULL,
     patch TEXT NOT NULL,
     updated_at INTEGER NOT NULL
   );
   CREATE TABLE IF NOT EXISTS permission_decisions (
     id TEXT PRIMARY KEY,
     run_id TEXT NOT NULL REFERENCES runs(id),
     agent_id TEXT NOT NULL,
     tool_class TEXT NOT NULL,
     target_path TEXT,
     decision TEXT NOT NULL,
     decided_at INTEGER NOT NULL
   );
   ```
6. **`internal/store/sqlite.go` (Create):** Open `%LOCALAPPDATA%\Kabin\kabin.db` with `SetMaxOpenConns(1)`, `PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=5000`, secret-redaction helper, and `GetRunAudit(runID string, cursor int64, limit int) (AuditPage, error)` (`WHERE run_id = ? AND id > ? ORDER BY id ASC LIMIT ?`).
7. **`internal/store/sqlite_test.go` (Create):** Test schema initialization, concurrent goroutine writes under `SetMaxOpenConns(1)`, secret redaction, and cursor pagination ordering.
8. **`internal/acp/types.go` (Create):** Define JSON-RPC 2.0 structs for `initialize`, `session/new`, `session/prompt`, `session/cancel`, `session/update`, and `session/request_permission`.
9. **`internal/acp/permission.go` (Create):** Implement `PermissionBroker` with `AllowOnce`, `AllowSession` (per tool class), `Deny`, `context.Context` unblocking on `CancelRun`, and canonicalized (`filepath.EvalSymlinks` + `filepath.Abs`) worktree-root confinement for edit presets (blocking `.git`, `.gitmodules`, external symlinks).
10. **`internal/acp/client.go` (Create):** Implement `stdio` JSON-RPC client using `bufio.Reader.ReadBytes('\n')`, `\r` stripping, non-JSON `stdout` quarantine, and decoupled `PermissionBroker` dispatch.
11. **`internal/acp/client_test.go` (Create):** Test `\r\n` framing, >64KB JSON lines, non-JSON banner quarantine, permission block + `CancelRun` unblocking, and path traversal denial.

### Phase 2: Orchestration (`drivers`, `worktree`, `orchestrator`)
*Checkpoint: `go vet ./internal/...` and `go test ./internal/...` pass.*

12. **`internal/drivers/discovery.go` (Create):** Phase 1 discovery for `gemini` (`gemini --version`, `gemini --acp`) and `claude` (`claude --version`) with `5s` preflight timeout, returning `[]CLIStatus` (`Ready`, `AuthRequired`, `MissingAdapter`, `NotInstalled`).
13. **`internal/drivers/adapters.json` & `internal/drivers/provisioner.go` (Create):** Phase 2 manifest (`{ "adapters": [{ "id", "binary", "acpArgs", "adapterPkg", "pinnedVersion" }] }`) embedded via `//go:embed`, plus `%LOCALAPPDATA%\Kabin\adapters` `npm install --prefix ... --no-save` installer triggered only on user confirmation.
14. **`internal/drivers/discovery_test.go` (Create):** Test manifest parsing and mock CLI status classification.
15. **`internal/worktree/manager.go` (Create):** Implement `GIT_INDEX_FILE` snapshotting to `refs/kabin/base/<run-id>` (with unborn `HEAD` handling), worktree creation at `%LOCALAPPDATA%\Kabin\wt\<8-char-id>` (`-c core.longpaths=true`), `.kabin.json` `untrackedAllowlist` copy, `5x` retry-backoff (300ms–1s) + `git worktree prune` cleanup, and startup orphan GC.
16. **`internal/worktree/diff.go` (Create):** Implement post-turn/tool-complete `git status --porcelain` and `git diff` extraction with `.git/index.lock` backoff, plus `ApplyWorkerDiff` (`git apply --check`, `--3way` fallback, atomic rollback).
17. **`internal/worktree/manager_test.go` (Create):** Integration tests on a temporary git repository verifying dirty+untracked snapshot, unborn `HEAD`, diff extraction, `ApplyWorkerDiff` conflict check, and cleanup.
18. **`internal/orchestrator/coordinator.go` & `internal/orchestrator/batcher.go` (Create):** Implement `RunCoordinator` state machine (`Snapshotting -> FanOut -> WaitingWorkers -> OverlapCheck -> ReadyForApply -> Done/Cancelled/Failed`), deterministic `git diff --name-only` overlap detection, change-driven coalesced `kabin:telemetry` (max 10Hz), immediate `kabin:permission`, and sequenced `kabin:stream` deltas.
19. **`internal/orchestrator/coordinator_test.go` (Create):** Test Fan-Out -> OverlapCheck -> CancelRun cleanup and delta coalescing with mock ACP clients.

### Phase 3: Wails Bindings, Frontend & Documentation
*Checkpoint: `cd frontend; npm install; npx tsc --noEmit; npm test; npm run build`, then `go build ./...`, `go vet ./...`, and `wails build`.*

20. **`app.go` & `main.go` (Modify):** Wire embedded `frontend/dist` (`//go:embed all:frontend/dist`) in `main.go`. Expose Wails-bound methods in `app.go`:
    * `DiscoverCLIs() ([]drivers.CLIStatus, error)`
    * `InstallAdapter(id string) error`
    * `StartRun(spec orchestrator.RunSpec) (string, error)`
    * `CancelRun(runID string) error`
    * `RespondPermission(reqID string, decision acp.PermissionDecision) error`
    * `GetRunAudit(runID string, cursor int64, limit int) (store.AuditPage, error)`
    * `ApplyWorkerDiff(runID string, agentID string) error`
    * `CleanupWorktrees(runID string) error`
21. **`frontend/package.json` (Modify):** Pin compatible dependencies (`react@^18.3`, `react-dom@^18.3`, `zustand@^5.0`, `three@^0.169`, `@react-three/fiber@^8.17`, `@react-three/drei@^9.114`, `@tanstack/react-virtual@^3.10`) and devDependencies (`vite@^5.4`, `@vitejs/plugin-react@^4.3`, `typescript@^5.6`, `@types/react@^18.3`, `@types/react-dom@^18.3`, `@types/three@^0.169`, `tailwindcss@^3.4`, `postcss`, `autoprefixer`, `vitest`).
22. **`frontend/index.html`, `frontend/vite.config.ts`, `frontend/tsconfig.json`, `frontend/tailwind.config.js`, `frontend/src/main.tsx`, `frontend/src/index.css`, `frontend/src/App.tsx` (Create):** Standard Vite + React 18 + Tailwind v3 scaffold, top-level navigation (`3D Office`, `Pipeline`, `Audit & Chat`), `PermissionBanner`, and `CliSetupModal`. Note `wails build` generates Go bindings into `frontend/wailsjs/`.
23. **`frontend/src/types/kabin.ts` & `frontend/src/stores/useKabinStore.ts` & `frontend/src/stores/useKabinStore.test.ts` (Create):** Define TypeScript interfaces for `kabin:telemetry`, `kabin:stream`, and `kabin:permission`, wire Wails `EventsOn`, manage `selectedAgentId` sync, and add Vitest unit tests for store segmentation and permission queue state.
24. **`frontend/src/components/PermissionBanner.tsx` & `frontend/src/components/CliSetupModal.tsx` (Create):** Global permission approval controls (`AllowOnce`, `AllowSession`, `Deny`) and CLI status / Phase 2 adapter install modal.
25. **`frontend/src/features/office3d/OfficeScene.tsx` & `frontend/src/features/office3d/AgentStation.tsx` (Create):** Low-poly 3D AI Office with `frameloop="demand"`, `invalidate()` triggered only on `kabin:telemetry` deltas / orbit / active beacons, and `frameloop="never"` when tab or `document.hidden` is inactive.
26. **`frontend/src/features/workflow/PipelineView.tsx` & `frontend/src/features/workflow/AgentCard.tsx` (Create):** Flex/Grid + SVG `Fan-Out -> Parallel Workers -> Fan-In` status view.
27. **`frontend/src/features/chat/ChatPanel.tsx` & `frontend/src/features/dashboard/AuditDashboard.tsx` (Create):** Streaming chat panel, virtualized (`@tanstack/react-virtual`) shell/tool audit timeline, overlapping-file warnings, and per-worker unified diff viewer with **Apply** action.
28. **`STRUCTURE.md` & `README.md` (Modify):** Update both files to list `internal/winproc/`, `internal/worktree/`, and all new `frontend/src/` modules, and replace stale `@xyflow/react` references with the v1 Flex/Grid + SVG Pipeline view.

### Verification Plan

*   **Frontend Build & Tests (must run before `go build` for `//go:embed all:frontend/dist`):**
    1. `cd frontend; npm install`
    2. `cd frontend; npx tsc --noEmit`
    3. `cd frontend; npx vitest run`
    4. `cd frontend; npm run build`
*   **Backend Build, Vet & Tests:**
    1. `go vet ./...`
    2. `go test ./internal/...` (covering Job Object child termination, `>64KB` & `\r\n` ACP framing, permission cancel unblocking, path traversal denial, `GIT_INDEX_FILE` dirty+untracked snapshot, `ApplyWorkerDiff` conflict check, and SQLite WAL concurrent writes)
    3. `go build ./...`
    4. `wails build`
*   **Manual E2E Verification (Windows):**
    1. Launch `wails dev` and verify CLI discovery + auth preflight status.
    2. Start a 2-agent parallel Fan-Out on a git repository with uncommitted + untracked changes.
    3. Verify 3D AI Office beacons, global permission banner approval, and Audit Dashboard diffs/shell logs.
    4. Apply a worker diff to the target branch and verify overlap warnings.
    5. Cancel an active run and confirm zero orphaned CLI child processes (e.g., `node.exe`) and zero leftover worktrees.

--------------------------------------------------------------------------------

*Drafted with EGM*
