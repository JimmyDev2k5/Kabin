# EGM Drift Report (2026-12-11)

## README.md
No drift detected.

## internal/README.md
No drift detected.

## internal/acp/README.md
No drift detected.

## internal/contentdemo/README.md
No drift detected.

## internal/drivers/README.md
No drift detected.

## internal/orchestrator/README.md
No drift detected.

## internal/store/README.md
No drift detected.

## internal/winproc/README.md
No drift detected.

## internal/worktree/README.md
- `[files.go:ListFiles]`: Described as returning "Git-visible tracked and untracked non-ignored paths via `git ls-files -z`", whereas `files.go:ListFiles` runs `git ls-files --cached --others -z` (without `--exclude-standard`) and returns tracked and untracked paths, including ignored outputs.
- `[manager.go:runGit]`: Listed alongside `[diff.go:runGitWithLockRetry]` as retrying on `index.lock` / `EBUSY` errors. In `manager.go`, `runGit` passes `-c core.longpaths=true` but executes `git` once without a retry loop (only `diff.go:runGitWithLockRetry` retries on `index.lock` / `EBUSY`).

## frontend/README.md
No drift detected.

## frontend/src/README.md
No drift detected.

## frontend/src/components/README.md
No drift detected.

## frontend/src/stores/README.md
No drift detected.

## frontend/src/types/README.md
No drift detected.

## frontend/src/features/README.md
No drift detected.

## frontend/src/features/agents/README.md
No drift detected.

## frontend/src/features/chat/README.md
No drift detected.

## frontend/src/features/dashboard/README.md
No drift detected.

## frontend/src/features/office3d/README.md
No drift detected.

## frontend/src/features/workflow/README.md
No drift detected.

## frontend/wailsjs/README.md
No drift detected.

## frontend/wailsjs/go/README.md
No drift detected.

## frontend/wailsjs/go/main/README.md
No drift detected.

## frontend/wailsjs/runtime/README.md
- `LogWarning` (`runtime.d.ts:86`, `runtime.js:27`) is omitted from the explicitly enumerated `Log*` host logging wrappers in `## Interface`.
- Exported notification interfaces `NotificationOptions` (`runtime.d.ts:252`), `NotificationAction` (`runtime.d.ts:261`), and `NotificationCategory` (`runtime.d.ts:267`) are omitted from the exported types list in `## Interface`.
