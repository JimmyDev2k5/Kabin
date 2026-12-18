# internal

## Overview
Go backend packages implementing Windows process isolation, ACP JSON-RPC communication, CLI discovery/provisioning, Git worktree sandboxing, parallel run orchestration, SQLite persistence, and the editorial content demo.

## Subdirectories & Boundaries
- [acp](./acp/README.md) — ACP JSON-RPC 2.0 `stdio` client, worktree-confined `PermissionBroker`, prompt options, and access error classification.
- [browseruse](./browseruse/) — Browser sessions and the [Chrome host installer](./browseruse/chromehost/).
- [computeruse](./computeruse/) — Desktop task execution, native controls, helper communication and [packaged diagnostics](./computeruse/probe/).
- [contentdemo](./contentdemo/README.md) — Editorial writing-and-audit demo pipeline with parallel initial handoff and up to 2 revision rounds.
- [drivers](./drivers/README.md) — Embedded `adapters.json` manifest, CLI discovery/preflight probing, pinned npm ACP adapter installation, and Windows CLI lookup/updates.
- [orchestrator](./orchestrator/README.md) — Fan-Out & persistent conversation coordinator, overlap detection, attachment/generated-file limits, and 100ms telemetry batcher.
- [store](./store/README.md) — Single-writer SQLite WAL persistence (projects, conversations, runs, sessions, audit events, diffs, permissions, profiles, snapshots) with secret redaction.
- [winproc](./winproc/README.md) — Windows-only hidden `CREATE_SUSPENDED` process launcher and `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` Job Object management.
- [worktree](./worktree/README.md) — Isolated Git worktree lifecycle, non-intrusive `GIT_INDEX_FILE` snapshot refs, file listing, and diff extraction/application.
