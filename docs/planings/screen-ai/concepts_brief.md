# Kabin Screen AI — Ask about a selected region

- **Author** JimmyDev2k5
- **Date** 2026-12-24
- **Status** Working proposal after seven independent reviews. Open decisions remain.

## Overview

Someone reading an email, debugging code or checking a table can ask about a region without leaving the current app. The Screen AI shortcut opens a selector. Before the user drags, show the receiving agent and model and explain what release does.

> Release to send the selected area to [agent] for suggestions. It may contain private information and use your subscription quota. Press Escape before release to cancel.

Releasing a valid selection sends only the crop immediately, without a confirmation step. Closing the overlay cannot recall an image already sent. Ordinary chat captures still wait for Send.

A question field opens beneath the selection. The user can type immediately while up to three suggested questions appear. The answer opens beside the selection and supports follow-ups. For example, someone checking a bill could ask “Which item increased the most?” even if the agent offers no suggestions.

## Analysis

**The main release blocker is whether agents can read an image without acting on it.** Kabin connects to signed-in agents through the Agent Client Protocol (ACP). An agent can accept images and still have permission to run commands. A screenshot can contain instructions that look like user requests. Verify that tools, including preauthorized actions, are disabled for suggestions, answers and reopened follow-ups. A prompt or a permission dialog alone cannot guarantee this.

The ideal result is one selection, an immediately usable field and one saved conversation only when the user asks. Three design choices could achieve it.

| Tension | Proposed approach | Cost |
| --- | --- | --- |
| Read untrusted pixels safely | Isolate Screen AI in a verified text-output mode. The guard in `internal/acp/planning.go` is a starting point, but its input is currently text only. | Fewer compatible agents and repeat testing per configuration. |
| Ask while suggestions are pending | Run suggestions in a temporary session separate from chat. Invalidate its results and request cancellation on submission. Start the answer without waiting. | Session startup and possibly a second image transmission. Cancellation may still consume quota. |
| Keep the original available after restart | Store one lossless crop with the first question. Retrieve it by first-turn ID when an explicit follow-up needs image context in a replacement session. | Track session state, storage growth and missing images. |

### Evidence from the seven reviews

All seven reviewers completed their reviews. The following findings concern the proposed feature and the current code.

| Lens | Evidence and implication |
| --- | --- |
| Design | Ten answered captures in a minute could trigger twenty requests before follow-ups. Limit output, time out suggestions and avoid automatic retries. |
| Codebase details | `internal/screenai/capture.go` returns an empty result for a missing selection and rejects files over 10 MiB. Distinguish local capture outcomes from provider failures. |
| Zoom out | `app_screen.go` restores Kabin after capture and returns only image data. An anchored overlay needs screen coordinates, display scale and separate focus handling. |
| Comprehension | A global shortcut can start outside Kabin. Resolve the destination before selection and require an explicit action to resend a failed crop to a different agent. |
| Implementation readiness | Version 6 in `internal/store/sqlite.go` can rebuild the conversations table. Add conversation origin after that migration and default older records to ordinary chat. |
| Structure | `SendPrompt` in `internal/orchestrator/conversation.go` creates durable turns, rejects overlap and copies attachments to history. Suggestions and restored image context need separate handling. |
| Inventive catalyst | `internal/acp/client.go` binds updates to the current turn. Give each capture and request a unique ID so a late suggestion cannot become an answer. |

## Goals vs. Non-Goals

- **In scope** — Configurable global shortcut, region capture, contextual questions, text answers, follow-ups and searchable chat history with a dedicated Screen AI icon. Preserve ordinary chat drafts and offer the existing attachment flow as a fallback.
- **Out of scope** — Sending mail, executing code, editing files or following instructions embedded in a crop. A suggested reply stays a draft. Never silently change agents or recapture the screen to recover an old image.

## Alternatives Weighed

- **Signed-in ACP agents** are the chosen route. They use the existing subscription without a separate API key. Even an abandoned capture may use quota.
- **Local text recognition and rules** avoid remote requests but lose visual context. A **local vision model** retains layout at the cost of installation and hardware requirements.
- **Typing alone** is the comparison for testing whether suggestions justify their cost. The fixed toolbar was removed from the mockup at the user's request.

## Key Decisions & Staging for Next Steps

**Confirmed agent and model settings.** Screen AI follows Chat's agent and model by default. In Settings → Screen AI, users can turn off “Use Chat settings” and select a separate agent and model for suggestions and answers. Save that choice across restarts without changing Chat. Turning the setting back on resumes following Chat's current selection. Only the agent and model are inherited. Screen AI keeps its own tool restrictions.

**Confirmed multi-agent selection.** When following Chat, use the first selected agent whose Chat model supports image input. Follow the order in `composerCliIds` in `frontend/src/stores/useKabinStore.ts`. Check capabilities without sending the crop. Send the image to that agent alone. An explicit Screen AI setting takes precedence.

**Proposed session behavior.** Resolve the agent and model before selection and keep the displayed pair for the current capture. Verify that changes to Chat affect the next capture only when following Chat. Test switching back after a restart. Never silently send a crop to another provider. If none of the selected agents supports images, show the agent picker before capture. Test a text-only agent followed by two image-capable agents and verify only the second agent receives the crop.

