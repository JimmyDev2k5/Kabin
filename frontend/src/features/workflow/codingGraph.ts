export type GraphState = 'pending' | 'running' | 'waiting' | 'done' | 'failed' | 'stopped' | 'ready' | 'unknown';

export interface CodingGraphAgent {
  agentId: string;
  cliId: string;
  status: string;
  diffCount?: number;
  waiting?: boolean;
}

export interface CodingGraphRun {
  id: string;
  status: string;
  agents: CodingGraphAgent[];
  overlaps?: string[];
}

export type StageKind = 'setup' | 'agent' | 'overlap' | 'review';
export interface CodingStage {
  id: string;
  kind: StageKind;
  state: GraphState;
  column: number;
  row: number;
  agent?: CodingGraphAgent;
}

function agentState(agent: CodingGraphAgent, runStatus: string): GraphState {
  if (agent.status === 'Done') return 'done';
  if (agent.status === 'Error') return runStatus === 'Interrupted' || runStatus === 'Cancelled' ? 'stopped' : 'failed';
  if (runStatus === 'Interrupted' || runStatus === 'Cancelled') return 'stopped';
  if (runStatus === 'Failed') return 'unknown';
  if (agent.waiting || agent.status === 'WaitingPermission') return 'waiting';
  if (agent.status === 'Thinking' || agent.status === 'Coding') return 'running';
  return agent.status === 'Idle' ? 'pending' : 'unknown';
}

export function buildCodingGraph(run: CodingGraphRun) {
  const complete = run.status === 'Done' || run.status === 'ReadyForApply';
  const checking = run.status === 'OverlapCheck';
  const stopped = run.status === 'Cancelled' || run.status === 'Interrupted';
  const failed = run.status === 'Failed';
  const prepared = !!run.agents.length || complete || checking || run.status === 'WaitingWorkers';
  const stage = (kind: Exclude<StageKind, 'agent'>, column: number, state: GraphState): CodingStage =>
    ({ id: `${run.id}:${kind}`, kind, column, row: 0, state });

  const setup = stage('setup', 0, prepared ? 'done' : failed ? 'failed' : stopped ? 'stopped' : 'running');
  const agents = [...run.agents].sort((a, b) => a.agentId.localeCompare(b.agentId)).map((agent, index, list): CodingStage => ({
    id: `${run.id}:agent:${agent.agentId}`,
    kind: 'agent', agent, column: 1, row: index - (list.length - 1) / 2,
    state: agentState(agent, run.status),
  }));
  if (agents.length === 0) agents.push({ id: `${run.id}:agents`, kind: 'agent', column: 1, row: 0, state: prepared ? 'unknown' : 'pending' });
  const hasOverlapEvidence = complete && run.overlaps !== undefined;
  const overlap = stage('overlap', 2, checking ? 'running' : hasOverlapEvidence
    ? (run.overlaps?.length ? 'waiting' : 'done')
    : complete || failed || stopped ? 'unknown' : 'pending');
  const review = stage('review', 3, run.status === 'Done' ? 'done' : complete ? 'ready' : failed || stopped ? 'unknown' : 'pending');
  const edges = agents.flatMap((agent) => [[setup.id, agent.id], [agent.id, overlap.id]]);
  edges.push([overlap.id, review.id]);
  return { stages: [setup, ...agents, overlap, review], edges };
}
