# Goldfish Annotated Review Report

**Status:** resolved
**Target:** `docs/planings/kabin-control-center.md` (`full file`: Lines 1–272)

## Prioritized Findings & AI Suggestions

### [Issue 1] [`egm-design`] - Severity: Blocker
*   **Affected Scope:** [Lines 146, 205](docs/planings/kabin-control-center.md#L146-L205) (`internal/worktree`)
*   **Discrepancy Description:** Pointing every worker's `node_modules` via `mklink /J` to the host repository allows any worker running `npm install`, `npx`, postinstall scripts, or cache writes to mutate the host repo and all other active workers simultaneously.
*   **Rationale:** The post-turn `package.json` fallback is race-prone because `npm install <pkg>` mutates both `package.json` and shared `node_modules` in a single command.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Removing shared mutable `mklink /J` in favor of read-only/isolated per-worktree dependencies (copy-on-write/`robocopy` or `npm ci` on demand, with package-manager commands blocked from mutating host `node_modules`) eliminates cross-worker corruption.
*   **Proposed Edit:**
    *   Location: `### Core Backend Components -> 4. internal/worktree` & `## Detailed Implementation Plan -> internal/worktree`
    *   Change: Replace `mklink /J` shared `node_modules` with isolated per-worktree dependency setup (or `robocopy` / `pnpm` store / on-demand `npm ci` when tests require `node_modules`), never mutating the host repository's `node_modules`.

### [Issue 2] [`egm-design`] - Severity: Blocker
*   **Affected Scope:** [Lines 142, 205](docs/planings/kabin-control-center.md#L142-L205) (`internal/acp` `PermissionBroker`)
*   **Discrepancy Description:** Auto-approving "worktree-scoped edits" has no defined path canonicalization or denylist boundary.
*   **Rationale:** An agent could traverse `..`, follow symlinks/junctions, or edit `.git/hooks/`, `.git/config`, or `package.json` (`scripts.postinstall`) to execute arbitrary code outside the sandbox.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Path canonicalization (`filepath.EvalSymlinks` + `filepath.Abs`) and explicit denylisting of `.git`, `.gitmodules`, and shell commands under edit presets are mandatory security boundaries.
*   **Proposed Edit:**
    *   Location: `### Core Backend Components -> 3. internal/acp` & `## Non-Functional Requirements`
    *   Change: Specify that worktree-scoped auto-approval applies strictly to ACP file-write/edit tool calls whose canonicalized paths resolve inside the worker's worktree root, explicitly denying `.git`, `.gitmodules`, and external symlink targets, and never auto-approving shell commands.

### [Issue 3] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 211–269](docs/planings/kabin-control-center.md#L211-L269) (`## Detailed Implementation Plan`)
*   **Discrepancy Description:** The Detailed Implementation Plan lists 11 flat items without incremental phases or intermediate build/test checkpoints.
*   **Rationale:** Breaking the work into phases that each leave the repo buildable and testable prevents blocked integration.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Partitioning into Phase 1 (Go Foundation: `winproc`, `store`, `acp`), Phase 2 (Orchestration: `drivers`, `worktree`, `orchestrator`), and Phase 3 (Wails Bindings & Frontend: `app.go`, `main.go`, React views) provides clear checkpoints.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan`
    *   Change: Reorganize the implementation list into Phase 1, Phase 2, and Phase 3, each ending with explicit `go test` / build verification commands.

### [Issue 4] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 223–257](docs/planings/kabin-control-center.md#L223-L257) (`## Detailed Implementation Plan`)
*   **Discrepancy Description:** Items 3–8 and 10 specify directories rather than exact `.go`, `.json`, `.ts`, `.tsx`, and `*_test.go` file paths; Item 9 mixes `Modify` and `Create`.
*   **Rationale:** An implementer needs an exact list of files to create or modify.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Enumerating every file path with explicit `(Create)` or `(Modify)` tags removes ambiguity.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan -> Target Files to Create/Modify`
    *   Change: Replace directory-level bullets with explicit repository-relative file paths and single-action `(Create)` or `(Modify)` markers.

### [Issue 5] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 219–221, 243–245](docs/planings/kabin-control-center.md#L219-L245) (`app.go`, `internal/orchestrator`)
*   **Discrepancy Description:** Missing Go method signatures, request/response structs for `app.go` Wails bindings, and TypeScript/JSON schemas for `kabin:telemetry`, `kabin:stream`, and `kabin:permission`.
*   **Rationale:** Without explicit RPC and IPC contracts, backend and frontend implementers cannot integrate without inventing schemas.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Defining exact Go signatures and TypeScript/JSON event payloads directly in the plan resolves all contract ambiguity.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan -> app.go & IPC Contracts`
    *   Change: Add Go method signatures (`DiscoverCLIs() ([]CLIStatus, error)`, `StartRun(spec RunSpec) (string, error)`, `CancelRun(runID string) error`, `RespondPermission(reqID string, decision PermissionDecision) error`, `GetRunAudit(runID string, cursor int64, limit int) (AuditPage, error)`, `ApplyWorkerDiff(runID, agentID string) error`, `CleanupWorktrees(runID string) error`) and payload structs for `kabin:telemetry`, `kabin:stream`, and `kabin:permission`.

### [Issue 6] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 155, 239–241](docs/planings/kabin-control-center.md#L155-L241) (`internal/store`)
*   **Discrepancy Description:** Missing SQLite `CREATE TABLE` DDL, DB file path, `busy_timeout` pragma, cursor pagination contract, and unresolved 4-vs-5 table inconsistency.
*   **Rationale:** Implementers need exact schema definitions and pagination rules to write migrations and queries.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Adding the 5-table `CREATE TABLE` DDL (`runs`, `agent_sessions`, `audit_events`, `file_diffs`, `permission_decisions`), `%LOCALAPPDATA%\Kabin\kabin.db` path, `SetMaxOpenConns(1)` + `PRAGMA busy_timeout=5000`, and cursor pagination (`id > cursor ORDER BY id ASC LIMIT limit`) resolves both the missing schema and the L155 inconsistency.
*   **Proposed Edit:**
    *   Location: `### Core Backend Components -> 6. internal/store` & `## Detailed Implementation Plan -> internal/store`
    *   Change: Align L155 to 5 tables and include the complete SQLite DDL and `GetRunAudit` cursor contract in the Detailed Implementation Plan.

### [Issue 7] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 227–229](docs/planings/kabin-control-center.md#L227-L229) (`internal/drivers`)
*   **Discrepancy Description:** Missing exact CLI discovery/auth-probe commands, flags, timeouts, and exit-code/stdout rules for `gemini` and `claude`, plus `adapters.json` schema.
*   **Rationale:** Implementers must know exact commands and classification rules for `Ready`, `AuthRequired`, and `NotInstalled`.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Defining exact preflight probe commands/timeouts for Phase 1 (`gemini`, `claude`) and gating `adapters.json` + `%LOCALAPPDATA%\Kabin\adapters` to a clear driver manifest schema resolves this.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan -> internal/drivers`
    *   Change: Specify exact `exec.LookPath` + preflight version/auth probe commands (`5s` timeout) and the `adapters.json` JSON schema.

### [Issue 8] [`egm-codebase-details`] - Severity: Blocker
*   **Affected Scope:** [Lines 247–250, 265, 267](docs/planings/kabin-control-center.md#L247-L267) (`frontend/package.json` & Verification Plan)
*   **Discrepancy Description:** `frontend/package.json` is missing Vite/TypeScript toolchain packages (`vite`, `@vitejs/plugin-react`, `typescript`, `@types/react`, `@types/react-dom`, `@types/three`) and scaffold files (`index.html`, `vite.config.ts`, `tsconfig.json`, `main.tsx`). Verification Plan runs `go build ./...` before `cd frontend; npm run build`, failing Wails `//go:embed all:frontend/dist` on a clean checkout.
*   **Rationale:** Both `tsc` and `go build ./...` fail without these dependencies and build ordering.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Adding the full Vite/TS toolchain + config files and reordering `cd frontend; npm run build` before `go build ./...` makes the verification commands executable.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan -> Frontend` & `### Verification Plan`
    *   Change: Add Vite/TypeScript devDependencies and scaffold files with pinned compatible major versions (React 18 + `@react-three/fiber` v8 + Tailwind v3), and run `cd frontend; npm run build` before `go build ./...`.

### [Issue 9] [`egm-design`, `egm-structural`] - Severity: Major
*   **Affected Scope:** [Lines 203–209](docs/planings/kabin-control-center.md#L203-L209) (`## Non-Functional Requirements`)
*   **Discrepancy Description:** Missing dedicated `## Risks & Limits` / `## Risks & Mitigations` section required by `feature-spec-standard.md`.
*   **Rationale:** Failure modes, scalability limits (max parallel workers, disk footprint, SQLite growth), and security boundaries must be documented explicitly.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Adding `## Risks & Mitigations` satisfies the standard and centralizes operational limits.
*   **Proposed Edit:**
    *   Location: After `## Non-Functional Requirements`
    *   Change: Insert `## Risks & Mitigations` covering max parallel workers (default cap 4), worktree disk footprint, SQLite growth/retention, ACP protocol drift, and secret scrubbing.

### [Issue 10] [`egm-design`, `egm-structural`, `egm-style`] - Severity: Major
*   **Affected Scope:** [Lines 175–199](docs/planings/kabin-control-center.md#L175-L199) (`## Alternatives Considered`)
*   **Discrepancy Description:** All four `Reason for Rejection` bullets begin with `"Rejected by author:"` without linked issues/PRs; Alternative A cites personal learning goals and Alternative D is circular.
*   **Rationale:** Violates the Alternatives Rule requiring concrete technical or scope trade-offs without unlinked maintainer/author attribution.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Replacing `"Rejected by author:"` with direct technical/scope trade-offs satisfies `feature-spec-standard.md`.
*   **Proposed Edit:**
    *   Location: `## Alternatives Considered`
    *   Change: Remove `"Rejected by author:"` prefixes and rewrite Alternative A (single-language Go concurrency/SQLite stack without Rust/CGO IPC) and Alternative D (spatial observability of parallel worker states is required in v1 and budgeted via `frameloop="demand"` + low-poly primitives).

### [Issue 11] [`egm-design`] - Severity: Major
*   **Affected Scope:** [Lines 25, 60, 145](docs/planings/kabin-control-center.md#L25-L145) (`internal/worktree` snapshot)
*   **Discrepancy Description:** `git stash create` ignores untracked files, creates dangling commits, and fails on unborn `HEAD`.
*   **Rationale:** New untracked files in the user's repo would be missing from worker worktrees.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Using a temporary `GIT_INDEX_FILE` (`git add -A` + `git write-tree` + `git commit-tree`) pinned to `refs/kabin/base/<run-id>` captures tracked and untracked files cleanly.
*   **Proposed Edit:**
    *   Location: `## The Problem`, `## Goals`, `### Core Backend Components -> 4. internal/worktree`, `## Detailed Implementation Plan -> internal/worktree`
    *   Change: Replace `git stash create` with temporary `GIT_INDEX_FILE` tree snapshotting pinned to `refs/kabin/base/<run-id>`, with explicit unborn-`HEAD` handling.

### [Issue 12] [`egm-design`] - Severity: Major
*   **Affected Scope:** [Lines 30, 131–133](docs/planings/kabin-control-center.md#L30-L133) (`internal/winproc`)
*   **Discrepancy Description:** Standard `cmd.Start()` runs the child before `AssignProcessToJobObject`, creating a race where fast-spawning `.cmd` shims escape the Job Object.
*   **Rationale:** Process trees must start inside the Job Object atomically.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Specifying `CREATE_SUSPENDED` + `AssignProcessToJobObject` + `ResumeThread` (or `PROC_THREAD_ATTRIBUTE_JOB_LIST`) eliminates the race.
*   **Proposed Edit:**
    *   Location: `### Core Backend Components -> 1. internal/winproc` & `## Detailed Implementation Plan -> internal/winproc`
    *   Change: Specify atomic Job Object attachment via `CREATE_SUSPENDED` -> `AssignProcessToJobObject` -> `ResumeThread`.

### [Issue 13] [`egm-design`, `egm-implementation-readiness`] - Severity: Major
*   **Affected Scope:** [Lines 38, 67, 152, 170, 235–237](docs/planings/kabin-control-center.md#L38-L237) (`internal/orchestrator` & `internal/worktree` Fan-In Apply)
*   **Discrepancy Description:** Unspecified conflict-handling and dirty-target semantics for `ApplyWorkerDiff` / **Apply to Target Branch**, plus missing retry constants and orphan worktree GC.
*   **Rationale:** Applying multiple worker diffs sequentially onto a potentially dirty working tree needs deterministic preflight and rollback rules.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Defining `git apply --check` preflight, `--3way` fallback, atomic rollback, `5x` retry (300ms–1s backoff), and startup orphan GC makes worktree management deterministic.
*   **Proposed Edit:**
    *   Location: `### Core Backend Components -> 4. internal/worktree` & `## Detailed Implementation Plan -> internal/worktree`
    *   Change: Specify `git diff` patch extraction, `git apply --check` + `--3way` preflight, startup orphan GC reconciling `%LOCALAPPDATA%\Kabin\wt\*`, and `5x` retry-backoff on `EBUSY`.

### [Issue 14] [`egm-design`, `egm-implementation-readiness`] - Severity: Major
*   **Affected Scope:** [Lines 140–142, 146, 155, 231–233, 239–241](docs/planings/kabin-control-center.md#L140-L241) (`internal/acp` & `internal/store`)
*   **Discrepancy Description:** `bufio.Scanner` 64KB limit, `PermissionBroker` read-loop decoupling and `CancelRun` unblocking, `AllowSession` scoping, `.env*` secret scrubbing, and SQLite single-writer serialization (`SetMaxOpenConns(1)`).
*   **Rationale:** Unaddressed buffer limits and locking cause runtime failures under real agent outputs.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Specifying `bufio.Reader.ReadBytes('\n')`, context-cancellable `PermissionBroker` decoupled from the `stdout` loop, per-tool-class `AllowSession`, secret redaction before SQLite writes, and `SetMaxOpenConns(1)` resolves these reliability gaps.
*   **Proposed Edit:**
    *   Location: `internal/acp`, `internal/worktree`, and `internal/store` in both Technical Plan and Detailed Implementation Plan
    *   Change: Add these exact constraints and error-handling rules.

### [Issue 15] [`egm-structural`, `egm-style`] - Severity: Major
*   **Affected Scope:** [Lines 11, 25, 29, 31, 33, 96–97, 111, 136, 229, 249](docs/planings/kabin-control-center.md#L11-L249)
*   **Discrepancy Description:** Inconsistent `PermissionQueue` vs `PermissionBroker`, omitted `kabin:permission` in diagram, uncalibrated `"proven"`/`"Conflict-Free"` claims, unquantified WebView2 budget, and run-on sentences in Overview/Problem.
*   **Rationale:** Precision and consistency across diagrams and prose prevent misinterpretation.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Standardizing naming, adding `kabin:permission` to the diagram, calibrating claims, and splitting run-on sentences improves clarity.
*   **Proposed Edit:**
    *   Location: `## Overview`, `## The Problem`, `## Goals`, `### System Architecture & Data Flow`, `## Detailed Implementation Plan`
    *   Change: Standardize `PermissionBroker`, add `kabin:permission` to the ASCII diagram, calibrate `"initial target CLIs"`, `"Isolated Parallel Fan-Out & Manual Fan-In"`, and split L11/L25 into concise sentences.

### [Issue 16] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Major
*   **Affected Scope:** [Lines 259–268](docs/planings/kabin-control-center.md#L259-L268) (`STRUCTURE.md`, `README.md`, Verification Plan)
*   **Discrepancy Description:** Verification Plan lacks concrete unit/frontend test assertions, and Item 11 omits updating stale `@xyflow/react` references in `README.md` and `STRUCTURE.md`.
*   **Rationale:** Testable assertions and synchronized repo docs are required for implementation readiness.
*   **AI Suggestion:** PROPOSE FIX
*   **Justification:** Adding concrete Go + Vitest/Zustand test cases and updating Item 11 to include `README.md` and `STRUCTURE.md` closes both gaps.
*   **Proposed Edit:**
    *   Location: `## Detailed Implementation Plan -> Item 11` & `### Verification Plan`
    *   Change: Include `README.md` + full `STRUCTURE.md` update, and enumerate concrete unit/integration test cases and verification order.

### [Issue 17] [`egm-design`, `egm-style`, `egm-structural`] - Severity: Nit
*   **Affected Scope:** [Lines 53–67, 131–171, 237, 256–257, 268](docs/planings/kabin-control-center.md#L53-L268)
*   **Discrepancy Description:** Minor style/formatting nits: `10Hz` telemetry negating `frameloop="demand"` (should `invalidate()` only on state deltas), `-c core.longpaths=true` on git commands, bold-label colons (`**Given**:`), list spacing, `"Lightweight"`, `"temp git repo"`.
*   **Rationale:** Low-risk polish items.
*   **AI Suggestion:** DECLINE
*   **Justification:** Core technical nits (`invalidate()` on delta and `core.longpaths=true`) will be folded into the `office3d`/`worktree` fixes above; purely cosmetic markdown spacing/colon nits are declined to keep diffs focused.
