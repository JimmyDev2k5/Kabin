# Office3D

## Overview
Renders the two-floor isometric 3D office scene (with a 2D floor-plan fallback) showing seated workstation agents, patrolling robots on stairs and hallways, floor switching, and agent selection.

## Interface
- `OfficeScene` (`[OfficeScene.tsx:OfficeScene]`): Main 3D/fallback office view integrating `useKabinStore` agent telemetry, floor switching, orbit controls, and agent profile actions.
- `AgentStation` (`[AgentStation.tsx:AgentStation]`): 3D desk, monitor, chair, and seated `Robot` with `OfficeBadge` for an assigned or active agent.
- `OfficePatrol` (`[AgentStation.tsx:OfficePatrol]`): Animated walking `Robot` following `patrolPose` across floors and stairs.
- `OfficeBadge` (`[OfficeBadge.tsx:OfficeBadge]`): Floating HTML status/action badge rendered via `@react-three/drei` `Html`.
- `Solid`, `desks`, `OfficeStairs`, `OfficeRoom` (`[OfficeFurniture.tsx:Solid]`, `[OfficeFurniture.tsx:desks]`, `[OfficeFurniture.tsx:OfficeStairs]`, `[OfficeFurniture.tsx:OfficeRoom]`): Reusable 3D geometry primitives and floor 1/2 room and staircase models.
- `Point`, `Floor`, `PatrolAction`, `floorHeight`, `staircase`, `patrolPose` (`[officeLayout.ts:Point]`, `[officeLayout.ts:Floor]`, `[officeLayout.ts:PatrolAction]`, `[officeLayout.ts:floorHeight]`, `[officeLayout.ts:staircase]`, `[officeLayout.ts:patrolPose]`): Spatial constants, types, and deterministic stair/hallway patrol kinematics.

## Invariants
- `[OfficeScene.tsx:OfficeScene]`: Assigns up to `desks.length` (`4`) agents to floor 1 desks and routes remaining agents (or 2 standby robots when empty) to `OfficePatrol`.
- `[OfficeScene.tsx:OfficeScene]`: Disables animation when `prefers-reduced-motion: reduce`, `document.hidden`, or `paused` is active, and falls back to 2D `FloorPlan` if WebGL2 is unavailable or `OfficeCanvasBoundary` catches a render error.
- `[officeLayout.ts:patrolPose]`: Computes cyclic patrol coordinates and `12`-step stair elevations (`floorHeight = 2.72`) across `Floor` `1 | 2`.

## Side Effects
- `[OfficeScene.tsx:OfficeScene]`: Probes WebGL2 support by creating a temporary `<canvas>` and immediately calling `loseContext()`, listens to `document` `visibilitychange` and `window.matchMedia('(prefers-reduced-motion: reduce)')`, schedules `requestAnimationFrame` canvas invalidation (~30 fps), and updates `useKabinStore` `selectedAgentId`.
- `[AgentStation.tsx:OfficePatrol]`: Calls `onFloorChange(agentId, location.floor)` when a patrolling robot transitions between floors.

## Verification
- Run: `npm test` (or `npm run build` in `e:\Kabin\frontend`)
