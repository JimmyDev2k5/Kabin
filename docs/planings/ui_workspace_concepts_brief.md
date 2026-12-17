# Kabin — Antigravity-Style Light Visual Workspace & Persistent Conversation Flow

* **Author:** QUANG221222
* **Date:** 2026-12-05

## Overview

This redesign transforms Kabin's Wails (Go + React) desktop UI into a Light-mode visual workspace modeled after Antigravity's layout, styled using `ui-ux-pro-max` design tokens and WCAG-compliant contrast. Instead of opening to a passive waiting screen, the center pane immediately displays live visual observability (3D AI Office, Pipeline Status, or Audit & Diffs) paired with a docked **Prompt Composer** at the bottom, a collapsible **Left Sidebar** (pinned Projects, Conversation history, `+ New Conversation`, `CLIs & Adapters`, `Settings`), and a toggleable **Right Chat/Activity Drawer**.

On the backend, Kabin shifts from one-shot `StartRun` execution to **persistent Conversation sessions**: each Conversation keeps its `git worktree` and ACP process alive across follow-up prompts (`session/prompt` into the existing `sessionID`) until the user clicks **Apply to Target Branch** or starts a **New Conversation**.

## Analysis

### Key Risks & Mitigations Found by Review Lenses

1. **Persistent ACP Process vs. Turn Lifecycle Coupling:**
   - Currently `Coordinator` spawns the CLI process and terminates it at the end of a single `RunWorker` call. Keeping an ACP process alive across idle gaps requires decoupling a **session-scoped context** (process + `acp.Client` + `worktreePath`) from a **turn-scoped context** (`session/prompt` + `session/cancel`) so cancelling a turn does not destroy the conversation's worktree or history.
   - Idle processes can exit unexpectedly or hold Windows file locks (`EBUSY`) when `Apply` or `RemoveWorktree` runs. Kabin will attach an exit listener (`onExit`) to mark disconnected sessions and respawn lazily on the next prompt inside the existing worktree, enforce an LRU cap (max 3–4 live idle ACP processes), and always terminate the ACP process before `RemoveWorktree`.
   - `app.go` `startup` currently calls `wt.PruneOrphans` with an empty keep-map; once conversations persist across restarts, `startup` must query SQLite for active/unapplied worktrees and preserve them.

2. **SQLite Schema Migration & Primary Key Collisions:**
   - `store.Open` only executes `CREATE TABLE IF NOT EXISTS` and lacks a migration runner. Introducing `projects`, `conversations`, and `turns` tables requires a `PRAGMA user_version` migration step.
   - `agent_sessions.id` currently uses `w.AgentID` (e.g., `"agent-1"`), which collides across turns or conversations. Keying `agent_sessions` by a composite `<convID>-<turnID>-<agentID>` UUID resolves the primary key collision while keeping `audit_events(run_id)`, `file_diffs(run_id)`, and `permission_decisions(run_id)` compatible.

3. **Switching Modes Mid-Conversation (`Single Agent` vs. `Parallel Fan-Out`):**
   - Mutating an active Single Agent conversation (1 worktree) into a Parallel Fan-Out conversation (N isolated worktrees) creates ambiguous diff provenance and lost dirty state. Locking `mode` per Conversation at creation—and offering an explicit "Fork to New Conversation" action if the user wants to fan out later—eliminates state ambiguity.

