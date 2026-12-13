# worktree

## Overview
Manages isolated Git worktrees under `%LOCALAPPDATA%\Kabin\wt` (falling back to `os.UserConfigDir()`), creates non-intrusive base snapshot refs, verifies worktree bindings, enumerates Git-visible files, and extracts/applies diffs with retry/backoff for Windows file locks (`index.lock` / `EBUSY`).

## Interface
- `[manager.go:Manager]` — worktree lifecycle manager rooted at `wtRoot`.
- `[manager.go:DefaultWorktreeRoot]` — resolves `%LOCALAPPDATA%\Kabin\wt` (or `os.UserConfigDir()`).
- `[manager.go:NewManager]` — constructs a `Manager` and ensures `wtRoot` exists on disk.
- `[manager.go:Manager.Root]` — returns the configured `wtRoot` directory.
- `[manager.go:Manager.VerifyConversationWorktree]` — validates that a saved worktree path is a direct child of `wtRoot`, shares `repoDir`'s `--git-common-dir`, is on `refs/heads/<branch>`, and has `baseRef` as an ancestor of `HEAD`.
- `[manager.go:Manager.CreateSnapshotRef]` — captures tracked and untracked working-tree changes using a temporary `GIT_INDEX_FILE` and pins the commit at `refs/kabin/base/<runID>`.
- `[manager.go:Manager.ProvisionWorktree]` — creates a Git worktree at `<wtRoot>/<shortID>` branched from `baseRef` and copies allowlisted untracked files from `.kabin.json`.
- `[manager.go:Manager.RemoveWorktree]` — removes `wtPath` with a 5-attempt retry/backoff loop, falling back to `os.RemoveAll` and `git worktree prune`.
- `[manager.go:Manager.PruneOrphans]` — removes directories in `wtRoot` absent from `activePaths` and runs `git worktree prune`.
- `[diff.go:FileDiff]` — represents a modified, added, or deleted file (`FilePath`, `Status`, `Patch`).
- `[diff.go:ExtractDiffs]` — runs `git status --porcelain` and `git diff` (using `--no-index` for `??` untracked files) in `wtPath` with lock-retry backoff.
- `[diff.go:ApplyWorkerDiff]` — stages all changes in `wtPath`, exports a binary unified patch against `baseRef`, validates with `git apply --check` on `targetRepoDir`, and applies it (falling back to `--3way` on conflict).
- `[files.go:ListFiles]` — returns Git-visible tracked and untracked non-ignored paths via `git ls-files -z`.

## Invariants
- `[manager.go:Manager.VerifyConversationWorktree]` requires `path` to resolve via `filepath.EvalSymlinks` as a direct child of `wtRoot`, share `repoDir`'s `--git-common-dir`, have `HEAD` at `refs/heads/<branch>`, and descend from `baseRef`.
- `[manager.go:Manager.CreateSnapshotRef]` uses a temporary `GIT_INDEX_FILE` so the user's repository index is never modified.
- `[manager.go:copyAllowlistedFiles]` ignores `.kabin.json` `untrackedAllowlist` entries that are absolute paths, traverse outside the repo (`..`), or refer to directories.
- `[diff.go:ApplyWorkerDiff]` runs `git apply --check` before applying and falls back to `git apply --3way` on overlap; returns `nil` when the generated patch is empty.
- `[diff.go:runGitWithLockRetry]` and `[manager.go:runGit]` pass `-c core.longpaths=true` to `git` and retry on `index.lock` / `EBUSY` errors.

## Side Effects
- `[manager.go:NewManager]`, `[manager.go:Manager.ProvisionWorktree]`, `[manager.go:copyAllowlistedFiles]` create directories and copy files on disk under `wtRoot`.
- `[manager.go:Manager.CreateSnapshotRef]` creates/deletes a temporary index file and writes Git objects and `refs/kabin/base/<runID>` in `repoDir`.
- `[manager.go:Manager.RemoveWorktree]`, `[manager.go:Manager.PruneOrphans]` delete worktree directories on disk and prune Git worktree metadata.
- `[diff.go:ApplyWorkerDiff]` stages all changes (`git add -A`) in `wtPath` and mutates working-tree files in `targetRepoDir` via `git apply`.
- `[files.go:ListFiles]`, `[diff.go:ExtractDiffs]` spawn `git` subprocesses.

## Verification
- Run: `go test ./internal/worktree/...`