**Confirmed question priority.** Typing leaves suggestions running. When the user submits a valid question by clicking Send, pressing Enter or selecting a suggestion, stop the loading indicator and invalidate the pending suggestion request. Request cancellation of that request only. Dispatch the question immediately without waiting for cancellation to finish. Ignore late suggestions and cancellation errors. A provider may still count work already started against the subscription quota.

**Acceptance check.** Delay cancellation acknowledgement and return suggestions after the answer starts. Verify that the question is dispatched once before acknowledgement, the answer continues uninterrupted, and no late suggestion or error changes the overlay or chat history.

**Confirmed suggestion behavior.** Clicking a suggestion sends its question immediately to the selected agent for the current crop. Show the answer in the same overlay. Keep the input independent of the suggestion. Never send, clear, overwrite or add the unsent draft to the transcript when the user clicks a suggestion. Keep the field editable during the request.

**Acceptance check.** Type part of a Vietnamese question, click a suggestion, then keep typing while waiting. Verify that only the suggested question appears in the outgoing turn and that success, cancellation or failure preserves the latest draft and cursor position. The user can then send the draft as a separate follow-up.

### Proposed implementation checks

1. **Verify the destination.** Check image support in `internal/acp/client.go` and `internal/acp/prompt_options.go`, then test each agent and model with a permitted sample image and misleading embedded instructions. Offer a picker if no eligible agent is selected. Explain sign-in, image support and rate-limit failures. Preserve the draft and disclose when a failed transfer may have reached the previous provider.
2. **Test the shortcut and overlay.** While Kabin runs, default to Alt + Shift + K on Windows and Option + Shift + K on macOS. In Settings → Screen AI, register a replacement before releasing the old shortcut. Explain conflicts, keep the working binding and persist successful changes. Test held keys, multiple displays, mixed scaling, permission denial, keyboard focus, Escape and return to the original app.
3. **Test pending requests.** Send nothing while dragging, after cancellation before release or for an empty selection. Start one suggestion request on valid release. Keep the field stationary and focused. Allow zero suggestions for weak evidence. Confirmed timeout: after 10 seconds cancel the suggestion request, stop loading and keep manual questions available. Never apply this deadline to user questions. Respect reduced motion. Ignore late results after dismissal, recapture, destination changes or submission. Verify that simultaneous Enter and click create only one first turn.
4. **Verify history.** Persist origin independently of title and agent. Expose it in conversation lists and details. Check it first in `frontend/src/components/Sidebar.tsx` and give the icon an accessible label. Test search, rename, restart, existing icons, interrupted upgrades and rollback. Older builds must not resume Screen AI with broader permissions.
5. **Verify the crop.** Compare original and restored PNG bytes through `internal/store/chat.go`. Opening history must stay local. Show the saved crop and receiving agent before submission. Test a fresh session with a question about a detail absent from the transcript. Include the image only in the outgoing request when needed. Check retries, paginated history, a clear notice if the saved crop is missing, individual deletion and clear-all. Local deletion cannot guarantee provider deletion.
6. **Measure usefulness.** Compare suggestions with typing in the same overlay on unfamiliar, permitted examples of email, code, tables, mixed languages, unreadable and sensitive content. Record time to a useful answer, unwanted suggestions, abandonment and image sends. Separate dispatch attempts from billed usage. For debugging, record only opaque IDs, timing and outcomes. Exclude images, text, paths and raw protocol messages.

**Evidence so far.** The baseline command `go test -count=1 ./internal/screenai ./internal/store ./internal/acp ./internal/orchestrator` passed. Capture and storage tests use placeholder bytes. They do not establish real PNG fidelity, desktop behavior or live agent compatibility. The mockup uses fixed samples. The checks above remain proposed.

### Screen AI storage

**Confirmed settings.** Default to 1 GB of local Screen AI image storage. Let users change the limit in Settings → Screen AI. Persist the limit across restarts and show usage separately from ordinary chat attachments. Never automatically delete saved images, even when storage is full or the user lowers the limit below current usage. Keep existing images available for viewing and follow-ups.

**Proposed storage accounting.** Offer 512 MB, 1 GB, 2 GB and 5 GB plus a custom value. Use decimal units consistently in Settings. Count the stored base64 bytes of each original crop once. Exclude chat text, database overhead and temporary files. A 1 MB PNG uses about 1.33 MB in base64. A 1 GB budget holds roughly 750 such images. Keep the existing 10 MiB limit per PNG.

**Confirmed full-storage behavior.** Check usage before opening the Screen AI selector. If usage meets or exceeds the limit, block new captures and show two actions, “Increase limit” and “Manage saved images”. Let the user choose which images to remove. Closing the notice cancels capture. Recheck available space on the next attempt. Existing chats and saved images remain available.

**Proposed edge case and checks.** If the selected crop exceeds the remaining space, show the same notice before sending it to the agent. Verify that a crop that fits exactly is accepted, the next capture is blocked, and raising the limit or manually freeing space restores capture. Verify that deleting a chat frees its image allowance and follow-ups do not double-count it. An early warning at 80% remains optional.

### Open decisions

- **History creation.** The proposed default starts one conversation on the first typed submission or suggestion click. Keep follow-ups together and discard unused suggestions on close.
- **Cost and retention.** Decide whether to warn at 80%, which agent configurations qualify, what provider quota limits apply, and how to explain provider retention.
