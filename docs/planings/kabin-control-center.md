# Kabin — Multi-Agent Subscription Control Center

*   **Author:** QUANG221222
*   **Status:** Proposed
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

Kabin is a Windows desktop application built with Wails (Go backend and React/TypeScript frontend) for orchestrating multiple local AI coding agents in parallel. Rather than requiring raw API keys, Kabin connects to subscription-backed CLIs already installed on the user's machine (starting with proven ACP-capable CLIs such as Gemini CLI and Claude Code in v1-alpha, then expanding to Codex, OpenCode, and Antigravity/`agy` after flag verification) over the Agent Client Protocol (ACP, newline-delimited JSON-RPC 2.0 over `stdio`), and isolates concurrent repository edits inside per-agent `git worktree` sandboxes.

A single Go coordinator and SQLite event store drive three synchronized frontend views:
1. **Pipeline Status View:** Lightweight React Flex/Grid + SVG view showing the fixed `Fan-Out -> Parallel Workers -> Fan-In` execution stages.
2. **Audit Dashboard:** Per-chat and global timeline of file diffs, shell commands, exit codes, and ACP permission decisions, plus per-worker diff apply controls.
3. **3D AI Office (Three.js / React Three Fiber):** Low-poly spatial telemetry view showing each agent's live state, blocked permission beacons, and completed work.

## The Problem

Developers running multiple AI coding CLIs in parallel across separate terminal windows face three operational failures:
1. **Loss of Visibility:** There is no unified view of which agents are thinking, running shell commands, blocked on interactive permission prompts, or finished.
2. **Untracked Side Effects:** File modifications and shell commands executed across multiple agents are scattered across terminal scrollback, making post-run auditing and diff review slow and error-prone.
3. **Concurrent File Collisions:** Running multiple agents in the same working directory causes concurrent overwrites and broken git state.

Kabin solves this by wrapping local subscription CLIs behind a Go ACP client, isolating each parallel worker in a short-path `git worktree` branched from a snapshot of the current working tree, persisting all ACP events and post-turn `git diff` snapshots in SQLite, and projecting segmented telemetry and incremental streams into synchronized Pipeline, Audit, and 3D Office views.

## Goals

*   **Zero-API-Key Subscription Execution:** Prove end-to-end ACP execution with 1–2 known ACP-capable CLIs (`gemini --acp`, `claude`) first, then expand to a pinned `adapters.json` manifest with explicit one-click provisioning into `%LOCALAPPDATA%\Kabin\adapters`.
*   **Safe Windows Process Control:** Spawn CLI/adapter processes without flashing console windows (`CREATE_NO_WINDOW`) and bind every agent process tree to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) so cancellations and app exits terminate `cmd.exe`, `node.exe`, and nested MCP servers cleanly without brittle `.cmd` shim parsing.
*   **Conflict-Free Parallel Fan-Out & Safe Fan-In:** Snapshot uncommitted working-tree changes via `git stash create`, spawn isolated worker worktrees under `%LOCALAPPDATA%\Kabin\wt\<8-char-id>`, isolate per-worker bundler/npm caches, and present per-worker diffs for user-selected apply (with optional read-only Synthesizer summary).
*   **Authoritative Audit & Permission Control:** Surface a persistent global queue for ACP `session/request_permission` requests and reconcile ACP tool events with event-driven (post-turn / tool-complete) `git status` and `git diff` ground truth in SQLite.
*   **Segmented 3-View Observability:** Keep `selectedAgentId` and `agentsById` synchronized across Pipeline Status, Audit Dashboard, and the 3D AI Office within WebView2 CPU/GPU limits by separating 10Hz fixed-size telemetry from incremental delta streams and using `frameloop="demand"`.

## Non-Goals

