# Kabin — Multi-Agent Subscription Control Center

* **Author:** QUANG221222
* **Date:** 2026-12-05

## Overview

Kabin is a Windows desktop application built with Wails (Go backend and React/TypeScript frontend) that orchestrates multiple local AI coding agents running in parallel. Instead of requiring raw API keys, Kabin discovers subscription-backed CLIs already installed on the user's machine (such as Antigravity/`agy`, Claude Code, Codex, Gemini CLI, and OpenCode), connects to them over the Agent Client Protocol (ACP, JSON-RPC 2.0 over `stdio`), and isolates concurrent edits using `git worktree`.

The interface synchronizes three views from a single Go/SQLite state store:
1. **Visual Workflow (React Flow):** Fan-out / fan-in task orchestration across parallel agents into a unified output.
2. **Audit Dashboard:** Per-chat and global tracking of file diffs, shell commands, and ACP permission approvals.
3. **3D AI Office (Three.js / React Three Fiber):** A spatial observability view showing what each agent is currently doing, whether it is blocked on a permission prompt, and what it has produced.

## Analysis

### Key Architectural Risks & Failure Modes

1. **Windows Process & `stdio` Fragility:**
   - Globally installed Node CLIs on Windows run through `.cmd`/`.ps1` shims. Spawning them via `os/exec` can flash console windows, intercept kill signals, and leave orphaned `node.exe` or MCP child processes.
   - CLIs or adapters may write UTF-8 BOMs, `\r\n`, ANSI escape sequences, or startup banners to `stdout`, breaking strict JSON-RPC framing, or hang indefinitely if an expired subscription token triggers an interactive TTY login prompt.
   - *Mitigation:* Parse `.cmd` shims to invoke `node.exe <entry.js>` directly where applicable, set `CreationFlags: 0x08000000` (`CREATE_NO_WINDOW`), and bind every spawned agent tree to a Windows Job Object (`golang.org/x/sys/windows` with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) so canceling a run or exiting Kabin terminates all child processes. Strip/quarantine non-JSON `stdout` lines and run a non-ACP auth preflight probe before starting sessions.

2. **ACP Adapter Auto-Provisioning & Capability Asymmetry:**
   - Silently auto-installing or updating adapters (`npm install -g` / `npx`) on startup causes version drift, corporate proxy failures, and Windows Defender delays.
   - Furthermore, native ACP CLIs (e.g., Gemini CLI `--acp`) and wrapped adapters vary in whether they route all file edits and shell commands through `session/request_permission`.
   - *Mitigation (Dual-Source Truth + Embedded Manifest):* Embed a pinned `adapters.json` (`//go:embed`) listing verified package versions. When an adapter is missing, prompt the user for one-click install into `%LOCALAPPDATA%\Kabin\adapters` via `npm install --prefix "%LOCALAPPDATA%\Kabin\adapters" --no-save <pkg>@<version>` with `CREATE_NO_WINDOW`. Pair ACP intent events (`session/update`, `session/request_permission`) with ground-truth `git status` / `git diff` polling inside each agent's worktree to catch out-of-band file changes.

3. **Git Worktree & Fan-In Hazards on Windows:**
   - Deep worktree paths hit Windows 260-character `MAX_PATH` limits; Windows Defender locks cause `EBUSY` errors during `git worktree remove`; untracked files (`.env`, local configs, `node_modules`) are missing in fresh worktrees; and `git worktree add` ignores uncommitted changes in the user's working tree.
   - *Mitigation:* Run `git stash create` before fan-out to capture uncommitted working-tree state into a temporary commit hash without altering the user's working directory, then run `git worktree add --detach C:\kabin-wt\<8-char-id> <hash>`. Support `.kabin.json` rules to copy `.env*` files and create directory junctions (`mklink /J`) for `node_modules`. Wrap `git worktree remove --force` in a 3–5x retry loop (300ms–1s backoff) followed by `git worktree prune`. Treat fan-in as a two-stage gate (deterministic merge preview into an integration worktree, followed by a Synthesizer Agent or user diff resolution).

