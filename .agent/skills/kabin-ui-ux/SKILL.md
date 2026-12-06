---
name: kabin-ui-ux
description: Design, implement, and review Kabin's Wails desktop interface, including the project sidebar, prompt composer, 3D Office, Pipeline, Audit & Diffs, and agent activity. Use for Kabin UI work that changes layout, interactions, visual states, or motion.
---

# Kabin desktop UI

## Find the implementation

- `frontend/src/App.tsx` owns the workspace, Wails calls, and event subscriptions. `frontend/src/stores/useKabinStore.ts` holds session selections, telemetry, and composer configuration.
- Read `frontend/src/index.css` for active semantic colors, spacing, and motion tokens. Use the deep petrol sidebar, warm cream workspace, and sage action surfaces across views. Keep Space Grotesk headings and DM Sans body text with the CSS font fallbacks. Reuse the Lucide wrapper in `components/Icon.tsx` for outline icons and the workspace styles for shared controls.
- The brand mark depicts an agent at an isometric workstation. Use `frontend/src/assets/kabin-office-mark.webp` in the sidebar and favicon. Keep `build/appicon.png` and the multi-size `build/windows/icon.ico` in sync when replacing it.
- Use the native window chrome and keep the composer docked beneath the selected view. Keep Activity available beside Office and Pipeline, and give Audit & Diffs the entire view width. When horizontal space is tight, make Activity an overlay and keep the sidebar collapsible.

## Preserve prompt behavior

- Keep repository context and the ready-first agent picker in the main composer. Put execution mode and the permission preset in Advanced and show a summary when a nondefault option is active. Use the shared discovery state for setup and selection. Bind mode, agent IDs, and the preset once a conversation starts. Fan-out accepts up to four agents via the store.
- Let users draft before choosing a repository or agent. Use the shared composer eligibility check for Send and Enter. Shift+Enter inserts a line break, and IME composition Enter commits text. Preserve the draft on failure and surface the error beside the field.
- Open saved conversations in Chat. Scope drafts and retry state to the project and conversation. Clear submitted text only after the saved turn succeeds. Keep Activity for raw agent events.
- Put interface strings and built-in suggestions in the English and Vietnamese catalog in `frontend/src/i18n.ts`. Keep provider output and user content in their original language.
- Use suggested prompts as editable drafts. Keep Stop available while a turn is running and expose Apply when telemetry reports `ReadyForApply`. Preserve permission prompts and the real backend choices. Check the Go bridge contract in `app.go` before adding any new control that depends on backend support.

## Motion and verification

- Use short color or focus transitions for controls and opacity/transform entrances for panels. Keep the Office visible in standby and during runs. Its React Three Fiber canvas renders on demand. Drive robot motion from telemetry, pause it when the app is hidden or the user requests reduced motion, and keep named workstation controls usable outside the canvas.
- Keep the floor switch outside the Canvas and mirror the room names in the floor plan. Idle and finished robots may walk fixed routes. Working, permission-blocked and failed agents stay at their desks.
- Check the workspace at its default 1280 × 820 window size and in a smaller desktop window. Check focus visibility, ESC from dialogs or disclosures, composer keyboard behavior, and that controls remain reachable when their labels wrap.
- Run `npm.cmd test` and `npm.cmd run build` from `frontend` on Windows. Use the Wails app to verify native repository selection and bridge-backed actions when relevant. Use controlled bridge data to exercise the waiting, error, and apply states repeatably.
