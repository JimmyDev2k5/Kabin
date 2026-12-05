# Kabin — Multi-Agent Subscription Control Center

*   **Author:** QUANG221222
*   **Status:** Draft
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

Kabin is a Windows desktop application built with Wails (Go backend and React/TypeScript frontend) for orchestrating multiple local AI coding agents in parallel. Rather than requiring raw API keys, Kabin discovers subscription-backed CLIs already installed on the user's machine (Antigravity/`agy`, Claude Code, Codex, Gemini CLI, and OpenCode), connects to them over the Agent Client Protocol (ACP, newline-delimited JSON-RPC 2.0 over `stdio`), and isolates concurrent repository edits inside per-agent `git worktree` sandboxes.

A single Go coordinator and SQLite event store drive three synchronized frontend views:
1. **Visual Workflow (React Flow):** Fan-out / fan-in task graph across parallel worker agents into a synthesized output.
2. **Audit Dashboard:** Per-chat and global timeline of file diffs, shell commands, exit codes, and ACP permission decisions.
3. **3D AI Office (Three.js / React Three Fiber):** Low-poly spatial telemetry view showing each agent's live state, blocked permission beacons, and completed work.

## The Problem

Developers running multiple AI coding CLIs in parallel across separate terminal windows face three operational failures:
1. **Loss of Visibility:** There is no unified view of which agents are thinking, running shell commands, blocked on interactive permission prompts, or finished.
2. **Untracked Side Effects:** File modifications and shell commands executed across multiple agents are scattered across terminal scrollback, making post-run auditing and diff review slow and error-prone.
3. **Concurrent File Collisions:** Running multiple agents in the same working directory causes concurrent overwrites and broken git state.

Kabin solves this by wrapping local subscription CLIs behind a Go ACP client, isolating each parallel worker in a short-path `git worktree` branched from a snapshot of the current working tree, persisting all ACP events and ground-truth `git diff` snapshots in SQLite, and projecting the unified state into synchronized Workflow, Audit, and 3D Office views.

## Goals

*   **Zero-API-Key Subscription Execution:** Discover locally installed CLIs (`agy`, `claude`, `codex`, `gemini`, `opencode`), verify auth readiness via preflight probes, and provision pinned ACP adapters into `%LOCALAPPDATA%\Kabin\adapters` on explicit user confirmation.
*   **Safe Windows Process Control:** Spawn CLI/adapter processes without flashing console windows (`CREATE_NO_WINDOW`), bypass `.cmd` shim signal loss where possible, and bind every agent process tree to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) so cancellations and app exits leave zero orphaned processes.
*   **Conflict-Free Parallel Fan-Out / Fan-In:** Snapshot uncommitted working-tree changes via `git stash create`, spawn isolated worker worktrees under `C:\kabin-wt\<id>`, and merge/synthesize results through a two-stage integration worktree gate.
*   **Authoritative Audit & Permission Control:** Surface a persistent global queue for ACP `session/request_permission` requests and reconcile ACP tool events with periodic `git status` / `git diff` ground truth in SQLite.
*   **Synchronized 3-View Observability:** Keep `selectedAgentId` and `agentsById` synchronized across React Flow, Audit Dashboard, and the 3D AI Office within WebView2 CPU/GPU limits (10Hz Go-to-React batching, `frameloop="demand"`).

## Non-Goals

*   **Arbitrary Cyclic Workflow Graphs:** No arbitrary loops, custom JavaScript workflow nodes, or conditional branching DSLs in v1 (fixed Fan-Out -> Parallel Workers -> Fan-In Synthesizer DAG only).
*   **Silent Background Adapter Auto-Updates:** No unprompted `npm install -g` or background auto-update daemons.
*   **Full 3D Game Mechanics:** No custom avatar editors, physics engines, walk-around FPS controls, or complex rigged GLTF animations.
*   **Multi-Repo or Remote Execution:** No distributed multi-repo orchestration, SSH/WSL2 remote agents, or automatic GitHub PR creation in v1.
*   **API Billing Estimation:** No dollar cost estimation; rely on CLI-reported metrics, wall-clock duration, and tool-call counts.

## Open Questions

