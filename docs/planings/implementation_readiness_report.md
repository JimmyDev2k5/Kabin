# Stage 9: Implementation Readiness Report (`DetailedRange`: Lines 211–272)

* **Target:** `docs/planings/kabin-control-center.md` (`DetailedRange`: Lines 211–272)
* **Reviewers:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Verdict:** **FAIL (Not Implementation-Ready)**

---

## Blockers

### 1. [Blocker] Missing Phasing & Checkpoints (`egm-implementation-readiness`, `egm-codebase-details`)
* **Affected Scope:** Detailed Implementation Plan (L211–269)
* **Finding:** Eleven flat work items are listed without incremental phases or intermediate buildable/testable checkpoints.
* **Guidance:** Partition into explicit phases (e.g., Phase 1: `winproc` + `store` + `acp`; Phase 2: `drivers` + `worktree` + `orchestrator`; Phase 3: `app.go` bindings + frontend shell/views) with build/test gates per phase.

### 2. [Blocker] Missing Exact File Paths & Mixed `Modify / Create` (`egm-implementation-readiness`, `egm-codebase-details`)
* **Affected Scope:** Items 3–10 (L223–257)
* **Finding:** Items 3–8 and 10 list directory paths rather than exact repository-relative `.go`, `.json`, `.ts`, `.tsx`, and `*_test.go` file paths; Item 9 mixes `Modify` (`frontend/package.json`) with `Create` files.

### 3. [Blocker] Unspecified Wails RPC API & Event Contracts (`egm-implementation-readiness`, `egm-codebase-details`)
* **Affected Scope:** Item 2 (`app.go`, L219–221) & Item 8 (`internal/orchestrator/`, L243–245)
* **Finding:** Missing Go method signatures, request/response structs, error contracts, and exact Go/TypeScript schemas for `kabin:telemetry`, `kabin:stream`, and `kabin:permission`.

### 4. [Blocker] Missing SQLite Schema & Cursor Pagination Contract (`egm-implementation-readiness`, `egm-codebase-details`)
* **Affected Scope:** Item 7 (`internal/store/`, L239–241)
* **Finding:** Missing `CREATE TABLE` DDL (columns, types, PK/FK, indexes), DB path (`%LOCALAPPDATA%\Kabin\kabin.db`), `busy_timeout` pragma, cursor pagination contract, and unresolved 4-vs-5 table inconsistency with L155.

### 5. [Blocker] Unspecified CLI Probe Logic & `adapters.json` Schema (`egm-implementation-readiness`, `egm-codebase-details`)
* **Affected Scope:** Item 4 (`internal/drivers/`, L227–229)
* **Finding:** Missing exact discovery/auth-probe commands, flags, timeouts, and stdout/exit-code classification rules for `gemini` and `claude`, as well as `adapters.json` schema and `%LOCALAPPDATA%\Kabin\adapters` install details.

### 6. [Blocker] Missing Vite/TypeScript Toolchain & Build Order Violation (`//go:embed`) (`egm-codebase-details`)
* **Affected Scope:** Item 9 (L247–250), Verification Plan (L265, L267), `frontend/package.json`
* **Finding:** `frontend/package.json` lacks `vite`, `@vitejs/plugin-react`, `typescript`, `@types/react`, `@types/react-dom`, `@types/three`, and scaffold files (`index.html`, `vite.config.ts`, `tsconfig.json`, `main.tsx`, Tailwind entrypoint). Additionally, Verification Plan runs `go build ./...` *before* `cd frontend; npm run build`, which fails Wails v2 `//go:embed all:frontend/dist` on a clean checkout.

---

## Major Findings

7. **[Major] Incomplete ACP Payload & `PermissionBroker` Semantics (`egm-implementation-readiness`):** Missing JSON-RPC payload fields, `AllowOnce`/`AllowSession`/`Deny` response mapping, and `CancelRun` unblocking behavior.
8. **[Major] Unspecified Worktree Lifecycle & Diff Apply Mechanics (`egm-implementation-readiness`):** Missing worker branch naming, clean-repo `git stash create` fallback, junction unlinking before `git worktree remove --force`, retry/backoff constants, fallback `npm install` trigger, and `git apply` vs. `cherry-pick` conflict handling.
9. **[Major] Unspecified Coordinator State Machine & Synthesizer Invocation (`egm-implementation-readiness`):** Missing `Run` and `Agent` status enums, transition rules, and Synthesizer configuration.
10. **[Major] Unspecified Frontend Store Shape & Component Contracts (`egm-implementation-readiness`):** Missing `useKabinStore` state/actions, `EventsOn` wiring, component props, and `frameloop="demand"` invalidation trigger.
11. **[Major] Missing Specific Test Cases & Frontend Tests (`egm-implementation-readiness`, `egm-codebase-details`):** Verification Plan lacks concrete unit/integration test cases and automated frontend tests.
12. **[Major] Stale `@xyflow/react` References in `README.md` & `STRUCTURE.md` (`egm-codebase-details`, `egm-implementation-readiness`):** Item 11 omits updating `README.md`, `STRUCTURE.md` line 25 (`React Flow`), and all new `internal/` and `frontend/src/` paths.
13. **[Major] Style: Uncalibrated Claim & Defensive Caveat (`egm-style`):** Replace `"proven ACP CLIs"` (L229) with `"ACP-compatible CLIs"` and remove/relocate `"(no @xyflow/react in v1)"` (L249).

---

## Nits

14. **[Nit] Unpinned Dependency Versions & `frontend/wailsjs/` (`egm-codebase-details`, `egm-implementation-readiness`):** Pin compatible React/R3F versions (React 18 + R3F v8 vs. React 19 + R3F v9), Tailwind v3 vs. v4, `go.mod` versions, and document Wails-generated `frontend/wailsjs/`.
15. **[Nit] Style & Verification Readability (`egm-style`):** Remove `"Lightweight"` (L256) and `"explicit"` (L257); change `"temp git repo"` to `"temporary git repository"` (L237); split the run-on Manual E2E bullet (L268) into numbered steps and broaden `"node.exe"` to `"CLI child processes (e.g., node.exe)"`.
