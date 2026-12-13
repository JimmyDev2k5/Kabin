## What this proposes

Kabin adds a video workflow to Chat. Research, Write, and Edit run in order through the existing signed-in Antigravity connection and produce a draft that opens in Preview. The user can edit the Vietnamese or English script, choose a bundled, uploaded, or generated reference image, and explicitly request a video. Preview plays and exports the returned MP4, while the coding and video workflows share a run graph presentation and Chat response layout.

## How the existing system works, per this document

Kabin already runs coding conversations through `agy acp`, stores text responses and tool activity, and displays coding runs in a three-column Pipeline. The tested Antigravity 1.5.25 session advertised image input, but the probe stopped at discovery and session creation. It verified neither image generation nor MP4 delivery. The separately documented Gemini API can produce MP4s, and the demo requires a verified callable tool and result path through Kabin’s signed-in Antigravity connection.

## Findings

Stage 6 used only the [target document](../kabin-video-workflow.md), feature lines 1–194 and detailed lines 195–249.

| ID | Severity | Target lines | Comprehension gap and requested clarification |
| --- | --- | --- | --- |
| C1 | Nit | 76–85, 208–211 | The capability section reads as if the three planning roles already run. State that the probe verified session and input capabilities the planned runner will use. |
| C2 | Major | 38, 81–85, 186–188, 197–200 | The same sign-in constraint is clear, but the design does not say which extensions qualify, especially an MCP tool requiring its own account or credentials. State the allowable extension and credential boundary. |
| C3 | Major | 26, 70–72, 159, 216, 232 | The image call snapshots a visible prompt, while the Preview specification omits its source, editing control, save order, and relationship to the current script. Define those before implementation. |
| C4 | Major | 27, 157–162, 203–205 | “Per draft” and “per workflow” describe different lock keys. State how revisions and image/video jobs interact, what is blocked, and what repeat dispatch returns. |
| C5 | Major | 62–66, 162–167, 205, 216–218 | The UI promises recovery, but refresh may be impossible when the provider ID was lost. Define the supported branch, durable hold, escalation, and criteria for resolving the job. |
| C6 | Major | 44–48, 113, 121–130, 138, 233–235 | The source of the selected run is unspecified when a conversation has several turns. Define the active and historical selection rules and preserve run, agent, and request or diff identity through navigation. |
