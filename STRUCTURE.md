# Kabin — Project Structure Index (AI Context Map)

This file maps the repository layout so AI agents and contributors can locate modules quickly.

## Root (`e:\Kabin`)
- `main.go` — Wails application entry point (`//go:embed all:frontend/dist`).
- `app.go` — Wails App struct, lifecycle hooks, and Go-to-React bindings.
- `go.mod` — Go module definition (`kabin`).
- `wails.json` — Wails build and dev-server configuration.
- `README.md` — Project overview and stack summary.
- `STRUCTURE.md` — This directory map.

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
