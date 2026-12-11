# Kabin Facebook publishing workflow

- **Author** Nguyen Nhat Quang
- **Date** 2026-12-07
- **Status** Reviewed by seven Goldfish reviewers and awaiting author alignment

## Overview

Kabin is a Windows desktop workspace built with Wails, Go, and React. Its coding Pipeline currently shows worktree setup, parallel agents, and diff review. The Facebook workflow adds a different kind of run. The user enters a topic in Chat, follows three agents as they hand work to each other, then edits and publishes the resulting post from inside Kabin.

The first demo uses the topic **Giới thiệu Kabin**. It produces a short Vietnamese caption and one illustration. Chat shows a draft card. **Mở Preview** opens a dedicated page inside Kabin where the user can edit the caption, replace the image, see the destination Fanpage, and choose **Duyệt và đăng**. Kabin sends that exact revision to the connected Page and records the outcome.

## Analysis

### Agent handoffs and progress

1. **Research** reads approved Kabin material and saves a short set of product facts and source references.
2. **Write** uses those facts to produce a short Vietnamese caption and an image brief. The first demo comes with one bundled illustration. The user can replace it with a local image in Preview.
3. **Edit** checks claims against the research, tightens the caption, and hands off the draft and a short editorial note.

Run each role as a distinct agent invocation. The same supported ACP provider can power all three roles. Give each role a stable identity independent of its provider. Pass validated outputs forward and cap handoff size and execution time. Save each completed handoff so an interrupted or failed stage can resume from the last valid input. If a new upstream result makes a downstream result stale, require rerunning that downstream work before adopting it. Keep user edits in Preview until the user explicitly chooses a regenerated draft.

Use an ordered workflow for content and reuse Kabin's ACP discovery, transport, and process lifecycle. Keep coding conversations on their existing single-agent and parallel worktree paths. The Facebook workflow can start without a Git repository. The current coding coordinator requires a repository and distinct CLI IDs for parallel workers. [Kabin conversation coordinator](internal/orchestrator/conversation.go)

### Chat, Pipeline, and Preview

