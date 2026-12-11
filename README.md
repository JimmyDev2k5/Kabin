# Kabin

Desktop AI Agent Control Center built with **Wails (Go + React)**.

## Architecture & Stack
- **Desktop Shell & Backend:** Wails v2 (Go)
- **Frontend:** React 18 + TypeScript + Tailwind CSS v3 + Zustand
- **3D AI Office:** Three.js (`@react-three/fiber` v8, `@react-three/drei` v9)
- **Coding Pipeline:** React Flow (`@xyflow/react`) shows worktree setup, agent branches, overlap status, and the matching Audit & Diffs view.
- **Audit Dashboard:** `@tanstack/react-virtual` + SQLite WAL (`modernc.org/sqlite`)
- **AI Model Harness:** ACP (Agent Client Protocol) over `stdio` + `git worktree` sandboxes (subscription-based, no raw API key required)

## Writing and audit demo

With Antigravity signed in, open **Pipeline → Write & audit** and run **Giới thiệu Kabin**, or edit the topic first. The writer drafts in Vietnamese while the audit agent prepares the checklist. The audit starts once both results arrive. Kabin applies up to two rounds of feedback and shows each version's progress in Pipeline. Open **Preview** to read or copy the result. If the audit still requests changes after the second revision, Preview shows the latest draft and its remaining feedback.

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
│           ├── workflow/   # React Flow coding pipeline
│           ├── chat/       # Streaming chat panel
│           └── dashboard/  # Virtualized Audit Dashboard & diff apply
└── docs/
    └── planings/
```