*   **Question 1 (Adapter Manifest Hosting):** Should the pinned `adapters.json` manifest only ship embedded in the Kabin binary (updated with app releases), or also support an optional user-triggered signed manifest refresh?
*   **Question 2 (Antigravity `agy` ACP Capability):** Does the installed `agy` CLI expose native `--acp` / JSON-stream flags, or does it require a thin Go adapter wrapper? (To be verified against local `agy --help` before Phase 1 implementation.)

## Critical User Journeys (CUJs)

### CUJ 1: First-Run CLI Discovery & Adapter Provisioning

*   **Given**: The user launches Kabin on Windows with one or more subscription CLIs installed and logged in.
*   **When**: Kabin scans `PATH` and known install locations, checks auth readiness, and detects a missing ACP adapter.
*   **Then**: Kabin displays the detected subscriptions (`Ready` / `Auth Required`) and offers a one-click checklist to install pinned adapters into `%LOCALAPPDATA%\Kabin\adapters` without modifying global npm packages.

### CUJ 2: Parallel Fan-Out Run with Permission Approval & 3D Observability

*   **Given**: The user opens a git repository (possibly with uncommitted changes) and configures a Fan-Out -> Synthesizer workflow across 2+ agents.
*   **When**: The user starts the run; Go snapshots the dirty state via `git stash create`, creates isolated worktrees under `C:\kabin-wt\<id>`, and spawns the ACP sessions.
*   **Then**: The 3D Office stations reflect live agent states (`Thinking`, `Coding`), any `session/request_permission` triggers an amber beacon in 3D and a global approval banner, and clicking any agent station syncs the Audit Dashboard and React Flow view to that agent's diffs and shell logs.

### CUJ 3: Two-Stage Fan-In Synthesis & Cleanup

*   **Given**: All parallel worker agents have completed their tasks in isolated worktrees.
*   **When**: The run enters the Fan-In stage.
*   **Then**: Go previews deterministic merges into an integration worktree, passes the combined diffs and summaries to the Synthesizer Agent (or user conflict resolver), and cleans up temporary worktrees with retry-and-prune handling on `EBUSY`.

## Technical Plan (Architecture)

### System Architecture & Data Flow

Kabin uses a unidirectional state architecture where Go owns process execution, git worktrees, and SQLite persistence, while React renders three synchronized views from a single Zustand store.

```text
+-----------------------------------------------------------------------------+
|                        React + TypeScript (WebView2)                        |
|                                                                             |
|  +------------------+   +--------------------+   +-----------------------+  |
|  |  3D AI Office    |   |  Visual Workflow   |   |  Chat & Audit         |  |
|  |  (Three.js/R3F)  |   |  (React Flow)      |   |  Dashboard            |  |
|  |  frameloop=demand|   |  Fan-Out / Fan-In  |   |  Diffs / Shell Logs   |  |
|  +--------+---------+   +---------+----------+   +-----------+-----------+  |
|           |                       |                          |              |
|           +-----------------------+--------------------------+              |
|                                   |                                         |
|                        +----------v-----------+                             |
|                        |   Zustand Store      | <--- Global Permission      |
|                        | (selectedAgentId,    |      Queue Banner           |
|                        |  agentsById, runs)   |                             |
|                        +----------+-----------+                             |
+-----------------------------------|-----------------------------------------+
                                    ^
             Wails Bindings (cmds)  |  Wails EventsEmit (10Hz batched)
                                    v
+-----------------------------------------------------------------------------+
|                              Go Backend (Wails)                             |
|                                                                             |
|  +------------------------+   +--------------------+   +-----------------+  |
|  | internal/orchestrator  |   | internal/store     |   | internal/       |  |
|  | - RunCoordinator (DAG) |-->| - SQLite (WAL)     |   | worktree        |  |
|  | - 2-Stage Fan-In Gate  |   | - Event Log & Diffs|   | - stash create  |  |
|  +-----------+------------+   +--------------------+   | - C:\kabin-wt\  |  |
|              |                                         +-----------------+  |
|  +-----------v------------+   +--------------------+                        |
|  | internal/drivers       |-->| internal/acp       |                        |
|  | - CLI & Auth Preflight |   | - JSON-RPC 2.0     |                        |
|  | - adapters.json embed  |   | - stdio framing    |                        |
|  | - %LOCALAPPDATA% inst. |   | - PermissionQueue  |                        |
|  +------------------------+   +---------+----------+                        |
|                                         |                                   |
|                               +---------v----------+                        |
|                               | internal/winproc   |                        |
|                               | - .cmd -> node.exe |                        |
|                               | - CREATE_NO_WINDOW |                        |
|                               | - Win Job Objects  |                        |
|                               +---------+----------+                        |
+-----------------------------------------|-----------------------------------+
                                          ^  stdio (NDJSON / JSON-RPC 2.0)
                                          v
+-----------------------------------------------------------------------------+
|               Local Subscription CLIs & Pinned ACP Adapters                 |
|   [agy]   [claude-code-acp]   [codex-acp]   [gemini --acp]   [opencode]     |
+-----------------------------------------------------------------------------+
```