*   **Editable / Cyclic Workflow Graphs in v1:** No `@xyflow/react` graph editor, arbitrary loops, custom JavaScript workflow nodes, or conditional branching DSLs in v1 (fixed `Fan-Out -> Parallel Workers -> Fan-In` layout only).
*   **Automated 3-Way AI Conflict Merging:** No blind automatic 3-way merge of conflicting parallel worker branches into the target branch in v1; users review and apply per-worker diffs explicitly.
*   **Silent Background Adapter Auto-Updates:** No unprompted `npm install -g` or background auto-update daemons.
*   **Full 3D Game Mechanics:** No custom avatar editors, physics engines, walk-around FPS controls, or complex rigged GLTF animations.
*   **Multi-Repo or Remote Execution:** No distributed multi-repo orchestration, SSH/WSL2 remote agents, or automatic GitHub PR creation in v1.
*   **API Billing Estimation:** No dollar cost estimation; rely on CLI-reported metrics, wall-clock duration, and tool-call counts.

## Open Questions

*   **Question 1 (Adapter Manifest Hosting):** Should the pinned `adapters.json` manifest (introduced after the initial 2-CLI ACP proof) only ship embedded in the Kabin binary, or also support an optional user-triggered signed manifest refresh?
*   **Question 2 (Antigravity `agy` ACP Capability):** Does the installed `agy` CLI expose native `--acp` / JSON-stream flags, or does it require a thin Go adapter wrapper? (To be verified against local `agy --help` before adding `agy` to the supported CLI list.)

## Critical User Journeys (CUJs)

### CUJ 1: First-Run CLI Discovery & Auth Verification

*   **Given**: The user launches Kabin on Windows with one or more subscription CLIs installed and logged in.
*   **When**: Kabin scans `PATH` and checks auth readiness for supported CLIs.
*   **Then**: Kabin displays the detected subscriptions (`Ready` / `Auth Required` / `Missing Adapter`) and, where an external adapter is needed, offers a one-click checklist to install pinned adapters into `%LOCALAPPDATA%\Kabin\adapters` without modifying global npm packages.

### CUJ 2: Parallel Fan-Out Run with Permission Approval & 3D Observability

*   **Given**: The user opens a git repository (possibly with uncommitted changes) and configures a Fan-Out run across 2+ agents.
*   **When**: The user starts the run; Go snapshots the dirty state via `git stash create`, creates isolated worktrees under `%LOCALAPPDATA%\Kabin\wt\<id>`, and spawns the ACP sessions.
*   **Then**: The 3D Office stations reflect live agent states (`Thinking`, `Coding`) via 10Hz lightweight telemetry, any `session/request_permission` triggers an amber beacon in 3D and a global approval banner, and clicking any agent station syncs the Audit Dashboard and Pipeline view to that agent's incremental diffs and shell logs.

### CUJ 3: Safe Fan-In Review & Cleanup

*   **Given**: All parallel worker agents have completed their tasks in isolated worktrees.
*   **When**: The run enters the Fan-In stage.
*   **Then**: An optional read-only Synthesizer Agent summarizes worker outputs and flags overlapping files, while the Audit Dashboard presents per-worker diffs for the user to selectively apply to the target branch. Temporary worktrees are cleaned up with retry-and-prune handling on `EBUSY`.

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
             Wails Bindings (cmds)  |  kabin:telemetry (10Hz fixed-size)
             + cursor pull          |  kabin:stream (event-driven deltas)
                                    v
+-----------------------------------------------------------------------------+
|                              Go Backend (Wails)                             |
|                                                                             |
|  +------------------------+   +--------------------+   +-----------------+  |
|  | internal/orchestrator  |   | internal/store     |   | internal/       |  |
|  | - RunCoordinator (DAG) |-->| - SQLite (WAL)     |   | worktree        |  |
|  | - Read-Only Synthesizer|   | - Event Log & Diffs|   | - stash create  |  |
|  +-----------+------------+   +--------------------+   | - %LOCALAPPDATA%|  |
|              |                                         +-----------------+  |
|  +-----------v------------+   +--------------------+                        |
|  | internal/drivers       |-->| internal/acp       |                        |
|  | - CLI & Auth Preflight |   | - JSON-RPC 2.0     |                        |
|  | - Pinned Manifest      |   | - stdio framing    |                        |
|  |   (Phase 2 expansion)  |   | - PermissionQueue  |                        |
|  +------------------------+   +---------+----------+                        |
|                                         |                                   |
|                               +---------v----------+                        |
|                               | internal/winproc   |                        |
|                               | - CREATE_NO_WINDOW |                        |
|                               | - Win Job Objects  |                        |
|                               +---------+----------+                        |
+-----------------------------------------|-----------------------------------+
                                          ^  stdio (NDJSON / JSON-RPC 2.0)
                                          v
