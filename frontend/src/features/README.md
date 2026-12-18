# Features

## Overview
Groups Kabin's frontend feature modules: agent profile management, multi-turn chat and streaming activity, audit and diff inspection, 3D office visualization, and workflow/demo pipelines.

## Subdirectories & Boundaries
- `agents`: [`./agents/README.md`](./agents/README.md) - Agent profile creation, editing, provider selection, and office room assignment (`AgentProfilesView`, `useAgentProfiles`).
- `chat`: [`./chat/README.md`](./chat/README.md) - Conversation timeline, streaming replies, tool/plan activity, clarifications, attachments, markdown rendering, and draft/history hooks (`ConversationView`, `ChatPanel`, `useChatHistory`).
- [computer-use](./computer-use/) — Desktop control settings, allowed apps, composer hints and task approval controls.
- `dashboard`: [`./dashboard/README.md`](./dashboard/README.md) - Virtualized audit log and paginated file-diff inspection with branch apply (`AuditDashboard`).
- `office3d`: [`./office3d/README.md`](./office3d/README.md) - Two-floor 3D React Three Fiber office scene with 2D fallback, seated workstations, and patrolling robots (`OfficeScene`, `AgentStation`, `OfficePatrol`).
- `workflow`: [`./workflow/README.md`](./workflow/README.md) - React Flow pipeline graphs for multi-agent coding runs and the editorial content demo (`PipelineView`, `ContentPipeline`, `ContentPreview`, `buildCodingGraph`, `useContentDemo`).