### Core Backend Components (`internal/`)

1. **`internal/winproc` (Windows Process & Job Object Sandbox)**
   * Resolves `.cmd`/`.ps1` npm shims on Windows to their underlying `node.exe <entry.js>` target when possible.
   * Launches every child process with `CreationFlags: 0x08000000` (`CREATE_NO_WINDOW`) and environment overrides (`NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`).
   * Assigns each spawned process tree to a Windows Job Object configured with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, ensuring cancellations and app shutdowns terminate all nested MCP servers and shell subprocesses.

2. **`internal/drivers` (CLI Discovery, Auth Preflight & Adapter Manifest)**
   * Embeds `adapters.json` (`//go:embed`) mapping each supported CLI (`agy`, `claude`, `codex`, `gemini`, `opencode`) to its binary name, auth probe command, ACP launch args, and pinned adapter npm package/version.
   * Scans `PATH` and standard Windows install paths; runs non-ACP auth preflight checks to classify each subscription as `Ready`, `AuthRequired`, or `MissingAdapter`.
   * On explicit user confirmation, installs missing adapters into `%LOCALAPPDATA%\Kabin\adapters` via `npm install --prefix ... --no-save <pkg>@<version>` without modifying global packages.

3. **`internal/acp` (ACP Client & Global Permission Broker)**
   * Implements newline-delimited JSON-RPC 2.0 over `stdin`/`stdout` (`initialize`, `session/new`, `session/prompt`, `session/cancel`).
   * Sanitizes `stdout` by stripping `\r` and routing any non-JSON startup banners or framing errors to the diagnostic log stream instead of crashing the parser.
   * Routes incoming `session/request_permission` calls into a thread-safe `PermissionBroker` channel, emitting an urgent event to the frontend's persistent global permission banner and blocking the requesting agent until the user selects `AllowOnce`, `AllowSession`, or `Deny` (or auto-approving if the run's capability preset allows worktree-scoped edits).

4. **`internal/worktree` (Isolated Parallel Sandboxes)**
   * **Pre-Run Snapshot:** Runs `git stash create` on the target repo to capture uncommitted changes into a temporary commit hash without mutating the user's working directory (falling back to `HEAD` if clean).
   * **Short-Path Provisioning:** Creates worker worktrees at `C:\kabin-wt\<run-short-id>-<agent-id>` (avoiding Windows 260-char `MAX_PATH` limits), copies configured untracked files (`.env*`), and creates directory junctions (`mklink /J`) for `node_modules` per `.kabin.json`.
   * **Ground-Truth Diff Polling:** Periodically and post-turn runs `git status --porcelain` and `git diff` inside each worktree so the Audit Dashboard catches out-of-band file edits even if an adapter bypasses ACP file-tool hooks.
   * **Safe Cleanup:** Wraps `git worktree remove --force` in a 3–5x retry loop (300ms–1s backoff) for Windows Defender `EBUSY` locks, followed by `git worktree prune`.

