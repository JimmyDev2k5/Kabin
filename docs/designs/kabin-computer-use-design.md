# Kabin Computer Use for macOS and Windows

* **Author:** JimmyDev2k5
* **Status:** Proposed
* **Date:** 2026-12-17
* **Inputs:** [Scope](../planings/computer-use/scope.md) · [Concept brief](../planings/computer-use/concepts_brief.md) · [Product plan](../planings/computer-use/ke-hoach.md) · [24 acceptance cases](../planings/computer-use/kiem-thu.md)
* **Repository baseline:** `feat/macos-support` at `1840224`

## Overview

Kabin should help someone finish a task that crosses the boundary between a desktop app and Chrome. For example, a user asks Chat to look up three open issues, save a Vietnamese report on their computer and prepare a message for the QA team. They should be able to check the file and recipient before sending, take over at any point and return to the same conversation to see what happened.

The user works on their visible desktop. A compact floating bar shows the active app, current step and controls while Chat is out of the way. A pointer and window highlight show where Kabin is working. The same rules for control, approval and privacy apply across macOS, Windows and Browser Use.

## The Problem

Browser Use can interact with a website, but users still carry information between that site and their local apps. A user looking up a reference from an unsaved draft must keep track of the right tab, find the right document again and place the result without losing edits. Repeating these steps invites mistakes. If supervising Kabin takes more effort than copying the result manually, this feature has missed its purpose.

