# Chat

## Overview
Implements the conversation timeline, streaming agent replies, tool/plan activity disclosures, clarification prompts, attachment previews, markdown rendering, and draft/history persistence.

## Interface
- `ConversationView` (`[ConversationView.tsx:ConversationView]`): Scrollable conversation thread combining archived and recent turns with older-page loading and jump-to-latest controls.
- `AgentReply` (`[AgentReply.tsx:AgentReply]`): Renders a single agent turn reply, streaming deltas, permissions, clarification card, generated files, and error states.
- `appendLiveReply` (`[AgentReply.tsx:appendLiveReply]`): Appends ordered `acp_update` `agent_message_chunk` stream deltas onto a stored `ChatReply`.
- `AgentActivity` (`[AgentActivity.tsx:AgentActivity]`): Collapsible status, elapsed timer, working plan, and tool execution log for an agent reply.
- `ChatResponse` (`[ChatResponse.tsx:ChatResponse]`): Semantic reply container with agent header and phase styling (`active`, `waiting`, `failed`, `settled`).
- `ChatMarkdown` (`[ChatMarkdown.tsx:ChatMarkdown]`): Memoized `react-markdown` renderer with GFM, code copy toolbar, and safe external link handling.
- `CopyChatText` (`[ChatMarkdown.tsx:CopyChatText]`): Copy-to-clipboard button with transient status feedback.
- `ClarificationCard` (`[ClarificationCard.tsx:ClarificationCard]`): Interactive radio/custom-answer form (or read-only history list) for agent clarification questions.
- `AttachmentList` (`[AttachmentList.tsx:AttachmentList]`): Attachment chip list with modal preview dialog for images, audio/video, and text.
- `SentAttachments` (`[SentAttachments.tsx:SentAttachments]`): Lazily fetches attachment previews for sent turns when visible.
- `maxAttachments`, `maxAttachmentBytes`, `attachmentImageSource`, `readPromptAttachment` (`[attachments.ts:maxAttachments]`, `[attachments.ts:maxAttachmentBytes]`, `[attachments.ts:attachmentImageSource]`, `[attachments.ts:readPromptAttachment]`): Attachment validation constants and file/image readers.
- `ChatPanel` (`[ChatPanel.tsx:ChatPanel]`): Side drawer displaying raw streaming events for the selected workstation agent from `useKabinStore`.
- `Draft`, `useDrafts`, `usePromptPreferences`, `FetchChat`, `useChatHistory` (`[useChat.ts:Draft]`, `[useChat.ts:useDrafts]`, `[useChat.ts:usePromptPreferences]`, `[useChat.ts:FetchChat]`, `[useChat.ts:useChatHistory]`): Hooks for persisted drafts, prompt preferences, and paginated/polled chat history.

## Invariants
- `[attachments.ts:maxAttachments]`, `[attachments.ts:maxAttachmentBytes]`, `[attachments.ts:readPromptAttachment]`: Defines `maxAttachments = 5` and `maxAttachmentBytes = 1024 * 1024`; `readPromptAttachment` decodes non-image files as fatal UTF-8 and rejects NUL bytes.
- `[AgentReply.tsx:appendLiveReply]`: Only appends `acp_update` `agent_message_chunk` events with `auditId > reply.lastMessageId`, deduplicating by `auditId` in ascending order.
- `[ChatMarkdown.tsx:ChatMarkdown]`: Renders markdown with `skipHtml` and restricts clickable links to `http:` / `https:` URLs.
- `[ConversationView.tsx:ConversationView]`: Deduplicates `archive` and `recent` turns by `runId` and preserves scroll anchor offset when prepending older turns.
- `[ClarificationCard.tsx:ClarificationCard]`: Requires a selected option or non-empty trimmed custom answer before invoking `onAnswer`.

## Side Effects
- `[useChat.ts:useDrafts]`, `[useChat.ts:usePromptPreferences]`: Reads and writes `localStorage` (`kabin.chat.drafts`, `kabin.chat.promptPreferences`).
- `[useChat.ts:useChatHistory]`: Polls `fetch(id, 0)` every `500` ms while `running` is true and loads older pages via `fetch(id, nextBefore)`.
- `[ChatMarkdown.tsx:CopyChatText]`, `[ChatMarkdown.tsx:ChatMarkdown]`: Calls Wails desktop `window.runtime.ClipboardSetText` / `BrowserOpenURL` (falling back to `navigator.clipboard.writeText`) and `window.setTimeout`.
- `[SentAttachments.tsx:SentAttachments]`: Uses `IntersectionObserver` to trigger `fetchPreviews(runId)` on intersection.
- `[AttachmentList.tsx:AttachmentList]`: Mounts a modal `<dialog>` into `document.body` via `createPortal` and calls `loadPreview` when opened.
- `[ConversationView.tsx:ConversationView]`: Attaches a `ResizeObserver` to auto-scroll the conversation pane when following latest output.
- `[AgentActivity.tsx:AgentActivity]`: Runs a `1000` ms `window.setInterval` timer to update elapsed work time while active.

## Verification
- Run: `npm test` (or `npm run build` in `e:\Kabin\frontend`)
