# Stage 7: Critic Review Report (`FeatureRange`: Lines 1–210)

* **Target:** `docs/planings/kabin-control-center.md` (`FeatureRange`: Lines 1–210)
* **Reviewers:** `egm-design`, `egm-structural`, `egm-style`

---

## Blockers

### 1. [Blocker] Mutable `node_modules` Directory Junction (`mklink /J`) Breaks Isolation (`egm-design`)
* **Affected Scope:** `internal/worktree` (L146, L205)
* **Finding:** Pointing every worker's `node_modules` via `mklink /J` to the host repo allows any worker running `npm install`, `npx`, postinstall scripts, or cache writes to mutate the host repo and all other active workers simultaneously. The post-turn `package.json` fallback is race-prone because `npm install <pkg>` mutates both `package.json` and shared `node_modules` in one command.
* **Recommendation:** Do not share mutable `node_modules` via `mklink /J` when workers can run package-manager/build commands; either unlink before package-manager runs, use copy-on-write/hardlink isolation (e.g., `pnpm` store / `robocopy`), or use isolated per-worktree `node_modules`.

### 2. [Blocker] Undefined Security Boundary for Worktree-Scoped Auto-Approval (`egm-design`)
* **Affected Scope:** `internal/acp` (`PermissionBroker`, L142, L205)
* **Finding:** Auto-approving "worktree-scoped edits" without path canonicalization or denylists lets an agent traverse `..`, follow junctions (`node_modules`), or edit `.git/hooks/`, `.git/config`, or `package.json` (`scripts.postinstall`) to execute arbitrary code outside the sandbox.
* **Recommendation:** Restrict worktree-scoped auto-approval strictly to ACP file-write/edit calls whose canonicalized paths (`filepath.EvalSymlinks` + `filepath.Abs`) resolve inside the worktree root, explicitly blocking `.git`, `.gitmodules`, and external junction/symlink targets. Never auto-approve shell commands under an edit preset.

---

## Major Findings

### 3. [Major] Missing `Risks & Limits / Risks & Mitigations` Section (`egm-design`, `egm-structural`)
* **Affected Scope:** Following `## Non-Functional Requirements` (L203–209)
* **Finding:** `feature-spec-standard.md` requires an explicit **Risks & Limits / Risks & Mitigations** section covering failure modes, scalability limits (max parallel workers, disk footprint, SQLite growth), and security implications.

### 4. [Major] Alternatives Attribution & Rationale Violations (`egm-design`, `egm-structural`, `egm-style`)
* **Affected Scope:** `## Alternatives Considered` (L175–199)
* **Finding:** All four alternatives start with `"Rejected by author:"` without linking any issue, discussion, or PR (violating the `feature-spec-standard.md` Alternatives Rule). Alternative A cites a personal learning goal rather than strictly technical/scope trade-offs, and Alternative D's rationale ("is a core v1 observability requirement") is circular.

### 5. [Major] `git stash create` Ignores Untracked Files & Unborn `HEAD` (`egm-design`)
* **Affected Scope:** `internal/worktree` (L25, L60, L145)
* **Finding:** `git stash create` skips untracked files, creates an unreferenced dangling commit (vulnerable to `git gc --auto`), and fails on repos with an unborn `HEAD`.
* **Recommendation:** Build the base snapshot using a temporary `GIT_INDEX_FILE` (`git add -A` + `git write-tree` + `git commit-tree`), pin it with `refs/kabin/base/<run-id>`, and handle unborn `HEAD` explicitly.

### 6. [Major] Windows Job Object Assignment Race & `.cmd` Shim Handling (`egm-design`)
* **Affected Scope:** `internal/winproc` (L30, L131–133)
* **Finding:** `cmd.Start()` runs the child before Go calls `AssignProcessToJobObject`, allowing fast-spawning `.cmd` shims or CLIs to spawn escaping grandchild processes. Furthermore, `.cmd` shims still require `cmd.exe /c` under `os/exec`, which can interfere with `stdio` framing.
* **Recommendation:** Spawn suspended (`CREATE_SUSPENDED`) or use `STARTUPINFOEX` with `PROC_THREAD_ATTRIBUTE_JOB_LIST` so the process starts inside the Job Object atomically, and document `.cmd` invocation handling.

