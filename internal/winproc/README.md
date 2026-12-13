# winproc

## Overview
Windows-only (`//go:build windows`) process-spawning and lifecycle management package that launches child processes hidden and suspended (`CREATE_NO_WINDOW | CREATE_SUSPENDED | CREATE_UNICODE_ENVIRONMENT`), atomically attaches them to a `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` Job Object (`ProcessGroup`), and wires piped standard I/O.

## Interface
- `[exec_windows.go:SpawnedProcess]` — struct holding `PID`, `Stdin`, `Stdout`, `Stderr`, process handle, and `sync.Once`-guarded exit state.
- `[exec_windows.go:SpawnAttached]` — resolves `command`, builds environment and command line, creates inheritable stdio pipes, spawns the process suspended, assigns it to `job` (if non-nil), resumes its main thread, and wires `ctx` cancellation to `Kill`.
- `[exec_windows.go:CommandLine]` — formats direct native executable command lines or wraps `.cmd`/`.bat` shims via `cmd.exe /d /s /v:off /c`.
- `[exec_windows.go:SpawnedProcess.Wait]` — blocks on `WaitForSingleObject`, closes `processHandle`, and returns the exit code once.
- `[exec_windows.go:SpawnedProcess.Kill]` — terminates the process via `windows.TerminateProcess`.
- `[job_windows.go:ProcessGroup]` — mutex-guarded wrapper around a Windows Job Object handle.
- `[job_windows.go:NewProcessGroup]` — creates a Job Object configured with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`.
- `[job_windows.go:ProcessGroup.Assign]` — attaches an open Windows process handle to the Job Object.
- `[job_windows.go:ProcessGroup.Close]` — closes the Job Object handle, terminating all assigned processes and descendants.

## Invariants
- `[exec_windows.go:SpawnAttached]` attaches the child process to `job` while `CREATE_SUSPENDED` is active, before `ResumeThread`, preventing orphan race conditions; on `Assign` or `ResumeThread` failure it terminates the process and closes all handles and pipes.
- `[exec_windows.go:CommandLine]` rejects `.cmd`/`.bat` script paths or arguments containing `%`, `"`, `\r`, or `\n`.
- `[exec_windows.go:buildEnvBlock]` forces `NO_COLOR=1`, `FORCE_COLOR=0`, and `PYTHONIOENCODING=utf-8` unless overridden by `extraEnv` or removed by `omitEnv` (case-insensitively).
- `[job_windows.go:ProcessGroup.Assign]` rejects assignment if the `ProcessGroup` is closed; `[job_windows.go:ProcessGroup.Close]` is idempotent under `pg.mu`.

## Side Effects
- `[exec_windows.go:SpawnAttached]` allocates OS pipes, spawns a Windows child process, and starts a goroutine watching `ctx.Done()` to call `Kill`.
- `[exec_windows.go:SpawnedProcess.Wait]`, `[exec_windows.go:SpawnedProcess.Kill]` wait on, terminate, and close Windows process handles.
- `[job_windows.go:NewProcessGroup]`, `[job_windows.go:ProcessGroup.Assign]`, `[job_windows.go:ProcessGroup.Close]` create, mutate, and close Windows Job Object kernel handles (killing all assigned processes on close).

## Verification
- Run: `go test ./internal/winproc/...`