4. **WebView2 Rendering & Permission Deadlocks:**
   - Running a 60fps Three.js loop alongside React Flow and high-frequency token streams in one WebView2 process risks CPU/GPU saturation. Meanwhile, parallel agents blocking on `session/request_permission` while the user is in another tab will stall fan-out invisibly.
   - *Mitigation:* Keep canonical state and event logs in Go/SQLite and batch UI updates to React at 10Hz (`100ms` intervals). Use `@react-three/fiber` `frameloop="demand"` (switching to `frameloop="never"` when the 3D Office tab is inactive), virtualize Audit/Shell log lists with `@tanstack/react-virtual`, and surface a persistent global permission queue across all three views.

### Inventive Contradiction Resolutions

* **Mandatory 3D Office vs. WebView2 Performance & Scope:** Treat the 3D Office as a live spatial telemetry HUD rather than a decorative game. Encode operational state directly into low-poly station geometry/light (monitor glow for active stream, amber beacon for blocked permission, red pulse for shell error, green for worktree ready) and link clicks directly to the Audit Dashboard and Workflow node.
* **Zero-Config Adapter Discovery vs. Security & Reproducibility:** Use an embedded manifest + one-click preflight provisioning checklist rather than silent background auto-updates.

## Goals vs. Non-Goals

* **In-Scope Goals (v1):**
  * Windows-first Wails (Go + React) desktop app with SQLite local event/audit persistence.
  * CLI discovery + auth preflight for local subscription CLIs (`agy`/Antigravity, `claude`, `codex`, `gemini`, `opencode`) + pinned adapter provisioning.
  * ACP `stdio` client supporting `initialize`, `session/new`, `session/prompt`, `session/update`, and `session/request_permission` with a global permission queue.
  * `git worktree` sandboxing for parallel fan-out runs from a snapshot ref, plus two-stage fan-in synthesis.
  * Three synchronized views backed by one Zustand store: fixed Fan-Out/Fan-In React Flow view, Per-chat & Global Audit Dashboard (diffs + shell logs + permissions), and a low-poly 3D AI Office (`@react-three/fiber`).
* **Out-of-Scope Non-Goals (Deferred Post-v1):**
  * Arbitrary cyclic workflow loops, custom JS workflow nodes, or conditional branching DSLs.
  * Background auto-updating adapter daemon, plugin marketplace, or remote SSH/WSL2 execution.
  * Custom 3D avatar creators, physics engines, walk-around FPS controls, or complex rigged GLTF animations.
  * Multi-repo distributed orchestration or automatic GitHub PR creation.
  * Raw API key billing/cost estimation (rely on CLI-reported metrics, duration, and tool-call counts instead).

## Alternatives Weighed

* **Tauri (Rust + React) instead of Wails (Go + React):** Rejected by author to prioritize learning Go + React with Wails; Go's `os/exec`, goroutines, and SQLite drivers fit the process-orchestration workload directly without needing a separate sidecar binary.
* **Silent Background Adapter Auto-Install:** Rejected in favor of a pinned manifest + explicit preflight confirmation to prevent non-deterministic upstream breakage and Windows Defender/proxy failures.
* **Shared Working Directory for Parallel Agents:** Rejected in favor of `git worktree` isolation to prevent concurrent file overwrites and race conditions.
* **Deferring 3D Office to v2:** Rejected by author because visual observability of AI activity and output in a 3D office is a core product requirement; scoped to a lightweight low-poly spatial HUD to fit v1 WebView2 budgets.

## Key Decisions & Staging for Next Steps

1. **Phase 0 — Wails + Windows Process & SQLite Foundation:** Set up Wails v2 dependencies, Windows Job Object + `CREATE_NO_WINDOW` process spawner, and SQLite append-only event store.
2. **Phase 1 — CLI Discovery, Adapter Manifest & ACP Client:** Implement preflight auth probing, manifest-pinned adapter provisioning, and the JSON-RPC 2.0 `stdio` ACP client.
3. **Phase 2 — Git Worktree Sandbox & Audit Dashboard:** Implement snapshot refs, short-path worktrees, dual-source diff/shell reconciliation, and the Audit Dashboard UI.
4. **Phase 3 — Fan-Out / Fan-In Orchestrator & React Flow:** Implement the Go DAG runner and live React Flow synchronization.
5. **Phase 4 — 3D AI Office (Three.js / R3F):** Build the low-poly spatial HUD synced to `agentsById` with adaptive frameloop throttling.