| Surface | What the user sees and does |
| --- | --- |
| **Chat** | Start the Facebook workflow from a visible choice beside ordinary chat. Show a compact current step, a short outcome when it finishes, and an action when blocked. For example, “Nghiên cứu đã bàn giao 4 nguồn” should appear only when a real handoff contains four sources. When the draft is ready, put the caption and image ahead of the activity details. The card opens the same saved draft in Preview. |
| **Pipeline** | Draw Research → Write → Edit → Preview and publish with `@xyflow/react`. Show pending, running, blocked, completed, and failed steps with text and visual status. Clicking an agent node opens its handoff and links to its settings page. Provide a keyboard-accessible text list for the same information. [React Flow custom nodes](https://reactflow.dev/learn/customization/custom-nodes) · [React Flow accessibility](https://reactflow.dev/learn/advanced-use/accessibility) |
| **Agent settings** | Give each agent a dedicated settings page for its role, instructions, compatible provider and model, and permitted tools. Let users save a custom profile and assign it to a role. Each run captures its effective settings so editing a profile applies to later runs. |
| **Preview** | Use a focused editor with a post preview alongside it on wide windows and a stacked layout on narrow windows. Keep the current Page name and the **Duyệt và đăng** button visible together. Save edits and show save status. Preserve Vietnamese accents and line breaks. Copy valid replacement images into Kabin storage so moving the original file cannot alter the draft. Canceled or invalid replacements leave the last valid image in place. Keep source links and editorial notes behind a disclosure. |

Use Kabin's green accent, quieter surfaces, and spacing that gives the draft the most room. Keep one primary action per screen. Use visible keyboard focus, text labels for status, and brief transitions that respect reduced-motion settings. Announce meaningful progress updates to assistive technology and return focus to the originating card when leaving Preview. Kabin's active UI locale controls interface copy. The demo caption is Vietnamese in either locale.

### Approval and publication

**Duyệt và đăng** applies to the saved caption, the exact imported image, and the verified Page shown in Preview. The backend checks the draft revision and the Page connection before dispatch. A caption edit, image replacement, or destination change requires approval of the new revision. While a save or publish is in progress, the app shows the current operation and guards against duplicate submissions.

| Outcome | Kabin behavior |
| --- | --- |
| **Đang đăng** | Save a publication attempt before sending the request. Claim it once in the backend so a double-click, stale window, or concurrent request cannot start a second submission. |
| **Đã đăng** | Save the Facebook post ID as soon as it is confirmed. Add the Facebook link when available. A failed link lookup leaves the successful receipt intact. |
| **Chưa đăng** | Show the confirmed failure and a specific next action, such as reconnecting an expired Page connection or replacing an invalid image. Keep the edited draft. A new attempt requires a new explicit approval. |
| **Cần xác minh** | Keep this state after a timeout, lost response, or restart during dispatch where Facebook may have accepted the request. Block further submissions for the affected draft, including edited revisions. Use read-only checks or help the user inspect the Page. A matching caption and time can suggest a candidate, and an empty result may still be inconclusive. Allow a retry only once non-publication is confirmed. |

Use the official Meta Page Photos endpoint for one published photo with a caption. Its documented response can include both a photo ID and a distinct Page Post ID. Verify that the chosen Meta app, operator, and Page can use the endpoint. The operator needs the Page's `CREATE_CONTENT` task and a Page token with the required permissions. Start with one authorized operator and one Page. A broader rollout to users without an app role can require Advanced Access and App Review. Verify audience visibility as part of the real-post test. [Meta Page Photos](https://developers.facebook.com/docs/graph-api/reference/page/photos/) · [Meta Page Post](https://developers.facebook.com/docs/graph-api/reference/page-post/) · [Meta App Review](https://developers.facebook.com/docs/resp-plat-initiatives/app-review/introduction/)

Give a Kabin-controlled publisher sole access to the Page connection and the publish command. Treat source text and agent output as untrusted inputs. Keep Page credentials out of agent prompts, their process environment, the frontend, workflow records, and logs. Windows credential storage protects secrets at rest. The live demo also requires an enforced boundary between the publisher and local agents. Verify isolation with the supported provider configuration or place the publisher behind a separately isolated service. Kabin currently inherits the parent environment when launching agents. [Kabin Windows process launcher](internal/winproc/exec_windows.go)

### Three tool approval modes

| Mode | Behavior |
| --- | --- |
| **Hỏi trước** | Show the existing prompt for actions that reach Kabin's permission broker. Preserve saved Ask-all behavior. |
| **Tự duyệt theo phạm vi** | Start with the existing policy for verified edits inside the worktree. Review other requests through the normal approval flow. |
| **Toàn quyền** | Offer the provider's supported broad-access mode when Kabin can verify the effective configuration. Show its actual file and network scope. Explain unavailable modes in the picker. |

**Duyệt và đăng** remains an explicit action inside Preview in all three modes. The ACP permission broker handles tool requests from agents. The publisher checks human approval and Page identity. [Kabin permission broker](internal/acp/permission.go)

### Persistence, cost, and diagnosis

Keep workflow runs, stage outputs, draft revisions, and publication attempts in dedicated local records. Use versioned, additive SQLite changes and test existing chat history, including attachments, on an upgraded database. Commit transitions before notifying Chat, Pipeline, or Preview. Reload a saved snapshot after restart or an event gap, and ignore updates from superseded attempts. Keep a short local timeline with stage and attempt IDs, durations, normalized errors, and Meta request identifiers when available. Publisher diagnostics contain metadata only.

Begin with one active workflow, three sequential invocations per fresh run, and one publisher request per approved attempt. Start image replacement with JPEG and PNG. Set file size, decoded dimensions, and retention limits before implementation. Measure stage times and provider usage where the provider reports it. Resolve the Facebook link with a read after confirmed success, and keep further recovery reads bounded.

## Goals vs. Non-Goals

- **Demo scope** A fixed three-agent workflow, a real Vietnamese caption and one illustration, Chat preview card, React Flow Pipeline, editable in-app Preview, and one real post to a connected Fanpage after the user's approval.
- **Workspace redesign scope** Agent settings pages and reusable custom profiles, meaningful work and answer states, and three accurately labeled tool approval modes. The Facebook demo validates the shared Chat, Pipeline, and Preview experience. Provider-specific modes can be delivered as their capabilities are verified.
- **Later work** Video generation, blog publishing, job applications, graph authoring, multi-Page operations, scheduled posting, and public self-service connection.

## Alternatives Weighed

| Alternative | Trade-off and decision |
| --- | --- |
| Edit directly in Chat or in a modal | Inline editing would compete with the conversation and add a second place to manage saved edits. A modal gives less room for the image, target Page, and failure recovery. Use the dedicated Preview page. |
| Use one model call with three role labels | One invocation lowers setup time, but it cannot produce independent handoffs, stage-specific progress, or a failed-stage retry. Use three invocations and allow a shared provider. |
| Require a separate vendor for each stage | Three vendor connections increase setup, rate-limit, and sign-in failure points. Keep provider selection independent of role identity. |
| Let the canvas edit and execute any graph | An editable graph requires validation, resume rules, and handling unsupported paths. Use the canvas to show and inspect the fixed workflow. |
| Give an agent the Page token and publishing tool | This makes the external write available to untrusted agent inputs and weakens proof of what the user approved. Use the Kabin-controlled publisher. |
| Upload an unpublished photo, then create a feed post | Two remote writes create intermediate state and leave an extra recovery problem. Validate the single-photo endpoint with the intended Page. |
| Start with a remote account service and public onboarding | A service adds account setup, credential lifecycle, and deployment work. Start with one authorized Page connection and use a separately isolated publisher if local isolation cannot be verified. |

## Key Decisions & Staging for Next Steps

1. **Verify prerequisites.** Check the exact Meta app, Page, operator role, supported API version, and credential isolation on Windows. Confirm the intended audience can read a real post during authorized acceptance. Keep live publishing unavailable until the connection is verified.
2. **Build and exercise one complete draft.** Start in Chat with **Giới thiệu Kabin**, run three real stages, and open the output in Preview. Change the caption and replace the image. Confirm that accents, line breaks, and image bytes survive navigation and restart. Verify the keyboard journey through Chat, Pipeline, and Preview.
3. **Exercise recovery with a test publisher.** Cover stale Preview, double-click, invalid image, Page switch, expired access, interruption between stages, lost response after remote acceptance, and failed link lookup after success. Verify that coding chats reopen and continue after upgrading and that a failed migration leaves existing data usable.
4. **Run controlled live acceptance.** The operator uses **Duyệt và đăng** on the intended Page. Verify one visible Page post with the final approved caption and replacement image. Restart Kabin and check that Chat and Preview still show the same receipt. The exact API access and audience visibility remain open until this run.
5. **Carry the reviewed mappings into formal design.** Specify the workflow records and state transitions, permission support by provider, the Page connection flow, and the accessibility checks. Complete the agent settings and custom-profile experience using the same role model.