5. **`internal/orchestrator` (Fan-Out / Fan-In DAG Engine)**
   * Executes a structured DAG: `Base Snapshot -> Parallel Worker Nodes -> Integration Worktree -> Synthesizer Agent`.
   * During Fan-In, attempts deterministic patch/3-way merge of worker worktrees into an integration worktree, then invokes the Synthesizer Agent with the merged state, worker summaries, and conflict markers (if any) to produce the final unified output.

6. **`internal/store` (SQLite Persistence & 10Hz Event Batcher)**
   * Stores `runs`, `agent_sessions`, `audit_events` (messages, tool calls, shell commands + exit codes, permission decisions), and `file_diffs` in SQLite (`modernc.org/sqlite` with WAL mode).
   * Maintains an in-memory `RunState` projection and flushes batched state snapshots to the Wails frontend at 10Hz (`100ms` ticks), while sending critical permission requests immediately.

### Core Frontend Architecture (`frontend/src/`)

1. **`stores/useKabinStore.ts` (Zustand Single Source of Truth)**
   * Holds `activeRunId`, `selectedAgentId`, `agentsById`, `workflowGraph`, `auditEventsByAgent`, and `pendingPermissions`.
   * Clicking an agent in the 3D Office, a node in React Flow, or a row in the Audit Dashboard updates `selectedAgentId` globally so all three views stay synchronized.
2. **`features/office3d/` (Three.js / `@react-three/fiber`)**
   * Renders an isometric low-poly office diorama with one workstation per active agent in `agentsById`.
   * Uses `frameloop="demand"` (triggered by 10Hz state updates or camera orbit) and `frameloop="never"` when the tab is inactive.
   * Maps operational state to geometry/light: monitor glow (`Coding`/`Streaming`), thought indicator (`Thinking`), amber beacon (`WaitingPermission`), red pulse (`Error`), green badge (`Done`).
3. **`features/workflow/` (`@xyflow/react`)**
   * Displays the Fan-Out -> Parallel Workers -> Fan-In Synthesizer graph with live node status borders and edge data-flow indicators.
4. **`features/chat/` & `features/dashboard/`**
   * Displays agent conversation streams, unified file diffs, and virtualized (`@tanstack/react-virtual`) shell/tool audit timelines per chat and globally.
   * Renders the persistent **Global Permission Banner** across all views whenever `pendingPermissions.length > 0`.

## Alternatives Considered

### Alternative A: Tauri (Rust + React) Instead of Wails (Go + React)

*   **Pros:** Single Rust toolchain for both desktop shell and process harness; avoids Go-to-Rust IPC if Rust libraries are needed later.
*   **Cons:** Requires Rust/Cargo learning curve alongside React and Three.js; slower iteration for author's stated goal of learning Go + React.
*   **Reason for Rejection:** Rejected by author: prioritizes learning Go + React with Wails, and Go's standard library (`os/exec`, goroutines, channels) plus `modernc.org/sqlite` handle `stdio` ACP orchestration directly without a separate sidecar binary.

### Alternative B: Silent Background Auto-Install / Auto-Update of ACP Adapters

*   **Pros:** Zero user clicks on first launch when npm and network access work as expected.
*   **Cons:** Causes non-deterministic version drift, corporate proxy failures, Windows Defender/SmartScreen quarantine delays, and global `npm -g` pollution.
*   **Reason for Rejection:** Rejected by author: replaced with an embedded pinned manifest (`adapters.json`) and explicit one-click user confirmation installing into `%LOCALAPPDATA%\Kabin\adapters`.

### Alternative C: Shared Working Directory for Parallel Agents

*   **Pros:** Zero worktree setup overhead; `.env` and `node_modules` are immediately present.
*   **Cons:** Parallel agents overwrite each other's files, corrupt `git diff` attribution in the Audit Dashboard, and create unrecoverable merge states.
*   **Reason for Rejection:** Rejected by author: parallel runs require `git worktree` isolation from a pre-run `git stash create` snapshot so each agent's diffs and shell commands remain cleanly attributable.

### Alternative D: Deferring the 3D AI Office to v2