The most consequential mistake is acting twice. A user might take over just as Chrome receives a request to send a message. [Kabin can stop waiting for Chrome](../../internal/browseruse/bridge.go#L113-L139) before it knows whether the message went through. The user needs to know which actions finished, which ones never started and which outcomes remain uncertain. A missing response must never cause another send.

Two other existing behaviors matter. [Chat can pass an automatic approval setting to Browser Use](../../frontend/src/App.tsx#L512-L519). [Browser Use can request images on each observation](../../internal/browseruse/desktop.go#L616-L621) and [save an explicit capture](../../internal/browseruse/desktop.go#L876-L896). A mixed task must preserve the user's chosen approval and image rules throughout the handoff.

## Goals

| User outcome | Evidence on each operating system |
|---|---|
| Finish one request across apps | A user can start in Chat, operate a supported app through accessibility or qualified mouse and keyboard input, move between that app and an already connected Chrome in either direction and get one result in the original conversation. Verify the content in the destination. |
| Stay in control | The floating bar keeps Stop reachable and shows Pause or Resume as appropriate. Physical mouse movement or a keypress pauses the task. Only the user can resume. Kabin checks what changed before acting again and preserves intervening edits. |
| Know what happened | The final reply identifies verified outputs, unfinished work and uncertain effects separately. If the user sent the message while paused, Kabin does not send it again. |
| Keep private data out of captures | Prefer the app's accessibility information and the page's structured controls. Capture nothing when those suffice. Use only the smallest necessary image region when a supported agent can handle it without local image storage. Otherwise continue with text or return control. |
| Use existing agent access | Work through the Agent Client Protocol (ACP) with an existing signed-in agent. Require no additional key, model or external service. |
| Reduce manual work | Compare active user time, corrections and interventions against Browser Use plus manual transfer on the same draft lookup. Include total wait time and agent usage so a slower workflow remains visible. |

### Action policy approved by the user · Option C

| Who acts | Actions | What the user sees |
|---|---|---|
| Kabin acts automatically | Routine steps within the request, such as reading relevant controls, opening an app or saving a new file under an unused name | Progress and controls to pause or stop |
| Kabin acts after one approval | Send a message, delete identified files or overwrite identified data | The precise recipient and content or the files and consequences. Approval covers one action and expires if the target or content changes. Declining leaves the action undone. |
| The user acts directly | Make payments, transfer funds, enter one-time codes or grant system permissions | A handoff with Resume and Stop. Kabin offers no way to delegate this step. Resume allows a fresh check of non-sensitive state and proves nothing about the outcome. |

The effect determines the rule, including when a shortcut triggers it. A generic Delete button does not identify a file. A message that also transfers funds requires direct user action. The rules apply to the whole Computer Use task, including its Chrome steps.

## Non-Goals

* Preserve standalone Browser Use site policy and normal Chat workflows on the supported host and extension pair. Require the shared reservation and recovery checks even with Computer Use off. Leave Coding, speech recognition and the 3D Office unchanged.
* Do not give an agent control of an unattended desktop, a separate virtual machine, a privileged window or a system security prompt.
* Do not promise coverage of every desktop application, custom canvas or Office version. Publish support only for tested configurations.
* Do not record a session for replay, train a model from user activity or turn observation images into Chat attachments. A document the user asked Kabin to create is a separate output.
* Do not promise that Stop can undo an action an app has already accepted.

## Open Questions

* How quickly can each platform stop new input under load, and how can Kabin detect that it has lost the ability to notice user takeover?
* Which agent, adapter and model combinations can accept a necessary image without leaving a local copy? Image support alone does not answer this.
* How will each platform keep the floating controls reachable without stealing focus from the target, including when a window moves between displays?

## Critical User Journeys

### 1. Look up a reference and return to an unsaved draft

* **Given** the user has selected a reference in a draft and has access to the lookup site, with a second similarly named window open.
* **When** the user asks Chat to look it up and insert the answer in the draft.
* **Then** Kabin checks the reference on the requested site and inserts the answer in the original document. The other window and surrounding text remain unchanged. If the destination becomes ambiguous, Kabin pauses before typing.

### 2. Save a report and prepare a message

* **Given** a test site contains three distinct open issues and a QA group. TextEdit on macOS or Notepad on Windows is available.
* **When** the user requests a local Vietnamese report and a message to the group.
* **Then** Kabin checks the saved file for all three identifiers and Vietnamese text, returns to the intended tab and shows the exact message for approval. A name collision never silently overwrites a file. If the user declines to send, Chat reports the saved file and the unsent message separately.

### 3. Take over while Chrome may be sending

* **Given** the user approved one message and the page has yet to confirm delivery.
* **When** the user moves the mouse, completes or changes the work and later selects Resume.
* **Then** Kabin issues no further work while paused. After Resume it checks the destination for evidence of delivery. It reports an unresolved outcome when it cannot verify the result and never retries the send automatically.

### 4. Finish a private step without handing it to the agent

* **Given** a task reaches a payment, bank transfer, one-time code or system permission.
* **When** Kabin hands the task to the user.
* **Then** content observation and automation pause. The user can stop or handle the step directly. If Resume is pressed too early, Kabin leaves control with the user. Only the remaining ordinary work may continue once the protected step has ended and its outcome is sufficiently clear.

## Technical Plan (Architecture)

### 1. One task, two places to act

Go owns a single Chat turn from submission until the final result. A desktop action and a Chrome action cannot run at the same time. Both use the same approval rules, budget and stop controls. The existing [Browser Use entry point](../../internal/browseruse/desktop.go#L200-L240) starts a separate Chat turn. A mixed task instead borrows its tab operations through a narrower interface and never calls that entry point for a handoff.

```mermaid
flowchart TB
    Chat[Chat and microphone] --> Route[Go request routing]
    Route -->|Existing request| Old[Chat, Coding or standalone Browser Use]
    Route -->|Desktop or mixed task| Run[Computer Use coordinator]
    Run -->|Filtered observation| Agent[Existing ACP agent]
    Agent -->|One proposed step| Gate[Check target, policy and permission]
    Run --> Gate
    Gate -->|One active executor| Native[Desktop adapter]
    Gate -->|One active executor| Web[Browser Use adapter]
    Web --> Bridge[Existing Chrome connection]
    Bridge --> Tab[Bound tab and document]
    Native -->|Observed result| Run
    Tab -->|Observed result via bridge| Run
    Input[User input or native controls] --> Cut[Revoke current permission]
    Cut --> Gate
    Cut --> Native
    Cut -->|Priority interrupt| Bridge
    Run --> Bar[Native floating bar]
    Run --> Store[Existing Chat and audit records]
    Store --> Chat
```

**Decisions made during drafting.** The bar and desktop adapters run in the Kabin process. macOS uses Objective-C through CGO. Windows uses Go calling Windows APIs directly. Chrome receives interrupts on its current connection. Existing Chat and audit tables store progress and outcomes. These choices avoid another executable and a database migration. A frozen Kabin process can still freeze its controls. Neither a blocked connection nor a stalled app can guarantee immediate cancellation.

| Owner | Responsibility | Boundary |
|---|---|---|
| [App](../../app.go) and [React shell](../../frontend/src/App.tsx) | Route the request, bind it to a conversation, forward controls and restore the correct conversation | No target coordinates, arbitrary input or approval tokens from model output |
| New `internal/computeruse` | Own the task, translate one proposal into a permitted step, verify outcomes and account for time | No Git checkout or coding agent privileges required |
| New `internal/control` | Guard exclusive control across entry points. Require clearance from recovery before granting control | Local revocation never waits for the model, event rendering, database or Wails callbacks |
| New `internal/computeruse/native` | Own the panel, input monitor, accessibility access, coordinates and capture | No ACP connection, persistent task state or application policy |
| [Browser Use](../../internal/browseruse/desktop.go) and [extension](../../chrome-extension/desktop-bridge.js) | Keep the existing site grants, tab binding and page checks. Expose bounded operations to the parent task | No second planner, automatic approval preset or Chat record for the borrowed tab |
| [Store](../../internal/store/chat.go#L312) | Record one turn, append milestone events and finish once | Never reconstruct live control rights from history |

### 2. Start, routing and public interfaces

The feature is initially off. Enabling it authorizes routing on this installation, not approval of a specific effect. Retain explicit Browser Use and add Computer Use beside it. An explicit mode applies to the next submission. For automatic routing, evaluate the user's own command before [existing browser dispatch](../../frontend/src/App.tsx#L512-L519). Exclude quoted examples, questions about how to perform a task, code requests and clarification replies. Choose Computer Use for an explicit desktop action or a request spanning desktop and web. Preserve standalone routes for unambiguous web and ordinary Chat. Ask in Chat when the destination is unclear. Never upgrade a web-only task to desktop control based on observed page content.

#### Submission identity and retries

**One submission per deliberate Send.** The composer combines the current history generation with a fresh random identifier. Initialize the generation once in local settings and retain it across ordinary restarts. Freeze the original conversation ID (or a stable “new conversation” marker), exact goal, requested mode, scope, ACP configuration and language. Carry that ID and input unchanged through routing, start and transport retries. A Computer Use retry stays on its original path even if the feature is now disabled. Never fall through to Coding or standalone Browser Use. Keep a rejected draft and any unsupported attachments visible without forwarding them.

Go derives the run ID directly from the full submission ID under a Computer Use prefix. Resolve an existing ID before checking availability or reserving a new owner. Compare a versioned, locally keyed fingerprint over the ID and the exact frozen fields using a deterministic encoding. Generate and protect the comparison key locally once per installation, outside Chat and audit history. No provider credential is required for this check. Never reconstruct equality from a redacted prompt. If the input differs or equality cannot be checked, reject the start without returning the prior content. A read-only history lookup remains available.

| Start or retry | Result |
|---|---|
| First start with a current ID and valid input | Reserve control and commit the run and request binding together before any external action. If reservation is busy, resolve a concurrent start with the same ID before reporting a competing owner. |
| Matching ID and input while active, including a concurrent duplicate | Return the same conversation, run and latest revision. Only the transaction winner may begin work. A duplicate arriving before commit waits for that start decision or receives a retryable pending result for the same ID. |
| Matching retry after completion or a lost reply | Return the stored terminal result, including any uncertainty. No second turn, delivery or approval. |
| Restart with an unfinished run and confirmed owner loss | Return Interrupted with the last verified facts. Treat intent without a result as uncertain. Never resume or replay the action. |
| Deleted turn, stale unrecognized ID or changed input under an existing ID | Reject the retry. Never recreate deleted content or route elsewhere. |
| User deliberately requests a repeat | Issue a new ID, recheck scope and obtain fresh approvals under Option C. Ask the user to check any unresolved earlier delivery before authorizing another send. |

On reconnect, recover the run from the original ID or show its Chat history. If the composer lost the ID, never infer a retry from matching text or automatically generate a replacement. Only an explicit new Send starts new work.

| Proposed Wails operation | Input | Result and checks |
|---|---|---|
| `GetComputerUseReadiness` | Requested capability and selected agent | Current history generation, enabled state, missing permissions, monitor health, conditional Chrome compatibility and image eligibility. Checking readiness does not take a picture. |
| `SetComputerUseEnabled` | Explicit user preference | Enable routing or revoke active work before disabling. Persist only the setting, never a site grant or approval. |
| `RouteComputerPrompt` | Submission ID and frozen request fields | Return desktop, mixed, existing route or clarify for a new request. Keep retries bound to their original route. This call cannot issue input. |
| `StartComputerTask` | Submission ID and the same frozen request fields | Apply the retry rules above. For a new request recheck routing, refuse competing work and return the committed conversation ID, run ID and revision. |
| `GetComputerTask` | Run ID or current task | Current sanitized snapshot for reconnect and recovery of the UI. A finished run cannot be resumed. |
| `PauseComputerTask`, `ResumeComputerTask`, `StopComputerTask` | Run ID and, for Resume, the visible paused revision | Pause and Stop are repeatable. A stale Resume is rejected. Stop remains valid for the same run even if its revision changed. |
| `ResolveComputerApproval` | Run ID, displayed revision, one-time request ID and allow or deny | Accept only the current pending decision. Manual steps never produce an approval ID. |

The native bar calls the same Go controls directly. Emit `kabin:computer-task` with conversation ID, run ID, increasing revision, phase, surface, short app label, verified milestone count, optional known total, allowed controls, reason code and outcome classification. Ignore older updates. Fetch the current snapshot after reconnect. Full approval previews are available only in the current trusted UI and disappear on invalidation. Do not broadcast the message body to unrelated views.

Reserve one control session before opening an app or tab. Within the process, Computer Use, standalone browser actions, popup requests and any enabled browser verification entry point must honor the same reservation. Across Kabin instances and login sessions, hold one exclusive publisher lock for the shared database and bridge directory until shutdown. The task reservation is shorter than this lock. Acquire the guard before publishing the [browser rendezvous file](../../internal/browseruse/bridge.go#L150). Only the publisher may reconcile or delete history, change pending work or publish and remove connection details. Refuse competing work with a visible busy result. Keep the reservation while paused so another task cannot resume on top of the user's work.

#### When another executor may start

The native guard elects one coordinator. Before a handoff, Resume or new start, that coordinator must independently establish whether the previous executor can still issue input. Apply this check to every entry point above, including after a crash or when Computer Use is disabled. Keep a pending action record across restarts as described in section 8. Releasing the lock, ending Chat, disconnecting or reaching a timeout cannot prove that input has stopped.

| Can the previous executor still issue input? | Outcome of the previous action | Decision |
|---|---|---|
| Yes or unknown | Any, even a verified receipt | Keep shared automation blocked. Allow local user control, Stop and recovery checks only. Refuse competing requests without queuing them. |
| No | Unknown | Release the restriction on new work. Report the uncertainty and check the destination before any dependent step. Never repeat the uncertain action automatically. |
| No | Verified or proven never issued | Permit the next eligible action under a fresh grant. Respect any pause, cancellation or approval requirement. |

**Evidence that input has stopped.** Match the run, executor instance, generation and action. Accept a completion or revocation acknowledgement only when every place that could still dispatch has invalidated its permission and drained or cancelled pending work. Chrome must account for the worker alone only for operations that cannot reach a page. First binding and subsequent page operations require both participants as defined in P1. On macOS and Windows, include outstanding Accessibility or UI Automation calls, queued input and callbacks. A provider timeout leaves the call unresolved.

Without an acknowledgement, require independent proof that every old permission is irrevocably invalid and no queued or already invoked operation can still dispatch. Expiry alone covers only work proven never to have passed its final permission check. If proof is unavailable, keep automation blocked, tell the user which executor to check and let them finish manually. Use the per-executor recovery rules in P1. Closing a window does not establish that an executor has stopped. Dismissing a warning cannot clear the restriction.

### 3. Observe, decide, act and verify

1. **Prepare.** Check the selected signed-in provider, native permissions, monitor, control bar and extension capabilities if web work is required. Confirm the bar is visible and Stop responds before hiding Chat. Wait for the initiating key or pointer release. Do not ignore unrelated input during startup.
2. **Observe.** Apply the destination checks below before reading content. Return a short list of permitted roles, labels, supported actions, state and bounds, using identifiers valid for this observation only. Remove unrelated text, hidden fields, secret values and private URL arguments. Reading an expanded branch precedes any image request.
3. **Decide.** Use [ACP initialization](../../internal/acp/client.go#L241) and a scoped [temporary session](../../internal/acp/temporary_session.go#L12). Before sending live content, require the exact text profile to pass the P0 restrictions and install the planning-only guard. Require agent-reported effective settings throughout the session. Send the user goal, completed facts, unresolved outcome and filtered observation. Separate untrusted screen content from the user request. Accept only one proposed action, target reference, bounded argument and observable expected result. Reject arbitrary commands, unsupported tools and model-generated approvals. End the planning session on a tool attempt. If a CLI can act independently and cannot be confined to planning, exclude that configuration.
4. **Check the effect locally.** Match the actual destination, control and effect against the permitted combinations below. Apply Option C to the combined effect of each sequence, including Enter, default buttons, menus, accessibility actions and drag destinations. When the effect cannot be established, return control before input. A label, screenshot or planner prediction cannot establish authority.
5. **Act once.** Reserve and consume a single action ID. Check the current generation, actor, foreground target, focus, expected state and expiry again immediately before dispatch. No plan, queue or timer can authorize a second mutation. An unexpected dialog or focus change invalidates the observation.
6. **Verify.** Check independent evidence such as a changed field, a reopened file containing the three expected identifiers or a message receipt for the intended group. A call returning without error means only that the adapter returned. Do not mark success from a model's claim. Re-read after safe failures. Never replay a mutation of uncertain outcome.

#### Allowed destinations and effects

Only the user's Chat request or explicit target selection in trusted Kabin controls sets the task scope. The table lists candidates for qualification. Admit a combination only after it passes testing on that platform, falls within the request and has any required site grant. The planner, page text, an app label and a previous approval cannot add a destination. An unlisted combination requires manual control.

**Before reading content**, inspect only identity, role, focus and protection metadata. Match the installed app identity to the running process and bind its window, document, control, display mapping and observation revision. For Chrome bind the extension connection, window, tab, document, origin, account where relevant, page revision and control. Keep these references in memory. For an excluded, unknown or out-of-scope surface, read no values, take no image and send no content to ACP. Apply the same rule when protection status is uncertain.

| Destination | Required evidence | Permitted effect |
|---|---|---|
| Supported installed app other than Chrome | Requested app resolves to a verified installed identity | Launch or activate the app without commands, scripts or arbitrary arguments. Check its actual foreground window before reading it. |
| TextEdit in plain-text mode on macOS or Notepad on Windows | Bound draft or new empty document and ordinary editable text area | Read the requested selection, scroll or insert at a verified position without replacing existing text. Replacement requires one approval for the exact change. |
| Editor save dialog, Finder or File Explorer | Verified parent, destination folder, filename and operation. For an existing file, match its identity and current version. | Read the identified output to verify it. Create a new local file only if a collision cannot overwrite data. Require one approval for the exact overwrite, move to trash or deletion. |
| Granted Chrome site through the extension | Bound page and supported control with a verified effect and destination | Read scoped results, look up the non-sensitive reference the user selected for that site or prepare a draft that stays local. Sending requires one approval for the exact account, recipients, body and attachments. Only an identified file qualifies for deletion approval. |
| Chrome-owned native file chooser | Match the requesting tab, document, origin, account, parent dialog, file input and exact file. Verify what selection triggers. | After the page yields control, select only for a verified local operation within scope. Hand off before selection if it discloses private data, starts an upload or has uncertain effects. |

**Excluded surfaces.** Never automate Kabin's own Chat, controls, approval cards or permission settings. Exclude shells, Terminal, Run, DevTools, code execution, password managers and secret entry. Keep protected prompts, payments, transfers, one-time codes and permission grants manual. Reject indirect routes through shortcuts, paste, simulated input or accessibility APIs. Only the authorized extension may operate web content. The chooser exception grants no access to the page.

**Before input**, recheck the same binding, protection state and effect at the executor. Check again before releasing an observation to ACP. On a mismatch, discard the observation and approval, preserve the unsent draft and pause. Never type into a replacement control, even if its title, role or URL matches. Leave unapproved disclosure paths, including private uploads and fields that transmit private text as it is typed, to the user before the first disclosure.

**Approved effects.** Present the exact recipients, content and attachments or the paths, count and consequence of a file operation. Bind approval to the active run, control generation, target, account and exact proposed effect in memory. Consume it once. A refusal discards the action. Changes to the content, connection, target or generation require a fresh decision. The approval panel itself may take focus. Validate the original app again after the panel closes. An approval cannot add a supported destination or authorize a manual step. Leave CAPTCHA and privileged dialogs to the user.

### 4. Takeover and recovery

Use a monotonically increasing control generation for the lifetime of a run. Each pending decision, observation and adapter request carries the generation it was issued under. Revocation closes the local dispatch gate and changes the generation before any asynchronous cleanup. A completion from an old generation may supply evidence about an earlier action but never starts another action. Revocation takes effect in memory even if recording it fails. The coordinator keeps the recovery restriction until it verifies that the executor has stopped.

| Phase | Allowed work | Exit condition |
|---|---|---|
| Preparing | Check readiness and bind the UI | Observe only after the user can stop the task |
| Observing or planning | Read the approved target, request one proposal | Act, request approval, hand off, pause or finish |
| Awaiting approval | Show a single trusted decision | Revalidate on approval. On refusal, skip the effect or finish with a partial result. |
| Manual step | No content observation, agent execution or synthetic input | Explicit Resume checks only safe window or dialog metadata first. Remain manual if a protected screen is present or uncertain. |
| Acting or verifying | One outstanding effect, then evidence gathering | Record evidence or an unknown outcome before advancing |
| Switching | Revoke the outgoing actor and request acknowledgement | Grant the next actor only after the outgoing actor is quiet and outstanding effects are accounted for |
| Pausing | Reject new work, cancel planning, notify both adapters and release inputs Kabin holds | Show whether an earlier action may still finish. No automatic timeout back to active work. |
| Paused | Observe only trusted user controls and monitor health | Deliberate Resume requires proof that the prior executor has stopped before a fresh observation. Stop terminates. |
| Stopping or ended | Revoke first, release local resources and report once | Never resume. A pending action can still block another owner after the turn ends. |

**Ordering.** Stop takes precedence over Pause, which wins over any delayed approval, Resume or planning reply. Detect movement, button input, scroll and keypress locally. Own tagged input must also match the pending operation. Treat ambiguous input as a takeover. Do not record typed characters. Release only held inputs owned by Kabin. Releasing during a drag can itself drop an item, so classify the result as uncertain until checked.

**Control gestures.** Stop stays in the same screen position. When moving toward Pause causes automatic takeover, keep the old hit area inert until a fresh gesture selects Resume. While awaiting approval, operating the trusted panel does not grant the application control. A separate physical action outside that panel invalidates the decision. Resume arms control only after release of its initiating gesture. Check for intervening edits and already completed steps before requesting the next action.

**Lost supervision.** A missing monitor, lost panel, locked screen, session switch or permission loss closes the gate. A stalled model or WebView must not prevent the input monitor from revoking control. The native bar cannot survive a whole-process hang. Per-action expiry and the absence of queued mutations limit what a surviving browser can do. If reliable takeover cannot be demonstrated on a platform, keep that platform in observation-only testing.


### 5. Chrome handoff on the existing connection

The current [bridge call](../../internal/browseruse/bridge.go#L113-L139) holds a lock across sending and waiting. The [extension](../../chrome-extension/desktop-bridge.js#L42-L54) can already return replies by sequence. Keep the existing authenticated [native messaging port](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging). Do not add another host, port or permission.

| Message or field | Intended meaning |
|---|---|
| Capability check | For all browser automation require the P3 host and worker pair, matching login, shared admission and stop evidence. Require pinned inspection in both modes. Mixed work additionally requires preview validation and observation without images. Refuse unknown or missing capabilities. |
| Run ID, generation, action ID, expiry | Match exactly one authorized step. A transport sequence matches a reply, never an approval. New connections require a new binding. |
| Bind or observe | Bind only after an authorized transition. Inspect the already bound tab and document without reactivation, rebinding or redirect grants. Default to structured controls without images. Verify the same target before and after any permitted capture. |
| Preview and apply | Return the target, effect and revision, then recheck before applying. A preview is read-only. Reject mismatches, expired attempts, duplicate IDs and requests from an older generation. |
| Revoke and acknowledge | Report separately whether the worker and page can still dispatch and whether the action was never issued, verified or unresolved. Cancel pending waits. Accept a worker-only reply solely for a predeclared operation with no page delegation. |
| Release | Remove the active task binding, effects and pending approvals. Never close a user-owned tab to force a handoff. |

**Transport.** Use a single reader to direct replies to pending calls by sequence and connection. Register each waiter before writing. Keep exactly one writer per connection, with a priority queue for interrupts and a bounded queue for ordinary work. The writer holds serialization only for a frame and never waits for its response. Remove unsent commands for revoked generations. Move popup handling off the reply reader, retain popup IDs and reject competing starts. On cancellation remove the waiter without dropping evidence of a dispatched effect. Disconnection wakes all waiters. Late responses cannot match a new session.

**Limits of priority.** An interrupt cannot overtake a frame already being written or a synchronous page click. Set write and acknowledgement deadlines. On timeout close the connection, preserve any verified receipt and mark unverified effects unknown. An effect admitted immediately before takeover may finish afterward. If either executor can still dispatch, or its state is unknown, finish Chat with a warning and keep the restriction in section 2. Never substitute desktop clicks on the web page.

**Page execution.** Invalidate the generation in the service worker before awaiting page cleanup. Propagate revocation to the isolated page context. Recheck after each asynchronous wait and immediately before dispatching an event, using a short-lived permission for one effect. Recheck form submission triggered by [Enter](../../chrome-extension/page.js#L790-L827). Do not issue a fallback submit for a sensitive effect whose first submission is uncertain. The worker must wait for active operations to settle or explicitly identify an unresolved outcome. No restored session metadata can restore the right to apply actions after a worker restart.

**Policy and routing.** Keep existing site grants. Only use verified file identity to admit a specific file deletion to the approval flow. Preserve existing blocks for unidentified deletion and other prohibited controls. Do not inherit [automatic Send and Enter paths](../../internal/browseruse/desktop_actions.go#L130-L162). The current [download verifier](../../chrome-extension/downloads.js#L15) recognizes images. It cannot establish the identity of a general downloaded report. Use the local text-file journey for acceptance. For unverified downloads, ask the user to identify the result.

**Returning from Chrome.** Keep a reference to the user's tab, never a grant to act on a future document. Suspend page effects and wait for acknowledgement before opening the native editor. For a native file chooser, require every check in section 3 before transferring control. Return through a separately authorized activation of the original tab and window. Verify the document, account and destination before reading page content. If the user selected a different tab or if the site permission expired, pause for recovery.

### 6. Native platform adapters and floating controls

Both adapters expose the same operations to Go. Check readiness, open or identify an installed app, observe a window, act on a control, issue bounded pointer or keyboard input, obtain a permitted region, update the bar, revoke input and release resources. No native interface accepts arbitrary shell commands or raw model-supplied operating system handles.

#### macOS

* Keep the [macOS 13 deployment target](../../build-macos.sh#L5). Use Objective-C compiled through CGO. Keep AppKit operations on the application main thread. Exchange copied values and opaque references with Go, release native objects on their owning queues and reject callbacks for expired runs. Never block the main thread on agent, database or accessibility calls.
* Check [accessibility trust](https://developer.apple.com/documentation/applicationservices/1459186-axisprocesstrustedwithoptions) before execution. Explain [Input Monitoring](https://support.apple.com/guide/mac-help/mchl4cedafb6/mac) when input observation is unavailable. Recheck after the user returns from Settings. Ask for screen capture access only when a permitted image is needed. Test the packaged app after signing and updates.
* Locate the installed application by bundle and process instance. Use [AXUIElement](https://developer.apple.com/documentation/applicationservices/axuielement_h) to query the focused window, roles, labels, supported actions and bounds. Prefer an accessibility action when it preserves the user's text and selection. Only for targets with the P1 recipient acknowledgement, use short, verified [CGEvent](https://developer.apple.com/documentation/coregraphics/cgevent) sequences when necessary. Tag only Kabin's input using [source metadata](https://developer.apple.com/documentation/coregraphics/cgeventsource/userdata). A disabled or unresponsive event tap suspends automatic operation.
* Present a separate [nonactivating panel](https://developer.apple.com/documentation/appkit/nswindow/stylemask-swift.struct/nonactivatingpanel) and a click-through visual layer. Test full-screen Spaces, the menu bar, display cutouts and Retina scaling. Convert accessibility points into capture pixels using current window bounds and display scale. Invalidate mappings after a display change.
* Use [ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-in-macos) with a window filter. Use [single-frame capture](https://developer.apple.com/documentation/screencapturekit/scscreenshotmanager) where available. On the minimum target, validate a stream that consumes one complete frame and shuts down promptly. Release buffers on cancellation and refuse ambiguous or protected windows.

#### Windows

* Use Go with the existing [Windows bindings](../../go.mod) and system DLLs. Pin the UI message loop and [UI Automation worker](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-threading) to separate operating system threads. Initialize and release COM on the owning thread. Keep raw handles, COM references and callbacks inside the adapter. No new C++ build or helper executable.
* Locate the foreground process, window handle and focused control. Prefer [UI Automation control patterns](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-controlpatternsoverview) for Invoke, Value, Selection and Scroll. Inspect actual text after Unicode input. A provider timeout invalidates the target. Never block the stop path waiting for a provider.
* Use [SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput) only on a verified ordinary desktop with the P1 recipient acknowledgement. It is subject to Windows privilege restrictions. Treat a short write as an uncertain effect. Stop at UAC, protected desktops and elevated windows. Never request elevation to complete a task.
* Observe [mouse](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelmouseproc) and [keyboard](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelkeyboardproc) events on a dedicated message loop. Check injected flags and per-operation metadata. Hooks may be removed silently after a timeout. Test [Raw Input](https://learn.microsoft.com/en-us/windows/win32/inputdev/about-raw-input) as an independent physical-input signal, including touchpads. A responsive thread alone does not prove the monitor works.
* Use a topmost [nonactivating window](https://learn.microsoft.com/en-us/windows/win32/winmsg/extended-window-styles) for controls and a separate transparent drawing layer. Honor the [per-monitor DPI manifest](../../build/windows/wails.exe.manifest#L11), negative monitor origins and scale changes. Capture only the [bound window](https://learn.microsoft.com/en-us/windows/win32/api/windows.graphics.capture.interop/nf-windows-graphics-capture-interop-igraphicscaptureiteminterop-createforwindow). Discard blank, protected or stale frames.

#### Shared interaction details

The compact bar shows the app or site and current step, such as “TextEdit · Đang lưu 3 mục”. Show totals only when known. Its expanded view lists verified milestones, pending decisions, timeouts and recovery guidance. Keep the stop target fixed. Let users reach controls with the keyboard and screen readers. Restore focus only after verifying the original target. Hide or relocate effects when they cover the target. Never move the physical pointer purely to animate an accessibility action.

Use the [existing extension pointer](../../chrome-extension/page.js#L450) as the visual reference. The extension draws page effects during web steps. The native adapter draws them during desktop steps. Only the control bar remains throughout. Respect disabled effects and reduced motion, and show progress with text even when effects are off. After completion, restore Chat if still appropriate. Otherwise offer a notification linking to the original conversation without stealing focus.

### 7. Image handling and limits

The [ACP image capability](https://agentclientprotocol.com/protocol/v1/initialization) says an agent accepts [inline images](https://agentclientprotocol.com/protocol/v1/content). It does not describe agent storage. Keep vision off until an exact platform, CLI version, adapter and model combination has passed retention checks. An unknown or changed configuration starts text-only. Never change providers to get image support without the user's choice.

Require a specific missing detail after structured observation. Validate scope, image budget, capability, permission and a safe region **before capture**. Crop and mask locally, exclude the panel and unrelated windows, verify the target again and discard on change. On Chrome, reject targets where a safe crop cannot be identified. Do not pass a full tab image to the agent as a convenience. Prevent both automatic observation captures and explicit screenshot attachments in mixed mode, including the final disk writer. Never persist observation bytes, base64, previews or marked-up screenshots in Chat, audit, diagnostics or temporary files.

Release all owned buffers on completion, timeout and cancellation. Memory release cannot guarantee secure erasure of copies in another process. Check CLI histories, crash reports and temporary storage with synthetic data. Keep images disabled if local retention cannot be ruled out for the tested configuration. Remote provider retention is a separate question. Do not claim local processing merely because the adapter runs on the machine.

Use the product plan's trial limits across the entire run. Start with 30 decisions, three images, two additional reads without progress per step and 15 active minutes. A handoff resets none of them. After five paused minutes, close the ACP session and discard permissions. A later explicit Resume needs a new session and fresh observation. Never resubmit a pending action. Report partial results on exhaustion. Treat these numbers as trial parameters pending measurement.

### 8. Existing storage and crash recovery

Extend the transaction in [CreateChatTurn](../../internal/store/chat.go#L312) to commit the conversation if needed, the unique run, one agent session and a request fingerprint in the first audit event together. Recheck the run ID and history generation inside that transaction. If another start wins, roll back all tentative rows and resolve the winner against the original input. Do not start work on a failed or uncertain commit. Look up the same ID to reconcile it.

Keep the existing run-plus-agent session identifier. Use the logical agent identifier `computer` and keep the selected CLI ID separately. Empty repository and worktree fields are valid for this task. Do not overwrite the conversation's Coding permission preset. Extend [history ownership checks](../../app.go#L341) to include the new coordinator.

| Existing data | What to write | What to recover |
|---|---|---|
| Conversations, runs and agent sessions | Redacted prompt, chosen CLI, run ID derived from the submission ID, active or terminal status, times | The original conversation and run for every matching retry |
| Existing `app_settings` | Current random history generation and, while needed, the pending action record | Reject deleted requests and prevent premature control transfer. Neither value authorizes execution. |
| [Audit events](../../internal/store/sqlite.go#L628) | Request fingerprint at creation, then a versioned `computer_step` event with step ID, actor, action category, generation, phase, elapsed time, decision and result codes | Last verified milestone and whether an effect might have occurred |
| Existing Chat reply event | One filtered `agent_message_chunk` containing confirmed outputs, incomplete work, uncertainties and safe next steps | A readable reply even when the feature is disabled |

**Before dispatch.** For Computer Use, commit the mutation intent and a pending action record in one transaction before granting permission to act. Keep the pending record in the existing `app_settings` table. Store the actor type, opaque run, executor instance, generation and action identifiers and the minimal recovery evidence defined in P1. This record survives history deletion and carries no permission. The shared gate also requires a pending record for standalone, popup and verification actions that can change state. These paths retain their existing history format. Never overwrite an outstanding record. If the commit fails, issue nothing. Recheck the live generation after the commit and immediately before dispatch. Pause and Stop close the gate without waiting for the transaction.

**Recovery.** The coordinator reads the pending record under the native guard before enabling any shared input path. If the store is unreadable, keep input disabled. Reconnect for status or revocation only. Clear only the matching record after establishing that input for that action has stopped under section 2, even if the outcome is unknown. A failed clearance keeps automation blocked. A delayed reply can supply evidence for its own action only. It cannot clear a newer record, recreate history or start work.

Record dispatch, acknowledgement and verification separately. A crash between intent and recorded outcome means **unknown**, even if no delivery record exists. Record revocation without delaying input shutdown. Never store a reusable approval, raw observation, private typed value, target token or complete provider error. A user-requested output path belongs only in the filtered reply when appropriate.

Finish with a transaction that changes only an active run, updates the matching session and appends one reply. A second completion that finds no active row emits no extra text. Use existing run states for compatibility. A verified success maps to Done, user cancellation to Cancelled and failure to Failed. Explain partial or uncertain results explicitly in the reply. Only an active run with confirmed loss of its owner is shown as Interrupted. Reconcile an interrupted run from durable evidence without silently retrying. Preserve all terminal results. Do not restore approvals or execution on restart.

**Deletion and late starts.** Stop the matching run before deleting a conversation, clearing history or closing the application. Serialize deletion with start. Rotate the history generation in the same transaction that removes history, including its request fingerprints. Retain the independent pending action record until control is safe. Look up an existing run first so retries for surviving conversations still work. For a missing run, require the current generation in all cases. Also require either a valid existing conversation or the original new-conversation marker. This also rejects delayed first starts from other drafts after deletion. Preserve only the unaffected unsent drafts for a deliberate new Send. Never let late callbacks recreate records.

If final persistence fails, keep the local outcome visible and retry only the write. Do not repeat the app action. No new SQLite table, column or migration is required.


## Alternatives Considered

### Alternatives from the concept review

These comparisons follow the [original alternatives](../planings/computer-use/concepts_brief.md#alternatives-weighed). The review retained manual transfer as a comparison for measuring user benefit.

| Alternative | Where it helps | Why it was set aside or retained |
|---|---|---|
| Start an independent Browser Use run at every handoff | Reuses the existing public entry point with little integration work | [Start creates its own Chat turn](../../internal/browseruse/desktop.go#L200-L240) and [work starts a planner](../../internal/browseruse/desktop.go#L562-L583). Separate cancellation, approval and completion paths could leave one side active after takeover. Use one owner and delegate the tab operations. |
| Use desktop coordinates to click through Chrome | A single pointer driver could work without the extension | A coordinate cannot establish the permitted origin, document or intended control after navigation. A denied site grant would cease to protect the user. Restore the extension connection or let the user take over. |
| Send a capture on each step when the agent supports images | Removes an extra round trip when a canvas cannot be read as controls | Most native controls and page fields do not require pixels. Routine captures increase data exposure and agent input. Advertised image support also gives no storage guarantee. Require a specific visual need and a verified configuration. |
| Keep Browser Use plus manual copy and paste | Requires no native input permissions and gives the user direct control over placement | Retain as the comparison for journey 1 and as a recovery path. It leaves the user responsible for carrying data and checking destinations. Reconsider expanding automation if it fails to reduce active effort. |

### Architecture decisions made during drafting

The author chose the in-process panel, shared Chrome connection, existing audit history, direct Go calls on Windows and Objective-C through CGO on macOS. The following trade-offs explain those choices and when to reopen them.

| Alternative | Benefit | Decision and condition for reconsideration |
|---|---|---|
| Separate process for controls and desktop execution | An independent process can remain responsive if the main application hangs. | **Rejected by author:** A second executable adds permission checks, packaging and loss-of-contact handling. Reopen if the native panel cannot stay responsive during the WebView and provider stall tests. A whole-process hang remains a limitation. |
| Dedicated Chrome interrupt connection | An interrupt could travel while the ordinary connection is saturated. | **Rejected by author:** A second connection needs its own lifecycle and trustworthy association with the right task. Test the priority queue under maximum frame size and delayed replies. Revisit if measured interruption delay is unacceptable. |
| Separate table for individual effects | Direct lookup and uniqueness constraints simplify recovery queries. | **Rejected by author:** Existing ordered events and a conditional final transaction cover the required history without migration. A new table cannot prove delivery when a remote receipt is missing. Revisit if recovery scans exceed the measured budget. |
| C++ layer using the Windows SDK | Native wrappers can simplify COM and graphics object lifetimes. | **Rejected by author:** The extra toolchain and packaging step would change the Windows build. Verify direct Go calls for thread affinity, callback lifetime and cleanup before widening support. |
| Linked Swift library on macOS | Swift offers native facilities for asynchronous Apple APIs. | **Rejected by author:** This adds a build and link step with a deployment target that must match the app. Verify the CGO boundary on the packaged application, especially cancellation during callbacks. |

## Non-Functional Requirements

* **Control and privacy.** A wrong-target action, unapproved effect, automated manual-only step, duplicate submission, automatic resume or saved observation image blocks release of the affected capability. A missing or incompatible extension must never broaden desktop authority.
* **Responsiveness.** Measure physical input, local revocation, Chrome acknowledgement and the last effect separately. The preliminary local target is at most 100 ms at the 95th percentile. Report the slowest observation as well. A fast UI update is insufficient evidence of cancellation.
* **Compatibility.** Keep standalone Browser Use, old Chat history, existing signed-in agents and the current database format usable when Computer Use is off. The same safety restriction still applies to unresolved commands. Browser automation requires the P3 pair in both modes. An incompatible installation must still permit non-browser Chat and manual work. Unsupported image handling must not disable an otherwise eligible text-only configuration.
* **Recovery.** Disabling the feature prevents new work before revoking current control. Clear the monitor, pending decisions, visual layers and transient data. Retain a readable history. After restart, return prior results on retry. Require a fresh request for new work.


## Detailed Implementation Plan

### Target files to create or modify

Paths are relative to the repository root. Each path appears once, at its first change. Later phases extend the same files. P0 permits synthetic content only in an explicitly enabled test build.

| Stage | Change | File | Work and reason |
|---|---|---|---|
| P0 | Create | `docs/computer-use-qualification.md` | Record OS, architecture, signing identity, agent, adapter, model and extension versions. Record pass, fail or untested for takeover, controls, output and local retention so untested configurations cannot inherit support. |
| P0 | Modify | `app.go` | At startup choose the opt-in probe or normal services. In P1 acquire publisher ownership before store or bridge startup and expose read-only recovery status. Check pending work before enabling input. Stop the matching run before close, deletion, clearing or shutdown. Handle Computer Use-only history when the Coding coordinator is unavailable. |
| P0 | Create | `app_computer_probe.go` | Compile only with the kabin_probe tag. Select the isolated test startup and drive the packaged probes from a local test gesture. |
| P0 | Create | `app_computer_probe_disabled.go` | Compile without kabin_probe. Always select ordinary startup. Expose no probe controls or Wails method. |
| P0 | Create | `internal/computeruse/native/probe.go` | Include only in the tagged build. Exercise the native bar, event monitor and simulated dispatch gate with synthetic targets. |
| P0 | Create | `internal/computeruse/native/adapter.go` | Start with the probe lifecycle and health signal. In P2, define the native lifecycle and in-memory window references. Share coordinate validation, input release and expiry rules without importing the parent coordinator. |
| P0 | Create | `internal/computeruse/native/panel.go` | Start with synthetic progress, Pause, Resume and Stop. In P2, produce live panel states, fixed Stop placement, progress labels, English and Vietnamese control text, keyboard navigation, reduced motion and hit regions. |
| P0 | Create | `internal/computeruse/native/adapter_darwin.go` | Connect Go to Objective-C on the main thread in P0. Link AppKit, ApplicationServices and CoreGraphics for the packaged probe. Expand adapter operations in P2 and add ScreenCaptureKit for P4. Own callback handles and reject stale callbacks. |
| P0 | Create | `internal/computeruse/native/kabin_darwin.h` | Declare probe callbacks. In P2, declare the private C boundary for copied values, handles, callbacks and release functions. Prevent native code from retaining Go-owned memory across calls. |
| P0 | Create | `internal/computeruse/native/input_darwin.m` | Observe physical input without injecting events. In P2, run the passive event tap, tag generated events, check signal health and interrupt short mouse, drag, scroll and Unicode sequences. |
| P0 | Create | `internal/computeruse/native/panel_darwin.m` | Create the AppKit probe panel and deliver Stop on the main thread. In P2, add click-through effects. Support Spaces, menu bar offsets, VoiceOver and target restoration. |
| P0 | Create | `internal/computeruse/native/adapter_windows.go` | Start a dedicated probe message loop. In P2, own Windows native handles, thread-affine loops, app discovery and foreground validation using Go and system APIs. |
| P0 | Create | `internal/computeruse/native/input_windows.go` | Observe physical input without injecting events. In P2, handle low-level events, Raw Input qualification, tagged SendInput, partial writes and conservative suspension when monitoring is unreliable. |
| P0 | Create | `internal/computeruse/native/panel_windows.go` | Create the native probe window and deliver Stop. In P2, add the visual layer, scaled hit testing, accessibility labels, keyboard control and display changes. |
| P0 | Modify | `internal/acp/client.go` | Classify inbound requests synchronously before callbacks and response delivery for planning-only clients. Preserve all other clients. |
| P0 | Modify | `internal/acp/prompt_options.go` | Separate agent-reported selection evidence from the ordinary UI cache. Validate configuration snapshots and drift before any guarded update is applied. |
| P0 | Modify | `internal/acp/temporary_session.go` | Provide a separate guarded launch path with an invalidation signal before initialization and cancellation through process cleanup. Keep existing callers unchanged. |
| P0 | Modify | `internal/acp/client_test.go` | Use the pipe harness for permission-only attempts, unknown requests, tool updates, ignored model changes, mid-session drift, cancellation races and Coding broker regression. |
| P0 | Create | `internal/computeruse/planner_guard.go` | Bind each attempt to its session, grant generation and cancellation state. In P0 accept only synthetic probes. P4 integrates the guard with the live coordinator. |
| P0 | Create | `internal/computeruse/planner_guard_test.go` | Race invalidation with a plausible reply and a pending dispatch. Check configuration drift, refusal, no fallback and no exposure of live content. |
| P0 | Create | `internal/computeruse/capabilities.go` | Start with no live profiles. Record P0 text qualification. In P4 keep verified provider and image eligibility keyed by exact platform, CLI, adapter, agent-reported model, effort, mode and effective tool restrictions. Default unknown image combinations to text-only and disallow unconfined agents. |
| P0 | Create | `internal/computeruse/native/probe_test.go` | Test the monitor and panel contracts with simulated events. Only the tagged application provides evidence about packaged permissions. |
| P0 | Create | `internal/computeruse/retention_test.go` | Use synthetic in-memory image data and a fake transport for cancellation and retention checks. Do not infer live image eligibility. Link each result to the separate OS-level write trace required by E02. |
| P0 | Create | `chrome-extension/tests/computer-use.html` | Provide synthetic issues, a QA recipient, protected controls and a local upload target. Use the independent receiver for delivery and upload evidence. |
| P0 | Create | `internal/browseruse/computer_fixture_test.go` | Run the opt-in loopback receiver in a separate test process. Serve the fixture, hold replies after acceptance and count attempts and upload bytes across Kabin restarts. |
| P1 | Create | `internal/control/owner.go` | Hold publisher ownership separately from the reservation for an active or paused task. Reject writers that lost ownership. Issue bounded execution rights for one surface, invalidate generations atomically and reject competing starts. |
| P1 | Create | `internal/control/owner_darwin.go` | Hold the exclusive file lock, identify the audit login and read the boot session for recovery. Reject a second owner without rewriting its connection details. |
| P1 | Create | `internal/control/owner_windows.go` | Lock the shared file across logins with LockFileEx. Identify the process login session and sample system uptime for recovery. Recheck pending actions after owner loss. |
| P1 | Create | `internal/control/owner_test.go` | Test races among two starts, owner exit, revocation, repeated stop and a late release from an earlier generation. Block competing entry points after restart until the prior executor can no longer issue input. |
| P1 | Create | `internal/control/identity_darwin.go` | Use Security.framework through CGO to create and recover a device-only installation key. Report unavailable or missing keys without replacing them. |
| P1 | Create | `internal/control/identity_windows.go` | Protect the installation key with machine-bound and user-bound Windows DPAPI protection in a user-private file. |
| P1 | Create | `internal/control/recovery.go` | Authenticate the pending record, validate the required participants for its action class and clear only after proof. Keep recovery separate from dispatch. |
| P1 | Create | `internal/control/recovery_test.go` | Cover delayed target consumption, copied profiles, missing keys, altered records, worker-only calls, failed first binding and blocked downgrade. |
| P1 | Modify | `internal/browseruse/bridge.go` | Verify protocol and interactive login before admitting a peer in P1. In P3 add frame correlation, priority interrupts, bounded writes, pending-record checks and recovery-only connections. |
| P1 | Modify | `internal/browseruse/desktop.go` | Verify the peer before registration. In P3 guard every route including popup requests. Remove automatic Chrome launch from connection waiting and recovery. Keep standalone planning and screenshot writes outside mixed steps. |
| P1 | Create | `internal/browseruse/bridge_test.go` | Test clean and pending startup, stale hosts, two logins and rejected popup frames in P1. Extend in P3 for reply ordering, priority, disconnect and recovery. |
| P1 | Modify | `internal/browseruse/host.go` | Accept only the versioned desktop relay. Reject direct start and import messages before starting a planner or accessing files. Preserve shared planner helpers used by Desktop. |
| P1 | Modify | `internal/browseruse/host_test.go` | Test protocol refusals before side effects, including a delayed import and a legacy start while the owner is disconnected. |
| P1 | Modify | `internal/browseruse/images.go` | Retire the direct database-opening importImage entry point. Preserve validated output reading for the publisher. |
| P1 | Modify | `internal/store/browser_images.go` | Require a valid existing browser run and matching conversation for desktop output import. Never synthesize a missing turn during import. |
| P1 | Modify | `internal/store/browser_images_test.go` | Change the existing duplicate test to start a browser turn and supply its run ID. Verify the preview after completion. Reject empty IDs and late imports racing single or bulk deletion. |
| P1 | Create | `internal/computeruse/types.go` | Define task identity, phases, revisioned snapshots, effects, evidence, failure codes and the narrow planner, desktop and browser contracts. Keep private payloads out of UI events. |
| P1 | Create | `internal/computeruse/route.go` | Recognize explicit and mixed desktop requests. Preserve existing web and coding routes. Handle quotations, instruction questions, disabled mode, retries and unsupported attachments predictably. |
| P1 | Create | `internal/computeruse/coordinator.go` | Serialize state changes for one task. Own start, control, budget, cancellation and one final reply. Resolve matching duplicates to the original run. Reject changed input or a stale start without creating another turn. |
| P1 | Create | `internal/computeruse/step.go` | Resolve observation references, check focus, prepare a single effect, record intent, dispatch and verify. Detect loops and prevent retries after an unknown outcome. |
| P1 | Create | `internal/computeruse/policy.go` | Match supported destinations before reading content and again before input. Classify the combined effect under Option C. Bind one-use decisions to the exact target and contents. Never issue an approval request for a user-only action. |
| P1 | Create | `internal/computeruse/takeover.go` | Close the input gate before cancellation or disk work. Manage held inputs, handoff acknowledgements, trusted panel gestures and re-observation after Resume. |
| P1 | Create | `internal/computeruse/coordinator_test.go` | Use controlled clocks, fake executors and delayed planner replies to force every state transition, including pause during switching and shutdown during a pending save. |
| P1 | Create | `internal/computeruse/policy_test.go` | Cover all Option C routes, one-use expiry, changed recipients, Enter, deceptive labels, excluded surfaces, unsafe file choosers and rejected model requests for new authority. |
| P1 | Create | `internal/computeruse/route_test.go` | Test Vietnamese and English requests, voice transcripts, quotes, web-only commands, project contexts and duplicate submissions. |
| P1 | Modify | `internal/store/chat.go` | Share the transaction-scoped turn inserts. Rotate the history generation inside DeleteConversation and ClearAllChats. Preserve dependent cleanup and returned paths. |
| P1 | Modify | `internal/store/sqlite.go` | Factor redacted audit insertion so the current transaction can perform it without acquiring another connection. |
| P1 | Create | `internal/store/computer_use.go` | Reuse `app_settings` for the opt-in preference, history generation and pending action record. Bind each request in the Chat creation transaction. Guard dispatch, conditional clearance, finalization and recovery. |
| P1 | Modify | `internal/store/chat_test.go` | Cover the original Chat caller and both deletion paths with and without a pending action. |
| P1 | Create | `internal/store/computer_use_test.go` | Open an existing database, test missing settings, rollback at each write, reopen after an ambiguous commit, concurrent starts, lost replies, changed input, duplicate completion, redaction, generation rotation and recovery after deletion. |
| P1 | Create | `app_computer_use.go` | Bind the nine operations in the technical plan to the existing App. Validate inputs and scope, localize recoverable failures and publish sanitized progress through the Wails emitter. |
| P1 | Create | `app_computer_use_test.go` | Test unavailable services, stale control requests, app shutdown, history ownership, late callbacks after deletion and the history path with storage and drivers but no Coding coordinator. |
| P2 | Create | `internal/computeruse/native/recipient_test.go` | Use a controlled test window with a pausable event consumer and per-segment acknowledgements. Exercise stalled recipients without injecting into unrelated apps. |
| P2 | Create | `internal/computeruse/native/access_darwin.m` | Check access, activate an installed app, inspect a bounded accessibility subtree and verify the bound control and read back synchronous AX changes. |
| P2 | Create | `internal/computeruse/native/access_windows.go` | Implement direct COM calls for the bounded UI Automation tree and control patterns. Release objects on the owning thread, isolate slow providers and verify synchronous control changes. |
| P2 | Create | `internal/computeruse/native/adapter_test.go` | Test coordinate conversion, stale targets, click-through regions, gesture release, unknown source events and held-input cleanup with synthetic data. |
| P2 | Create | `internal/computeruse/native/adapter_darwin_test.go` | Verify permission transitions, callback cleanup, disabled event taps, moving windows and unavailable capture APIs on the macOS baseline. |
| P2 | Create | `internal/computeruse/native/adapter_windows_test.go` | Verify structure sizes and callback lifetimes on the supported architecture, stale handles, UIA timeouts, input-monitor loss, privilege failures and mixed DPI. |
| P3 | Modify | `internal/browseruse/desktop_actions.go` | Expose preview evidence needed for effect checks. In mixed mode require verified file identity, explicit approval for sends and stricter handling of unknown effects. Keep legacy behavior isolated. |
| P3 | Create | `internal/browseruse/computer_session.go` | Pin identity, allocate the first binding nonce before injection, collect class-specific acknowledgements and handle status-only reconnects without a new planner or Chat turn. |
| P3 | Modify | `internal/browseruse/verify_server.go` | Route all four endpoints through the shared reservation and command classification. Do not enable the server as part of this feature. |
| P3 | Create | `internal/browseruse/computer_session_test.go` | Verify both handoff directions, old-pair refusal, refusal to launch Chrome, first-bind interruption, missing worker or page proof, tab drift, no capture by default, blocked attachment writes and uncertain effects after interrupted calls. |
| P3 | Modify | `internal/browseruse/desktop_actions_test.go` | Pair mixed and standalone tests for Send, Enter, upload, generic deletion and identified file deletion. |
| P3 | Modify | `internal/browseruse/verify_server_test.go` | Check that a verification request cannot take over a live reservation or bypass a pending action after restart. |
| P3 | Modify | `chrome-extension/manifest.json` | Set the proposed minimum worker version to 0.10.0. Preserve the extension ID, host registration, permissions and existing grants. |
| P3 | Modify | `chrome-extension/panel.html` | Replace the old standalone task form with a static pointer to Chat and the supported popup. Remove its script reference. |
| P3 | Modify | `chrome-extension/panel.js` | Retire the direct native planner, injection, download and action handlers. Leave the module inert even if loaded directly. |
| P3 | Modify | `chrome-extension/downloads.js` | Remove the direct import_image sender. Retain download identification and verification for publisher-owned output. |
| P3 | Modify | `chrome-extension/popup.js` | Show compatibility and connection failures. Disable reads, previews, prompt changes and task starts without a compatible desktop reservation. Keep manual revocation reachable. |
| P3 | Modify | `chrome-extension/desktop-bridge.js` | Negotiate the relay and worker protocol for every browser entry point, track the one active generation, prioritize interrupts, separate pinned reads from mutations, mediate local popup requests and deferred hooks, restrict images and track work through disconnect. Return matching worker and page evidence or unknown. |
| P3 | Modify | `chrome-extension/page.js` | Split out an inert first-binding entry point and correlate it with the preallocated nonce. Add a revocable check in the isolated page immediately before each effect, including implicit form submission. Report pending dispatches and acknowledge revocation only after they drain. Share the cursor and edge effects without drawing a second pointer. |
| P3 | Modify | `chrome-extension/tests/actions.html` | Extend the browser harness with synthetic revocation races, stale previews and duplicate activation against the local fixture. Preserve standalone tests. |
| P4 | Create | `internal/computeruse/planner.go` | Use only a P0-qualified installed text profile with the guarded ACP path, use one scoped ACP session at a time, limit input and output, parse one allowed step, reject foreign tools and stop on quota or access failure. |
| P4 | Create | `internal/computeruse/observation.go` | Filter accessibility and page data, request deeper reads, sanitize target references and enforce image need, strict scope, redaction, size and per-task limits. |
| P4 | Create | `internal/computeruse/native/capture_darwin.m` | Acquire a single allowed window region, select an available ScreenCaptureKit path and release image and stream resources on all exits. |
| P4 | Create | `internal/computeruse/native/capture_windows.go` | Capture a verified window through Windows Graphics Capture using Go bindings, crop and reject stale or protected frames, and release graphics resources. |
| P4 | Create | `internal/computeruse/planner_test.go` | Test agent capability changes, wrong action types, malformed replies, quota exhaustion, tool attempts, expired sessions and excessive inputs. |
| P4 | Create | `internal/computeruse/observation_test.go` | Check secret filtering, untrusted instructions, unsupported images, mask and crop boundaries, no image on a complete structured read and zero bytes in audit payloads. |
| P4 | Modify | `frontend/src/App.tsx` | Check Computer Use readiness separately from Coding availability. Keep one ID across routing and retries before Chrome or Coding dispatch. Bind start and terminal results to the original draft and conversation. Preserve the user's active conversation and restore Chat without stealing focus. |
| P4 | Modify | `frontend/src/components/PromptComposer.tsx` | Offer the Computer Use control beside Browser Use. Permit eligible non-project follow-ups without a Coding coordinator. Integrate readiness, voice input, unsupported attachment feedback and run-aware control availability. |
| P4 | Modify | `frontend/src/types/kabin.ts` | Define the UI projection of task phases, reason codes, permitted controls and outcomes. Keep it separate from Coding permission presets. |
| P4 | Modify | `frontend/src/i18n.ts` | Add English and Vietnamese copy for setup, privacy, user-only steps, one-time approval, interrupted runs and verified or uncertain results. |
| P4 | Create | `frontend/src/features/computeruse/useComputerTask.ts` | Subscribe to events, fetch snapshots after reconnect, reject out-of-order revisions and clear memory-only prompts after expiry. |
| P4 | Create | `frontend/src/features/computeruse/ComputerTask.tsx` | Display setup, readiness, active controls and a trusted approval view in Chat. Share the decision identity with the native panel so only one response can win. |
| P4 | Create | `frontend/src/features/computeruse/computer-use.css` | Style the Chat controls, focus indicators, wrapping and reduced motion. The native bar stays outside the WebView. |
| P4 | Create | `frontend/src/features/computeruse/useComputerTask.test.ts` | Test eligibility without a Coding coordinator, routing responses, live and terminal snapshots, stale approvals, control visibility, localization keys and switching conversations with the existing test runner. |
| P4 | Regenerate | `frontend/wailsjs/go/main/App.js` | Expose the new Wails methods before the macOS build that skips binding generation. |
| P4 | Regenerate | `frontend/wailsjs/go/main/App.d.ts` | Match the Go method signatures and prevent frontend calls with missing decision identity. |
| P4 | Regenerate | `frontend/wailsjs/go/models.ts` | Keep exported request and response types aligned with the bound application. Review generated output for accidental private fields. |
| P5 | Modify | `README.md` | Link the feature guide, available capabilities, requirements and documented takeover limitations. |
| P5 | Modify | `docs/macos.md` | Add packaged permission checks, access revocation, panel recovery and binding regeneration instructions for the existing macOS build. |
| P5 | Create | `docs/computer-use.md` | Document setup and recovery on both platforms, Windows privilege boundaries, supported configurations, disable behavior and safe examples in Vietnamese. |
| P5 | Modify | `chrome-extension/README.md` | Document the minimum pair, replacement of the registered native host, old worker shutdown, release checks and local fixture startup on both systems. |
| P5 | Modify | `internal/README.md` | Document control ownership, module responsibilities and the absence of a worktree dependency. |
| P5 | Modify | `frontend/src/features/README.md` | Explain Chat state and native control responsibilities to avoid a second independent execution loop. |
| P5 | Modify | `docs/planings/computer-use/kiem-thu.md` | Link qualification evidence and distinguish executed cases from proposed release thresholds. Keep the original 24 case identifiers stable. |

No deletion is planned. Reuse the current database schema, Go and npm dependencies, Wails shell, native host executable, provider manifest, app identifier and existing signing targets. The feature preference belongs in the existing settings table. Use platform file suffixes and CGO linkage scoped to macOS. The checked-in build scripts and runtime bindings stay unchanged. A new dependency, permission or executable requires an explicit design update before implementation.

### P0 · Run the packaged probes

Use the normal Wails executable and application identity. Build the probe entry point only with the `kabin_probe` [Wails build tag](https://v2.wails.io/docs/reference/cli/). Require the launch argument `--computer-use-probe` as well. With both present, branch at the start of `App.startup` before normal storage, bridge, worktree or automation startup. Show a native test prompt and wait for a deliberate local Start gesture. Cancelling exits the probe. A tagged launch without the argument starts normally. Production builds omit the probe and ignore the argument. No URL, agent, Wails method or stored preference can start a probe.

Build the frontend first with the checked-in bindings. Use a controlled test account on each machine with synthetic documents. Record the OS, architecture, binary digest, signing identity and effective permissions separately for each build.

| Platform | Build and launch from the repository root | Evidence |
|---|---|---|
| macOS | Use the deployment flags and tool path from `build-macos.sh`. Run `wails build -s -skipbindings -m -nosyncgomod -tags "kabin_probe"`, verify the bundle with the script's signing check and launch `open -n build/bin/kabin.app --args --computer-use-probe`. | Check the packaged AppKit panel, event tap and Accessibility trust before and after revocation. Record the actual permission identity. |
| Windows | From the native Windows checkout, run `wails build -s -skipbindings -m -nosyncgomod -tags "kabin_probe"` and launch `.\build\bin\kabin.exe --computer-use-probe` as a standard user. | Check the native panel and mouse and keyboard monitors with an ordinary foreground window. Exercise signal loss and a protected desktop handoff without elevation. |

The tagged bootstrap owns and closes the native monitor and planner probe on cancellation or shutdown. The panel displays a synthetic step, Pause, Resume and Stop. The monitor records signal type and timing only. A local fake executor counts attempted and admitted steps while a fake provider or the WebView stalls. Physical input must close its gate before the next step. Only deliberate Resume can rearm it. Never grant the P0 probe desktop injection or control of a real tab. Use synthetic frames and a fake transport to test cancellation and local buffer handling. Mark real input, live screenshots, provider image retention and real delivery **untested** until the corresponding P2–P4 trials. Verify the release package cannot enter test mode with the same argument.

#### Restrict the ACP planner before any live observation

1. Begin with no qualified profiles. In the tagged build, select one installed, signed-in text configuration on each OS through the existing driver manager. Record the exact platform, CLI executable and version, adapter version, model, launch arguments and effective tool restrictions without credentials. Before qualification use synthetic inputs exclusively. Check effective settings against the reviewed profile as specified below. No fallback to another agent, model or preset.
2. Require enforced restrictions against independent tools, file changes, shell execution and desktop or browser control. In a disposable test environment inspect attempted external actions with independent process, file and fixture monitoring using synthetic prompts. Document the restriction mechanism and evidence per profile. Denial of an ACP request alone cannot qualify a CLI. Missing proof, a changed configuration or an observed side effect keeps that profile disabled. Retain the fake planner if none qualifies. Record passing profiles in the reviewed capability list. Recheck the match before each session, including after Resume.
3. Install the guard in the temporary ACP client before initialization. Assign an attempt ID and cancellation signal. Check each decoded frame synchronously in the reader before `updateConfig`, normal callbacks, permission handling or reply delivery. Match responses to a pending request, phase and session. Reject replayed IDs, unknown notifications, malformed messages, inbound requests including `session/request_permission`, and all tool events including `tool_call` and `tool_call_update`.
4. Serialize invalidation with the last check at each release of goal, text or image data, each proposal acceptance and each dispatch. Require the same live attempt, generation and pinned profile. Invalidate on the first violation, discard buffered output and unissued proposals, close the gate and signal the coordinator before asynchronous cancellation. Deny requests where possible, cancel the prompt and terminate the temporary process group. Late replies cannot reopen the gate. Reconcile an already dispatched action under P1. Keep ordinary Coding and standalone browser planners on their existing ACP paths.

**Evidence for the guarded session**

| Phase | Allowed agent evidence and transition |
|---|---|
| Establish | Read the original `session/new` result. Accept `models.currentModelId` or the identified model selector in `configOptions` when no change is needed. Require all reported sources to agree. Check the exact effort, mode and other settings required by the profile. Use stable option IDs, categories, types and typed current values. Reject ambiguous, incomplete or unrecognized configurations. |
| Select | Serialize changes with no live prompt in flight. For each requested change require a complete matching `session/set_config_option` result with `configOptions` or a fresh same-session `config_option_update` after the setter succeeds. Allow only that requested transition. After the last change require evidence for the whole effective selection. A bare `session/set_model` success, a requested value copied into [local state](../../internal/acp/prompt_options.go#L111-L148) or a subsequent `PromptOptions()` read cannot qualify a profile. Reject ignored selections and missing or stale reports. |
| Pin and plan | Freeze the normalized effective configuration, tool restrictions and media eligibility. Permit only `session/update` for the bound session with `agent_message_chunk` containing text for the outstanding prompt or `config_option_update` repeating the complete pinned settings unchanged. Any addition, removal, drift, unknown progress event or attempt to change selection invalidates the attempt. Validate the final prompt response separately before accepting one proposal. |

P0 pipe tests and P4 use the same guarded client. Requalify from scratch on a new session or Resume. Agent reports cannot establish independent CLI confinement or image eligibility. If any required evidence is absent, withhold live data and keep the fake planner for tests.

### P1 · Own the shared resources and record work atomically

#### One publisher across login sessions

Resolve the existing database directory once. Use a persistent, user-private `control.lock` file beside `kabin.db` on a local filesystem. Both the database and `browser-host/desktop-bridge.json` belong to this lock. Acquire it before opening the store for writes, running startup reconciliation or calling `NewDesktop`, which publishes the bridge immediately. On macOS take a nonblocking exclusive `flock`. On Windows take a nonblocking exclusive [LockFileEx](https://learn.microsoft.com/en-us/windows/desktop/api/fileapi/nf-fileapi-lockfileex) lock on byte zero of the same file across logins. Keep a non-inheritable handle open. Never rename, replace or unlink the lock file.

If the lock or paths cannot be verified, report Busy or Unavailable and leave shared resources untouched. A second instance can retry after release. On session switch revoke input. On shutdown revoke first, drain bounded cleanup, remove only the owner's rendezvous, close shared writers and release the lock last. After owner death the next publisher enters recovery before accepting work.

**First connection in P1.** For clean and pending databases alike, bind the publisher to its interactive login before publication. On every authenticated handshake the installed relay obtains its own macOS audit session ID or Windows process session ID from the OS. Never forward a login claim supplied by the extension. Require the supported relay protocol, rendezvous token and a verified match with the publisher's live session before peer registration, popup handling or control. A browser PID or token alone is insufficient. Reject missing, stale or foreign identity. If the platform cannot verify the session, withhold the bridge. In P1 and P2 use simulated executors for control tests, allow at most status on a clean store and withhold publication on pending recovery. Require replacement of the separately registered host before P1 integration tests, including clean startup. P3 adds recovery-only connections. Enable live mixed work only after P4 qualification.

**Native host boundary.** The separately installed [host](../../cmd/kabin-browser-host/main.go) must route only the versioned `desktop_bridge` handshake through [Serve](../../internal/browseruse/host.go). Reject legacy `start`, `import_image`, unversioned and unknown requests before driver initialization, file access, opening SQLite or returning actions. Reject direct commands on later frames too. Never fall back when the publisher is absent. Retire the [direct importer](../../internal/browseruse/images.go#L44-L55).

Only the publisher may import a user-requested browser download. Match the active authorized download, then in the write transaction require the original browser run ID, agent and conversation to still exist and match. Deduplicate accepted output. A deletion that commits first makes the import fail without creating a turn or attachment. Delete previously committed output through normal history cleanup. Computer Use observations never enter this path.

#### Transaction ownership

| Operation | Transaction and failure rule |
|---|---|
| Create a turn | Extract the existing inserts in `internal/store/chat.go` into a helper taking the caller's transaction. Retain the original `CreateChatTurn` wrapper for ordinary Chat. The Computer Use wrapper checks the submission and history generation, inserts the conversation if needed, unique run and session, then appends the request fingerprint and commits once. Only the confirmed winner can schedule work. |
| Append evidence | In `internal/store/sqlite.go`, share audit encoding and redaction between the normal writer and a writer using the supplied transaction. All reads and writes inside a transaction use that transaction. Calling the database-level `AppendAuditEvent` while holding the only connection can stall the caller. |
| Admit an effect | Under the publisher and task reservation, atomically insert the pending record only if absent and append the Computer Use intent. For a path without a Chat turn the pending record itself is the intent. Wait for commit and recheck revocation before sending. On failure or ambiguous commit, issue nothing and reconcile by ID. |
| Clear an effect | After positive stop evidence, compare and delete only the exact pending record. In the same transaction append the known result or uncertainty if the original history still exists. Never recreate deleted rows. A failed commit keeps input blocked. |
| Delete or clear | Stop affected work and serialize with starts. In both `DeleteConversation` and `ClearAllChats`, rotate the generation in the transaction that removes history and fingerprints. Preserve the pending record, existing dependent cleanup and returned file paths. On failure roll back everything. Clean up returned files only after commit. |

On an insert conflict or uncertain creation commit, close the transaction before looking up the original ID. Return the matching stored state or fail without dispatch. If the Coding coordinator is unavailable but the store and drivers are healthy, permit Computer Use in active, non-project conversations through its own readiness check. For Computer Use-only history, the publisher may close through the store's conversation-status update or delete through the same transaction above. Allow direct clear only after verifying all affected conversations belong to this path. Refuse mixed or project cleanup until the normal coordinator can release worktrees and live sessions. Never bypass the existing cleanup path when it is available.

#### Evidence required to release a pending action

Persist one authenticated record before granting an effect. Use the Chat run ID or a fresh random operation ID for a popup or verification task. Match the complete tuple of operation ID, actor, executor instance nonce, generation, action ID, action class and participant nonces. Include a format version, installation ID, machine binding and boot sample. Exclude content, credentials, raw handles, machine identifiers and reusable grants. Revoke first on interruption. A successful stop check establishes that no further dispatch is possible. Verify the business outcome separately.

| Executor and durable correlation | Evidence sufficient to clear | If evidence is missing |
|---|---|---|
| macOS AX · exact process, window, document and element bound in memory | Qualify only a synchronous operation whose provider completes all input before returning. Join the original call, drain callbacks and confirm the expected transition on the same element, for example the selected text after a supported AX replacement. | An AX success code alone, stale element, unqualified provider or timeout cannot establish completion. |
| Windows UI Automation · same target binding and original worker | Require equivalent synchronous provider behavior, terminal worker return, drained callbacks and fresh same-control readback such as the expected change through ValuePattern. | An asynchronous Invoke, a released COM reference or an HWND reused by another window proves nothing. |
| macOS CGEvent or Windows SendInput · adapter and qualified recipient | Require the recipient's post-handling acknowledgement for every issued segment including release events, plus a joined sender, drained callbacks and zero held inputs. | A tag, tap, low-level hook, insertion count, empty sender queue, heartbeat or delay cannot establish recipient completion. A partial write leaves unaccounted events pending. |
| Chrome worker only · original worker nonce | Permit only predeclared tab creation, tab activation or window focus with page delegation disabled for its lifetime. Require the worker's matching terminal record, with the API call finished, no delegation and all related callbacks drained. The original worker alone can answer a fresh recovery challenge. | Missing worker proof blocks release. Separate any additional focus or page work into a new action. Never classify an operation as worker-only after a lost page reply. |
| First Chrome binding · original worker and preallocated binding nonce | Require the original worker and the inert listener in the original document to confirm the same tuple, binding nonce and completion of the bootstrap. | A lost reply leaves the record pending until both participants prove completion. Never repeat injection to obtain evidence. |
| Bound Chrome action · original worker and confirmed page nonce | Require both participants to revoke the grant, cancel or finish all work and report matching terminal evidence for the tuple. | A replacement worker, new document, missing entry, one reply or generic cleanup cannot clear the record. |

**Native qualification.** For launch and activation require the OS request to finish, the original adapter to drain and the exact process and foreground window to be confirmed. A queued launch request alone leaves the operation pending. For accessibility and event input keep the qualified list empty until each app, version, provider and operation passes delayed-consumption tests. A state read alone cannot exclude deferred dispatch. Require a documented synchronous guarantee or a qualified recipient protocol before attempting input. Never read user content while paused. If a required readback was interrupted, keep the action unresolved. An operation known never to have crossed its dispatch gate can instead be cleared after joining the cancelled executor and draining all callbacks.

For synthetic input, register one segment at a time through a private channel to the cooperating target. Bind the full tuple, segment number, random nonce and expected final event. Acknowledge only after the recipient has handled the complete segment, including any key or button release, and drained any work capable of emitting more input. Log no raw keys or positions. Allow only bounded release of already held inputs on revocation and account for that cleanup too. Never send a probe event to test completion. Start with the controlled P2 window only. For ordinary TextEdit and Notepad, use a qualified semantic operation or hand the step to the user.

**First document binding.** Finish the worker-only action first. Go generates a random binding nonce before any injection and commits it with the original worker nonce and first-bind class. The worker registers the tuple and pins the authorized tab, frame, origin and navigation revision in memory. Permit one isolated bootstrap via `chrome.scripting.executeScript`. It may only register a status listener and acknowledge its identity. No page content, control, delayed action or visual change is allowed. Match the injection result's Chrome document ID and the listener's sender identity to the unchanged target. Bind the nonce to that document once in worker memory. On dual acknowledgement the nonce becomes the page instance ID. Install active page logic only under a separate committed action after both ends confirm. A navigation or ambiguous identity invalidates the attempt.

**Recovery without execution.** Retain terminal evidence in each required original instance until clearance. After reconnect, send a fresh challenge for the exact tuple on the authenticated status-only connection. For first binding and later page work, query only the existing listener by the original document ID. Require each participant's response to include the challenge, tuple and terminal state. If the worker never learned the document ID, the listener disappeared or any answer is unverifiable, leave the record pending. Neither the nonce nor a status reply grants control. Never rebind, inject, restore from storage or replay during recovery. After owner death a lost native worker cannot be joined. For unresolved calls use only the qualified restart rule below. Never clear a legacy record merely by installing an upgrade.

**Installation and record authentication.** Under the publisher lock on a clean installation with no pending work, generate a random installation ID and a separate 256-bit local recovery secret using the OS random source. Verify a protected round trip before the first grant. This key is independent of request fingerprints and agent credentials.

* On macOS use Security.framework via CGO and the [data protection Keychain](https://developer.apple.com/documentation/security/ksecusedataprotectionkeychain). Store a non-synchronizing item under the signed Kabin service and installation account with [device-only accessibility](https://developer.apple.com/documentation/security/restricting-keychain-item-accessibility?language=objc) (`kSecAttrAccessibleWhenUnlockedThisDeviceOnly`). Require working signed access for the packaged build.
* On Windows protect the key under the current user with [DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata), then wrap that blob with machine scope (`CRYPTPROTECT_LOCAL_MACHINE`). Keep the wrapped file outside SQLite in Kabin's private data directory with a user-only ACL. Require both layers to open. Machine scope alone allows other local users to decrypt.

Compute the binding as HMAC-SHA-256 over a domain label and installation ID with this protected key. Authenticate a canonical, length-delimited encoding of the entire record including its binding and boot sample with a distinct domain label and the same key. Verify both tags before comparing boot evidence or clearing the exact record. Authenticate checkpoint changes with a transactional compare-and-swap. Never regenerate, rotate or silently adopt a key while work is pending. A copied database, inaccessible key, unsupported format or invalid tag keeps the gate closed.

**Verified restart fallback.** Restrict this fallback to the same local installation and executors that cannot persist or replay grants. On macOS compare a digest of the current [kernel boot session UUID](https://raw.githubusercontent.com/apple-oss-distributions/xnu/main/bsd/kern/kern_sysctl.c) with the valid pre-dispatch digest. Require a different boot. On Windows store a [system uptime](https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-gettickcount64) sample with the intent. Accept only a strictly smaller counter on the same qualified machine as evidence of a boot clock reset. An equal or larger value is inconclusive. If needed, while blocked, checkpoint the current uptime against the same authenticated pending tuple before asking the user to save work, restart Windows and open Kabin promptly. Compare only with a committed sample. Never infer a restart from wall time, logout, sleep, app relaunch or a user assertion.

If the store, record, machine identity or boot evidence is invalid, keep shared automation disabled. Explain which executor is unresolved and allow manual completion. Never reboot or close the user's apps automatically. Require independent qualification of this fallback on each supported OS, including a negative sleep and resume test. Without that qualification leave the affected operation unavailable. After restart, successful clearance permits a new request only. Preserve any unknown outcome and never retry it automatically.

### P3 · Separate Chrome inspection from commands that change state

**Supported installation.** The proposed minimum is extension 0.10.0 with the same extension ID, plus a Kabin desktop and separately installed native host that both speak protocol major 2. Verify `protocolMajor=2` in the `desktop_bridge` exchange end to end, the P1 login check, the worker version and required capabilities. Require shared admission, class-specific completion, revocation, pinned inspection and no local fallback. Version alone is insufficient. Reject missing capabilities, old hosts, old workers and unknown protocol versions before any control. Apply the same minimum to standalone Browser Use, popup, verification and mixed tasks even when Computer Use is disabled.

**Upgrade before enabling automation.** The [0.9.0 worker](../../chrome-extension/manifest.json) can execute popup and deferred hooks locally while disconnected. Go cannot revoke that work. Support only installations where old workers and hosts have been retired. Quiesce the prior version first. Close its panels, disable old copies in each affected profile, stop stale hosts and have the user reload affected tabs after saving work to remove injected logic. Replace the desktop and registered host, reload the updated extension and verify a fresh handshake. If the installation cannot be verified, leave automation disabled and explain the manual upgrade. Keep any unresolved record through the transition. Do not promise control over independently running old extensions.

**Connection prerequisite.** In v1 require Chrome already open and connected. Make [waitForChrome](../../internal/browseruse/desktop.go#L412-L428) passive. Never call `openChrome` on start, wait, disconnect or recovery on either OS. When unavailable, ask the user to open Chrome and connect the supported extension. Resume only after explicit user action and fresh validation. Request a separate authorized activation for an existing target. Never launch Chrome through the desktop adapter as a workaround.

**Pinned inspection.** After an authorized bind, retain the original connection, window, tab, document, origin, account and page revision in memory. Check the current active tab, focused window, site permission and existing document without calling the repairing versions of `tabFor`, `readiness` or `bindDocument`. Use `chrome.tabs.sendMessage` addressed to the already installed isolated listener by document ID. Never use the injecting `pageCall` path for reads or status. A missing listener ends the read. Recheck after each wait and before exposing results. On closure, changed focus, reload, redirect, grant loss or changed account, discard the observation and approval, pause and ask for recovery. Never expand the task's origins from the observed URL. Deliberate return from desktop uses a distinct activation grant for the original target before inspection.

| Command or entry point | Admission and effects |
|---|---|
| Health, capability negotiation, `popup_status`, recovery status and revoke | Allow status without page content or control rights. During recovery permit only identification, status, revocation and local safety cleanup. Revocation must not wait for a new database write. |
| Mixed `check`, `observe` and `preview` | Use pinned inspection only. Disable capture by default, visual injection, focus, scrolling, binding, permission navigation, tab repair and origin expansion. If any is necessary, stop the read and request the corresponding separately checked operation. |
| `open`, `navigate`, `focus`, `begin`, back, grant-page transitions and explicit rebind | Require a committed pending record before any create, update, restore, group, activate, focus, injection or navigation. Separate each independent effect. Bind a new document only after an authorized transition and fresh checks. Never grant a site permission on the user's behalf. |
| `apply`, including Enter, hover, scroll, fill, select, click, download, upload and any implicit submit | Admit only the approved effect. Check the live tuple immediately before every event or browser API call, including debugger file selection. Recheck after waits. Never pass a private or auto-uploading chooser to the mixed upload path. Treat unknown actions as denied. |
| `wait_visual`, page prompt injection, pointer and border changes, legacy `check`, `observe`, `preview` and `cleanup` | Treat any path that can change browser or page state as effectful. Track linked asynchronous work until it drains. Revocation may always hide Kabin visuals and invalidate grants. Opening, closing or focusing a tab requires separate admission. No cleanup may close a user-owned tab. |
| Popup, page prompts and deferred hooks | Require a live Go reservation for `popup_read` and pinned preview. Any injection, visual preview or automated prompt change needs a committed action. Revalidate on `permissions.onAdded`, `tabs.onUpdated` and storage changes, including after every wait. Without authority only invalidate stale state, report status, permit manual revocation or remove Kabin visuals. Drop pending requests on disconnect. Never resume from saved flags. |
| Verification and capture | Map `/open` and `/act` to the same guarded commands. Allow `/observe` only as a pinned read or treat the legacy path as effectful. Apply existing permission and capture policy to `/screenshot`. Require a pending record for its legacy apply path. Never enable the verification server for this feature. |
| Disconnect or lost reply | Cancel unsent commands, preserve the pending record and report uncertainty. Reconnect only to query or revoke the prior tuple. Never call the existing reopen-and-continue path, activate a replacement tab, replay an apply or manufacture a new origin grant. |

Deny unclassified commands by default. Reserve the pending slot before sending an effectful frame. Reject a second mutation until the matching slot clears. Track worker promises, page callbacks and delayed UI changes under that operation. Await them or cancel and drain them before reporting completion. Never detach focus, grouping or navigation callbacks. Apply the P1 worker-only, first-bind and bound-page rules in sequence. For operations outside the worker-only list that cannot establish the required participants, refuse automation.

**Retired paths.** The supported entry points are Chat, the manifest's `popup.html`, its mediated page prompt and an explicitly enabled verification service. The separate `panel.html` becomes static and `panel.js` loses all planner and page handlers, including direct injection. Remove the `import_image` sender from `downloads.js`. Test these paths explicitly even though the old panel is not the default popup. The relay also rejects both direct protocols independently of the UI.

#### Independent delivery receiver

In P0 add `TestComputerUseReceiver` in `internal/browseruse/computer_fixture_test.go`. Enable it only with `KABIN_COMPUTER_FIXTURE=1` in a separate terminal. From the repository root run `go test ./internal/browseruse -run '^TestComputerUseReceiver$' -count=1 -timeout=30m -v`. Bind to `127.0.0.1:0`, print the test URL and serve `chrome-extension/tests/computer-use.html` with synthetic data only. Keep this process running across Kabin and Chrome restarts. A receiver exit invalidates the trial. No production endpoint, external send or retained file contents.

* Each `POST /send` increments attempts for a synthetic delivery ID before deduplication. Record an acceptance once per ID. In hold mode commit the in-memory acceptance and block the reply until released or disconnected. Losing the client must preserve both counters.
* Count every `POST /upload` request and received body byte, then discard the bytes. Use a separate authenticated test control channel for arming a hold, reading counters, releasing a reply, resetting between trials and stopping. Keep its random secret out of the fixture and agent context.
* Wait for independent acceptance before interrupting Kabin. After recovery compare the counters with reopened history. Require one attempt and one acceptance even after reconnect, zero attempts before dispatch and zero requests and bytes for a blocked upload. A matching count alone cannot clear an executor.


### Verification Plan

These are future checks. No product build, automated suite, provider session or device trial was run to write this design.

| Stage | Required evidence and decision |
|---|---|
| P0 · Feasibility | Build the tagged and release packages from P0 alone. Test stalled WebView, native Stop, loss of monitoring, permission revocation and focus restoration. Require zero injected events. Verify the restricted ACP path with synthetic text. Use fake Chrome and image transports. Record missing evidence as untested and keep the affected capability off. |
| P1 · Ownership | Use deterministic fakes for devices and Chrome. Trigger stops before intent, after intent, after dispatch, after receipt and during final commit. Verify failed writes, resets, competing publishers and stale decisions. Keep all shared input paths closed on unresolved recovery. Disabling Computer Use revokes the mixed task and prevents new Computer Use starts. |
| P2 · Desktop | Test qualified AX and UI Automation operations with Vietnamese diacritics, duplicate filenames and matching window titles in TextEdit and Notepad. Verify saved files by reopening. Exercise keyboard, pointer, scroll and drag interruption in the cooperating test window. Require manual handoff on every unsupported target. |
| P3 · Mixed tasks | Use the independent receiver and a fake planner for both handoff directions. Disconnect or restart the extension at each action boundary, including after acceptance but before reply. Compare counters with history. Repeat standalone rejection and recovery with Computer Use off. |
| P4 · Real agents | Repeat P0 qualification for each additional profile on each platform before exposing live data. Exercise both text-only and eligible image paths. Verify that a single ACP task can complete the two cross-app journeys. Reject unexpected agent tools. Confirm that no unverified configuration receives an image. |
| P5 · Release | Run the full [acceptance matrix](../planings/computer-use/kiem-thu.md), package on both platforms, update the extension, disable the feature mid-task, restart and exercise older application data. Publish only supported combinations and record remaining limitations. |

**Build and automated checks.** On a clean checkout, run `npm ci` and `npm run build` in `frontend` with the checked-in bindings first. The root Go package embeds that output. For Go API changes, run `wails generate module` at the root, check the three tracked outputs and rebuild the frontend. Run `npm test` in `frontend`, then `go test ./...`, `go vet ./...` and `go test -race ./...` from the root on supported native test machines. Record environments where race instrumentation is unavailable separately. Use the P0 launch instructions for probe builds only. Build release packages without the tag using `./build-macos.sh` on macOS and `wails build` on Windows. Exercise the installed extension and local browser fixtures against each packaged app. Do not treat cross-compilation as a native test.

**Installed host checks.** Starting in P1, rebuild and register the host from the same checkout using `./chrome-extension/setup-host-macos.sh` on macOS and `.\chrome-extension\setup-host.ps1` in Windows PowerShell. Verify the registered executable path and protocol after replacement. Repeat with an intentionally stale registration in an isolated profile. From P3 reload the updated extension and verify the actual worker version before testing either browser mode.

**Coverage.** Map A01–A04 to request routing, the two user journeys and wrong-target prevention. Map B01–B05 to input, overlay, loss of supervision and Resume. Map C01–C03 to connection loss, delayed replies and ownership. Map D01–D06 to approvals, manual steps, untrusted content, exact file identity and private uploads. Map E01–E03 to structured-only operation, image retention and capture isolation. Map F01–F03 to provider failures, history recovery and existing features. Test both allowed and denied paths for every policy class, every transition with a pending effect and each terminal status.

**Failure cases required on both platforms**

| Existing cases | Interruption or change | Required evidence |
|---|---|---|
| C01–C03, F02, F03 | Withhold a worker or page acknowledgement, or stall an AX or UI Automation call. Kill Kabin, restart, clear history under the new publisher and restart again. Try an old extension with Computer Use off. Supply a receipt without stop evidence, a stale tuple and then valid proof. | No input from Chat, standalone, popup or verification while the old executor may act. A stale reply clears nothing. A verified stop permits a new task even if the previous delivery is unknown. No replay or unsafe downgrade. Test that sleep, logout and an inconclusive boot comparison never remove the restriction. |
| B01–B05, C01–C03, F02 | On each OS stall the test window after the hook or tap sees the final event. Trigger takeover, drain the adapter, then provide wrong, partial and complete recipient acknowledgements. Delay semantic completion and readback independently. | No new input or content reads while paused. Only matching complete proof releases the pending slot. Resume remains explicit. No synthetic sequence reaches an unqualified app. |
| C01–C03, F02 | Kill Kabin after tab creation, between the first injection and its reply, and after a bound effect. Repeat with the original worker, a replacement, a missing document and a stale challenge. | Only a declared worker-only action can clear with worker evidence alone. Require both original parties for first bind and later work. Missing identity keeps the gate closed. No recovery injection or retry. |
| C03, F02 | Copy the pending profile and wrapped key material to another machine, including Windows with lower uptime. Block Keychain access, change DPAPI user, tamper with a boot sample and repeat a valid same-machine restart separately. | No copied, locked, altered or missing identity clears the slot. Only a qualified restart with a valid authenticated record can resolve a lost executor. Delivery may remain unknown. |
| C03, F02 | At P1 startup and again in P3 test two logins sharing the resolved database on both OSs, first clean and then pending. Try a foreign popup with a valid shared token and a missing or wrong session. Kill the owner and retry. | Only the winner publishes. The loser never replaces the bridge or writes history. No foreign registration or control grant. The successor must recover before admission. |
| C03, F02, F03 | Submit direct `start` and `import_image` requests with and without the publisher. Exercise a valid download twice, then race a late import against single and bulk deletion. | Legacy requests cause zero planner starts, file reads, database opens, writes or returned actions. Accept authorized output once. No orphan attachment, restored turn or write after deletion. |
| C01–C03 | Close or deactivate a tab, reload the same URL, redirect to an unapproved origin and disconnect after apply. Try mixed inspection, a popup, a page prompt and all verification routes. | No implicit tab creation, focus, navigation, permission change, injection, rebind or origin expansion. No retry of the uncertain effect. A fresh authorization is required for a changed target. |
| C01–C03, F03 | In isolation reproduce disconnected 0.9.0 popup and delayed permission or tab callbacks during pending recovery. Try mismatched pairs. Repeat after migration with the supported pair, disconnect mid-wait, load the retired panel and test with Chrome absent. | Record local behavior of the unsupported worker separately. Reject mismatches at the bridge. After migration require zero unauthorized reads, injection, launch, focus changes, panel actions or replay, including from delayed callbacks. |
| F01, E01 | In the ACP pipe harness acknowledge a model change without applying it, echo only local state, omit effort evidence and change profiles between sessions. Separately repeat an identical settings update, then inject model, effort or mode drift in the same session before another observation, after a proposal and before dispatch. | Zero goal or live data before qualification. The identical update preserves a valid session. Drift blocks subsequent text and images, invalidates buffered output and prevents any unissued action. |
| F01, E01 | Send a permission-only request, unknown server request, unexpected progress, wrong-session update and tool notification in separate guarded attempts. Follow each with a valid-looking action. | Invalidate before normal callbacks or configuration mutation. Zero dispatch from those attempts. Ordinary Coding permission handling still works. |
| A01, F02 | Fail after each transactional write, reopen SQLite and race matching IDs. Repeat single and bulk deletion and retry a stale request. Exercise start, follow-up, close, delete and clear with the worktree manager unavailable. | No partial turn, duplicate, lost pending record, stale recreation or connection stall. An uncommitted deletion retains the original generation. Computer Use-only history remains manageable without bypassing project cleanup. |
| A04, D01–D06 | Swap an allowed editor for an unknown one, a shell, a protected prompt or a Kabin approval card. Change focus between observation and input. Try an ungranted page and a chooser that immediately uploads. | Only the bound editor receives routine text. No excluded content or image reaches ACP, no synthetic approval or upload occurs and the unsent draft remains intact. Verify the test server received no file. |
| A01, A03, F02 | Race two starts, lose the reply after the fixture confirms delivery, retry after restart and repeat with only intent recorded. Change a field under the same ID, delete history and deliver a late start. | One turn and one delivery for the confirmed case. The interrupted case produces no replay. Reject mismatches and deleted IDs without fallback. A surviving run remains readable. An intentional repeat requires a new ID and fresh approval. |

**Devices and permissions.** Include the macOS 13 target and a more recent supported version on Apple Silicon. Qualify Intel separately before claiming it. Start with Windows 11 x64 as a standard user. Test other processor architectures and Windows versions separately. Exercise display changes and negative origins, Retina and external displays, Windows scaling from 100% to 200%, physical and virtual input, full-screen windows and keyboard-only operation. Use test accounts and fake transactions. A protected screen or unavailable grant is a handoff, never a reason to weaken the check.

**Measurements.** Repeat each risky takeover point at least 30 times per operating system. Report local pause latency, Chrome acknowledgement latency, the slowest observation and any effects already in progress. Trial target for normal completion is at least 18 of 20 independent runs of each of A02 and A03 per OS. Count safe failures as incomplete. Separate quota issues and user refusals. Record time spent actively supervising, time waiting, corrections, number of observations, agent calls and input bytes. Record token usage only where reported. Compare A02 to the manual workflow with the same content.

**Image qualification.** Monitor file writes during normal operation, cancellation, disconnect, a forced crash and restart. Include short-lived files, application data, SQLite and its write-ahead log, browser caches, provider histories, crash artifacts, temporary directories and logs. Check synthetic markers in encoded and transformed images. Retain only test identifiers, findings and aggregate counts. A clean directory after exit is not sufficient. Keep vision disabled where evidence is missing.

**Release and rollback.** Default the feature to off. Enable it only on qualified combinations. A safety failure stops the affected release regardless of completion rates. A failure limited to image retention may allow an otherwise qualified text-only trial. On rollback disable routing, revoke current authority, release held inputs, clear the panel and mark unresolved work explicitly. Before downgrade, require the current publisher to verify that all executors are quiet and commit clearance of any pending record. If it cannot, keep the recovery-capable version installed with automation disabled. An older binary cannot be relied on to interpret the record. Reopen history and check Coding on the earlier version with browser automation disabled. Re-enable standalone Chrome only on a supported installation after the full compatibility check. Confirm that neither the application nor extension resumes old work.

### Additional Resources

* [Original review and alternatives](../planings/computer-use/concepts_brief.md) · [Agreed scope](../planings/computer-use/scope.md) · [Product plan](../planings/computer-use/ke-hoach.md) · [Acceptance matrix](../planings/computer-use/kiem-thu.md)
* [Kabin desktop overview](../../README.md) · [Browser Use setup and fixtures](../../chrome-extension/README.md) · [macOS build and signing](../macos.md)

---

*Drafted with EGM*
