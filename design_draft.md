# Kabin video workflow with Antigravity

- **Author** Nguyen Nhat Quang
- **Status** Finalized at [Kabin video workflow](docs/planings/kabin-video-workflow.md).
- **Date** 2026-12-07

## Overview

Kabin is a Windows desktop workspace built with Wails, Go, and React. The first video demo starts in Chat with **Giới thiệu Kabin**. Three agents hand off a fact brief, a short script, and reviewed scene instructions. In a dedicated **Preview** page, the user edits a Vietnamese or English script and selects a bundled, uploaded, or generated reference image. The user clicks **Tạo video**, then watches the returned MP4 and saves it locally in the same page.

The approved video direction replaces the Facebook publishing demo in the [source concepts brief](concepts_brief.md). The Chat, Pipeline, and dedicated Preview requirements carry into this design. The demo uses the existing signed-in Antigravity session through ACP for agent work and both kinds of media generation. Each generation action depends on its own verified capability through that connection.

## The Problem

Kabin can run a coding conversation through Antigravity and show tool activity. A video workflow needs an editable draft, visible handoffs between roles, an explicit generation action, and a playable artifact. Without those pieces, the user would have to transfer a script and image between tools and manage the resulting file separately.

Kabin launches Antigravity with `agy acp`. The installed CLI reports version `1.5.25`. Google's ACP guide documents the agent connection and its tools. Google's Omni guide separately documents MP4 generation through the Gemini API. The existing ACP connection has yet to be verified as a path to video generation and MP4 delivery. Proving that path is an acceptance requirement for the live demo. [Kabin adapter manifest](internal/drivers/adapters.json) · [Antigravity ACP](https://antigravity.google/docs/ide/extensions/acp/) · [Gemini video generation](https://aistudio.google.com/docs/omni)

## Goals

- Start **Giới thiệu Kabin** from Chat and run three visible roles. Research hands off product facts, Write hands off a short script in the chosen language, and Edit hands off the reviewed script and scene instructions. The demo defaults to Vietnamese and also supports English.
- Use `@xyflow/react` to show which role is working, what it handed off, and which step needs attention. Keep Chat focused on short progress updates and a card that opens the correct draft. Show progress only when backed by an agent, generation, or file event.
- Give Preview a clean layout with a Vietnamese or English script editor and a reference image panel. Preserve Unicode and line breaks. Changing the language choice keeps the existing text until the user edits it or requests a regenerated script. The reference panel supports an uploaded file or **Tạo ảnh tham chiếu**. Show the generated candidate before the user selects it with **Dùng ảnh này**. Keep the last selected image if generation fails or the candidate is dismissed.
- Generate a real short video from Preview using the supported capability exposed through the connected Antigravity workflow. Distinguish ready, generating, complete, failed, and outcome unknown. Track one active generation per draft, and keep any previous playable version available while a new version renders.
- Play the returned MP4 in Preview and let the user save a copy to a chosen location. After generation completes, opening the saved draft again should show the same playable result.
- Carry forward the workspace goals from the brief. Pipeline nodes link to agent details and settings. Users can save a custom role profile. The three tool approval modes describe the provider's actual access. Paid or quota-consuming work starts from the relevant explicit action, **Tạo ảnh tham chiếu** or **Tạo video**, in every tool approval mode.

## Non-Goals

- Facebook publishing, social accounts, and posting schedules belong to a separate workflow.
- Full timeline editing, long-form assembly, and arbitrary graph authoring belong to later releases.

## Open Questions

- Which video tool can the approved Antigravity connection expose? The capability check in the Technical Plan found no video generator in the tested configuration. The live test must cover both inputs, a real job outcome, and retrieval of the finished MP4.
- Can this Antigravity ACP session invoke its image generation tool and return a reference image that Kabin can validate and import? Google documents image generation in Antigravity. The tested ACP handshake advertised image input. The exact output path and image availability on this account still need a separate live check. [Antigravity model guide](https://antigravity.google/docs/models/)
- Confirm the clip length, aspect ratio, and whether Vietnamese narration is part of the acceptance test once the renderer's supported controls are known.

## Critical User Journeys

### Create and save a video

- **Given** the Antigravity connection has a verified video capability and Kabin has a draft for **Giới thiệu Kabin**.
- **When** the user opens Preview, edits the Vietnamese or English script, selects an uploaded or generated reference image, and clicks **Tạo video**.
- **Then** Kabin starts one generation using those exact inputs. Preview shows progress and then plays the returned MP4. The user can save the same MP4 to a chosen location and reopen the draft later to play it again.

### Keep an edited draft when video generation is unavailable

- **Given** the user has edited the script or selected a replacement image.
- **When** the connected provider cannot generate video, rejects the request, or loses its result before the outcome can be confirmed.
- **Then** Preview preserves those edits and any prior playable result. It shows the specific failure or unresolved state and the available recovery action. When generation may still be running, Kabin holds the draft in that state until the outcome can be checked.

### Create and use a reference image

- **Given** the Antigravity connection has a verified image output capability and Preview has a saved draft.
- **When** the user clicks **Tạo ảnh tham chiếu**, reviews the result, and chooses **Dùng ảnh này**.
- **Then** Kabin creates a new draft revision pointing to the validated image. The script is preserved. The video operation starts only after the user chooses **Tạo video**. A failed or dismissed image result leaves the existing selected image in place.

## Technical Plan (Architecture)

### What the current Antigravity connection supports

| Check on the target Windows machine | Observed result |
| --- | --- |
| `agy --version` and `agy acp --help` | Antigravity CLI 1.5.25 is installed and provides the ACP server used by Kabin. |
| ACP `initialize` and `session/new` with the same client identity and empty session MCP list as Kabin | The protocol version 1 handshake and session creation worked. The agent advertised image input. The returned selectable model options had no video, Omni, or Veo model. |
| `agy models` and `agy mcp list` in the Kabin directory | The CLI model listing had no video, Omni, or Veo model. The MCP command reported no configured servers. The plugin inventory showed no video generation entry by name or description. |
| Kabin's current input and output paths | The ACP client captures image input support and starts sessions with an empty `mcpServers` list. Chat stores text replies and activity. The desktop shell currently serves the bundled web assets. A generation operation and a managed video result are missing from this path. |

The current configuration supports using Antigravity for the three planning roles and accepting images as prompt input. The checks exposed no callable video generator or managed MP4 result through that connection. The probe stopped at discovery and session creation. It submitted no generation request and produced no MP4. This conclusion applies to the tested configuration. Antigravity can connect to additional tools through MCP. Google's Gemini Omni API documents a separate MP4-producing operation. [Kabin ACP client](internal/acp/client.go) · [Kabin chat storage](internal/store/chat.go) · [Kabin desktop shell](main.go) · [Antigravity ACP](https://antigravity.google/docs/ide/extensions/acp/) · [Antigravity MCP](https://antigravity.google/docs/cli/mcp/) · [Google video API](https://aistudio.google.com/docs/omni)

### Components and data flow

```mermaid
flowchart LR
    Chat["Chat"] --> Workflow["Video workflow in Go"]
    Workflow --> ACP["Antigravity ACP"]
    ACP --> Research["Research"]
    Research --> Write["Write"]
    Write --> Edit["Edit"]
    Edit --> Draft["Saved draft"]
    Workflow --> State["SQLite workflow state"]
    State --> Pipeline["React Flow Pipeline"]
    Draft --> Preview["Preview: Vietnamese or English script"]
    Preview --> Upload["Upload a local reference image"]
    Preview --> ImageTool["Generate an image via Antigravity ACP"]
    Upload --> Draft
    ImageTool --> Candidate["Review and select image"]
    Candidate --> Draft
    Preview --> Generate["Tạo video"]
    Generate --> Jobs["Generation coordinator"]
    Jobs --> Tool["Verified video tool via Antigravity"]
    Tool --> Files["Managed MP4"]
    Jobs --> State
    Files --> Player["Preview player and Save MP4"]
```

- **Desktop bridge and views.** Add a video workflow entry and a Preview route in [App.tsx](frontend/src/App.tsx). Add a video draft link in Chat and a fixed video graph in [PipelineView.tsx](frontend/src/features/workflow/PipelineView.tsx). Keep the coding pipeline available through its existing route. Share one typed workflow snapshot across Chat, Pipeline, and Preview through the Wails bridge in [app.go](app.go). Mirror text labels and accessible status announcements into the existing Vietnamese and English message catalog.
- **Role runner.** Use Antigravity ACP discovery and sessions for three ordered invocations. Each stage reads only the input it needs and produces a validated handoff. Research returns facts and source references. Write returns a script in the chosen language and scene notes. Edit returns a reviewed script and visual instructions as separate fields. A run stores the effective role, profile, and provider settings. Changes to saved profiles apply to later runs. Failed authoring stages can restart from the last valid handoff. Any adopted upstream revision makes dependent results stale. Keep edited user drafts until the user chooses to adopt regenerated content.
- **Generation coordinator.** Put video dispatch behind a narrow backend interface with capability discovery, start, result lookup where supported, and output retrieval. A compatible adapter must expose an explicit callable tool, accept script and image inputs, and return a structured outcome and approved media handle. A chat answer, a model name, or a path printed by an agent carries no evidence that a real video operation ran.
- **Antigravity integration.** Reuse the existing signed-in ACP connection for the three roles and the image and video operations. Check and report image and video availability independently. Scope each media tool to its explicit operation. Use the verified image tool to return an image candidate and the verified video tool to return an MP4. Preview shows an unavailable capability beside its action and preserves the draft. Image upload remains available when image generation cannot run.
- **Media and persistence.** Keep draft revisions, handoffs, and generation records in additive SQLite tables. Store the selected image and returned video in app-managed files. Use a content digest to identify imported media. Keep only metadata and opaque media IDs in the bridge, snapshots, and logs. Publish success to the UI after the MP4 is validated and committed to app storage. Existing project and conversation records retain their current shape. [Kabin store schema](internal/store/schema.sql)

### Draft and generation contracts

The following bridge operations describe the intended contract. Names are provisional until the implementation section.

| Operation | Contract |
| --- | --- |
| `StartVideoWorkflow(topic, language, roleProfiles)` | Start Research with the chosen script language and a snapshot of the three effective role configurations. Return a workflow ID. |
| `GetVideoWorkflow(workflowId)` | Return current stages, the editable draft, separate image and video capabilities, current jobs, the latest image candidate, and the last completed video version. |
| `ChooseVideoReference(workflowId)` | Open a Windows image picker, validate the selected image, and copy it into app storage. Return an opaque image ID. Cancel leaves the current selection intact. |
| `StartReferenceImageGeneration(workflowId, revision, imagePrompt)` | Run the verified image tool through ACP using the saved revision and the visible image prompt. Return a job ID. On success, surface a validated candidate. Choosing the candidate saves a new revision based on the current editor state. |
| `SaveVideoDraft(workflowId, expectedRevision, language, script, imageId)` | Save an immutable revision with the exact script, a Vietnamese or English language tag, reviewed visual instructions, and selected image. Return a stale-revision error if another edit won. |
| `StartVideoGeneration(workflowId, revision)` | Verify the capability and current saved revision. Reserve one durable job for the draft, use the exact saved script and image, and return a job ID. Repeat clicks read the existing job. |
| `RefreshMediaGeneration(workflowId, jobId)` | Refresh the existing image or video operation when the provider supports lookup. Never starts a new operation. |
| `SaveVideoAs(videoId)` | Open a Windows Save As dialog and copy the managed MP4 the user is watching to the chosen file. Cancel leaves the file and draft intact. |

Keep the script and visual instructions separate in the request so an old draft prompt cannot substitute for the text visible in Preview. A job binds its inputs to an immutable revision and records backend job ID, revision ID, provider operation ID when available, timestamps, failure reason, and result ID. Edits made while a video renders create a new revision. Once a job completes, Preview identifies the revision associated with that result and keeps it available until a newer video is ready.

A successful transition follows **Ready → Generating → Complete**. Known rejection, missing capability, or asset problems expose a specific error. When a request might have been accepted before a crash or timeout, persist **Cần xác minh** and look up the existing provider operation when supported. Avoid submitting a second operation while the first might still run. An accepted operation with a failed download can retry retrieval using the same provider reference. Keep the last committed state across restart and reload the snapshot if the frontend misses events. Emit compact changes only after commit.

### Preview playback and Save As

Copy the returned media into a temporary app-owned file. Validate the container, probe for a playable video stream, enforce a byte ceiling, and move it into the managed media store before making it selectable. Obtain any remote media only through the verified adapter using approved provider locations, or consume an app-owned result supplied by that adapter. Protect the rest of the filesystem by accepting opaque IDs and serving only manifest entries. Honor the same content limits on reference images and rendered media before allocating large buffers.

Use a local media route and the native HTML video player for playback controls and seeking. The candidate transport is a Wails media handler for a dedicated path with HTTP byte ranges, wired in [main.go](main.go). Verify the packaged Windows build and development flow independently. Wails documents limits on asset handlers with Vite 5 and on response streaming in the Windows backend. The packaged WebView2 proof must include play, pause, seek, audio when present, and bounded memory with a representative file. Keep the native Save As operation independent of the playback transport. [Wails dynamic assets](https://v2.wails.io/docs/v2.15.0/guides/dynamic-assets/) · [Wails AssetServer options](https://v2.wails.io/docs/reference/options/)

### Verification before live demo

1. **Test the local journey with fixtures.** Save drafts in Vietnamese and English, import an image, and use a generated-image fixture as a replacement candidate. Verify that selecting the candidate preserves the text. Use a small known-good MP4 in a test adapter to verify playback, seeking, Save As, matching file digests, and reopening after restart.
2. **Prove the selected Antigravity capability.** Identify its callable tool from the target connection and verify how it accepts the two inputs, reports progress or status, and returns the completed output. Run one real authorized generation. Save both the provider receipt when available and the validated result. A passing fixture test cannot substitute for this check.
3. **Exercise failures.** Cover a missing renderer, a rejected image, a double-click, a stale edit, a lost response, a failed download, and a restart during generation. Keep the draft and last completed video available. Reopen and use an existing coding conversation after upgrading the database.
4. **Enable the demo on verified configurations.** Verify image output separately from video. With both tools ready on the target ACP connection, complete **Giới thiệu Kabin** in the packaged app using an edited script and a generated reference the user selects in Preview. Watch and save the exact resulting MP4. Repeat the draft journey with the other script language and an uploaded reference.

## Alternatives Considered

| Alternative | Benefit | Limitation and decision |
| --- | --- | --- |
| Call the Gemini Developer API directly | Google documents generation from text and image inputs and a video response. | Rejected by author. A separate Gemini API connection would require its own credentials and billing setup. The demo uses the existing signed-in Antigravity session through ACP. [Google video API](https://aistudio.google.com/docs/omni) |
| Generate in the Gemini web app and import the MP4 | A user with an eligible Gemini plan can create a clip and bring the file back to Kabin. | Rejected by author. The demo must start generation from **Tạo video** inside Kabin and receive its result in the same Preview. [Gemini Apps video help](https://support.google.com/gemini/answer/16126339) |
| Ask the existing ACP chat model to return a video in a normal reply | This fits the current chat transport and needs little wiring. | The installed session exposes an image input and ordinary chat output. A finished reply gives no stable generation operation or verifiable MP4. Generation requires a callable tool exposed through ACP and a validated result. |
| Put the editor directly in Chat or in a modal | Either option gives users a short path from the draft card. | The dedicated Preview gives the script, image, playback, and generation or recovery actions a single editing surface. Use the draft card as its entry point. |
| Use one agent call to imitate three roles | One call reduces setup and can reduce repeated context. | It removes independent handoffs and stage-specific retry. Use three invocations through the same connected Antigravity provider and pass compact stage outputs forward. |
| Let React Flow define arbitrary execution | Users could create pipelines beyond the first demo. | Arbitrary graphs require validation and recovery rules for incompatible steps, reruns, and cycles. Use React Flow to display and inspect the fixed demo workflow. |

## Detailed Implementation Plan

1. **Verify the live ACP route before wiring a production renderer.**
   - Check image and video capability separately in the existing signed-in `agy acp` session. Record how the client identifies each tool, its accepted inputs, its output and operation identity, and how Kabin retrieves the finished asset. Verify how Antigravity confines each tool to its generation session and whether the provider can recover an accepted request after disconnect.
   - The latest local probe opened an ACP session and confirmed image input. It found no video model or configured MCP server. A documented Antigravity image tool is a candidate for the image step. Confirm its actual ACP output handling on this account. For each exposed media capability, perform an authorized smoke test with small demo inputs. Record the version, tool identity, status transitions, media digest, and result handling. Video generation remains a release blocker until a real MP4 is returned and plays in the packaged app. [Antigravity image tooling](https://antigravity.google/docs/models/)
   - Use the installed Antigravity session and its existing sign-in as the sole credential source for the demo. Cover draft editing, image candidate selection, video playback, and Save As with fixture adapters compiled into tests only. Show an actionable unavailable state beside each unverified capability. Keep the script editor and local image picker available.

2. **Store workflow records beside the existing coding database.**
   - Create [internal/store/video_schema.sql](internal/store/video_schema.sql) for six record groups. Store workflow ID, optional project ID, topic, sequence, and active revision in `video_workflows`. Store role, attempt ID, handoff references, status, timestamps, and normalized error in `video_stage_attempts`. Store the revision, UTF-8 script, language, visual instructions, and selected image ID in `video_draft_revisions`. Store image or video kind, input revision, state, provider operation ID, output ID, timing, and normalized error in `video_generation_jobs`. Store opaque ID, origin, kind, managed relative name, digest, media type, and size in `video_assets`. Store stable profile IDs, eligible roles, names, instructions, settings, and permission presets in `video_agent_profiles`. Save the effective three profiles on the workflow when it starts.
   - Create [internal/store/video.go](internal/store/video.go) to apply the feature schema in its own transaction after the existing database opens. Version the video schema separately within the same SQLite database so earlier Kabin builds can open their original tables. A feature schema failure rolls back the new transaction and disables the video workspace with a startup reason. Existing Chat continues using the opened store.
   - Use compare-and-set writes for the draft revision and each job transition. Make a nonterminal generation unique per workflow and link every attempt to a fixed revision. Persist a monotonically increasing workflow sequence in the same transaction. Commit the video manifest and completed job before informing the UI. Recover unfinished authoring attempts as interrupted on startup. Recover generation attempts with a provider ID by looking up their existing operation. Keep a dispatch with an uncertain outcome in **Cần xác minh** even after restart.
   - Create [internal/store/video_test.go](internal/store/video_test.go) for fresh install, existing coding history with attachments, feature migration rollback, competing edits, a unique active generation, and reopening interrupted work.

3. **Run three Antigravity authoring stages with explicit handoffs.**
   - Create [internal/orchestrator/acp_session.go](internal/orchestrator/acp_session.go) to share the existing short-lived ACP process lifecycle. Keep the current options probe working through [internal/orchestrator/prompt_settings.go](internal/orchestrator/prompt_settings.go). Use Windows process-group cancellation and a managed temporary directory. Bind workflow sessions to the existing permission broker so requests have the same visible approval surface as coding sessions. Each stage has its own role ID, attempt ID, and ACP invocation.
   - Create [internal/video/workflow.go](internal/video/workflow.go) to run Research, Write, and Edit in order. For the demo, embed a short approved product description drawn from the Kabin README so Research has its source when the app runs outside a checkout. Pass the chosen language to Write and Edit. Write produces a short script and scene notes. Edit emits the reviewed script and visual instructions as distinct fields. Validate all three outputs against their expected fields and byte limits. Persist the accepted handoff, then advance. Route malformed output, unavailable provider, or cancellation to that stage with a specific recovery action.
   - Start an explicit authoring retry from the last accepted input for that stage. Mark any downstream handoff derived from a replaced result as stale. Keep the user's edited Preview revision and previous MP4 until the user accepts a regenerated draft. Reuse role and tool metadata in [internal/acp/client.go](internal/acp/client.go) and [internal/acp/types.go](internal/acp/types.go) where the verified tool contract needs typed options or update fields. Keep ordinary coding calls to `NewSession` on their existing defaults.
   - Create [internal/video/workflow_test.go](internal/video/workflow_test.go) for the three ordered invocations, checkpoint retry, stale output, isolation from user edits, and preservation of the coding single-agent and fan-out routes.

4. **Bind image and video generation to explicit actions and saved inputs.**
   - Create [internal/video/antigravity.go](internal/video/antigravity.go) for the ACP media adapter. Define separate image and video capabilities behind a common start, status, and result contract. Wire each production tool mapping only after the corresponding live verification in step 1. Map the verified image result to the asset importer and the verified video result to the MP4 importer. Validate tool identity and result structure. Use the existing sign-in and public interfaces. Allow only the verified tool expected for the active operation and treat general agent output as informational.
   - Create [internal/video/generation.go](internal/video/generation.go) for the operation lifecycle. For **Tạo ảnh tham chiếu**, snapshot the visible image prompt and draft revision. Import the result as a candidate. **Dùng ảnh này** selects it through the normal save path and preserves the current script and language. If the candidate belongs to a previous draft revision, keep it available for deliberate selection. For **Tạo video**, compare the requested revision with the active saved one, verify that the selected image belongs to the workflow, and freeze the script, visual instructions, and chosen image. Persist each local attempt and its dispatch state before invoking ACP. Save the provider ID promptly when available. A repeat click or a second window receives the existing active job. Let the user retry confirmed pre-dispatch failures. Keep possible remote acceptance unresolved until Kabin can check the existing operation. A failed download can retry retrieval of the same result.
   - Keep the previous completed video playable while a newer job renders. Link each result to its source revision so an old result stays labeled if the script or picture has since changed. Publish only transitions reported by the provider or committed by Kabin. Display an indeterminate progress state when the provider supplies no measurable progress.
   - Create [internal/video/generation_test.go](internal/video/generation_test.go) for separate capabilities, stale revision, one dispatch on two clicks, image candidate acceptance and dismissal, failed image generation with an existing reference, repeated result retrieval, restart after provider acceptance, unknown outcome without a provider ID, and revision-specific video display. Keep fake adapter outputs in test code.

5. **Import references, play the returned file, and save the same MP4.**
   - Create [internal/video/media.go](internal/video/media.go) for image import, video ingestion, playback reads, and export. Open a local reference through Wails' Windows file dialog or take a generated result from the verified ACP tool. Start with JPEG and PNG, a 1 MiB cap matching Kabin's existing ACP image input limit, and a 4096-pixel maximum per side. Validate the decoded format and dimensions. When provider output must be resized or re-encoded to fit the input limit, show the actual normalized image for selection and submit those same managed bytes. Cancel or validation failure preserves the current image and script.
   - Add [internal/video/assets/kabin-reference.png](internal/video/assets/kabin-reference.png) as the first draft's replaceable reference image. Use the existing Kabin workstation mark as its source and register the bundled PNG through the same asset import path as a user-selected image.
   - Store videos under the app data directory with opaque names and a 32 MiB file limit for the short demo. Stream the verified adapter result into staging with a byte limit. Check the MP4 container and that it contains a video stream. Compute its digest and move it into the managed directory atomically before committing the manifest. If the state write fails, retain or clean up the staged output through recovery without exposing it as a completed result. Resolve file reads only through the asset manifest. Reconcile only files owned by this workflow, keeping referenced files.
   - Update [main.go](main.go) to route a dedicated video media path through Wails middleware. Use ranged reads for the local HTML video player. Check play, pause, seek, and audio when present in the packaged Windows WebView2 runtime. Check the development route separately because the project uses Vite 5. If the packaged route cannot play and seek a valid MP4 within the memory limit, settle the local transport before marking playback ready.
   - Use a native Save As dialog and copy the exact managed file selected in the player. Resolve the output path from the dialog in Go and stage the copy beside the destination before replacing it with normal OS confirmation behavior. File errors appear beside **Lưu MP4**. Cancel leaves the managed file and draft intact.
   - Create [internal/video/media_test.go](internal/video/media_test.go) for invalid references, deleted original input after import, oversized or malformed MP4, range reads, export digest equality, and picker cancellation. Add [internal/video/testdata/preview.mp4](internal/video/testdata/preview.mp4) as a small locally generated test clip with no third-party content. Validate actual playback and export separately in the packaged app.

6. **Expose the Windows workspace through Wails and React.**
   - Update [app.go](app.go) to initialize the workflow independently of the Git worktree coordinator and close its sessions before closing the store. Create [app_video.go](app_video.go) for the typed workflow bridge with `StartVideoWorkflow`, `ListVideoWorkflows`, `GetVideoWorkflow`, `RetryVideoStage`, `ChooseVideoReference`, `SaveVideoDraft`, `StartReferenceImageGeneration`, `StartVideoGeneration`, `RefreshMediaGeneration`, `SaveVideoAs`, `ListVideoAgentProfiles`, and `SaveVideoAgentProfile`. Reuse `RespondPermission` by routing each request to its owning session. Emit `kabin:video-workflow` with workflow ID and committed sequence to invalidate snapshots. Validate ownership in Go for every action. Follow the existing checked-in bridge pattern in TypeScript. Generated Wails bindings remain build output for this change.
   - Update [frontend/src/App.tsx](frontend/src/App.tsx) and [frontend/src/components/PromptComposer.tsx](frontend/src/components/PromptComposer.tsx) with a clear video workflow choice in Chat. Use **Giới thiệu Kabin** as the demo starter. Send video topics to the video bridge. Keep ordinary coding sends on their existing path. Open the dedicated Preview route from the draft card and return focus to that card on exit.
   - Create [frontend/src/features/video/videoWorkflow.ts](frontend/src/features/video/videoWorkflow.ts) for TypeScript contracts, bridge wrappers, active workflow selection, and saved snapshots. Reload the selected draft on open and sequence gaps, and ignore late responses for a different workflow or an older sequence. Make the saved revision, current editable script and image, active job, and last completed result distinct in state. Await draft autosave before enabling the creation action. If a revision is stale, preserve the user's in-memory edits and offer a reload.
   - Create [frontend/src/features/video/VideoRunCard.tsx](frontend/src/features/video/VideoRunCard.tsx) for the current stage and output card in Chat. Create [frontend/src/features/video/VideoPreview.tsx](frontend/src/features/video/VideoPreview.tsx) for the Vietnamese or English script editor, reference picker, **Tạo ảnh tham chiếu**, candidate review, **Dùng ảnh này**, **Tạo video**, last result, in-app player, and **Lưu MP4**. Keep one dominant action for each state, expose live status with accessible text, and preserve edits and results while switching between views.
   - Update [frontend/src/features/workflow/PipelineView.tsx](frontend/src/features/workflow/PipelineView.tsx) to retain the coding view and route video runs to the new [frontend/src/features/video/VideoPipeline.tsx](frontend/src/features/video/VideoPipeline.tsx). Use `@xyflow/react` with stable node identities for the three stages, Preview, generation, and the MP4 result. Use selectable nodes and a text list for keyboard access. Create [frontend/src/features/video/VideoAgentSettings.tsx](frontend/src/features/video/VideoAgentSettings.tsx) for a role's input and handoff details, profile selection, and saving a custom profile.
   - Update [frontend/src/types/kabin.ts](frontend/src/types/kabin.ts) and [frontend/src/stores/useKabinStore.ts](frontend/src/stores/useKabinStore.ts) for the new workspace view IDs and provider-reported mode availability. Preserve the saved coding presets. In [frontend/src/components/PromptComposer.tsx](frontend/src/components/PromptComposer.tsx), label the three approval choices by their actual provider scope. Update [internal/acp/permission.go](internal/acp/permission.go) and [internal/acp/types.go](internal/acp/types.go) where an added preset needs backend validation. Keep **Toàn quyền** disabled for configurations without a verified provider mapping. The action that starts rendering still comes from **Tạo video**.
   - Update [frontend/src/i18n.ts](frontend/src/i18n.ts) and [frontend/src/index.css](frontend/src/index.css) for bilingual copy, a focused desktop Preview, visible keyboard focus, status indicators beyond color, and reduced motion. Add `@xyflow/react` in [frontend/package.json](frontend/package.json) and regenerate [frontend/package-lock.json](frontend/package-lock.json). Create [frontend/src/features/video/videoWorkflow.test.ts](frontend/src/features/video/videoWorkflow.test.ts) for stale snapshot handling, saved revision checks, unavailable capability, and retaining the previous result through a new job.

7. **Verify and document the end-to-end outcome.**
   - Run the Go and frontend suites and build the packaged Windows app. With fixtures, test Chat → Pipeline → Preview in Vietnamese and English, preserving accents and line breaks. Exercise upload, image generation, and candidate selection. Save and reopen the draft, play and seek the MP4, and export it to a chosen path. Compare the exported digest with the managed artifact. Label fixture results as test data.
   - With verified Antigravity ACP tools, generate a real reference image and select it in Preview, then create a real video. Check that the video provider receives the edited script in the chosen language and the selected image, the result appears in the same Preview, Save As copies that exact MP4, and the result survives reopening Kabin. Record the actual clip length, aspect ratio, audio availability, and the Windows runtime used. Live image and video each must pass their own verification before their corresponding action is enabled.
   - Check that an upgraded database still opens existing chats and attachments, that both single-agent and fan-out coding flows run, and that disabled video capability leaves those entry points usable. Update [README.md](README.md) with the supported connection, the Preview workflow, and the distinction between an available Antigravity agent and an available video tool. No files are planned for removal.

## Reconciliation with the source brief

The author replaced the original brief's **Duyệt và đăng** destination with **Tạo video** and a local MP4. The author also expanded the short Vietnamese text into an editable Vietnamese or English script, and expanded reference replacement to include explicit image generation and selection inside Preview. The additional provider interfaces are image generation and video generation through the same signed-in Antigravity ACP connection. The existing Chat progress, three-role handoffs, React Flow Pipeline, agent settings, custom profiles, and accurate permission labels carry forward. The approved design and the live capability checks are separate milestones.


