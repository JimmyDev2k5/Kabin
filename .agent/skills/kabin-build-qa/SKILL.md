---
name: kabin-build-qa
description: Run automated micro-bug & visual evidence QA against the built Kabin app (frontend/dist and optional build/bin/kabin.exe) in complete isolation without affecting running source code or user data. Use when verifying a build, hunting subtle layout/contrast/i18n/keyboard bugs, or collecting annotated screenshot evidence.
---

# Kabin Build QA

Run automated pixel-level, DOM-geometry, contrast, i18n, keyboard/IME, and runtime-error checks directly against the **built** Kabin output (`frontend/dist` and optionally `build/bin/kabin.exe`), producing annotated screenshot evidence without modifying source files or touching `%LOCALAPPDATA%\Kabin\kabin.db`.

## Isolation Guarantees

- **Zero source impact**: Serves `frontend/dist` on an ephemeral `127.0.0.1:<free_port>` using Python's built-in HTTP server; never touches `frontend/src` or any running `vite dev` / `wails dev` process.
- **Zero data impact**: Injects an isolated Wails bridge (`scripts/bridge_mock.js`) via Playwright `add_init_script`. When `--smoke-exe` is enabled, `kabin.exe` runs with temporary `LOCALAPPDATA` and `WEBVIEW2_USER_DATA_FOLDER` directories that are deleted immediately after the test.
- **Clean workspace**: By default, reports and screenshots are written to `%TEMP%\kabin-qa-reports\<timestamp>\` unless `--out <dir>` is passed.

## Quick Run

Run from the Kabin repository root (or anywhere with `--repo`):

```powershell
# Frontend build micro-bug audit + screenshot evidence
python .agent\skills\kabin-build-qa\scripts\kabin_qa.py --repo e:\Kabin

# Include isolated native kabin.exe smoke check + window screenshot
python .agent\skills\kabin-build-qa\scripts\kabin_qa.py --repo e:\Kabin --smoke-exe

# Write evidence to a specific folder
python .agent\skills\kabin-build-qa\scripts\kabin_qa.py --repo e:\Kabin --out C:\path\to\qa-report
```

### Prerequisites
- Python 3.10+ with `playwright` and `pillow` (`pip install playwright pillow`).
- Built frontend at `frontend/dist` (`npm.cmd run build` in `frontend`).
- Microsoft Edge or Google Chrome installed (uses Edge WebView2 engine by default).

## What It Detects (Micro-Bugs)

1. **Pixel-level layout & geometry**:
   - `horizontal-overflow`: Even 1px `documentElement.scrollWidth > innerWidth`.
   - `clipped-label`: Buttons/tabs where `scrollWidth > clientWidth` without ellipsis.
   - `control-overlap`: Interactive controls whose bounding boxes overlap unexpectedly.
   - `offscreen-control`: Controls extending outside `1280×820`, `900×650`, or `720×540` viewports.
   - `tiny-hit-target`: Interactive controls smaller than `20×20px`.
2. **Visual & asset integrity**:
   - `broken-image`, `empty-canvas` (WebGL Office 3D), `low-contrast` (WCAG ratio check).
3. **i18n & state leaks**:
   - Switches between `en` and `vi` and scans for unresolved `{placeholder}`, `undefined`, `NaN`, or `[object Object]`.
4. **Keyboard, IME & error-state regressions**:
   - `Ctrl+K` / `Escape` sidebar search & focus restoration.
   - `Shift+Enter` newline insertion, IME `compositionstart` + `Enter` guard, and draft preservation when `SendPrompt` fails.
5. **Runtime errors**:
   - Any `pageerror`, `console.error`, or HTTP `>= 400` response.

## Interpreting Output & Evidence

The script prints JSON containing:
- `report_json`: Full machine-readable findings (`severity`, `category`, `message`, `selector`, `rect`, `evidence_image`).
- `report_html`: Self-contained visual gallery with annotated evidence screenshots (`screenshots/*_evidence.png` with red/amber/blue bounding boxes and `#N` callouts).
- Exit code `0` if all assertions pass with zero runtime errors; `1` if any assertion, runtime error, or native smoke check fails.

When reporting results to the user, open or link `report.html` and highlight the `high`/`medium` findings along with their annotated `*_evidence.png` screenshots.
