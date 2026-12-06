# Resumable chat and a two-floor office

**Author** Nguyen Nhat Quang

**Date** 2026-12-06

## Overview

Open a saved Kabin conversation to read past messages and send a follow-up after restarting the Windows app. Keep the draft if the agent cannot reconnect. Give the 3D office two browsable floors with agents that move when idle and return to their desks for work.

## Analysis

Kabin currently keeps live ACP sessions in memory. SQLite already stores the user's prompt, each agent's output events, and worktree information. Use that data to display past turns and rebuild the connection to the existing worktree. If the previous agent process is gone, send a bounded excerpt of successful user and assistant turns as background with the next prompt. Only include the selected agent's text. Omit raw tool transcripts, failed turns, and prompts from other conversations. Distinguish partial answers and failed attempts in the visible history.

Retain the submitted draft until the turn succeeds. A retry should use the same conversation, with no automatic resend. Provide a first-class Chat tab for human-readable replies. Keep the agent's setup and retry controls next to the composer. Keep history readable even if the original agent is unavailable or the conversation has been applied or archived.

Floor one contains reception, shared desks, and a lounge. Floor two contains meeting, review, and testing rooms. Use a floor switch and fixed walking routes. Active or permission-blocked agents should be easy to locate. Motion must respect the app's pause and operating system's reduced motion settings. A text-based floor and agent view remains usable without WebGL.

## Goals and boundaries

- Read old and new chats after restart, and continue active chats in their original worktrees.
- Preserve draft text and provide an explicit retry when a connection fails.
- Keep the office presentation independent of provider activity and permissions.

## Alternatives weighed

- Native ACP restoration could preserve richer context. Support differs by CLI, so project-owned text history provides a shared first implementation.
- A full navigation mesh could handle arbitrary furniture placement. Fixed rooms can use a small set of walking routes.

## Key decisions and staging

Goldfish found that a reused ACP session could send messages and approvals to its first turn. Bind the current turn when reusing a session, and preserve the previous run's identity when switching conversations. Hold one active turn per conversation. Commit the workspace bindings before starting an agent. Skip orphan pruning when the database cannot list the worktrees to keep.

Use the saved outcome to clear a submitted draft. When retrying a fan-out, send only to the workers that did not complete the failed attempt. Warn when an interrupted attempt may have made changes. Old replies with uncertain attribution remain visible with a note and are excluded from replay. Use up to six recent exchanges per worker, with a 24 KB cap on the restored text.

Keep floor labels, agent status and desk locations visible outside the 3D view. A floor plan replaces the 3D view when graphics support is unavailable. Verify restart with existing and newly created conversations, the draft failure path, floor switching, and reduced motion.
