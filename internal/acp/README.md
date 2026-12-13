# acp

## Overview
`acp` implements Kabin's Agent Client Protocol (ACP) client over newline-delimited JSON-RPC 2.0 on stdio, along with permission brokering, worktree path confinement, prompt model/effort configuration, and provider access error classification.

## Interface
- `Client` / `NewClient`: JSON-RPC 2.0 stdio transport and background stdout read loop (`[client.go:Client]`, `[client.go:NewClient]`)
- `(*Client).BindTurn`, `(*Client).Done`, `(*Client).Call`, `(*Client).Initialize`, `(*Client).NewSession`, `(*Client).Prompt`, `(*Client).PromptContent`, `(*Client).Cancel`: Turn binding, lifecycle, and ACP RPC methods (`[client.go:Client.BindTurn]`, `[client.go:Client.Done]`, `[client.go:Client.Call]`, `[client.go:Client.Initialize]`, `[client.go:Client.NewSession]`, `[client.go:Client.Prompt]`, `[client.go:Client.PromptContent]`, `[client.go:Client.Cancel]`)
- `PromptChoice`, `PromptSelector`, `PromptOptions`, `PromptSelection`, `(*Client).PromptOptions`, `(*Client).ConfigurePrompt`: Model and reasoning-effort selectors and session option updates (`[prompt_options.go:PromptOptions]`, `[prompt_options.go:PromptSelection]`, `[prompt_options.go:Client.PromptOptions]`, `[prompt_options.go:Client.ConfigurePrompt]`)
- `PermissionBroker` / `NewPermissionBroker`, `(*PermissionBroker).IsPathSafeInWorktree`, `(*PermissionBroker).EvaluateOrRequest`, `(*PermissionBroker).Resolve`: Permission mediation and worktree boundary checks (`[permission.go:PermissionBroker]`, `[permission.go:NewPermissionBroker]`, `[permission.go:PermissionBroker.IsPathSafeInWorktree]`, `[permission.go:PermissionBroker.EvaluateOrRequest]`, `[permission.go:PermissionBroker.Resolve]`)
- `AccessFailure`: Classifies `*RPCError` into `"sign_in"`, `"billing"`, `"quota"`, or `"rate_limit"` (`[access.go:AccessFailure]`)
- Protocol & policy types: `PermissionDecision` (`DecisionAllowOnce`, `DecisionAllowSession`, `DecisionDeny`), `CapabilityPreset` (`PresetAskAll`, `PresetWorktreeEdits`), `RPCError`, `RPCMessage`, `ClientInfo`, `InitializeParams`, `SessionNewParams`, `SessionNewResult`, `ContentBlock`, `SessionPromptParams`, `SessionCancelParams`, `SessionUpdateParams`, `PermissionRequestParams`, `PendingPermission` (`[types.go:PermissionDecision]`, `[types.go:CapabilityPreset]`, `[types.go:RPCError]`, `[types.go:RPCMessage]`, `[types.go:SessionNewResult]`, `[types.go:PendingPermission]`)

## Invariants
- `Client.readLoop` reads newline-delimited JSON-RPC 2.0 frames using a 64 KiB `bufio.Reader`, strips UTF-8 BOM (`0xEF, 0xBB, 0xBF`), and routes non-`{` lines to `onDiag` (`[client.go:Client.readLoop]`, `[client.go:Client.handleLine]`).
- Inbound `session/request_permission` calls are dispatched in a separate goroutine (`go c.handlePermissionRequest`) so waiting on user approval never stalls `readLoop` (`[client.go:Client.handleLine]`).
- `Client.Initialize` sends `ProtocolVersion: 1` with `ClientInfo{Name: "kabin", Version: "0.1.0"}` and records `agentCapabilities.promptCapabilities.image` (`[client.go:Client.Initialize]`).
- `Client.PromptContent` returns an error when `stopReason` is non-empty and not `"end_turn"` (`[client.go:Client.PromptContent]`).
- `PermissionBroker.IsPathSafeInWorktree` requires non-empty `worktreeRoot` and `targetPath`, resolves symlinks (or nearest existing ancestor via `evalExistingPathOrParent`), rejects paths escaping `worktreeRoot`, and rejects any `.git` or `.gitmodules` path segment case-insensitively (`[permission.go:PermissionBroker.IsPathSafeInWorktree]`, `[permission.go:evalExistingPathOrParent]`).
- `PermissionBroker.EvaluateOrRequest` auto-approves `file_write` / `file_edit` under `PresetWorktreeEdits` only when `req.Mode == ""` and `IsPathSafeInWorktree` is true; `sessionAllow` caching also applies only when `req.Mode == ""` (`[permission.go:PermissionBroker.EvaluateOrRequest]`).
- `PermissionBroker.Resolve` rejects `DecisionAllowOnce` when `entry.mode == permissionDeny` and rejects `DecisionAllowSession` when `entry.mode != ""` (`[permission.go:PermissionBroker.Resolve]`).
- `Client.ConfigurePrompt` validates selections against available `PromptSelector` choices and verifies that `session/set_config_option` updated the active value (`[prompt_options.go:Client.ConfigurePrompt]`).
- `AccessFailure` classifies provider errors without storing raw response payloads (`[access.go:AccessFailure]`).

## Side Effects
- `NewClient` spawns a background goroutine running `Client.readLoop(stdout)`, closing `c.done` on exit (`[client.go:NewClient]`, `[client.go:Client.readLoop]`).
- `Client.writeMessage` acquires `writeMu` and writes newline-delimited JSON to `stdin` (`[client.go:Client.writeMessage]`).
- `Client.BindTurn`, `Client.Call`, `Client.NewSession`, `Client.updateConfig`, and `Client.ConfigurePrompt` mutate `turn` (under `turnMu`), `config` (under `configMu`), and `pending` (`sync.Map`) (`[client.go:Client.BindTurn]`, `[client.go:Client.Call]`, `[client.go:Client.NewSession]`, `[prompt_options.go:Client.updateConfig]`, `[prompt_options.go:Client.ConfigurePrompt]`).
- `PermissionBroker.EvaluateOrRequest` and `PermissionBroker.Resolve` mutate `pending` and `sessionAllow` under `mu` and invoke `onPrompt` when prompting the user (`[permission.go:PermissionBroker.EvaluateOrRequest]`, `[permission.go:PermissionBroker.Resolve]`).
- `PermissionBroker.IsPathSafeInWorktree` performs `os.Lstat` and `filepath.EvalSymlinks` filesystem checks (`[permission.go:evalExistingPathOrParent]`).

## Verification
- Run: `go test ./internal/acp/...`
