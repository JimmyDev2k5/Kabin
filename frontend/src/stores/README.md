# Frontend Stores

## Overview
Zustand state store managing Kabin's active workspace tab, sidebar/drawer visibility, projects, conversations, prompt composer configuration, live run telemetry, streaming agent deltas, CLI discovery status, and pending permission requests.

## Interface
- `[useKabinStore.ts:ActiveTab]` — Union type of workspace tabs (`'chat' | 'office3d' | 'pipeline' | 'audit' | 'preview' | 'agents'`).
- `[useKabinStore.ts:maxFanOutAgents]` — Constant (`4`) capping the number of agents selectable in `'fanout'` mode.
- `[useKabinStore.ts:AgentScan]` — Union type (`'scanning' | 'done' | 'error'`) for CLI discovery state.
- `[useKabinStore.ts:composerAgentIssue]` — Pure validation helper returning an issue key (`'historicalConversation'`, `'scanningAgents'`, `'scanFailed'`, `'savedAgentInvalid'`, `'chooseAgent'`, `'noReadyAgents'`, `'selectedAgentUnavailable'`) or `null` when composer agent selection is ready.
- `[useKabinStore.ts:useKabinStore]` — Zustand store hook exposing state and actions (`setActiveTab`, `toggleSidebar`, `toggleChatDrawer`, `setProjects`, `selectProject`, `setConversations`, `selectConversation`, `startNewConversation`, `setComposerMode`, `toggleComposerCli`, `chooseComposerProfile`, `setComposerPreset`, `setSelectedAgentId`, `setCLIs`, `setAgentScan`, `setActiveTurn`, `applyTelemetry`, `appendStreamDelta`, `enqueuePermission`, `resolvePermissionLocally`).

## Invariants
- `[useKabinStore.ts:maxFanOutAgents]` / `[useKabinStore.ts:toggleComposerCli]` / `[useKabinStore.ts:selectConversation]` — In `'single'` mode at most 1 CLI ID is kept; in `'fanout'` mode at most `maxFanOutAgents` (`4`) unique non-empty CLI IDs are permitted, and switching to `'fanout'` clears `composerProfile`.
- `[useKabinStore.ts:selectConversation]` — Selecting a conversation switches `activeTab` to `'chat'`, resets active run/stream state, and validates `conv.cliIdsJson` as a deduplicated array of non-empty strings within the mode's agent limit (falling back to `[]` if malformed).
- `[useKabinStore.ts:applyTelemetry]` — Retains at most 12 recent `snapshots`, clears `pendingPermissions` for a run when `runStatus` reaches `'ReadyForApply'`, `'Done'`, `'Cancelled'`, or `'Failed'`, and ignores telemetry updates for non-active runs/conversations unless no run or conversation is active yet (`initialStandaloneRun`).
- `[useKabinStore.ts:appendStreamDelta]` — Drops deltas whose `runId !== state.activeRunId` or `seq <= state.lastSeq`, and caps `streamsByAgent[delta.agentId]` to the last 200 entries (`existing.slice(-199)` plus the new delta).
- `[useKabinStore.ts:enqueuePermission]` — Deduplicates incoming permission requests by `req.id`.

## Side Effects
- `[useKabinStore.ts:useKabinStore]` — Evaluates `window.matchMedia('(max-width: 580px)').matches` during initial store creation to set default `sidebarOpen`.

## Verification
- Run: `npm test` (in `e:\Kabin\frontend`)
