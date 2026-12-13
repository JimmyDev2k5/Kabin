# Dashboard

## Overview
Provides the audit and file-diff inspection dashboard for viewing per-agent activity logs, browsing generated file patches, and applying agent diffs to the branch.

## Interface
- `AuditDashboard` (`[AuditDashboard.tsx:AuditDashboard]`): View component switching between `changes` (paginated file diff list and patch viewer) and `activity` (virtualized audit event log), with branch apply support.

## Invariants
- `[AuditDashboard.tsx:AuditDashboard]`: Guards `handleApply` so it does not run when `!runId || !agentId || !canApply || applying`.
- `[AuditDashboard.tsx:AuditDashboard]`: Filters audit events by `agentId` when specified and virtualizes rows using `useVirtualizer`.
- `[AuditDashboard.tsx:AuditDashboard]`: Tracks `pageGeneration` ref in `AuditChanges` to ignore stale `onListDiffs` responses across filter or run changes.

## Side Effects
- `[AuditDashboard.tsx:AuditDashboard]`: Invokes `onFetchAudit(runId, 0, 200)` in `activity` view, `onListDiffs` and `onFetchDiff` in `changes` view, and `onApplyDiff(runId, agentId)` when applying changes.

## Verification
- Run: `npm test` (or `npm run build` in `e:\Kabin\frontend`)
