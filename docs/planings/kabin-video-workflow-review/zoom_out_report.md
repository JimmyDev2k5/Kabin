# Stage 5 — Initial Zoom Out

Target: [Kabin video workflow](../kabin-video-workflow.md), lines 1–249.  
Reviewers: Zoom Out and Inventive Catalyst, each in a fresh context.  
Scope: design and linked workspace evidence. Live rendering was outside this document review.

## Zoom Out

| ID | Severity | Target lines | Finding and requested evidence |
| --- | --- | --- | --- |
| Z1 | Blocker | 13, 38–39, 80–85, 197–200, 241 | The tested ACP session established image input. Neither media output was demonstrated and discovery exposed no callable video tool. The current client sends an empty MCP list and reads a turn stop reason. Keep image and video as independent release gates. Prove the callable tool, exact inputs, result retrieval and validated asset using the installed Antigravity sign-in alone. Separate coding, Chat, and editable Preview from live-media release. |
| Z2 | Major | 29, 116, 148, 197–200, 209, 215 | The ACP broker sees only requests emitted by the provider. Filtering tool results after dispatch does not protect the explicit button boundary. Prove that coding and authoring sessions cannot invoke billable media tools in any approval mode and that each explicit button dispatches the intended tool once. |
| Z3 | Major | 66, 162, 167, 198, 205, 216 | An accepted job can lose its response before Kabin saves the provider operation ID. The durable lock then has no defined way to resolve. Verify provider lookup or a definitive reconciliation path, and specify a truthful unresolved state for connections without one. |
| Z4 | Major | 46–48, 121–130, 233, 243 | Normal coding sends emit their first snapshot after worktree preparation and publish overlap and review state together. The UI cannot reconstruct live setup from those snapshots. Define observable states, emit a backend transition for any stage required live, and give historical diffs a read-only run-and-agent query. Preserve current apply authority. |
| Z5 | Major | 52–54, 113, 203, 229–232, 242 | A shared reply frame does not restore video Chat history. Coding history is conversation-scoped and the sidebar and composer expect a project or repo. Define a durable video entry independent of a repo, with a stable workflow reference, and restore the same draft in Preview. |
| Z6 | Major | 48, 126, 134, 145–148, 209, 229, 235–236 | The existing permission banner selects the first request for the active coding run and the clarification action sends a coding turn. Select the precise request by owner and ID. Define a video-stage clarification path or explicitly use stage retry. The worktree consent copy must account for the actual adapter request types. |
| Z7 | Nit | 173, 197–200, 224, 240 | Windows Wails buffers response bodies through the current writer. Range support alone does not establish bounded playback. Move packaged Windows playback, seeking, and memory measurement forward before choosing playback transport. |

## Inventive Catalyst

| ID | Severity | Target lines | Constraint, proposed resolution and trade-off |
| --- | --- | --- | --- |
| I1 | Major | 26–29, 62–72, 157–167, 198–205, 215–218 | A lost optional image job can lock an entire draft, including video generation using an already selected reference. Use independent locks per media kind if the provider permits it, and document the actual shared-quota case. A pre-dispatch correlation or equivalent reconciliation is needed for same-kind recovery. This adds concurrency and provider-proof cases. |
| I2 | Major | 50–54, 132–138, 156–157, 203–204, 229–235 | Unifying response presentation without a persisted video history anchor leaves restore ambiguous. Use an intermediary Chat projection or a dedicated workflow-backed entry with explicit ordering and a stable Preview link. This adds list, restart and project-free navigation tests. |
