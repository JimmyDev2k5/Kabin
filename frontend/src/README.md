# frontend/src

## Overview
Root React application shell, Wails event bridge wiring, and bilingual (`en` / `vi`) internationalization store for Kabin's desktop UI.

## Interface
- `[main.tsx:ReactDOM.createRoot]` — Mounts `<App />` inside `React.StrictMode` onto `#root`.
- `[App.tsx:App]` (default and named export) — Main application shell coordinating workspace tabs (`chat`, `office3d`, `pipeline`, `preview`, `audit`), Wails RPC calls via `getAppBridge`, and lazy-loaded feature views.
- `[i18n.ts:Locale]`, `[i18n.ts:Message]`, `[i18n.ts:translate]`, `[i18n.ts:useLanguage]`, `[i18n.ts:useText]`, `[i18n.ts:availabilityText]`, `[i18n.ts:agentStatusText]`, `[i18n.ts:runStatusText]` — Bilingual (`en` / `vi`) message lookup and Zustand language state.
- Subdirectories:
  - [components](./components/README.md) — Shared UI components (`Sidebar`, `PromptComposer`, `CliSetupModal`, `PermissionBanner`, etc.)
  - [features](./features/README.md) — Feature views (`agents`, `chat`, `dashboard`, `office3d`, `workflow`)
  - [stores](./stores/README.md) — Segmented Zustand store (`useKabinStore`)
  - [types](./types/README.md) — Shared TypeScript domain models

## Invariants
- `[App.tsx:getAppBridge]` — Accesses `window.go.main.App` with safe empty-object fallback when Wails bindings are absent.
- `[i18n.ts:initialLocale]` / `[i18n.ts:useLanguage]` — Restricts `locale` to `'en' | 'vi'` and falls back gracefully if `window.localStorage` throws.

## Side Effects
- `[App.tsx:App]` — Subscribes to Wails runtime events (`kabin:telemetry`, `kabin:stream`, `kabin:permission`, `kabin:conversation-title`), reads/writes `localStorage` (`kabin.chat.lastSelection`), and invokes Go backend RPCs.
- `[i18n.ts:useLanguage]` — Reads/writes `localStorage` (`kabin.language`) and inspects `window.navigator.language`.

## Verification
- Run: `npm test` (from `frontend/`)
