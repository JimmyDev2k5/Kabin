# Comprehension Audit Report: `kabin-control-center.md`

## Paraphrase: FeatureRange (Lines 1–210)

### What this proposes
This document proposes **Kabin**, a Windows desktop application built with Wails (Go backend and React/TypeScript frontend) that orchestrates multiple locally installed, subscription-backed AI coding CLIs in parallel over the Agent Client Protocol (ACP) without requiring raw API keys. To prevent concurrent file collisions, Kabin snapshots uncommitted repository state with `git stash create`, spawns each agent in an isolated short-path `git worktree` under `%LOCALAPPDATA%\Kabin\wt\<8-char-id>`, binds each process tree to a Windows Job Object, and records ACP events and post-turn `git diff` snapshots in SQLite. A segmented Zustand store drives three synchronized frontend views—a fixed `Fan-Out -> Parallel Workers -> Fan-In` Pipeline Status view, a virtualized Audit Dashboard with per-worker diff review and selective apply controls, and a low-poly 3D AI Office—alongside a global permission banner for `session/request_permission` approvals.

### How the existing system works, per this document
The document does not describe an existing Kabin application codebase; instead, it describes the current manual workflow of developers running multiple local AI coding CLIs (such as Gemini CLI and Claude Code) in parallel across separate terminal windows. In that current workflow, there is no unified visibility into agent states or permission prompts, file edits and shell commands are scattered across terminal scrollback, and running multiple agents in the same working directory causes file overwrites and broken git state.

---

## Paraphrase: DetailedRange (Lines 211–272)

### What this proposes
This section proposes a concrete file-by-file implementation plan across Go and React/TypeScript to build Kabin's backend packages (`internal/winproc`, `internal/drivers`, `internal/acp`, `internal/worktree`, `internal/store`, `internal/orchestrator`), wire them into Wails entry points (`go.mod`, `main.go`, `app.go`), and implement the frontend store and views (`frontend/src/`). It also specifies updating `STRUCTURE.md` and defines a verification plan consisting of Go/frontend/Wails builds, `go test ./internal/...` unit and integration tests, static analysis (`go vet`, `tsc --noEmit`), and a manual Windows end-to-end test run.

### How the existing system works, per this document
The Detailed Implementation Plan implies that a baseline Wails v2 repository scaffold already exists—specifically `go.mod`, `main.go`, `app.go`, `frontend/package.json`, `frontend/src/App.tsx`, and `STRUCTURE.md` (all marked `Modify`)—while the `internal/` packages and frontend feature modules do not yet exist (marked `Create`). However, the document does not describe the current contents, existing Wails bindings, or existing frontend layout of those baseline files.

---

## Comprehension Findings

### 1. Ambiguous ACP vs. Headless CLI Protocol Contract for `claude` and Future CLIs
* **Severity:** Major
* **Affected Scope:** Overview (L11), Goals (L29), System Architecture Diagram (L125), `internal/drivers` (L136–137)
* **Discrepancy Description & Rationale:** Line 11 states Kabin connects to "proven ACP-capable CLIs such as Gemini CLI and Claude Code in v1-alpha" over ACP (newline-delimited JSON-RPC 2.0 over `stdio`). While `gemini` is consistently shown with an explicit `--acp` flag (`gemini --acp`), `claude` is written without any flag, and line 136 introduces the term `"ACP/headless CLIs"` without defining what a "headless CLI" is or how `internal/acp` communicates with a CLI that does not natively speak ACP JSON-RPC 2.0. A new team member cannot tell whether `claude` speaks native ACP or requires an adapter/wrapper.

### 2. Ambiguous Fan-Out Input Model (Broadcast Prompt vs. Per-Worker Subtasks)
* **Severity:** Major
* **Affected Scope:** Overview (L14), CUJ 2 (L59–60), `internal/orchestrator` (L151), `features/workflow/` (L168)
* **Discrepancy Description & Rationale:** The document repeatedly describes the fixed `Fan-Out -> Parallel Workers -> Fan-In` pipeline, but never explains how tasks are assigned during Fan-Out. It is unstated whether the user enters a single prompt broadcast identically to all selected agents, assigns distinct prompts/subtasks per worker, or both.

### 3. Unclear Execution & Conflict Semantics for "Apply to Target Branch"
* **Severity:** Major
* **Affected Scope:** CUJ 3 (L67), `internal/orchestrator` (L152), `features/chat/` & `features/dashboard/` (L170)
* **Discrepancy Description & Rationale:** Line 152 mentions "explicit user-selected apply/cherry-pick to the target branch," and line 170 mentions an **Apply to Target Branch** button on per-worker diffs. However, the document does not explain: (a) whether workers create git commits (required for `cherry-pick`) or leave changes uncommitted (implied by `git diff` extraction in L147), (b) what happens if the user's target working tree already has uncommitted changes (explicitly allowed in CUJ 2, L59), or (c) how conflicts are handled if a user applies Worker A's diff and then applies Worker B's diff affecting overlapping files.

