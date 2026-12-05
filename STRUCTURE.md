# Kabin — Project Structure Index (AI Context Map)

This file maps the repository layout so AI agents and contributors can locate modules quickly.

## Root (`e:\Kabin`)
- `main.go` — Wails application entry point.
- `app.go` — Wails App struct, lifecycle hooks, and Go-to-React bindings.
- `go.mod` — Go module definition (`kabin`).
- `wails.json` — Wails build and dev-server configuration.
- `README.md` — Project overview and stack summary.
- `STRUCTURE.md` — This directory map.

## Backend (`internal/`)
- `internal/acp/` — Agent Client Protocol (JSON-RPC 2.0 over stdio) client, session manager, and permission request bridge.
- `internal/drivers/` — Adapter drivers for local subscription CLIs (`claude`, `codex`, `gemini`, `opencode`, `ollama`, etc.) and event normalization.
- `internal/orchestrator/` — Workflow execution engine (sequential, parallel, conditional routing, agent handoffs).
- `internal/store/` — SQLite persistence layer (sessions, messages, tool logs, file diffs, workflow definitions).

## Frontend (`frontend/src/`)
- `frontend/package.json` — Frontend dependencies and Vite/TypeScript scripts.
- `frontend/src/stores/` — Zustand stores (single source of truth syncing 3D Office, Workflow, Chat, and Dashboard).
- `frontend/src/types/` — Shared TypeScript interfaces matching Go/Wails event payloads.
- `frontend/src/components/` — Reusable UI primitives.
- `frontend/src/features/office3d/` — Three.js / `@react-three/fiber` 3D AI Office scene, desks, avatars, and state-driven animations.
- `frontend/src/features/workflow/` — React Flow visual workflow editor and live execution overlay.
- `frontend/src/features/chat/` — Chat stream viewer, markdown/code rendering, and ACP permission approval UI.
- `frontend/src/features/dashboard/` — Per-chat session analytics, file diff summary, and tool/terminal audit timeline.

## Documentation & Planning (`docs/`)
- `docs/planings/` — Brainstorm briefs, RFCs, and implementation plans.
