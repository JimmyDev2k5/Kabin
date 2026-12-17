# Kabin Computer Use · Scope for independent review

Author JimmyDev2k5 · 2026-12-17 · Planning only

On macOS and Windows, the user starts a multi-step task in Kabin Chat. Kabin operates desktop apps with the mouse and keyboard, reads the screen and hands work to and from the existing Browser Use extension. Chat returns the outcome. During execution Kabin collapses into a Dynamic Island-style floating bar with progress, Pause, Resume and Stop. Keep cursor and edge effects consistent with Browser Use.

Use existing agents through ACP with no extra API keys or separate models. Prefer accessibility data. Send a screenshot only if needed. Do not save screenshots to disk. When the user moves the mouse or presses a key, pause for takeover and require explicit Resume.

**Decision after review · Option C · 2026-12-17.** Kabin handles routine steps automatically. Sending messages, deleting files and overwriting data each require one explicit approval for the exact action. The user makes payments, transfers money, enters one-time codes and grants system permissions directly. Resume never authorizes an action or proves that the user completed it. These rules apply on both platforms and across Browser Use handoffs.

The review should challenge feasibility, safety and user value on both platforms. Distinguish requirements from proposals and unresolved tests. No implementation or edits to existing workflows.
