# Orchestrator

## Overview
Coordinates Kabin's parallel Fan-Out runs and persistent Single-Agent / Fan-Out conversations (`internal/orchestrator`). It manages Git worktree provisioning and diff extraction, ACP agent process lifecycles, permission brokering, generated file capture, prompt/attachment validation, and throttled Wails event emission.

## Interface
- Coordinator & lifecycle: `Coordinator` (`[coordinator.go:Coordinator]`), `NewCoordinator` (`[coordinator.go:NewCoordinator]`), `(*Coordinator).Close` (`[coordinator.go:Coordinator.Close]`), `(*Coordinator).OwnsRun` (`[coordinator.go:Coordinator.OwnsRun]`)
- Run orchestration: `RunStatus` (`RunSnapshotting`, `RunFanOut`, `RunWaitingWorkers`, `RunOverlapCheck`, `RunReadyForApply`, `RunDone`, `RunCancelled`, `RunFailed`), `WorkerSpec`, `RunSpec`, `WorkerCallbacks`, `WorkerRunner`, `(*Coordinator).StartRun`, `(*Coordinator).RespondPermission`, `(*Coordinator).CancelRun`, `(*Coordinator).ApplyWorkerDiff`, `(*Coordinator).CleanupWorktrees`, `DetectOverlaps` (`[coordinator.go]`)
- Conversation orchestration: `ConversationMode` (`ModeSingle`, `ModeFanOut`), `SendPromptReq`, `SendPromptResult`, `(*Coordinator).CanContinueConversation`, `(*Coordinator).UpdateAgent`, `(*Coordinator).SendPrompt`, `(*Coordinator).ApplyConversation`, `(*Coordinator).CloseConversation` (`[conversation.go]`)
- Prompting & editorial demo: `PromptAttachment` (`[prompt_settings.go:PromptAttachment]`), `(*Coordinator).ProbePromptOptions` (`[prompt_settings.go:Coordinator.ProbePromptOptions]`), `(*Coordinator).AskContentDemo` (`[content_demo.go:Coordinator.AskContentDemo]`)
- Event batching: `EventEmitter`, `TelemetryAgentState`, `TelemetrySnapshot`, `StreamDelta`, `Batcher`, `NewBatcher`, `(*Batcher).Close`, `(*Batcher).MarkDirty`, `(*Batcher).Flush`, `(*Batcher).EmitPermission`, `(*Batcher).EmitConversationTitleChanged`, `(*Batcher).EmitStream` (`[batcher.go]`)

## Invariants
- `maxParallelWorkers` (4) caps concurrent workers in `StartRun` and `ModeFanOut` conversations (`[coordinator.go:StartRun]`, `[conversation.go:SendPrompt]`).
- `validatePermissionPreset` rejects `"full_access"` and unknown presets; empty presets default to `acp.PresetAskAll` (`[coordinator.go:validatePermissionPreset]`, `[coordinator.go:StartRun]`, `[conversation.go:SendPrompt]`).
- `SendPrompt` serializes conversation setup/teardown with `c.conversationMu` and allows at most one active turn per conversation (`conv.turnCancel != nil`) (`[conversation.go:SendPrompt]`).
- `evictOldestIdleACP` bounds idle persistent ACP sessions across conversations to `maxIdleLiveSessions` (4) (`[conversation.go:evictOldestIdleACP]`).
- `ApplyConversation` and `CloseConversation` refuse to run while a turn is active (`conv.turnCancel != nil`) and terminate live ACP handles before removing worktrees (`[conversation.go:ApplyConversation]`, `[conversation.go:CloseConversation]`).
- `attachmentContent` caps attachments at 5 files and 1 MiB total decoded size, rejecting path separators, control characters, NUL bytes in text, or mismatched image MIME headers (`[prompt_settings.go:attachmentContent]`, `[prompt_settings.go:validImageAttachment]`).
- `generatedWorktreeFiles` and `returnedFiles` cap previews at `maxTextPreview` (256 KiB), `maxMediaPreview` (12 MiB), and `maxTurnPreviews` (32 MiB) (`[generated_files.go:readGeneratedFile]`, `[generated_files.go:returnedFiles.capture]`).
- `Batcher` coalesces `kabin:telemetry` snapshots on a 100ms ticker while emitting `kabin:permission` and `kabin:stream` (with monotonic `Seq`) immediately (`[batcher.go:NewBatcher]`, `[batcher.go:Flush]`, `[batcher.go:EmitPermission]`, `[batcher.go:EmitStream]`).

## Side Effects
- Spawns external agent CLI subprocesses inside Windows Job Objects (`winproc.NewProcessGroup`, `winproc.SpawnAttached`) and communicates over ACP stdin/stdout (`[coordinator.go:defaultWorkerRunner.RunWorker]`, `[conversation.go:runPersistentACP]`, `[prompt_settings.go:runTemporaryACPSession]`).
- Creates, verifies, applies, and removes Git worktrees and snapshot refs via `worktree.Manager`, `worktree.ApplyWorkerDiff`, and `worktree.ExtractDiffs` (`[coordinator.go:StartRun]`, `[conversation.go:SendPrompt]`, `[conversation.go:ApplyConversation]`, `[conversation.go:CloseConversation]`, `[chat_resume.go:restoreConversation]`).
- Persists runs, conversations, agent sessions, audit events, file diffs, generated file previews, and permission decisions via `store.SQLiteStore` (`[coordinator.go:Coordinator]`, `[conversation.go:SendPrompt]`, `[conversation.go:executeConversationTurn]`).
- Reads worktree files via `os.OpenRoot` (`[generated_files.go:existingTurnFiles]`, `[generated_files.go:generatedWorktreeFiles]`) and creates/removes temporary directories for temporary ACP sessions (`[prompt_settings.go:runTemporaryACPSession]`).
- Emits `kabin:telemetry`, `kabin:permission`, `kabin:stream`, and `kabin:conversation-title` events through `EventEmitter` (`[batcher.go:Batcher]`).

## Verification
- Run: `go test ./internal/orchestrator/...`
