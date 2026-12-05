import { beforeEach, describe, expect, it } from 'vitest';
import { useKabinStore } from './useKabinStore';

describe('useKabinStore', () => {
  beforeEach(() => {
    useKabinStore.setState({
      activeTab: 'office3d',
      activeRunId: null,
      runStatus: 'Idle',
      selectedAgentId: null,
      agentsById: {},
      overlappingFiles: [],
      streamsByAgent: {},
      lastSeq: 0,
      pendingPermissions: [],
      clis: [],
    });
  });

  it('synchronizes telemetry and auto-selects first agent', () => {
    useKabinStore.getState().applyTelemetry({
      runId: 'run-1',
      runStatus: 'WaitingWorkers',
      agents: {
        a1: {
          agentId: 'a1',
          cliId: 'gemini',
          status: 'Coding',
          activeTool: 'write_file',
          hasPendingPermission: false,
          diffCount: 1,
        },
      },
      overlappingFiles: ['shared.go'],
    });

    const st = useKabinStore.getState();
    expect(st.activeRunId).toBe('run-1');
    expect(st.selectedAgentId).toBe('a1');
    expect(st.overlappingFiles).toEqual(['shared.go']);
  });

  it('deduplicates stream deltas by monotonic seq and manages permission queue', () => {
    const store = useKabinStore.getState();
    store.appendStreamDelta({
      runId: 'run-1',
      agentId: 'a1',
      seq: 1,
      kind: 'message',
      payloadJson: '{"text":"hi"}',
    });
    store.appendStreamDelta({
      runId: 'run-1',
      agentId: 'a1',
      seq: 1,
      kind: 'message',
      payloadJson: '{"text":"dup"}',
    });
    expect(useKabinStore.getState().streamsByAgent['a1']).toHaveLength(1);

    store.enqueuePermission({
      id: 'perm-1',
      runId: 'run-1',
      agentId: 'a1',
      sessionId: 's1',
      toolClass: 'shell_exec',
      command: 'npm test',
    });
    expect(useKabinStore.getState().pendingPermissions).toHaveLength(1);

    store.resolvePermissionLocally('perm-1', 'AllowOnce');
    expect(useKabinStore.getState().pendingPermissions).toHaveLength(0);
  });
});
