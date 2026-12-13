# Frontend Components

## Overview
Shared UI components for Kabin's desktop interface, including the workspace sidebar, prompt composer, model/effort options popover, CLI setup modal, permission approval banner, Radix select wrapper, conversation title marquee helper, motion disclosure container, and Lucide icon wrapper.

## Interface
- `[ChoiceSelect.tsx:ChoiceSelect]` — Radix UI `@radix-ui/react-select` wrapper supporting compact/icon-only triggers, option details, language attributes, and disabled items.
- `[CliSetupModal.tsx:CliSetupModal]` — Native `<dialog>` modal displaying CLI availability (`Ready`, attention-needed, `NotInstalled`), adapter installation/connect actions, update triggers, and external documentation links.
- `[ConversationTitle.tsx:ConversationTitle]`, `[ConversationTitle.tsx:measureConversationTitle]` — Conversation title span and overflow measurement helper setting `--title-offset` and `--title-duration` CSS custom properties.
- `[Icon.tsx:Icon]`, `[Icon.tsx:IconName]` — Lucide icon wrapper mapping `IconName` keys to `lucide-react` glyphs with `strokeWidth={1.75}` and `aria-hidden="true"`.
- `[MotionDisclosure.tsx:MotionDisclosure]` — Animated disclosure container toggling `data-open`, `aria-hidden`, and `inert` based on `open`.
- `[PermissionBanner.tsx:PermissionBanner]` — Sticky banner for pending permission requests matching `requestId` or `activeRunId`, providing Inspect, `AllowOnce`, `AllowSession`, and `Deny` actions.
- `[PromptComposer.tsx:PromptComposer]` — Main prompt form handling draft input, Enter-to-send, file attachments, capability preset selection, single/fanout agent picker, model/effort popover, retry flow, apply action, and run cancellation.
- `[PromptOptionsPanel.tsx:PromptOptionsPanel]` — Popover fetching and rendering per-agent `model` and `effort` selectors via `fetchOptions`, with fallback to default model options when a previously selected model fails.
- `[Sidebar.tsx:Sidebar]` — Collapsible workspace sidebar listing projects, nested conversations, agent connection status count, and `en`/`vi` language selector.

## Invariants
- `[PromptComposer.tsx:runAction]` — Uses `pendingRef` as a synchronous guard so concurrent `'send'`, `'stop'`, or `'apply'` invocations cannot overlap.
- `[PromptComposer.tsx:addFiles]` — Enforces `maxAttachments` and `maxAttachmentBytes` across existing and newly added files before reading attachments.
- `[PromptComposer.tsx:PromptComposer]` — Disables switching agents/modes when `activeConversationId` is set (`locked`), and prevents Enter submission during IME composition (`event.nativeEvent.isComposing || event.keyCode === 229`).
- `[PromptOptionsPanel.tsx:PromptOptionsPanel]` — Cancels stale async `fetchOptions` responses on cleanup (`cancelled = true`) and disables effort selection while loading or showing stale fallback options.
- `[CliSetupModal.tsx:CliSetupModal]` — Synchronizes `open` prop with `HTMLDialogElement.showModal()` / `close()` and intercepts `onCancel` to invoke `onClose()`.

## Side Effects
- `[CliSetupModal.tsx:externalGuide]` — Invokes `window.runtime.BrowserOpenURL(url)` when running in Wails, or `window.open(url, '_blank', 'noopener,noreferrer')` otherwise.
- `[CliSetupModal.tsx:CliSetupModal]` — Calls `showModal()` / `close()` on the underlying `<dialog>` DOM element and invokes `onConnect` / `onUpdate` callbacks.
- `[ConversationTitle.tsx:measureConversationTitle]` — Mutates `dataset.overflow` and inline CSS variables (`--title-offset`, `--title-duration`) on `.conversation-title-text`.
- `[PromptComposer.tsx:PromptComposer]` — Registers `pointerdown` and `focusin` listeners on `document` while a popover panel is open, mutates `inputRef.current.style.height` on draft changes, and reads `File` contents via `readPromptAttachment`.
- `[PromptOptionsPanel.tsx:PromptOptionsPanel]` — Calls `fetchOptions(id, model)` asynchronously when `open` and `id` are truthy.
- `[Sidebar.tsx:Sidebar]` — Updates `useLanguage.setLocale` and `useKabinStore` project/conversation/sidebar state.

## Verification
- Run: `npm test` (in `e:\Kabin\frontend`)
