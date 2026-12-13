import { describe, expect, it } from 'vitest';
import { buildCodingGraph, type CodingGraphAgent } from './codingGraph';

const agy: CodingGraphAgent = { agentId: 'agy-1', cliId: 'agy', status: 'WaitingPermission', waiting: true };
const claude: CodingGraphAgent = { agentId: 'claude-2', cliId: 'claude', status: 'Done', diffCount: 2 };

describe('coding graph', () => {
  it('keeps branch identity and positions stable as worker state changes', () => {
    const working = buildCodingGraph({ id: 'run', status: 'WaitingWorkers', agents: [claude, agy] });
    const done = buildCodingGraph({ id: 'run', status: 'ReadyForApply', agents: [{ ...agy, status: 'Done' }, claude], overlaps: ['main.go'] });

    expect(working.stages.filter((stage) => stage.kind === 'agent').map(({ id, state }) => [id, state])).toEqual([
      ['run:agent:agy-1', 'waiting'], ['run:agent:claude-2', 'done'],
    ]);
    expect(done.stages.map(({ id, column, row }) => [id, column, row])).toEqual(
      working.stages.map(({ id, column, row }) => [id, column, row]),
    );
    expect(done.edges).toEqual(working.edges);
    expect(done.stages.find((stage) => stage.kind === 'overlap')?.state).toBe('waiting');
  });

  it('distinguishes a known empty overlap from absent historical data', () => {
    const run = { id: 'older', status: 'ReadyForApply', agents: [claude] };
    expect(buildCodingGraph(run).stages.find((stage) => stage.kind === 'overlap')?.state).toBe('unknown');
    expect(buildCodingGraph({ ...run, overlaps: [] }).stages.find((stage) => stage.kind === 'overlap')?.state).toBe('done');
  });

  it('does not interpret an interrupted worker as a failed or still active operation', () => {
    const graph = buildCodingGraph({ id: 'old', status: 'Interrupted', agents: [{ ...agy, status: 'Error' }] });
    expect(graph.stages.find((stage) => stage.kind === 'agent')?.state).toBe('stopped');
  });
});