+-----------------------------------------------------------------------------+
|                    Local Subscription CLIs & ACP Adapters                   |
|        v1-alpha: [gemini --acp]  [claude]   |   Later: [codex] [agy]        |
+-----------------------------------------------------------------------------+
```

### Core Backend Components (`internal/`)

1. **`internal/winproc` (Windows Process & Job Object Sandbox)**
   * Launches CLI/adapter processes directly via `os/exec` with `CreationFlags: 0x08000000` (`CREATE_NO_WINDOW`) and normalized environment variables (`NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`).
   * Assigns every spawned process tree to a Windows Job Object configured with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, so cancellations and app shutdowns terminate `cmd.exe`, `node.exe`, and all nested MCP/shell subprocesses without needing custom `.cmd` shim parsing.

2. **`internal/drivers` (CLI Discovery, Auth Preflight & Adapter Manifest)**
   * Starts in v1-alpha with direct definitions for proven ACP/headless CLIs (`gemini`, `claude`), scanning `PATH` and running non-ACP auth preflight checks to classify each subscription as `Ready`, `AuthRequired`, or `MissingAdapter`.
   * Expands in subsequent iterations via an embedded `adapters.json` (`//go:embed`) manifest for additional CLIs (`codex`, `opencode`, `agy` once verified), installing adapters into `%LOCALAPPDATA%\Kabin\adapters` on explicit user confirmation.

3. **`internal/acp` (ACP Client & Global Permission Broker)**
   * Implements newline-delimited JSON-RPC 2.0 over `stdin`/`stdout` (`initialize`, `session/new`, `session/prompt`, `session/cancel`).
   * Sanitizes `stdout` by stripping `\r` and routing any non-JSON startup banners or framing errors to the diagnostic log stream instead of crashing the parser.
   * Routes incoming `session/request_permission` calls into a thread-safe `PermissionBroker`, emitting an immediate `kabin:permission` event to the frontend's global permission banner and blocking the requesting agent until the user selects `AllowOnce`, `AllowSession`, or `Deny` (or auto-approving if the run's capability preset allows worktree-scoped edits).

