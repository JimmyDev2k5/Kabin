# Kabin — Project Structure Index (AI Context Map)

This file maps the repository layout so AI agents and contributors can locate modules quickly.

## Root
- `main.go` — Wails application entry point (`//go:embed all:frontend/dist`).
- `app.go` — Wails App struct, lifecycle hooks, and Go-to-React bindings.
- `app_computer_use.go` — Wails methods for Computer Use and Chrome setup.
- `go.mod` — Go module definition (`kabin`).
- `wails.json` — Wails build and dev-server configuration.
- `README.md` — Project overview and stack summary.
- `STRUCTURE.md` — This directory map.

## Computer Use and Browser Use
- [Computer Use](internal/computeruse/) — Task planning, app switching, approval and verification. [Native controls](internal/computeruse/native/) and the [helper client](internal/computeruse/helper/) support macOS and Windows.
- [Computer Use helper](cmd/kabin-computer-use/) — Independent per-user executable shared by Wails dev and production. [Build hooks](cmd/kabin-helper-build/) cache it and sign each host for [peer verification](internal/computeruse/hostauth/).
- [Diagnostics](internal/computeruse/probe/) — Permission checks, desktop round trips and the Chat webview driver. See the [launcher instructions](cmd/kabin-ui-probe/README.md).
- [Browser Use](internal/browseruse/) — Browser sessions and messaging. [Chrome host setup](internal/browseruse/chromehost/) installs and updates the [native messaging host](cmd/kabin-browser-host/).
- [Chrome extension](chrome-extension/) — Browser runtime files. `embed.go` lists packaged files and `build/chrome_host_*.go` embeds the platform executable from `build/bin/`.
- [Computer Use UI](frontend/src/features/computer-use/) — Settings, app permissions, composer hints, approvals, task status and styles.

## Backend (`internal/`)
- `internal/winproc/` — Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) and `CREATE_NO_WINDOW | CREATE_SUSPENDED` process launcher.
- `internal/acp/` — Agent Client Protocol (JSON-RPC 2.0 over `stdio`) client, `bufio.Reader` framing, and `PermissionBroker`.
- `internal/drivers/` — CLI discovery, auth preflight probes, and pinned `adapters.json` manifest installer (`%LOCALAPPDATA%\Kabin\adapters`).
- `internal/worktree/` — `GIT_INDEX_FILE` snapshotting, short-path worktrees (`%LOCALAPPDATA%\Kabin\wt`), diff extraction, and `ApplyWorkerDiff`.
- `internal/orchestrator/` — Fan-Out / OverlapCheck coordinator and change-driven 10Hz telemetry batcher.
- `internal/store/` — SQLite WAL persistence layer (5 tables), secret redaction, and cursor-paginated audit queries.

## Frontend (`frontend/src/`)
- `frontend/package.json` — Frontend dependencies and Vite/TypeScript scripts.
- `frontend/src/App.tsx` — Top-level navigation shell and Wails `EventsOn` wiring.
- `frontend/src/stores/useKabinStore.ts` — Segmented Zustand store synchronizing all three views.
- `frontend/src/types/kabin.ts` — Shared TypeScript interfaces matching Go/Wails payloads.
- `frontend/src/components/` — Global `PermissionBanner` and `CliSetupModal`.
- `frontend/src/features/office3d/` — Three.js / `@react-three/fiber` low-poly 3D AI Office (`frameloop="demand"`).
- `frontend/src/features/workflow/` — DOM-based Flex/Grid + SVG `Fan-Out -> Parallel Workers -> Fan-In` Pipeline Status view.
- `frontend/src/features/chat/` — Streaming agent conversation panel.
- `frontend/src/features/dashboard/` — Virtualized Audit Dashboard, overlapping-file warnings, and per-worker diff **Apply** controls.

## Documentation & Planning (`docs/`)
- `docs/planings/` — Brainstorm briefs, design docs, and EGM review reports.
