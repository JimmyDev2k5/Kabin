# Frontend Types

## Overview
Shared TypeScript domain types and interfaces for the Kabin frontend, mirroring Go backend records, ACP prompt/permission payloads, telemetry snapshots, stream deltas, and chat/diff pagination models.

## Interface
- `[kabin.ts:AgentStatus]`, `[kabin.ts:PermissionDecision]`, `[kabin.ts:CapabilityPreset]`, `[kabin.ts:ConversationMode]`, `[kabin.ts:AvailabilityStatus]`, `[kabin.ts:AgentColor]` — Core union types for agent lifecycle, permission responses, capability presets, conversation modes, CLI availability, and profile colors.
- `[kabin.ts:ProjectRecord]`, `[kabin.ts:ConversationRecord]`, `[kabin.ts:AgentProfile]`, `[kabin.ts:OfficeAgentProfile]`, `[kabin.ts:CLIStatus]` — Workspace, conversation, agent profile, and CLI discovery records.
- `[kabin.ts:TelemetryAgentState]`, `[kabin.ts:TelemetrySnapshot]`, `[kabin.ts:StreamDelta]`, `[kabin.ts:PendingPermission]` — Live run telemetry, streaming output deltas, and pending permission request shapes.
- `[kabin.ts:AuditEvent]`, `[kabin.ts:AuditPage]`, `[kabin.ts:FileDiffEntry]`, `[kabin.ts:FileDiffPage]` — Paginated audit event and file diff records.
- `[kabin.ts:ChatTurn]`, `[kabin.ts:ChatReply]`, `[kabin.ts:ClarificationQuestion]`, `[kabin.ts:ChatPage]`, `[kabin.ts:GeneratedFileCard]` — Chat history turn, reply, clarification, and generated file card models.
- `[kabin.ts:SendPromptReq]`, `[kabin.ts:PromptSelection]`, `[kabin.ts:PromptPreference]`, `[kabin.ts:PromptSelector]`, `[kabin.ts:AgentPromptOptions]`, `[kabin.ts:AttachmentPreview]`, `[kabin.ts:PromptAttachment]`, `[kabin.ts:SendPromptResult]` — Prompt dispatch, model/effort selection, and attachment payload interfaces.

## Invariants
- None

## Side Effects
- None

## Verification
- Run: `npm test` (in `e:\Kabin\frontend`)
