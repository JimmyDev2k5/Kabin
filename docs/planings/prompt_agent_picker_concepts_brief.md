# Agent selection and language settings

- **Author** Nguyen Nhat Quang
- **Date** 2026-12-05
- **Status** Reviewed by seven Goldfish lenses and implemented

## Overview

Give the prompt one agent picker. In single-agent mode it selects one agent. In Fan-out it selects up to four. List ready agents first with a green dot and a text label. Move Fan-out and permission settings into Advanced. Add a persistent language setting for Tiếng Việt and English in the desktop interface.

## Analysis

- Discovery, agent settings, and Send share one scan result. Show scanning, failure with retry, or no ready agent beside the composer. Use the same launch resolver for discovery and execution. The green status describes the local checks. An account or provider can still reject a run.
- Put installed agents that require sign-in or an adapter below ready agents. Show the reason in the list and route users to the existing agent management screen for setup or rescan. The management screen can also show supported agents that have yet to be installed.
- Use manifest order for the first ready agent in a fresh draft. Once an agent is shown, preserve it across rescans. In Fan-out, users can remove a member that loses readiness, and Send stays disabled while any member still needs setup. A live conversation can reuse a running agent, so follow-ups use its saved IDs and let the coordinator decide whether a new launch is needed. Historical conversations without a live session stay visible with a clear way to start a new chat.
- Advanced keeps the default composer simple. When Fan-out or an alternate permission preset is active, show a short summary on the Advanced control so users can see what will happen before sending.
- Translate interface labels, built-in prompt suggestions, accessible names, help, and app-owned status summaries together. Use the Windows/WebView language on first launch where it resolves to Vietnamese or English, and use English as the fallback. Save the explicit choice on the device and apply it immediately. Keep provider names, provider output, and user content in their original form.
- Use Lucide's outline icons for navigation and actions through Kabin's existing icon component. Keep the Kabin workstation artwork as the app mark.

## Goals and scope

- Show scan progress, ready agents, and reasons an installed agent needs setup.
- Keep the prompt draft editable before an agent or repository is ready. Enable Send when the repository, draft, and selected agents meet the existing run requirements.
- Keep the current Fan-out limit and permission presets accessible through Advanced.
- Support keyboard navigation, meaningful status labels, and both languages at compact desktop widths.
- Use the existing CLI discovery and prompt flow. Verify and reuse the installed adapter entry points for providers that require them. Provider-specific model versions, local model runtimes, and restoring prior ACP sessions after restart fall outside this change.

## Alternatives weighed

- Adding a green dot to the current dropdown alone would improve scanning while leaving unavailable options selectable and crowding the composer.
- Showing only ready agents would simplify the list, but a user whose installed agent needs authentication would lose the explanation. Keep installed agents that need attention visible below the ready group.
- Automatically replacing a previously selected agent on every scan would reduce blocked sends at the cost of changing where a user's prompt goes. Default only when the user has yet to make a selection.
- Separate layouts for English and Vietnamese would duplicate behavior. Use shared components with labels that can wrap where necessary.

## Decisions and staging

1. Add the ready-first agent picker and move run settings into Advanced using the existing discovery data.
2. Add the persistent language setting and translate the desktop interface.
3. Replace action and navigation icons with Lucide. Check empty, mixed, ready-only, and existing-conversation states in both languages.

The implementation used the existing setup screen for rescans and adapter installation. Claude Code and Codex use the documented ACP adapter entry points. Each adapter remains pinned to a published version.

Frontend tests and a browser flow with controlled discovery covered default selection, agent order, Fan-out, stale and failed scans, historical and live conversations, bilingual persistence, and compact layout. Go tests covered agent discovery and adapter command resolution. The Windows build opened with its real scan result.