### 4. Unspecified Read-Only Synthesizer Agent Lifecycle and Enforcement
* **Severity:** Major
* **Affected Scope:** Goals (L31), CUJ 3 (L67), System Architecture Diagram (L104), `internal/orchestrator` (L151), Detailed Plan #8 (L245)
* **Discrepancy Description & Rationale:** The document references an "optional Read-Only Synthesizer Agent" that summarizes worker outputs and flags overlapping files during Fan-In. It does not state which CLI/model runs the Synthesizer, how the user selects or configures it, what exact inputs it receives (raw diffs, summaries, or audit logs), or how "read-only" is enforced (e.g., auto-denying write/shell `session/request_permission` calls vs. running without a worktree).

### 5. Undefined "Capability Preset" Concept
* **Severity:** Major
* **Affected Scope:** `internal/acp` (L142), Non-Functional Requirements (L205)
* **Discrepancy Description & Rationale:** Line 142 states that `PermissionBroker` blocks until user decision "(or auto-approving if the run's capability preset allows worktree-scoped edits)." "Capability preset" is a project-specific term that is never defined elsewhere in the document—its available preset values, what tool/permission types they cover, and where the user configures them are all unstated.

### 6. Unspecified "Non-ACP Auth Preflight Checks" Mechanism
* **Severity:** Major
* **Affected Scope:** CUJ 1 (L54–55), `internal/drivers` (L136), Detailed Plan #4 (L229)
* **Discrepancy Description & Rationale:** Line 136 states `internal/drivers` runs "non-ACP auth preflight checks to classify each subscription as `Ready`, `AuthRequired`, or `MissingAdapter`." The document does not explain how auth readiness is probed for each CLI (e.g., CLI status subcommands, credential file inspection, or test invocations), leaving an implementation-critical handoff undefined.

### 7. Unstated Configuration Source for Untracked Files (`.env*`)
* **Severity:** Major
* **Affected Scope:** `internal/worktree` (L146)
* **Discrepancy Description & Rationale:** Line 146 states that `internal/worktree` "copies configured untracked files (`.env*`)" into worker worktrees, but the document never specifies where or how these untracked file patterns are configured (e.g., repo-level config file, SQLite app settings, or run-creation UI).

### 8. Undefined Acronym `MCP` and Unlinked Tool `Antigravity`/`agy`
* **Severity:** Major
* **Affected Scope:** Overview (L11), Goals (L30), Open Questions (L47), `internal/winproc` (L133), `internal/drivers` (L137)
* **Discrepancy Description & Rationale:**
  * `MCP` ("nested MCP servers" / "nested MCP/shell subprocesses", L30 & L133) is used without expansion or definition.
  * `Antigravity` / `agy` (L11, L47, L125, L137) is referenced as a target local CLI without any description or link to documentation.

### 9. Inconsistency Between FeatureRange and DetailedRange on `adapters.json` Scope and SQLite Schema
* **Severity:** Major
* **Affected Scope:** System Architecture Diagram (L111–112), `internal/drivers` (L136–137), `internal/store` (L155), Detailed Plan #4 (L229) & #7 (L241)
* **Discrepancy Description & Rationale:**
  * Line 112 labels the pinned `adapters.json` manifest as `Phase 2 expansion`, and lines 29 and 136–137 describe proving 2 CLIs in `v1-alpha` before expanding to `adapters.json`; however, Detailed Plan #4 (L229) includes `adapters.json` and the `%LOCALAPPDATA%\Kabin\adapters` installer in the current implementation plan without clarifying phase boundaries.
  * FeatureRange (L155) lists four SQLite tables (`runs`, `agent_sessions`, `audit_events`, `file_diffs`) with permission decisions inside `audit_events`, whereas DetailedRange #7 (L241) adds a fifth table (`permission_decisions`).

### 10. Omitted `kabin:permission` Event in Architecture Diagram & Ambiguous `frameloop="never"` Trigger
* **Severity:** Nit
* **Affected Scope:** System Architecture Diagram (L96–97), `features/office3d/` (L165), Detailed Plan #10 (L255)
* **Discrepancy Description & Rationale:**
  * The architecture diagram (L96–97) lists `kabin:telemetry` and `kabin:stream` on the backend-to-frontend channel, omitting `kabin:permission` (referenced in L142 and L249).
  * Line 165 states Three.js uses `frameloop="never"` "when the tab is inactive," without clarifying whether "tab" refers to the in-app navigation tab (`3D Office` vs. `Pipeline`/`Audit & Chat`) or browser/WebView2 window visibility (`document.hidden`).

### 11. Assumed Baseline Repository State in DetailedRange & Undefined Footer Acronym `EGM`
* **Severity:** Nit
* **Affected Scope:** Detailed Plan #1, #2, #9, #11 (L215–221, L247–250, L259–261), Footer (L272)
* **Discrepancy Description & Rationale:**
  * Several DetailedRange targets are marked `Modify` (`go.mod`, `main.go`, `app.go`, `frontend/package.json`, `frontend/src/App.tsx`, `STRUCTURE.md`), assuming the reader knows the existing repository scaffold, which is not described in the document.
  * Line 272 ends with `*Drafted with EGM*`, where `EGM` is undefined for a fresh reader.
