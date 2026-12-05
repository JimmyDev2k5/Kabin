# Kabin

Desktop AI Agent Control Center built with **Wails (Go + React)**.

## Architecture & Stack
- **Desktop Shell & Backend:** Wails v2 (Go)
- **Frontend:** React 18 + TypeScript + Tailwind CSS v3 + Zustand
- **3D AI Office:** Three.js (`@react-three/fiber` v8, `@react-three/drei` v9)
- **Pipeline View:** DOM-based Flex/Grid + SVG (`Fan-Out -> Parallel Workers -> Fan-In`)
- **Audit Dashboard:** `@tanstack/react-virtual` + SQLite WAL (`modernc.org/sqlite`)
- **AI Model Harness:** ACP (Agent Client Protocol) over `stdio` + `git worktree` sandboxes (subscription-based, no raw API key required)

## Project Structure
```text
kabin/
├── main.go
├── app.go
├── go.mod
├── wails.json
├── internal/
│   ├── winproc/        # Windows Job Objects & hidden process launcher
│   ├── acp/            # ACP Client (JSON-RPC 2.0 over stdio) & PermissionBroker
│   ├── drivers/        # CLI discovery, auth preflight & pinned adapters.json
│   ├── worktree/       # GIT_INDEX_FILE snapshots, short-path worktrees & diff apply
│   ├── orchestrator/   # Fan-Out / OverlapCheck coordinator & 10Hz batcher
│   └── store/          # Local SQLite WAL persistence (5 tables)
├── frontend/
│   ├── package.json
│   └── src/
│       ├── components/ # PermissionBanner, CliSetupModal
│       ├── stores/     # Segmented Zustand store
│       ├── types/      # Shared TypeScript types
│       └── features/
│           ├── office3d/   # 3D AI Office (Three.js / R3F)
│           ├── workflow/   # Pipeline Status view (Flex/Grid + SVG)
│           ├── chat/       # Streaming chat panel
│           └── dashboard/  # Virtualized Audit Dashboard & diff apply
└── docs/
    └── planings/
```