### 7. [Major] Unspecified Fan-In `Apply to Target Branch` Conflict Semantics (`egm-design`)
* **Affected Scope:** `internal/orchestrator` & Dashboard (L38, L67, L152, L170)
* **Finding:** Applying Worker A's diff and then Worker B's diff onto a potentially dirty target working tree has no defined preflight, conflict-resolution, or atomic rollback behavior.
* **Recommendation:** Specify `git apply --check`, clean/stashed target preflight or `--3way` fallback, and atomic rollback on partial multi-file failure.

### 8. [Major] ACP `stdio` Buffer Limit, Read-Loop Coupling & `AllowSession` Granularity (`egm-design`)
* **Affected Scope:** `internal/acp` (L140–142)
* **Finding:** `bufio.Scanner` defaults to a 64KB token limit (`ErrTooLong` on large diffs/outputs); blocking on `PermissionBroker` must be decoupled from the `stdout` read loop and cancellable via `context.Context`; and `AllowSession` lacks per-tool-class scoping.
* **Recommendation:** Use `bufio.Reader` (`ReadBytes('\n')`) or multi-MB buffer, decouple `stdout` reading from permission waits, and scope `AllowSession` by tool/action class.

### 9. [Major] `.env*` Secret Exposure & SQLite Write Contention (`egm-design`)
* **Affected Scope:** `internal/worktree` (L146) & `internal/store` (L155)
* **Finding:** Auto-copying `.env*` exposes secrets to workers and plaintext SQLite audit logs; concurrent worker writes to `modernc.org/sqlite` without a serialized writer risk `SQLITE_BUSY`.
* **Recommendation:** Use an explicit per-file allowlist, scrub secrets before SQLite persistence, and enforce `SetMaxOpenConns(1)` + `busy_timeout` + delta batching.

### 10. [Major] Crash Orphan Cleanup for Worktrees (`egm-design`)
* **Affected Scope:** `internal/worktree` (L148)
* **Finding:** If Kabin crashes or is killed, worktrees in `%LOCALAPPDATA%\Kabin\wt\*` and `.git/worktrees/*` remain orphaned on disk.
* **Recommendation:** Reconcile `%LOCALAPPDATA%\Kabin\wt\*` against active SQLite runs on startup and prune orphans.

### 11. [Major] Internal Naming & IPC Inconsistency (`egm-structural`)
* **Affected Scope:** Architecture Diagram (L96–97, L111) vs. `internal/acp` (L142)
* **Finding:** Diagram uses `PermissionQueue` while prose uses `PermissionBroker`; diagram omits `kabin:permission` on the Wails IPC channel.

### 12. [Major] Uncalibrated Claims, Unquantified Performance & Bloated Sentences (`egm-style`)
* **Affected Scope:** Overview (L11), The Problem (L25), Goals (L29, L31, L33), Alternatives (L199), NFRs (L206)
* **Finding:** `gemini`/`claude` are called "proven" without citation; "Conflict-Free Parallel Fan-Out & Safe Fan-In" overstates guarantees; "WebView2 budget" lacks measurable thresholds; L11 (80+ words) and L25 (52 words) are run-on sentences.

---

## Nits

13. **[Nit] 10Hz Telemetry Negates `frameloop="demand"` (`egm-design`):** Trigger `invalidate()` only on actual state deltas or active beacon animations, not every 100ms tick.
14. **[Nit] Windows `core.longpaths=true` (`egm-design`):** Pass `-c core.longpaths=true` on `git` invocations in `internal/worktree`.
15. **[Nit] Style & Terminology Consistency (`egm-style`, `egm-structural`):** Standardize on "3D AI Office" / "agent workstation"; remove vague qualifiers ("lightweight", "cleanly", "blind", "survive"); move `EBUSY` retry details out of CUJ 3 `Then`; standardize bold-label colons (`**Given:**`) and numbered list spacing; clarify `features/chat/` vs. `features/dashboard/` boundary.
