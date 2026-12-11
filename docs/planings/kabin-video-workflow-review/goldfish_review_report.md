# Goldfish Annotated Review Report

**Target** [Kabin video workflow](../kabin-video-workflow.md), full file  
**Input** [Consolidated review](consolidated_review_report.md), blockers B1–B3  
**Status** Resolved. All three proposed design fixes accepted and applied. Live ACP media and provider Full access still require runtime evidence.

## Prioritized Findings & AI Suggestions

### B1 — Image and MP4 capability through Antigravity ACP

- **Severity** Blocker for live media.
- **Affected scope** [What the current Antigravity connection supports](../kabin-video-workflow.md#what-the-current-antigravity-connection-supports) and the first implementation step.
- **Discrepancy** The current connection has no demonstrated callable video tool, verified image output, or validated MP4 output.
- **Rationale** The latest local inventory reported Antigravity 1.5.25, no configured MCP servers, and no video, Omni, or Veo entry in the model listing. The earlier ACP handshake verified image input. Neither check established an output route. The production client opens sessions with an empty MCP server list and reads the prompt stop reason. [ACP client](../../../internal/acp/client.go)
- **AI suggestion** PROPOSE FIX.
- **Proposed edit** Add the following release criterion to the Antigravity capability section and reference it in implementation and acceptance.

> “Image and video are separate live capabilities. Each needs an evidence record for the exact Antigravity version and account, callable tool identity, scoped session configuration, accepted input schema, structured result, and bounded output retrieval. Use the existing signed-in Antigravity ACP session as the only authorized credential source. An extension is eligible only if its own call and output retrieval are covered by that same sign-in. Verify a genuine image and a genuine MP4 separately. A video test can use a local reference image. Keep each action unavailable until its own evidence is recorded.”

This edit resolves the design's release rule. The live capability remains unverified, so it does not authorize an alternate provider or substitute billing credentials.

### B2 — Explicit media dispatch before tool execution

- **Severity** Blocker for live media.
- **Affected scope** [Draft and generation contracts](../kabin-video-workflow.md#draft-and-generation-contracts) and the Antigravity adapter plan.
- **Discrepancy** Explicit Preview buttons and filtered tool results do not establish that a paid media call can run only after a matching action.
- **Rationale** The current ACP client receives tool updates and handles the permission requests the provider chooses to emit. If the provider executes a media tool without a blocking callback, filtering the result or offering an approval mode cannot stop the call. [ACP client](../../../internal/acp/client.go) · [Broker policy](../../../internal/acp/permission.go)
- **AI suggestion** PROPOSE FIX.
- **Proposed edit** Add the following dispatch contract before the generation state rules.

> “The selected Preview action reserves one durable job tied to its media kind, workflow, immutable draft revision, and frozen inputs. Dispatch uses a dedicated ACP session whose provider-side tool scope has been verified before execution. Allow only the media tool for that job. General coding and authoring in the new workflow must have no route to that tool. Reject an unknown, mismatched, or unsolicited supported request before the general approval broker. Correlate the returned artifact to the authorized session, tool, and job. Full access cannot widen this boundary. If the provider cannot enforce the tool scope and return verifiable results, keep that media capability unavailable.”

The negative acceptance suite should cover no user action, wrong tool identity or kind, an out-of-session result, duplicate clicks, and dispatch with Full access selected. Existing coding execution can proceed independently of the new media path.

### B3 — Effective policy for three approval choices

- **Severity** Blocker for shipping the three-mode permission feature.
- **Affected scope** [Three approval modes](../kabin-video-workflow.md#three-approval-modes) and the picker and backend validation plan.
- **Discrepancy** Coding currently accepts two persisted values. The scoped branch only auto-approves eligible legacy requests. The picker cannot disable individual choices, and the provider probe does not verify a broader grant.
- **Rationale** Standard ACP requests get a different permission mode before reaching the broker. The existence of the Antigravity CLI flag for skipping tool prompts alone does not establish an unrestricted or appropriately isolated grant. [Existing coding validation](../../../internal/orchestrator/conversation.go) · [Broker](../../../internal/acp/permission.go) · [Choice picker](../../../frontend/src/components/ChoiceSelect.tsx) · [Antigravity ACP permission flags](https://antigravity.google/docs/ide/extensions/acp/)
- **AI suggestion** PROPOSE FIX.
- **Proposed edit** Replace the mode descriptions and add an enforcement paragraph.

| Choice | Effective behavior |
| --- | --- |
| **Hỏi trước** | Preserve `ask_all`. Kabin prompts for requests that require a decision, subject to verified provider defaults and applicable session allowances. |
| **Tự duyệt theo phạm vi** | Preserve `worktree_edits`. Automatically approve only eligible broker requests whose edit targets pass the verified worktree check. Explain that standard requests still prompt where an adapter has no verified scoped mapping. Preserve existing denials for invalid or out-of-scope targets. |
| **Toàn quyền** | Display the choice with a reason when disabled. Enable it only for a verified provider and launch or session configuration whose actual file and network scope Kabin can describe. A prompt-skipping flag alone does not satisfy the check. |

> “For an active single-agent or fan-out selection, use the intersection of effective provider support. Validate the chosen mode in both coding start paths and before reuse of an ACP session. Reject unsupported requests with a clear reason, without silently widening access. Keep previously saved `ask_all` and `worktree_edits` behavior. Run the two existing modes and unavailable Full access state in regression tests. Enable Full access only with an independently verified provider mapping.”

## Work that can proceed after approval

Implement the coding React Flow Pipeline and shared Chat activity and response surface independently of the live media gates. Preserve existing coding primitives, Markdown and attachments, clarifications, and tool-request handling. Scope navigation and permission state to the chosen run, agent, and request. A third choice can remain visible and explicitly unavailable while provider verification is outstanding.