*   **Pros:** Reduces v1 frontend scope and WebView2 GPU/memory usage.
*   **Cons:** Removes the primary spatial observability view intended to help users understand how parallel AI agents are operating and what each agent has done.
*   **Reason for Rejection:** Rejected by author: the 3D AI Office is a core v1 observability requirement; WebView2 budget risks are mitigated instead by scoping v1 to a low-poly spatial HUD with `frameloop="demand"` and 10Hz Go-to-React batching.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy:** Kabin never collects, stores, or transmits raw API keys; all model authentication stays inside the user's locally logged-in subscription CLIs. Untrusted ACP `session/request_permission` requests default to explicit user approval unless the user enables worktree-scoped edit auto-approval for a run.
*   **Performance & Latency (WebView2 Budget):** Go-to-React state snapshots are throttled to 10Hz (`100ms` batches); Three.js runs with `frameloop="demand"` (and `frameloop="never"` when hidden); Audit/Shell logs use DOM virtualization (`@tanstack/react-virtual`).
*   **Process Reliability on Windows:** Every spawned CLI/adapter process tree is bound to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) with `CREATE_NO_WINDOW`, and worktree cleanup uses retry-with-backoff + `git worktree prune` to survive Windows Defender `EBUSY` locks.

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `go.mod` (Modify)
*   **Type / Scope**: Go Module Configuration
*   **Proposed Changes**: Add dependencies for Wails v2 (`github.com/wailsapp/wails/v2`), Windows kernel APIs (`golang.org/x/sys/windows`), and pure-Go SQLite (`modernc.org/sqlite`).

#### 2. `main.go` & `app.go` (Modify)
*   **Type / Scope**: Wails Entry Point & Frontend Bindings
*   **Proposed Changes**: Wire embedded frontend assets in `main.go`. In `app.go`, initialize `store.SQLiteStore`, `drivers.Manager`, `orchestrator.Coordinator`, and expose Wails-bound methods: `DiscoverCLIs()`, `InstallAdapter(id)`, `StartRun(spec)`, `CancelRun(runID)`, `RespondPermission(reqID, decision)`, `GetRunAudit(runID)`, and `CleanupWorktrees(runID)`. On `OnShutdown`, close all active Windows Job Objects and SQLite connections.

#### 3. `internal/winproc/job_windows.go`, `internal/winproc/exec_windows.go`, `internal/winproc/exec_test.go` (Create)
*   **Type / Scope**: Windows Process & Job Object Sandbox
*   **Proposed Changes**:
    *   `job_windows.go`: Wrap `CreateJobObjectW`, `SetInformationJobObject` (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), and `AssignProcessToJobObject` behind a `ProcessGroup` handle with `Close() error`.
    *   `exec_windows.go`: Implement `ResolveShim(cmdPath)` to unwrap `.cmd` npm shims into `node.exe <entry.js>` when applicable, and `SpawnHidden(ctx, cmd, args, dir, env)` setting `CREATE_NO_WINDOW` (`0x08000000`), `NO_COLOR=1`, `FORCE_COLOR=0`, `PYTHONIOENCODING=utf-8`, and attaching the process to `ProcessGroup`.
    *   `exec_test.go`: Verify `.cmd` shim resolution, hidden spawn exit codes, and child-tree termination on `ProcessGroup.Close()`.

#### 4. `internal/drivers/adapters.json`, `internal/drivers/discovery.go`, `internal/drivers/provisioner.go`, `internal/drivers/discovery_test.go` (Create)
*   **Type / Scope**: CLI Discovery, Auth Preflight & Adapter Manifest
*   **Proposed Changes**:
    *   `adapters.json`: Embedded (`//go:embed`) manifest defining `id`, `binary`, `authProbeArgs`, `acpArgs`, `adapterPkg`, `pinnedVersion` for `agy`, `claude`, `codex`, `gemini`, and `opencode`.
    *   `discovery.go`: Scan `PATH` and known Windows directories, execute non-ACP auth preflight probes with short timeouts, and return `[]CLIStatus` (`Ready`, `AuthRequired`, `MissingAdapter`, `NotInstalled`).
    *   `provisioner.go`: Install pinned adapters into `%LOCALAPPDATA%\Kabin\adapters` via `npm install --prefix <dir> --no-save <pkg>@<version>` using `winproc.SpawnHidden`, only when invoked by user confirmation.
    *   `discovery_test.go`: Test manifest parsing, status classification, and mock probe outputs.

