# frontend

## Overview
Vite + React 18 + TypeScript + Tailwind CSS v3 frontend package for Kabin's Wails desktop UI.

## Interface
- `[vite.config.ts:defineConfig]` — Configures `@vitejs/plugin-react` and builds output to `dist` (`emptyOutDir: true`).
- `[tailwind.config.js]` — Scans `./index.html` and `./src/**/*.{ts,tsx}` for Tailwind utility classes.
- `[postcss.config.js]` — Enables `tailwindcss` and `autoprefixer` PostCSS plugins.
- `[package.json]` — Defines `dev`, `build` (`tsc && vite build`), `preview`, and `test` (`vitest run`) scripts.
- Subdirectories:
  - [src](./src/README.md) — React application root, i18n, components, features, stores, and types
  - [wailsjs](./wailsjs/README.md) — Auto-generated Wails v2 Go RPC bindings, models, and runtime wrappers

## Invariants
- `[vite.config.ts:defineConfig]` — Production bundle always emits to `frontend/dist` for embedding via `//go:embed all:frontend/dist` in `main.go`.

## Side Effects
- `[vite.config.ts:defineConfig]` — Empties and writes `frontend/dist` during builds.

## Verification
- Run: `npm test`
