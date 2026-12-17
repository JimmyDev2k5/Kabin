# Kabin Computer Use

* **Author:** JimmyDev2k5
* **Date:** 2026-12-17

## Overview

The hardest case is a user taking control just as Chrome sends a message. Kabin must prevent the next action, explain whether the message went through and avoid sending it again when the user resumes.

The [scope](scope.md) calls for a single Chat task that can move between desktop apps and Browser Use on macOS and Windows. A useful first test is to read a reference from an unsaved draft, look it up in Chrome and insert the verified answer back into the same draft. Compare the effort with using Browser Use and copying the answer manually.

This brief records a planning review. The user selected Option C after the review on 2026-12-17. The implementation details remain proposals. Neither platform has passed a feasibility test in this review.

## Analysis

### Three blockers for a mixed task

**1. Who can act after takeover?** [The browser bridge](../../../internal/browseruse/bridge.go#L113-L139) can stop waiting after it has sent a command. Chrome may still complete it. Split execution into desktop and browser steps under one Chat task. Give one executor at a time permission to issue one action. Before a handoff, require the previous executor to acknowledge that it has stopped and account for any outstanding action. This adds a wait at each switch.

On physical input or Pause, block new actions at both executors, release held keys and buttons, and invalidate pending steps and approvals. On explicit Resume, read the current target again. If an earlier submission remains uncertain, ask the user to check it before proceeding. Stop ends the task. Neither control can undo a completed action.

**2. What exactly did the user approve?** [Browser rules](../../../internal/browseruse/desktop_actions.go#L95-L190) can allow Send or Enter automatically and deny some payment or deletion controls outright. [Chat presets](../../../frontend/src/App.tsx#L512-L519) can also [skip confirmation](../../../internal/browseruse/desktop.go#L762-L778). Put one decision point before every click, shortcut, accessibility action and extension command. Treat app and page content as observations. Only the user can grant permission.

**Decision · Option C.** Kabin handles ordinary actions automatically. It may send a message, delete a file or overwrite data only after the user approves that specific action once. Show the recipient and content or the exact files and consequences. Discard approval after use or any change to the target, content, focus or connection. In a mixed task, the proposed browser change allows review of a verified file deletion only. A generic Delete button is insufficient. Standalone Browser Use keeps its current rules.

The user makes payments, transfers money, enters one-time codes and grants system permissions directly. Kabin pauses before these steps and offers no approval button to delegate them. Resume permits a fresh check of non-sensitive state. It neither authorizes an action nor proves that the user completed it.

**3. Can a screenshot stay off disk?** Browser Use [requests images during observation](../../../internal/browseruse/desktop.go#L616-L621) when the agent supports them and [writes explicit captures as JPEG attachments](../../../internal/browseruse/desktop.go#L876-L896). Separate observation from attachment saving. Start with accessibility data or structured page controls. If a necessary detail is missing, send the smallest useful region in memory only to a verified image-capable agent. Otherwise continue with text or request takeover. A second observation costs time. [Temporary workspace cleanup](../../../internal/acp/temporary_session.go#L12-L20) alone cannot establish what an agent retains.

### User experience and operating cost

Keep Stop in a fixed position when moving toward the bar triggers Pause. A deliberate Resume gesture must work without immediately pausing again. Surface the active app or site, pending decision, expiry and recovery instructions in the bar. [Composer-only approval controls](../../../frontend/src/components/PromptComposer.tsx#L223-L245) could disappear when Chat collapses. Restore Chat with verified results, unfinished steps and uncertain effects clearly separated.

Share time, step, retry and image limits across handoffs. Stop if repeated observations show no progress. Reuse the [audit store](../../../internal/store/sqlite.go#L627-L661) for step identifiers, executor, elapsed time, decisions and outcome codes. Exclude screenshots, screen text, typed values and raw errors. A missing audit record must never cause a repeat action.

**Ideal result.** One existing agent carries a task across apps. Routine steps need no intervention. The user approves specific actions once and directly handles financial transactions, one-time codes and system permissions.

## Goals vs. Non-Goals

* **Required by the scope.** Start and finish in Chat on macOS and Windows. Read and operate desktop apps with mouse and keyboard, hand work both ways to Browser Use, and show progress, Pause, Resume and Stop in a compact floating bar with familiar cursor and edge effects. Pause on user mouse movement or keypress until explicit Resume. Apply Option C across both executors. Prefer accessibility data and use screenshots only when necessary.
* **Excluded by the scope.** Extra API keys, separate models, saving screenshots to disk, implementation during this review and changes to existing workflows.

## Alternatives Weighed

| Option | Why the review favors a different approach |
| --- | --- |
| Start a standalone Browser Use task inside each handoff | [Start](../../../internal/browseruse/desktop.go#L200-L240) creates a separate Chat run and [work](../../../internal/browseruse/desktop.go#L562-L583) starts another agent session. Reuse the extension commands under one owner to keep progress and cancellation together. |
| Operate web pages through desktop coordinates | This loses browser checks on the active tab, document and site. An unavailable extension should lead to recovery or takeover. |
| Capture every step for image-capable agents | Capability says nothing about need or retention. Structured observations reduce exposure and agent input costs. |
| Keep manual copy and paste | This remains a viable baseline if cross-app automation adds more waiting and corrections than it saves. |

## Key Decisions & Staging for Next Steps

Carry forward the existing Agent Client Protocol (ACP) connection and Browser Use extension. The following sequence is proposed for a later implementation phase.

1. **Prove control separately on each platform.** Test permission denial and revocation, physical versus generated input, delayed actions, mixed display scales, focus and restoration. The [current window minimum](../../../main.go#L17-L23) is 720 × 540. Test shrinking and restoring it before choosing a separate overlay. Measure time to stop dispatching. Require zero new actions while paused or stopped.
2. **Exercise both handoff directions.** Run the draft lookup with old and new extension versions, disconnected bridges, stale approvals and both automatic approval presets. Refuse incompatible handoffs. Require zero unapproved sensitive actions or duplicate submissions. Check synthetic test images against agent histories, logs, temporary files, Chat storage and crash recovery before enabling images for each agent and platform.
3. **Decide whether to expand.** Compare verified completion, user interventions, active time and agent usage against manual transfer. Set performance thresholds from those results. Test disabling the feature and restarting mid-task. Chat history and standalone Browser Use should remain usable, with interrupted work clearly marked and no automatic restart.

### Reviewer status

| Reviewer | Status | Distinct contribution |
| --- | --- | --- |
| `egm-design` | completed | Shared limits on agent input, retries and time across handoffs |
| `egm-codebase-details` | completed | Trace dispatch and acknowledgement separately without logging private content |
| `egm-zoom-out` | completed | Test the draft lookup against manual transfer before expanding coverage |
| `egm-comprehension` | completed | Keep Stop reachable and decisions visible when Chat collapses |
| `egm-implementation-readiness` | completed | Test incompatible extensions, rollback and interrupted Chat history |
| `egm-structural` | completed | Isolate platform input, display and accessibility code behind shared task rules |
| `egm-inventive-catalyst` | completed | Separate observation from storage, centralize approval and divide control into revocable steps |
