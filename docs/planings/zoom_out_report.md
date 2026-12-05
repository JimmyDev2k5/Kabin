# Stage 5: Initial Zoom Out Review Report

* **Target:** `docs/planings/kabin-control-center.md`
* **Reviewers:** `egm-zoom-out`, `egm-inventive-catalyst`

---

## Part 1: Zoom Out Review (`egm-zoom-out`)

**Overall Assessment:** **Needs Simplification (Major Revisions Recommended).**
The document defines the root problem and objective clearly, but the proposed v1 architecture bundles multiple high-complexity subsystems simultaneously—many of which violate YAGNI, introduce premature optimizations, or build speculative infrastructure before validating the core ACP orchestration loop.

### Findings

1. **[Blocker] Speculative Multi-CLI Adapter Pipeline Before Proving Core ACP Loop**
   * **Affected Scope:** Open Questions (L45–46), `internal/drivers`, `internal/winproc` `.cmd` shim unwrapping
   * **Rationale:** Designing an embedded `adapters.json` manifest, `npm install --prefix` provisioning pipeline, and auth preflight probe framework across 5 CLIs (`agy`, `claude`, `codex`, `gemini`, `opencode`) in v1 is premature—especially when Open Question 2 notes `agy` ACP support is unverified. Parsing `.cmd`/`.ps1` shims is also brittle across Windows node managers (`nvm-windows`, `fnm`, `volta`, `pnpm`) and largely redundant when processes are already bound to a Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`).
   * **Simpler Alternative:** Prove the end-to-end ACP + worktree loop with 1–2 known ACP-capable CLIs (`claude` / `gemini`) using direct `os/exec` + Job Objects first.

2. **[Major] YAGNI: `@xyflow/react` for a Fixed, Non-Editable DAG**
   * **Affected Scope:** Non-Goals, `features/workflow/`
   * **Rationale:** Non-Goals exclude arbitrary loops, custom nodes, and conditional branching in v1. Pulling in `@xyflow/react` solely to render a static 3-stage `Fan-Out -> N Workers -> Fan-In` layout is unnecessary overhead.
   * **Simpler Alternative:** Render the fixed 3-stage pipeline as a responsive React flex/grid status view; add `@xyflow/react` only when users can author/edit arbitrary DAGs.

3. **[Major] Over-Engineered Two-Stage Fan-In Merge & Synthesizer Agent**
   * **Affected Scope:** CUJ 3, `internal/orchestrator`
   * **Rationale:** Automatically 3-way merging N parallel AI-edited worktrees into an integration worktree and feeding raw git conflict markers to a Synthesizer Agent is high-risk in v1 and frequently produces broken code requiring manual review anyway.
   * **Simpler Alternative:** Keep worker outputs in their isolated worktrees/branches and present per-worker diffs in the Audit Dashboard for user-selected apply/cherry-pick (or sequential handoff).

4. **[Major] Premature Optimization: 10Hz `RunState` Snapshot Batcher & Dual-State Projection**
   * **Affected Scope:** Goals, `internal/store`, `internal/orchestrator/batcher.go`
   * **Rationale:** Emitting full `RunState` snapshots every 100ms increases JSON serialization and React diffing overhead as logs grow, while duplicating state management between SQLite and memory.
   * **Simpler Alternative:** Persist events to SQLite and emit lightweight, event-driven Wails deltas directly when agent events arrive.

5. **[Major] Triple-View v1 Scope (3D AI Office + Workflow + Audit/Chat)**
   * **Affected Scope:** Overview, Alternative D, `features/office3d/`
   * **Rationale:** Building Three.js alongside React Flow and a virtualized Audit Dashboard triples frontend surface area and WebView2 budget risk.
   * **Recommendation:** If 3D is a non-negotiable v1 goal, drop `@xyflow/react` (Finding #2) and keep the 3D scene strictly to minimal primitive geometry.

6. **[Major] Periodic `git diff` Polling Contends with Windows File Locks**
   * **Affected Scope:** `internal/worktree/diff.go`
   * **Rationale:** Periodic `git status --porcelain` and `git diff` inside active worktrees while agents and Windows Defender write files triggers `EBUSY` / `.git/index.lock` contention.
   * **Simpler Alternative:** Run `git status` / `git diff` post-turn (when an agent finishes a prompt/tool batch) and on-demand when selected.

7. **[Nit] Hardcoded `C:\kabin-wt\` Root Path**
   * **Affected Scope:** Goals, `internal/worktree`
   * **Rationale:** Writing directly to `C:\kabin-wt\` assumes `C:\` root write permissions (often blocked in managed Windows environments).
   * **Simpler Alternative:** Default to `%LOCALAPPDATA%\Kabin\wt` (or a short user-configurable base directory).

8. **[Nit] Premature Code-Level Detail in Implementation Plan (Altitude Drop)**
   * **Affected Scope:** Detailed Implementation Plan
   * **Rationale:** Specifying 15+ exact file paths, helper function names, and retry timings before `agy` CLI flags are verified is premature.

---

## Part 2: Inventive Catalyst Review (`egm-inventive-catalyst`)

1. **[Major] False Compromise: 10Hz Full `RunState` Snapshots Over Wails IPC**
   * **Affected Scope:** `internal/store`, `internal/orchestrator/batcher.go`, `useKabinStore.ts`
   * **False Compromise:** Pushing full `RunState` snapshots at 10Hz couples lightweight, fixed-size telemetry (3D beacons, node states) with unboundedly growing payloads (chat streams, shell logs, diffs), causing $O(\text{history})$ serialization/churn on every 100ms tick.
   * **Proposed Resolution (Segmentation + Inversion):** Split hot, fixed-size telemetry state (pushed at 10Hz) from append-only bulk streams (delivered via sequence-numbered incremental delta events or cursor-based pull `GetRunAudit` when the Audit/Chat view is active).
   **Secondary Liabilities:** Requires sequence/cursor tracking between Go and Zustand.

2. **[Major] False Compromise: Shared Mutable `node_modules` Directory Junction (`mklink /J`)**
   * **Affected Scope:** `internal/worktree/manager.go`
   **False Compromise:** Junctioning `node_modules` points all parallel workers to the same mutable host directory; any worker running `npm install` or writing build caches (`node_modules/.vite`, `node_modules/.cache`) mutates shared state and triggers `EBUSY` locks across other workers.
   * **Proposed Resolution (Extraction + Beforehand Cushioning):** Isolate tool/bundler cache directories per worker via environment overrides (`VITE_CACHE_DIR`, `npm_config_cache`, `TMPDIR`), treat junctioned `node_modules` as read-only by default, and fall back to a per-worktree isolated install when `package.json`/`package-lock.json` changes or an install command is detected.

3. **[Nit] False Compromise: Blind Periodic `git diff` Polling**
   * **Affected Scope:** `internal/worktree/diff.go`
   * **Proposed Resolution (Inversion + Dynamics):** Replace periodic polling with event-driven diffing triggered on ACP `session/update` tool-call completion, post-turn boundaries, or debounced filesystem watcher events, with adaptive backoff on `.git/index.lock` or `EBUSY`.
