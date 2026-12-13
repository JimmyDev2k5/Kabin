# Agents

## Overview
Manages agent profile creation, editing, provider selection, and office room assignment for Kabin workspaces.

## Interface
- `AgentProfilesView` (`[AgentProfilesView.tsx:AgentProfilesView]`): Page component displaying the office summary, agent profile roster, template presets, and profile editor form.
- `agentColors` (`[useAgentProfiles.ts:agentColors]`): Color hex map for `AgentColor` values (`mint`, `sky`, `violet`, `amber`).
- `AgentProfilesBridge` (`[useAgentProfiles.ts:AgentProfilesBridge]`): Wails bridge interface (`ListAgentProfiles`, `SaveAgentProfile`, `SetOfficeAgent`).
- `useAgentProfiles` (`[useAgentProfiles.ts:useAgentProfiles]`): Hook loading room-scoped profiles and exposing `reload`, `save`, and `assign` actions.
- `AgentProfilesState` (`[useAgentProfiles.ts:AgentProfilesState]`): Return type of `useAgentProfiles`.

## Invariants
- `[AgentProfilesView.tsx:AgentProfilesView]`: Serializes `save` and `assign` actions using an `operation` ref and disables interactive controls while `busy` is set.
- `[AgentProfilesView.tsx:AgentProfilesView]`: Requires loaded `agents.items`, a resolved `provider`, and non-empty trimmed `profile.name` and `profile.role` to enable form submission.
- `[useAgentProfiles.ts:useAgentProfiles]`: Scopes cached `result` to `roomId` (`result?.room === roomId`) and sorts updated roster entries by `profile.name` then `profile.id`.
- `[useAgentProfiles.ts:useAgentProfiles]`: Throws an error in `save` or `assign` if `SaveAgentProfile` or `SetOfficeAgent` is missing from the bridge.

## Side Effects
- `[useAgentProfiles.ts:useAgentProfiles]`: Invokes `ListAgentProfiles`, `SaveAgentProfile`, and `SetOfficeAgent` on the backend bridge.
- `[AgentProfilesView.tsx:AgentProfilesView]`: Focuses `nameField` when selecting an existing profile or starting a new profile.

## Verification
- Run: `npm test` (or `npm run build` in `e:\Kabin\frontend`)
