# Store

## Overview
SQLite WAL-mode persistence layer for Kabin (`internal/store`). It embeds `schema.sql`, manages forward schema migrations, redacts secrets on write, and provides typed query/command methods on `SQLiteStore` for projects, conversations, runs, agent sessions, audit events, file diffs, permission decisions, chat history/previews, generated file previews, agent profiles, and content demo snapshots.

## Interface
- Lifecycle & redaction: `DefaultDBPath` (`[sqlite.go:DefaultDBPath]`), `Open` (`[sqlite.go:Open]`), `(*SQLiteStore).Close` (`[sqlite.go:SQLiteStore.Close]`), `RedactSecrets` (`[sqlite.go:RedactSecrets]`), `RedactAuditPayload` (`[sqlite.go:RedactAuditPayload]`)
- Core store types: `SQLiteStore` (`[sqlite.go:SQLiteStore]`), `ProjectRecord` (`[sqlite.go:ProjectRecord]`), `ConversationRecord` (`[sqlite.go:ConversationRecord]`), `RunRecord` (`[sqlite.go:RunRecord]`), `AgentSessionRecord` (`[sqlite.go:AgentSessionRecord]`), `AuditEvent` (`[sqlite.go:AuditEvent]`), `AuditPage` (`[sqlite.go:AuditPage]`), `FileDiffRecord` (`[sqlite.go:FileDiffRecord]`), `FileDiffEntry` (`[sqlite.go:FileDiffEntry]`), `FileDiffPage` (`[sqlite.go:FileDiffPage]`), `PermissionDecisionRecord` (`[sqlite.go:PermissionDecisionRecord]`)
- Chat & clarification types: `ChatReply` (`[chat.go:ChatReply]`), `ChatTool` (`[chat.go:ChatTool]`), `ChatPlanStep` (`[chat.go:ChatPlanStep]`), `ChatTurn` (`[chat.go:ChatTurn]`), `ChatPage` (`[chat.go:ChatPage]`), `AttachmentPreview` (`[chat.go:AttachmentPreview]`), `ClarificationFence` (`[clarification.go:ClarificationFence]`), `ClarificationQuestion` (`[clarification.go:ClarificationQuestion]`), `ClarificationOption` (`[clarification.go:ClarificationOption]`)
- Profile & generated-file types: `AgentProfile` (`[agent_profiles.go:AgentProfile]`), `OfficeAgentProfile` (`[agent_profiles.go:OfficeAgentProfile]`), `GeneratedFileCard` (`[generated_files.go:GeneratedFileCard]`), `GeneratedFilePreview` (`[generated_files.go:GeneratedFilePreview]`)
- Store methods:
  - Projects & runs: `UpsertProject`, `ListProjects`, `CreateRun`, `UpdateRunStatus`, `CreateAgentSession`, `UpdateAgentStatus`, `ListActiveWorktreePaths` (`[sqlite.go:SQLiteStore]`)
  - Audit, diffs & permissions: `AppendAuditEvent`, `GetRunAudit`, `ListRunDiffs`, `GetRunDiff`, `UpsertFileDiff`, `RecordPermissionDecision` (`[sqlite.go:SQLiteStore]`)
  - Conversations & chat: `CreateConversation`, `ListConversations`, `UpdateConversationTitle`, `UpdateConversationStatus` (`[sqlite.go:SQLiteStore]`), `GetAttachmentPreviews`, `ChatHistory`, `GetConversation`, `ConversationWorkspace`, `CreateChatTurn` (`[chat.go:SQLiteStore]`)
  - Generated files: `FinishChatAgent`, `GetGeneratedFilePreview` (`[generated_files.go:SQLiteStore]`)
  - Agent profiles: `ListAgentProfiles`, `GetAgentProfile`, `SaveAgentProfile`, `SetOfficeAgent` (`[agent_profiles.go:SQLiteStore]`)
  - Content demo: `LoadContentDemo`, `SaveContentDemo` (`[content_demo.go:SQLiteStore]`)

## Invariants
- `Open` configures a single-writer pool (`db.SetMaxOpenConns(1)`) with `PRAGMA journal_mode=WAL;`, `PRAGMA busy_timeout=5000;`, and `PRAGMA foreign_keys=ON;` (`[sqlite.go:Open]`).
- `migrate` applies incremental schema changes guarded by `PRAGMA user_version` up to version 4 (`[sqlite.go:migrate]`).
- `RedactSecrets` / `RedactAuditPayload` mask matching credentials before persisting conversation titles, agent prompts, audit payloads, file diffs, attachment preview text, generated file preview text, and agent profiles (`[sqlite.go:RedactSecrets]`, `[sqlite.go:RedactAuditPayload]`, `[sqlite.go:insertConversation]`, `[sqlite.go:UpdateConversationTitle]`, `[sqlite.go:CreateAgentSession]`, `[sqlite.go:AppendAuditEvent]`, `[sqlite.go:UpsertFileDiff]`, `[chat.go:CreateChatTurn]`, `[generated_files.go:FinishChatAgent]`, `[agent_profiles.go:SaveAgentProfile]`).
- `UpsertFileDiff` truncates patches exceeding `maxDiffBytes` (512 KiB) (`[sqlite.go:UpsertFileDiff]`).
- `SaveAgentProfile` requires non-empty trimmed `Name` (<=56 runes) and `Role` (<=80 runes), `Instructions` <=4000 runes, and `Color` in `{"mint", "sky", "violet", "amber"}` (`[agent_profiles.go:SaveAgentProfile]`).
- `parseClarification` only extracts `ClarificationFence` blocks <=8192 bytes with 2–4 distinct options on `Done` replies (`[clarification.go:parseClarification]`, `[chat.go:ChatHistory]`).
- `ListActiveWorktreePaths` returns only worktree paths linked to conversations with `status = 'active'` (`[sqlite.go:ListActiveWorktreePaths]`).

## Side Effects
- Creates parent directories and opens/creates the SQLite database file on disk (when `dbPath != ":memory:"`) and executes `schemaSQL` and `migrate` (`[sqlite.go:Open]`, `[sqlite.go:schemaSQL]`).
- Reads and writes SQLite tables defined in `schema.sql` (`projects`, `conversations`, `runs`, `chat_attachment_previews`, `agent_sessions`, `chat_generated_files`, `audit_events`, `file_diffs`, `permission_decisions`, `content_demo`, `agent_profiles`, `office_agents`) (`[schema.sql]`).
- Reads `LOCALAPPDATA` or `os.UserConfigDir()` in `DefaultDBPath` (`[sqlite.go:DefaultDBPath]`).

## Verification
- Run: `go test ./internal/store/...`
