# Kabin

Desktop AI Agent Workspace built with **Wails (Go + React)**.

## Architecture & Planned Stack
- **Desktop Shell & Backend:** Wails (Go)
- **Frontend:** React + TypeScript + Tailwind CSS + Zustand
- **3D AI Office:** Three.js (`@react-three/fiber`, `@react-three/drei`)
- **Visual Workflow:** React Flow (`@xyflow/react`)
- **Local Storage:** SQLite
- **AI Model Harness:** ACP (Agent Client Protocol) & local CLI adapters (BYO-CLI / Subscription-based, no API key required)

## Project Structure
```text
kabin/
├── main.go
├── app.go
├── go.mod
├── wails.json
├── internal/
│   ├── acp/            # ACP Client (JSON-RPC 2.0 over stdio)
│   ├── drivers/        # CLI / Agent adapters (Claude, Codex, Gemini, Ollama...)
│   ├── orchestrator/   # Workflow execution engine
│   └── store/          # Local SQLite persistence
├── frontend/
│   ├── package.json
│   └── src/
│       ├── components/ # Shared UI components
│       ├── stores/     # Zustand global state
│       ├── types/      # Shared TypeScript types
│       └── features/
│           ├── office3d/   # 3D AI Office (Three.js)
│           ├── workflow/   # Visual Workflow editor & live runner
│           ├── chat/       # Chat & permission approval UI
│           └── dashboard/  # Per-chat analytics & audit dashboard
└── docs/
```