#### 5. `internal/acp/types.go`, `internal/acp/client.go`, `internal/acp/permission.go`, `internal/acp/client_test.go` (Create)
*   **Type / Scope**: ACP JSON-RPC 2.0 `stdio` Client & Permission Broker
*   **Proposed Changes**:
    *   `types.go`: Define JSON-RPC 2.0 request/response/notification structs for `initialize`, `session/new`, `session/prompt`, `session/cancel`, `session/update`, and `session/request_permission`.
    *   `client.go`: Manage `stdin` writer mutex and `stdout` `bufio.Scanner` loop; strip `\r`, quarantine non-JSON lines into a diagnostic log callback, and correlate pending RPC IDs.
    *   `permission.go`: Implement `PermissionBroker` holding pending `chan PermissionDecision` keyed by request ID, supporting `AllowOnce`, `AllowSession`, `Deny`, and optional worktree-scoped edit auto-approval.
    *   `client_test.go`: Test JSON-RPC framing with `\r\n`, non-JSON banner lines on `stdout`, permission blocking/unblocking, and cancellation.

#### 6. `internal/worktree/manager.go`, `internal/worktree/diff.go`, `internal/worktree/manager_test.go` (Create)
*   **Type / Scope**: Git Worktree Sandbox & Ground-Truth Diff Polling
*   **Proposed Changes**:
    *   `manager.go`: Implement `CreateSnapshotRef(repoDir)` (`git stash create`, fallback to `HEAD`), `ProvisionWorktree(repoDir, ref, shortID)` into `C:\kabin-wt\<shortID>`, `.kabin.json` untracked file copy + `mklink /J` junction for `node_modules`, and `RemoveWorktree(wtPath)` with 5x retry-backoff on `EBUSY` + `git worktree prune`.
    *   `diff.go`: Run `git status --porcelain` and `git diff` inside a worktree to produce structured `FileDiff` records for reconciliation with ACP tool events.
    *   `manager_test.go`: Integration tests on a temporary git repo verifying dirty snapshot preservation, isolated edits, diff extraction, and cleanup.

#### 7. `internal/store/schema.sql`, `internal/store/sqlite.go`, `internal/store/sqlite_test.go` (Create)
*   **Type / Scope**: SQLite Persistence Layer
*   **Proposed Changes**:
    *   `schema.sql`: Define tables `runs`, `agent_sessions`, `audit_events`, `file_diffs`, and `permission_decisions`.
    *   `sqlite.go`: Initialize `modernc.org/sqlite` with `PRAGMA journal_mode=WAL`, and provide typed insert/query methods for runs, per-agent audit timelines, and diff summaries.
    *   `sqlite_test.go`: Verify schema migration, concurrent WAL writes, and audit query ordering.

#### 8. `internal/orchestrator/coordinator.go`, `internal/orchestrator/batcher.go`, `internal/orchestrator/coordinator_test.go` (Create)
*   **Type / Scope**: Fan-Out / Fan-In DAG Runner & 10Hz Event Batcher
*   **Proposed Changes**:
    *   `coordinator.go`: Orchestrate `Run` lifecycle (`Snapshotting -> FanOut -> WaitingWorkers -> IntegrationMerge -> Synthesizing -> Done/Failed/Cancelled`), spawn per-worker `acp.Client` + `worktree`, and execute two-stage Fan-In into an integration worktree before invoking the Synthesizer Agent.
    *   `batcher.go`: Aggregate `RunState` mutations and flush Wails `EventsEmit("kabin:state", snapshot)` every `100ms` (10Hz), while emitting `kabin:permission` immediately.
    *   `coordinator_test.go`: Test Fan-Out -> Fan-In state transitions, cancellation cleanup, and 10Hz batching with mock ACP clients.

