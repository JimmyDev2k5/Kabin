# EGM review — Kabin video workflow and shared workspace

[Reviewed design](../kabin-video-workflow.md) · 2026-12-07

The uninterrupted review ran all five stages using ten independent reviewer sessions. The feature specification was at lines 1–194 and the detailed plan at lines 195–249. The baseline was the document and 27 existing linked workspace files. External URLs in the design were left out of the reviewer baseline. The target text was held constant during review. Its status line was updated afterward to link this report.

**Decision.** The design now covers the coding React Flow Pipeline, shared Thinking and Response across Chat, the three approval choices, and the full in-app video Preview. The independent reviewers found open conditions for implementation and release. The live media route and effective three-mode policy need evidence before those capabilities can be advertised. The last documented probe opened `agy acp` and verified image input. It established neither image generation nor MP4 output. This review ran no live generation, packaged player session, or application tests.

## Blockers

| ID | Action | Evidence required to close |
| --- | --- | --- |
| B1 | Prove image generation and MP4 generation independently through the existing signed-in Antigravity ACP connection. No separate Gemini API key or alternate sign-in is part of the approved route. | Record the real tool identity, supported session and auth boundary, structured input and outcome, and authenticated retrieval. Import the returned image through the normal asset path. For video, use the exact saved script and selected local or generated reference and recover a real validated MP4. Keep each unproven action disabled. The combined Preview journey using a generated reference is a separate acceptance case. |
| B2 | Enforce the two explicit media actions before any billable tool executes. | The planning roles and ordinary coding sessions cannot invoke either media tool. Each user action reserves one durable job against the exact saved inputs. Verify the session or tool enforcement and correlate every result to its job. Test incorrect, missing, opposite-kind and unsolicited tool calls, plus the same cases under Full access. Showing or filtering a tool event after execution cannot close this blocker. |
| B3 | Define and test effective policy for all three approval choices before claiming three functioning modes. | List what each supported provider actually grants for Ask first, scoped auto-approval and Full access, including legacy versus standard ACP permission requests, mixed-provider runs, and reused sessions. The current coding route accepts just two presets. Standard ACP requests do not enter the legacy worktree auto-approval branch. Extend the picker and backend together, preserve old saved values, and show an unavailable or accurate fallback state where verification fails. |

## Major findings

| ID | Action | Evidence required to close |
| --- | --- | --- |
| A1 | Specify media admission, immutable inputs and recovery across restarts. | Define whether a job holds one media kind or both. If using a workflow-wide hold, explain why and show both affected actions. Initialize the editable image prompt from reviewed visual instructions and save the exact prompt, language, script and reference revision used by each job. Define effects of a superseded result, changed draft, lost provider ID, partial file move, and failed download. Keep **Cần xác minh** durable. Offer Refresh only with a provider lookup path. Retrying after an ambiguous response cannot create another remote job. |
| A2 | Give image selection and MP4 playback separate, executable acceptance paths. | Verify upload, bundled default, image candidate generation, **Dùng ảnh này**, and error/cancel retention in Preview. Add a test-only packaged Wails entry or equivalent fixture deployment with a non-shipping guard. Verify the packaged Windows transport early, since the current response writer buffers bodies. Declare media limits and supported codecs, test seek and memory with a representative actual output, and verify that **Lưu MP4** exports the same bytes. Exercise both Vietnamese and English scripts. |
| A3 | Project the selected coding run into React Flow from real live or stored data. | Define an inspection run separately from the active composer, exact run/agent links, visible stage evidence, and stored diff queries. Current snapshots arrive after worktree setup, and the overlap phase is coalesced into review-ready. Emit a checkpoint only for a promised live phase. Show unknown historical overlap separately from a known empty result. The common node opens run-wide Audit, a branch opens that agent's saved patch, and unowned historical runs remain inspect-only. Test older run B while A is live. |
| A4 | Persist a video Chat entry and route decisions to their actual owner. | Give each project-optional workflow a stable Chat entry and Preview link. Define ordering, reopen behavior, and cleanup of exact workflow/run, attempt/agent and request IDs. Test two fan-out requests and a video request when the coding coordinator is unavailable. Define whether a video stage handles a typed clarification or offers explicit stage retry. |
| A5 | Specify common Thinking and Response precedence and history behavior. | Define identity and precedence for phase, pending decisions, terminal state, streaming answer and saved artifacts. Verify fast replies, sparse telemetry, late and duplicate events, partial errors, attachments, and return-to-latest without scroll jumps or repeated announcements. Test both UI languages and keyboard flow in single-agent, fan-out and video. Keep raw reasoning and sensitive details out of the shared activity surface. |
| A6 | Make the implementation file list and risk evidence executable. | List each tracked Create/Modify/Delete path, including newly required provider options, picker, shared selection, permission banner, sidebar, diff storage/read bridge and tests. Separate generated Wails outputs from tracked bridge source. Assign acceptance evidence for bounded media, duplicate dispatch, sensitive event display, history and accessibility. |

## Minor findings

| ID | Action |
| --- | --- |
| N1 | Explain Agent Client Protocol on first use and distinguish the completed probe from the planned role runner. Attribute alternative decisions to the recorded scope decision rather than implying vendor documentation establishes who chose them. |

## Delivery order

1. Formalize dispatch authority, permission-mode semantics, media lock/recovery rules and the coding/Chat navigation contracts.
2. Run separate ACP capability checks and a packaged WebView2 playback check early. Keep the core coding and Chat work and fixture-backed Preview independent of those live-media switches.
3. Verify the exact same Preview end to end. Edit the Vietnamese or English script, import or generate and select an image, click **Tạo video**, play and seek the resulting MP4, save the same bytes, and restore the draft after reopening. Enable only capabilities with observed evidence.

## Traceability matrix

| Action | Stage 5 | Stage 6 | Stage 7 | Stage 8 | Stage 9 |
| --- | --- | --- | --- | --- | --- |
| B1 | Z1 | C1, C2 | D1, S1, T1 | M1 | R1, K1, V1 |
| B2 | Z2 | C2 | D2 | M1 | R1, K1 |
| B3 | Z6 | C6 | T4 | M4 | K2 |
| A1 | Z3, I1 | C3, C4, C5 | D2, S2, T2 | M2 | R2, V2 |
| A2 | Z7, I1 | C3 | D3, S2, T2 | M2, M5 | R3, V1 |
| A3 | Z4, Z6 | C6 | D4, S3, T3 | M4 | R4, K3, V3 |
| A4 | Z5, Z6, I2 | C6 | D5, S4 | M3, M4 | R5, K4, V4 |
| A5 | Z5, I2 | C6 | D5, S4 | M3 | R5, V4 |
| A6 | Z7 | C4 | S2 | M5 | R2, R3, K5 |
| N1 | Z1 | C1 | S5, T1 | M1 | V1 |

## Stage reports

1. [Initial Zoom Out and Inventive Catalyst](zoom_out_report.md)
2. [Comprehension](comprehension_report.md)
3. [Design, Structural and Style](critic_report.md)
4. [Intermediate Zoom Out](intermediate_zoom_out_report.md)
5. [Implementation Readiness, Codebase and Style](implementation_readiness_report.md)
