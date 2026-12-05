# Stage 8: Intermediate Zoom Out Review Report

* **Target:** `docs/planings/kabin-control-center.md`
* **Prior Audit:** `docs/planings/zoom_out_report.md` (Stage 5)
* **Reviewer:** `egm-zoom-out`
* **Overall Assessment:** **Substantially Improved — Minor YAGNI & Scope-Gating Gaps Remain Before Stage 9.**

---

## 1. Audit of Stage 5 Simplifications

| Stage 5 Finding | Status | Notes |
| :--- | :--- | :--- |
| **Part 1 #1 [Blocker]:** Speculative Multi-CLI Adapter Pipeline | **Partially Applied** | `.cmd` shim unwrapping was removed in favor of `os/exec` + Windows Job Objects (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), and v1-alpha now starts with 1–2 proven CLIs (`gemini --acp`, `claude`). However, `adapters.json` + `%LOCALAPPDATA%\Kabin\adapters` provisioning is still bundled into the v1 Detailed Implementation Plan (`internal/drivers/`, `CliSetupModal`). |
| **Part 1 #2 [Major]:** YAGNI `@xyflow/react` for Fixed DAG | **Applied** | Dropped `@xyflow/react` from Non-Goals, `features/workflow/`, and `frontend/package.json`; replaced with React Flex/Grid + SVG connectors. |
| **Part 1 #3 [Major]:** Two-Stage Fan-In Merge & Synthesizer Agent | **Partially Applied** | Automatic 3-way conflict merging was moved to Non-Goals in favor of per-worker diff review and explicit user apply. An "optional Read-Only Synthesizer Agent" remains in Goals, CUJ 3, and `internal/orchestrator`. |
| **Part 1 #4 & Part 2 #1 [Major]:** 10Hz `RunState` Snapshot Batcher | **Applied** | Replaced with segmented IPC: fixed-size `kabin:telemetry`, incremental `kabin:stream` deltas, and cursor-based `GetRunAudit(runID, cursor)`. |
| **Part 1 #5 [Major]:** Triple-View v1 Scope | **Resolved (Decision)** | Alternative D documents the author's decision to keep the 3D AI Office in v1, mitigated by dropping `@xyflow/react`, using `frameloop="demand"` / `"never"`, and restricting 3D to low-poly primitives. |
| **Part 1 #6 & Part 2 #3 [Major/Nit]:** Periodic `git diff` Polling | **Applied** | Replaced with post-turn and tool-completion `git status` / `git diff` with adaptive backoff on `.git/index.lock` / `EBUSY`. |
| **Part 1 #7 [Nit]:** Hardcoded `C:\kabin-wt\` Path | **Applied** | Moved to `%LOCALAPPDATA%\Kabin\wt\<8-char-id>`. |
| **Part 1 #8 [Nit]:** Altitude Drop in Implementation Plan | **Applied** | Detailed Implementation Plan now operates at package/module boundaries rather than helper-function pseudocode. |
| **Part 2 #2 [Major]:** Shared Mutable `node_modules` Junction | **Applied** | Added per-worker cache env isolation (`VITE_CACHE_DIR`, `npm_config_cache`, `TMPDIR`) and fallback per-worktree install on `package.json` / `package-lock.json` edits. |

---

## 2. Remaining Zoom Out Gaps & New Complexity Risks

1. **[Major] Un-Gated `adapters.json` Provisioner & Open Question 1 in v1 Plan**
   * **Affected Scope:** Open Questions (L46), CUJ 1 (L55), `internal/drivers/` (L136–137, L229), `components/CliSetupModal` (L254)
   * **Simplicity Rationale:** Although Goals (L29) state Kabin will prove the end-to-end ACP loop with `gemini --acp` and `claude` first, the Detailed Implementation Plan (L229, L254) still includes the embedded `adapters.json` manifest, `%LOCALAPPDATA%\Kabin\adapters` installer, and `CliSetupModal` in the same v1 deliverable. Additionally, Open Question 1 (L46) leaves open whether to support "an optional user-triggered signed manifest refresh," which would introduce signing/verification infrastructure for speculative future adapters.
   * **Recommendation:** Close Open Question 1 as **No (embedded/deferred)** for v1, and explicitly split `internal/drivers/` into **Phase 1 (v1-alpha: `gemini` + `claude` PATH & auth preflight)** and **Phase 2 (pinned `adapters.json` + `%LOCALAPPDATA%\Kabin\adapters` installer)**.

2. **[Major] YAGNI: Optional Read-Only Synthesizer Agent in v1**
   * **Affected Scope:** Goals (L31), CUJ 3 (L67), `internal/orchestrator` (L105, L151, L245)
   * **Simplicity Rationale:** Even as an optional read-only step, running a Synthesizer Agent in Fan-In requires spawning an extra ACP session, serializing N worker diffs into a prompt, and handling Synthesizer failures/cancellations. Detecting overlapping modified files across worktrees is deterministic in Go (`git diff --name-only` intersection), and the Audit Dashboard already presents per-worker diffs for user selection.
   * **Recommendation:** Defer the LLM Synthesizer Agent to v2; compute overlapping-file warnings deterministically in Go during Fan-In.

3. **[Nit] Unconditional 10Hz Telemetry Ticker vs. Change-Driven Throttled Push**
   * **Affected Scope:** `internal/store` (L156), `features/office3d/` (L165), `internal/orchestrator` (L245)
   * **Simplicity Rationale:** Pushing `kabin:telemetry` on a fixed 10Hz ticker emits IPC payloads and triggers `frameloop="demand"` Three.js re-renders (L165) even when all agents are idle or blocked on permissions.
   * **Recommendation:** Clarify that `kabin:telemetry` is **change-driven and throttled** (coalesced at max 10Hz only when agent state changes), not an unconditional background ticker.

4. **[Nit] Stale `@xyflow/react` References in `README.md` and `STRUCTURE.md`**
   * **Affected Scope:** Detailed Implementation Plan Item 11 (`STRUCTURE.md`, L259–261); `README.md` (L9, L33); `STRUCTURE.md` (L25)
   * **Simplicity Rationale:** Both `README.md` and `STRUCTURE.md` still list React Flow (`@xyflow/react`) for `features/workflow/`. Item 11 should also note updating those stale references when `features/workflow/` is created so repository docs match the simplified architecture.

---

## 3. Readiness Verdict for Stage 9

The architecture is clean, coherent, and free of the major premature optimizations and speculative frameworks flagged in Stage 5. Resolving Findings **#1** (closing Open Question 1 and gating `adapters.json` + installer UI to Phase 2) and **#2** (deferring the optional Synthesizer Agent) will make the v1 scope minimal and ready for Stage 9 Implementation Readiness.
