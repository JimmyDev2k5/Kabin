# Workflow

## Overview
Implements interactive React Flow pipeline visualizations for multi-agent coding runs and the editorial content demo (write/prepare/audit/revise/preview), along with demo run polling and control state.

## Interface
- `buildCodingGraph`, `GraphState`, `CodingGraphAgent`, `CodingGraphRun`, `StageKind`, `CodingStage` (`[codingGraph.ts:buildCodingGraph]`, `[codingGraph.ts:GraphState]`, `[codingGraph.ts:CodingGraphAgent]`, `[codingGraph.ts:CodingGraphRun]`, `[codingGraph.ts:StageKind]`, `[codingGraph.ts:CodingStage]`): Pure graph builder converting a coding run into 4-column DAG stages and edges.
- `PipelineView` (`[PipelineView.tsx:PipelineView]`): Coding run pipeline page with run picker, status bar, React Flow graph, and stage inspector.
- `ContentPipeline`, `ContentPreview` (`[ContentDemo.tsx:ContentPipeline]`, `[ContentDemo.tsx:ContentPreview]`): Editorial demo pipeline graph/round log and formatted article preview views.
- `defaultContentTopic`, `DemoStep`, `DemoError`, `DemoRound`, `DemoRun`, `ContentDemoBridge`, `useContentDemo`, `ContentDemoState` (`[useContentDemo.ts:defaultContentTopic]`, `[useContentDemo.ts:DemoStep]`, `[useContentDemo.ts:DemoError]`, `[useContentDemo.ts:DemoRound]`, `[useContentDemo.ts:DemoRun]`, `[useContentDemo.ts:ContentDemoBridge]`, `[useContentDemo.ts:useContentDemo]`, `[useContentDemo.ts:ContentDemoState]`): Hook and bridge types managing content demo lifecycle and polling.

## Invariants
- `[codingGraph.ts:buildCodingGraph]`: Builds a 4-column DAG (`setup` -> sorted `agent` stages -> `overlap` -> `review`) and marks `overlap` as `unknown` on completed runs if `run.overlaps === undefined`.
- `[PipelineView.tsx:PipelineView]`: Prevents duplicate `onStop` calls while `stopping` is true.
- `[useContentDemo.ts:useContentDemo]`: Guards `start` and `stop` against concurrent calls via a `request` ref and requires non-empty trimmed `topic` to start.

## Side Effects
- `[useContentDemo.ts:useContentDemo]`: Polls `GetContentDemo` using `window.setTimeout` (`2000` ms while loading, `700` ms while `status === 'running'`) and calls `StartContentDemo` and `CancelContentDemo` on the bridge.
- `[PipelineView.tsx:PipelineView]`: Triggers `onStop`, `onPermission`, `onReview`, `onSelectRun`, and `onOpenChat` callbacks.

## Verification
- Run: `npm test` (or `npm run build` in `e:\Kabin\frontend`)