4. **Light-Mode 3D Contrast, R3F `frameloop="demand"`, and `1280x820` Spatial Budget:**
   - `OfficeScene.tsx` and `AgentStation.tsx` currently hardcode `#020617` dark surfaces that clash with a Light workspace. Restyling the 3D canvas to a Soft Studio Light palette (`#F8FAFC` background, `#F1F5F9` floor, `#FFFFFF` desks, `#059669`/`#0284C7`/`#D97706`/`#E11D48` status accents, light `<Html>` pills) keeps the 3D Office cohesive and legible.
   - Pure `frameloop="demand"` freezes continuous beacon/avatar animations when `agentsById` is static. Adding a lightweight `<ActiveAnimationDriver />` inside `<Canvas>` that calls `invalidate()` in `useFrame` **only while at least one agent is `Thinking`, `Coding`, or `WaitingPermission`** (or during camera damping) keeps idle GPU usage near zero while animating active agents smoothly.
   - To avoid layout thrashing and WebGL canvas resize stalls at `1280x820`, DOM animations use GPU-composited `transform`/`opacity` only, and the Right Chat Drawer auto-suppresses when the `Audit & Diffs` tab is active so the diff viewer retains full center width.

## Goals vs. Non-Goals

* **In-Scope Goals:**
  * Light-mode 3-zone workspace (`Collapsible Left Sidebar` + `Center Visual Canvas` + `Toggleable Right Chat Drawer` + `Bottom Prompt Composer`) built with `ui-ux-pro-max` design tokens and SVG icons.
  * Bottom Prompt Composer supporting `Mode` (`Single Agent` | `Parallel Fan-Out`), `CLI` picker, and `Permission Preset` (`ask_all` | `worktree_edits`).
  * Persistent `projects`, `conversations`, and `turns` SQLite persistence (`PRAGMA user_version` migrations) + Go session lifecycle (`sessionCtx` vs `turnCtx`, LRU idle cap, `startup` orphan preservation).
  * Light-mode 3D AI Office with `<ActiveAnimationDriver />` hybrid demand-driven animation and `prefers-reduced-motion` support.
* **Out-of-Scope Non-Goals:**
  * Switching a live Conversation between `Single Agent` and `Parallel Fan-Out` in-place (lock mode per conversation).
  * Per-CLI model picker overrides (keep to CLI + Capability Preset until ACP `session/set_model` is verified across adapters).
  * Heavy animation libraries (`framer-motion`, `GSAP`) or rich Monaco-style inline merge editors.
  * Rendering background conversations in 3D (only active conversation renders in `OfficeScene`; background ones show status dots in the sidebar).

## Alternatives Weighed

* **Create a New Worktree on Every Follow-Up Prompt:** Rejected because re-cloning/provisioning worktrees and restarting ACP processes on every turn breaks conversational memory and adds multi-second latency per message; keeping 1 live worktree + ACP session per Conversation preserves context and accumulates clean diffs.
* **Run `frameloop="always"` at 60fps for 3D Animations:** Rejected to protect WebView2 GPU/CPU budget when all agents are idle; hybrid `<ActiveAnimationDriver />` animates only during active agent states.
* **Keep Chat Stream Always Open Next to Audit & Diffs at `1280x820`:** Rejected because a 360px chat drawer plus 240px sidebar leaves only ~680px, cramping unified diff inspection; making the chat drawer toggleable and suppressing it on the Audit tab preserves workspace clarity.

## Key Decisions & Staging for Next Steps

1. **Design System First (`ui-ux-pro-max`):** Generate and persist Kabin's Light-mode `MASTER.md` and CSS tokens (`--bg-canvas`, `--bg-surface`, `--border-subtle`, `--text-primary`, `--accent-primary`) before rewriting components.
2. **Backend Session & Migration Layer:** Add `PRAGMA user_version` migrations (`projects`, `conversations`, `turns`), refactor `Coordinator` for persistent `ConversationSession` (`sessionCtx` vs `turnCtx`, LRU cap), fix `startup` orphan pruning, and expose Wails bindings (`ListProjects`, `PinProject`, `ListConversations`, `SendPrompt`, `ApplyConversation`, `CloseConversation`).
3. **Frontend Redesign & 3D Light Polish:** Implement the Antigravity-style 3-zone Light shell, Bottom Prompt Composer, Toggleable Chat Drawer, Light-mode `OfficeScene` + `<ActiveAnimationDriver />`, and Vitest/Go verification.