#### 9. `frontend/package.json` (Modify) & `frontend/tsconfig.json`, `frontend/vite.config.ts`, `frontend/index.html`, `frontend/src/main.tsx`, `frontend/src/App.tsx` (Create)
*   **Type / Scope**: Frontend App Shell & Dependencies
*   **Proposed Changes**: Add `react`, `react-dom`, `zustand`, `@xyflow/react`, `three`, `@react-three/fiber`, `@react-three/drei`, `@tanstack/react-virtual`, `tailwindcss`, and TypeScript dev dependencies. Build top-level layout with tab switcher (`3D Office`, `Workflow`, `Audit & Chat`), `CliSetupModal` trigger, and persistent `PermissionBanner`.

#### 10. `frontend/src/types/kabin.ts` & `frontend/src/stores/useKabinStore.ts` (Create)
*   **Type / Scope**: Shared Types & Zustand Store
*   **Proposed Changes**: Define TypeScript interfaces matching Go `RunState`, `AgentSession`, `AuditEvent`, `FileDiff`, and `PermissionRequest`. Subscribe to Wails `kabin:state` and `kabin:permission` events and expose `setSelectedAgentId(id)` to synchronize all three views.

#### 11. `frontend/src/components/PermissionBanner.tsx` & `frontend/src/components/CliSetupModal.tsx` (Create)
*   **Type / Scope**: Global Permission Triage & Adapter Provisioning UI
*   **Proposed Changes**: `PermissionBanner` displays queued `session/request_permission` requests across all views with `Allow Once`, `Allow Session`, `Deny`, and jump-to-agent controls. `CliSetupModal` renders `DiscoverCLIs()` status and one-click `InstallAdapter()` actions.

#### 12. `frontend/src/features/office3d/OfficeScene.tsx` & `frontend/src/features/office3d/AgentStation.tsx` (Create)
*   **Type / Scope**: 3D AI Office Spatial Telemetry View
*   **Proposed Changes**: Render isometric low-poly workstations using `@react-three/fiber` with `frameloop="demand"` (and `frameloop="never"` when tab is hidden). Map `agentsById[id].status` to station monitor glow, amber permission beacon, red error pulse, and green completion badge; clicking a station calls `setSelectedAgentId(id)`.

#### 13. `frontend/src/features/workflow/WorkflowCanvas.tsx` & `frontend/src/features/workflow/AgentNode.tsx` (Create)
*   **Type / Scope**: Visual Workflow (React Flow)
*   **Proposed Changes**: Render the Fan-Out -> Parallel Workers -> Fan-In Synthesizer DAG with live status borders and edge activity indicators synchronized to `useKabinStore`.

#### 14. `frontend/src/features/chat/ChatPanel.tsx` & `frontend/src/features/dashboard/AuditDashboard.tsx` (Create)
*   **Type / Scope**: Chat Stream & Per-Chat/Global Audit Dashboard
*   **Proposed Changes**: `ChatPanel` renders streaming agent output and prompts for the selected agent. `AuditDashboard` renders virtualized (`@tanstack/react-virtual`) shell command logs (command, exit code, duration), unified file diffs, and permission decision history.

#### 15. `STRUCTURE.md` (Modify)
*   **Type / Scope**: Project Documentation
*   **Proposed Changes**: Update directory map to include `internal/winproc/` and `internal/worktree/` once created.

### Verification Plan

*   **Compilation / Build:**
    *   Backend Go compile & Windows build check: `go build ./...`
    *   Frontend TypeScript check & Vite bundle: `cd frontend; npm run build`
    *   Full desktop binary build: `wails build`
*   **Unit & Integration Tests:**
    *   Go backend unit & worktree integration suite: `go test ./internal/...` (covering `winproc`, `drivers`, `acp`, `worktree`, `store`, and `orchestrator`).
*   **Static Analysis & Linting:**
    *   Go static check: `go vet ./...`
    *   Frontend typecheck: `cd frontend; npx tsc --noEmit`
*   **Manual E2E Verification (Windows):**
    *   Launch `wails dev`, verify CLI discovery + pinned adapter install into `%LOCALAPPDATA%\Kabin\adapters`, run a 2-agent parallel Fan-Out on a git repo with uncommitted `.env` / tracked edits, verify 3D Office beacons + permission approval + Audit Dashboard diffs, and confirm zero orphaned `node.exe` processes or leftover worktrees after cancellation.

--------------------------------------------------------------------------------

*Drafted with EGM*
