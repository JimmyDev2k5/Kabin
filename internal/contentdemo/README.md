# contentdemo

## Overview
Orchestrates an editorial writing-and-review demo pipeline (`Service`) that runs an initial writer/auditor handoff in parallel and iterates up to `MaxRevisions` (2) revision rounds against an `ask` callback, persisting `Run` snapshots via `snapshots`.

## Interface
- `[service.go:MaxRevisions]` — constant `2`, maximum revision rounds after the initial round.
- `[service.go:Draft]` — struct with `Title` and `Body`.
- `[service.go:Review]` — struct with `Verdict` (`"pass"` or `"revise"`) and `Findings`.
- `[service.go:Round]` — struct tracking a single write/audit iteration (`Number`, `Write`, `Draft`, `Audit`, `Review`).
- `[service.go:Run]` — struct representing the full demo run state (`ID`, `Topic`, `Status`, `Prepare`, `Criteria`, `Rounds`, `Error`).
- `[service.go:Service]` — stateful coordinator managing run lifecycle, cancellation, and persistence.
- `[service.go:New]` — constructs a `Service` from a `snapshots` store and an `ask` function.
- `[service.go:Service.Latest]` — returns the latest `Run` (loading from `store.LoadContentDemo` if `s.run` is nil, marking any persisted `"running"` run as `"interrupted"`).
- `[service.go:Service.Start]` — validates/normalizes `topic`, persists a new `"running"` `Run`, and launches `execute` asynchronously.
- `[service.go:Service.Cancel]` — cancels the active run context if `id` matches the currently running `Run`.
- `[service.go:Service.Close]` — marks the service closed, cancels any active run, and waits for `done` to close.

## Invariants
- `[prompts.go:normalizeTopic]` enforces trimmed topic length between 1 and 160 runes and redacts secrets via `store.RedactSecrets`.
- `[service.go:Service.Start]` allows at most one active run at a time and rejects starts once `closed` is true.
- `[service.go:Service.Latest]` returns a shallow value copy of `s.run` under `s.mu` so published drafts, reviews, and criteria remain immutable to callers.
- `[prompts.go:Service.request]` enforces a 90-second per-request timeout, strips optional markdown code fences, caps reply size at 24,576 bytes, and requires valid JSON object output.
- `[prompts.go:Service.write]`, `[prompts.go:Service.prepare]`, `[prompts.go:Service.audit]` validate response schemas (`validText`, `validList`, `"pass"` with empty findings or `"revise"` with 1–5 findings) and redact secrets.

## Side Effects
- `[service.go:Service.Start]`, `[service.go:Service.execute]`, `[service.go:Service.work]` spawn background goroutines and mutate `s.run`, `s.stop`, `s.done`, `s.closed` under `s.mu`.
- `[service.go:Service.save]`, `[service.go:Service.Latest]` read and write JSON snapshots via `snapshots.LoadContentDemo` and `snapshots.SaveContentDemo` with a 5-second timeout.
- `[prompts.go:Service.request]` invokes the external `s.ask` callback and maps ACP, provider, timeout, and cancellation errors to status codes.

## Verification
- Run: `go test ./internal/contentdemo/...`
