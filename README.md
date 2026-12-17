# Kabin Blueprint

[Build and run on macOS](docs/macos.md) · [Chrome integration](chrome-extension/README.md) · [Computer Use preview](docs/computer-use.md)

## System Overview
Desktop AI Agent Control Center built with **Wails v2 (Go + React)**.

- **Desktop Shell & Backend:** Wails v2 (Go)
- **Frontend:** React 18 + TypeScript + Tailwind CSS v3 + Zustand
- **3D AI Office:** Three.js (`@react-three/fiber` v8, `@react-three/drei` v9)
- **Coding Pipeline:** React Flow (`@xyflow/react`) shows worktree setup, agent branches, overlap status, and the matching Audit & Diffs view.
- **Audit Dashboard:** `@tanstack/react-virtual` + SQLite WAL (`modernc.org/sqlite`)
- **AI Model Harness:** ACP (Agent Client Protocol) over `stdio` + `git worktree` sandboxes (subscription-based, no raw API key required)

### Writing and audit demo

With Antigravity signed in, open **Pipeline → Write & audit** and run **Giới thiệu Kabin**, or edit the topic first. The writer drafts in Vietnamese while the audit agent prepares the checklist. The audit starts once both results arrive. Kabin applies up to two rounds of feedback and shows each version's progress in Pipeline. Open **Preview** to read or copy the result. If the audit still requests changes after the second revision, Preview shows the latest draft and its remaining feedback.

## Local Interface & Invariants
- `[main.go:main]` — Embeds `frontend/dist` (`//go:embed all:frontend/dist`) and launches `wails.Run` binding `NewApp()` with `startup` and `shutdown` lifecycle hooks.
- `[app.go:App]`, `[app.go:NewApp]` — Wails-bound backend facade exposing project, conversation, chat, agent profile, CLI discovery/provisioning, run orchestration, diff/audit, and content demo RPCs (`StartRun`, `CancelRun`, `RespondPermission`, `SendPrompt`, `GetChatHistory`, `ApplyWorkerDiff`, `ApplyConversation`, `CloseConversation`, `DiscoverCLIs`, `InstallAdapter`, `UpdateAgent`, `StartContentDemo`, etc.).
- **Invariants:**
  - `[app.go:App.startup]` — Initializes `SQLiteStore`, `drivers.Manager`, `worktree.Manager` (pruning orphan worktrees not in active store), `orchestrator.Coordinator`, and `contentdemo.Service`; all public `App` methods guard against `nil` uninitialized services.
  - `[app.go:App.SaveAgentProfile]` — Rejects unknown ACP providers not present in `drivers.Manager.FindSpec`.
  - `[app.go:App.GetChatHistory]` — Marks persisted `WaitingWorkers` turns as `"Interrupted"` when `Coordinator.OwnsRun` is false.
- **Side Effects:**
  - `[app.go:wailsEmitter.Emit]` — Emits Wails runtime events (`kabin:telemetry`, `kabin:stream`, `kabin:permission`, `kabin:conversation-title`) to the WebView.
  - `[app.go:App.SelectRepoDirForLanguage]` — Opens a native OS directory picker dialog via `runtime.OpenDirectoryDialog`.
  - `[app.go:App.shutdown]` — Closes `contentdemo.Service`, `orchestrator.Coordinator`, and `store.SQLiteStore`.

## Subdirectories & System Boundaries
- [frontend](./frontend/README.md) — Vite + React 18 + TypeScript desktop UI, Zustand store, 3D Office, React Flow pipeline, chat, audit dashboard, and Wails JS bindings.
- [internal](./internal/README.md) — Go backend subsystems (`acp`, `contentdemo`, `drivers`, `orchestrator`, `store`, `winproc`, `worktree`).

## Global Invariants
- **Worktree & Path Isolation:** Coding agents execute inside isolated Git worktrees under `%LOCALAPPDATA%\Kabin\wt` (`internal/worktree`), with `acp.PermissionBroker` confining file access to the worktree root and rejecting `.git`/`.gitmodules` traversal.
- **Process & Concurrency Bounds:** Child processes on Windows are spawned suspended and attached to `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` Job Objects (`internal/winproc`); parallel Fan-Out runs are capped at 4 workers and idle live ACP sessions at 4 (`internal/orchestrator`).
- **Persistence & Redaction:** `internal/store` enforces single-writer SQLite WAL mode (`SetMaxOpenConns(1)`) and redacts secrets before persisting titles, prompts, audit payloads, diffs, previews, and profiles.

## Global Side Effects
- Persists application state in a local SQLite WAL database (`%LOCALAPPDATA%\Kabin` / user config dir).
- Creates/removes Git worktrees, temporary `GIT_INDEX_FILE` objects, and `refs/kabin/base/<runID>` refs on target repositories.
- Spawns external AI CLI / Node.js / Git / npm subprocesses and installs pinned ACP adapters under `%LOCALAPPDATA%\Kabin\adapters`.

## System Verification
- Run: `go test ./...` (Go backend)
- Run: `npm test` in `frontend/` (Frontend Vitest suite)
