# Stage 7 — Critic Review

Target: [Kabin video workflow](../kabin-video-workflow.md), feature lines 1–194.  
Reviewers: Design Critic, Structural, and Style, each in a fresh context.  
All reviewers returned. This is a single pass on the document before remediation.

| ID | Reviewer | Severity | Target lines | Finding and proposed correction |
| --- | --- | --- | --- | --- |
| D1 | Design | Blocker | 38–40, 80–85, 115–116, 175–180 | Neither media tool is proven in the target session. Require two records identifying the authenticated callable tool, supported input and result contracts, bounded output retrieval, and actual output. Use only the existing Antigravity sign-in. Keep an unproven operation disabled. |
| D2 | Design | Major | 29, 114–116, 140–148, 159–167 | Buttons do not enforce dispatch authority. Define the isolated, allowlisted media route and bind each explicit user action to one operation, workflow revision, and durable job. Apply duplication, restart, and supersession controls to image as well as video. |
| D3 | Design | Major | 27–28, 169–180 | Wails playback is a candidate, with known Windows buffering limitations. Specify supported containers and codecs, bounded delivery behavior, a fallback or a hard gate, and measure actual provider MP4 seeking and memory in the packaged runtime. |
| D4 | Design | Major | 44–48, 113, 119–130, 175–180 | Define a run-scoped projection and query. The current overlap phase is transient, history lacks full overlap evidence, and Audit uses the active run. Express absent overlap separately from a known empty result. Test a historical run while another is live. |
| D5 | Design | Major | 50–54, 132–138, 175–180 | Define per-run and per-role activity precedence and stable event identity across stream and stored state. Cover sparse, late and duplicate events, parallel decisions, partial terminal output, focus and scroll, and reopening the video artifact. |
| S1 | Structural | Major | 36–40, 76–85, 115–116, 175–180, 182–193 | Separate image and MP4 capability decisions and acceptance. Specify whether a supported ACP extension can qualify and what credential and artifact evidence it must supply. |
| S2 | Structural | Major | 117, 165–173, 182–194 | Feature risks and limits are spread across sections. Map key risks to limits, mitigations, owner or acceptance evidence. Cover untrusted media, concurrent jobs, bounded playback, historical data and sensitive activity. |
| S3 | Structural | Major | 44–48, 119–130, 175–180 | Add feature-level coding graph acceptance for single and fan-out topology, a branch-scoped decision, known and unavailable overlap, exact diff targets, and keyboard navigation. Detailed coverage exists later and can be referenced. |
| S4 | Structural | Major | 50–54, 132–138, 175–180 | Add or cross-reference distinct shared Chat tests for ordinary answers, sparse activity, streaming, approvals and clarification, cancellation or failure with partial text, and reopened history. |
| S5 | Structural | Nit | 186–187 | Make the author's decision traceable in the design. Vendor documentation is evidence of capability, while the review intake establishes the author decision. |
| T1 | Style | Major | 13, 85 | Expand Agent Client Protocol on first use and describe the probe as establishing session and input support. The three-role runner and generated output are planned. |
| T2 | Style | Nit | 9, 26, 59, 70–72 | Include the bundled reference in the editing goal and journey or clarify its initial-default role. |
| T3 | Style | Major | 48, 121, 127, 130 | Define which target a fan-out graph's common review node opens. A run-wide target and a separate branch-specific action remove ambiguity. |
| T4 | Style | Major | 144–145 | State that the broker may reuse session allowances and that only eligible requests and verified worktree paths qualify for automatic approval. Describe denial of unsafe targets and fallback behavior explicitly. |