4. **`internal/worktree` (Isolated Parallel Sandboxes)**
   * **Pre-Run Snapshot:** Runs `git stash create` on the target repo to capture uncommitted changes into a temporary commit hash without mutating the user's working directory (falling back to `HEAD` if clean).
   * **Short-Path Provisioning & Cache Isolation:** Creates worker worktrees at `%LOCALAPPDATA%\Kabin\wt\<8-char-id>` (avoiding `C:\` root permission assumptions and `MAX_PATH` limits), copies configured untracked files (`.env*`), and creates directory junctions (`mklink /J`) for `node_modules` while isolating bundler/npm caches per worker via env overrides (`VITE_CACHE_DIR`, `npm_config_cache`, `TMPDIR`). If a worker modifies `package.json` or `package-lock.json`, falls back to a per-worktree isolated install.
   * **Event-Driven Diff Extraction:** Runs `git status --porcelain` and `git diff` **post-turn** and on ACP file-tool completion (never blind timer polling), with adaptive backoff on `.git/index.lock` or `EBUSY`.
   * **Safe Cleanup:** Wraps `git worktree remove --force` in a retry loop with backoff for Windows Defender `EBUSY` locks, followed by `git worktree prune`.

5. **`internal/orchestrator` (Fan-Out / Fan-In Coordinator)**
   * Executes a fixed DAG: `Base Snapshot -> Parallel Worker Nodes -> Per-Worker Diff Review (+ optional Read-Only Synthesizer Summary)`.
   * Avoids error-prone automatic 3-way AI merges; instead exposes per-worker diffs and branches for explicit user-selected apply/cherry-pick to the target branch.

6. **`internal/store` (SQLite Persistence & Segmented Event Dispatch)**
   * Stores `runs`, `agent_sessions`, `audit_events` (messages, tool calls, shell commands + exit codes, permission decisions), and `file_diffs` in SQLite (`modernc.org/sqlite` with WAL mode).
   * **Segmented IPC:** Pushes small, fixed-size telemetry snapshots (`kabin:telemetry`: `agentId`, `status`, `activeTool`, `hasPendingPermission`) at 10Hz, while delivering chat tokens and audit logs as sequence-numbered incremental deltas (`kabin:stream`) or cursor-based pulls (`GetRunAudit(runID, cursor)`).

### Core Frontend Architecture (`frontend/src/`)

1. **`stores/useKabinStore.ts` (Zustand Segmented Store)**
   * Separates hot telemetry (`agentsById`, `pendingPermissions`) from cursor-paginated bulk logs/diffs (`auditEventsByAgent`).
   * Clicking an agent in the 3D Office, Pipeline Status view, or Audit Dashboard updates `selectedAgentId` globally so all three views stay synchronized.
2. **`features/office3d/` (Three.js / `@react-three/fiber`)**
   * Renders an isometric low-poly office diorama with one primitive workstation per active agent in `agentsById`.
   * Uses `frameloop="demand"` (triggered by telemetry updates or camera orbit) and `frameloop="never"` when the tab is inactive.
   * Maps operational state to geometry/light: monitor glow (`Coding`/`Streaming`), thought indicator (`Thinking`), amber beacon (`WaitingPermission`), red pulse (`Error`), green badge (`Done`).
3. **`features/workflow/` (Pipeline Status View)**
   * Renders the fixed `Fan-Out -> Parallel Workers -> Fan-In` execution flow using lightweight React Flex/Grid + SVG connectors synchronized to `useKabinStore` (deferring `@xyflow/react` until user-editable DAGs are introduced).
4. **`features/chat/` & `features/dashboard/`**
   * Displays streaming agent output, per-worker unified file diffs with explicit **Apply to Target Branch** actions, and virtualized (`@tanstack/react-virtual`) shell/tool audit timelines.
   * Renders the persistent **Global Permission Banner** across all views whenever `pendingPermissions.length > 0`.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Tauri (Rust + React) Instead of Wails (Go + React)

*   **Pros:** Single Rust toolchain for both desktop shell and process harness; avoids Go-to-Rust IPC if Rust libraries are needed later.
*   **Cons:** Requires Rust/Cargo learning curve alongside React and Three.js; slower iteration for author's stated goal of learning Go + React.
*   **Reason for Rejection:** Rejected by author: prioritizes learning Go + React with Wails, and Go's standard library (`os/exec`, goroutines, channels) plus `modernc.org/sqlite` handle `stdio` ACP orchestration directly without a separate sidecar binary.

### Alternative B: Silent Background Auto-Install / Auto-Update of ACP Adapters

*   **Pros:** Zero user clicks on first launch when npm and network access work as expected.
*   **Cons:** Causes non-deterministic version drift, corporate proxy failures, Windows Defender/SmartScreen quarantine delays, and global `npm -g` pollution.
*   **Reason for Rejection:** Rejected by author: replaced with an embedded pinned manifest and explicit one-click user confirmation installing into `%LOCALAPPDATA%\Kabin\adapters` after the initial 2-CLI ACP loop is proven.

### Alternative C: Shared Working Directory for Parallel Agents

*   **Pros:** Zero worktree setup overhead; `.env` and `node_modules` are immediately present.
*   **Cons:** Parallel agents overwrite each other's files, corrupt `git diff` attribution in the Audit Dashboard, and create unrecoverable merge states.
*   **Reason for Rejection:** Rejected by author: parallel runs require `git worktree` isolation from a pre-run `git stash create` snapshot so each agent's diffs and shell commands remain cleanly attributable.

### Alternative D: Deferring the 3D AI Office to v2

*   **Pros:** Reduces v1 frontend scope and WebView2 GPU/memory usage.
*   **Cons:** Removes the primary spatial observability view intended to help users understand how parallel AI agents are operating and what each agent has done.
*   **Reason for Rejection:** Rejected by author: the 3D AI Office is a core v1 observability requirement; WebView2 budget risks are mitigated instead by scoping v1 to a low-poly spatial HUD with `frameloop="demand"`, segmented 10Hz telemetry, and dropping `@xyflow/react` in favor of a lightweight Flex/Grid pipeline view.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy:** Kabin never collects, stores, or transmits raw API keys; all model authentication stays inside the user's locally logged-in subscription CLIs. Untrusted ACP `session/request_permission` requests default to explicit user approval unless the user enables worktree-scoped edit auto-approval for a run.
*   **Performance & Latency (WebView2 Budget):** Only fixed-size telemetry pushes at 10Hz (`kabin:telemetry`); bulk chat/audit logs stream incrementally or load via cursor pull; Three.js runs with `frameloop="demand"` (and `frameloop="never"` when hidden); Audit/Shell logs use DOM virtualization (`@tanstack/react-virtual`).
*   **Process Reliability on Windows:** Every spawned CLI/adapter process tree is bound to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) with `CREATE_NO_WINDOW`, and worktree cleanup uses retry-with-backoff + `git worktree prune` to survive Windows Defender `EBUSY` locks.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `go.mod` (Modify)
*   **Type / Scope**: Go Module Configuration
*   **Proposed Changes**: Add dependencies for Wails v2 (`github.com/wailsapp/wails/v2`), Windows kernel APIs (`golang.org/x/sys/windows`), and pure-Go SQLite (`modernc.org/sqlite`).

#### 2. `main.go` & `app.go` (Modify)
*   **Type / Scope**: Wails Entry Point & Frontend Bindings
*   **Proposed Changes**: Wire embedded frontend assets in `main.go`. In `app.go`, initialize the SQLite store, CLI driver manager, and run coordinator, and expose Wails-bound commands for CLI discovery, adapter provisioning, run lifecycle (`StartRun`, `CancelRun`), permission responses, cursor-based audit queries, per-worker diff application, and worktree cleanup. Close all active Windows Job Objects and SQLite handles on `OnShutdown`.

#### 3. `internal/winproc/` (Create)
*   **Type / Scope**: Windows Process & Job Object Sandbox
*   **Proposed Changes**: Implement Windows Job Object creation/assignment (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), hidden process spawning (`CREATE_NO_WINDOW`, `NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`), and unit tests verifying full child-tree termination on Job Object close.

#### 4. `internal/drivers/` (Create)
*   **Type / Scope**: CLI Discovery, Auth Preflight & Adapter Provisioner
*   **Proposed Changes**: Implement PATH scanning and non-ACP auth preflight checks starting with proven ACP CLIs (`gemini`, `claude`), plus an embedded manifest (`adapters.json`) and `%LOCALAPPDATA%\Kabin\adapters` one-click installer for subsequent CLI expansion, with unit tests against mock probe outputs.

#### 5. `internal/acp/` (Create)
*   **Type / Scope**: ACP JSON-RPC 2.0 `stdio` Client & Permission Broker
*   **Proposed Changes**: Implement newline-delimited JSON-RPC 2.0 client (`initialize`, `session/new`, `session/prompt`, `session/cancel`, `session/update`, `session/request_permission`), `\r` stripping and non-JSON `stdout` quarantine, thread-safe permission blocking/unblocking, and framing/cancellation unit tests.

#### 6. `internal/worktree/` (Create)
*   **Type / Scope**: Git Worktree Sandbox & Event-Driven Diffs
*   **Proposed Changes**: Implement pre-run `git stash create` snapshotting, short-path worktree provisioning under `%LOCALAPPDATA%\Kabin\wt\`, per-worker cache env isolation (`VITE_CACHE_DIR`, `npm_config_cache`, `TMPDIR`) with fallback install on `package.json` edits, post-turn/tool-complete `git status` + `git diff` extraction with lock backoff, retry-and-prune cleanup, and integration tests on a temp git repo.

#### 7. `internal/store/` (Create)
*   **Type / Scope**: SQLite Persistence Layer
*   **Proposed Changes**: Define SQLite WAL schema (`runs`, `agent_sessions`, `audit_events`, `file_diffs`, `permission_decisions`) and cursor-paginated query methods with concurrent write tests.

#### 8. `internal/orchestrator/` (Create)
*   **Type / Scope**: Fan-Out / Fan-In Coordinator & Segmented Event Dispatcher
*   **Proposed Changes**: Implement the `Base Snapshot -> Parallel Workers -> Per-Worker Diff Review (+ optional Read-Only Synthesizer)` lifecycle, 10Hz fixed-size `kabin:telemetry` emitter, sequence-numbered `kabin:stream` delta emitter, and mock-ACP orchestrator tests.

#### 9. `frontend/package.json`, `frontend/src/App.tsx`, `frontend/src/stores/useKabinStore.ts`, `frontend/src/types/kabin.ts` (Modify / Create)
*   **Type / Scope**: Frontend Shell & Segmented Zustand Store
*   **Proposed Changes**: Install `react`, `react-dom`, `zustand`, `three`, `@react-three/fiber`, `@react-three/drei`, `@tanstack/react-virtual`, and `tailwindcss` (no `@xyflow/react` in v1). Build top-level tab layout (`3D Office`, `Pipeline`, `Audit & Chat`), segmented store subscriptions (`kabin:telemetry`, `kabin:stream`, `kabin:permission`), and shared `selectedAgentId` synchronization.

#### 10. `frontend/src/components/` & `frontend/src/features/` (Create)
*   **Type / Scope**: Synchronized Views & Permission UI
*   **Proposed Changes**:
    *   `components/`: Global `PermissionBanner` and `CliSetupModal`.
    *   `features/office3d/`: Low-poly isometric diorama with `frameloop="demand"` (and `"never"` when hidden) and state-driven beacons/lights.
    *   `features/workflow/`: Lightweight Flex/Grid + SVG `Fan-Out -> Parallel Workers -> Fan-In` status view.
    *   `features/chat/` & `features/dashboard/`: Streaming chat panel, virtualized shell/tool audit timeline, and per-worker unified diff viewer with explicit **Apply** action.

#### 11. `STRUCTURE.md` (Modify)
*   **Type / Scope**: Project Documentation
*   **Proposed Changes**: Update directory map to include `internal/winproc/` and `internal/worktree/` when created.

### Verification Plan

*   **Compilation / Build:** `go build ./...`, `cd frontend; npm run build`, and `wails build`
*   **Unit & Integration Tests:** `go test ./internal/...` (covering `winproc`, `drivers`, `acp`, `worktree`, `store`, and `orchestrator`)
*   **Static Analysis & Linting:** `go vet ./...` and `cd frontend; npx tsc --noEmit`
*   **Manual E2E Verification (Windows):** Launch `wails dev`, verify CLI discovery + auth preflight, run a 2-agent parallel Fan-Out on a git repo with uncommitted changes, verify 3D Office beacons + global permission approval + Audit Dashboard diffs + selective diff apply, and confirm zero orphaned `node.exe` processes or leftover worktrees after cancellation.

--------------------------------------------------------------------------------

*Drafted with EGM*
