import { beforeEach, describe, expect, it } from 'vitest';
import { composerAgentIssue, useKabinStore } from './useKabinStore';
import type { CLIStatus } from '../types/kabin';

const agent = (id: string, status: CLIStatus['status']): CLIStatus => ({
  id, name: id, status, binary: id, acpArgs: [], phase: 1,
});

describe('useKabinStore', () => {
  beforeEach(() => {
    useKabinStore.setState({
      activeTab: 'office3d',
      sidebarOpen: true,
      chatDrawerOpen: false,
      projects: [],
      selectedProjectId: null,
      conversations: [],
      activeConversationId: null,
      composerTool: 'auto',
      composerMode: 'single',
      composerCliIds: [],
      composerPreset: 'ask_all',
      composerAgentChoiceMade: false,
      activeRunId: null,
      runStatus: 'Idle',
      selectedAgentId: null,
      agentsById: {},
      overlappingFiles: [],
      streamsByAgent: {},
      lastSeq: 0,
      snapshots: [],
      pendingPermissions: [],
      clis: [],
      agentScan: 'scanning',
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
    store.setActiveTurn('conversation-1', 'run-1');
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

  it('keeps completed telemetry when the send acknowledgement arrives late', () => {
    const store = useKabinStore.getState();
    store.applyTelemetry({ runId: 'run-1', conversationId: 'conversation-1', runStatus: 'ReadyForApply', agents: {} });
    expect(useKabinStore.getState().activeRunId).toBeNull();

    store.setActiveTurn('conversation-1', 'run-1');

    expect(useKabinStore.getState()).toMatchObject({
      activeConversationId: 'conversation-1',
      activeRunId: 'run-1',
      runStatus: 'ReadyForApply',
    });
  });

  it('manages composer mode and multi-CLI selection up to 4', () => {
    const store = useKabinStore.getState();
    store.setCLIs(['gemini', 'claude', 'codex', 'agy', 'opencode'].map((id) => agent(id, 'Ready')));
    store.setComposerMode('fanout');
    store.toggleComposerCli('claude');
    store.toggleComposerCli('codex');
    store.toggleComposerCli('agy');
    store.toggleComposerCli('opencode'); // 5th should be ignored (max 4)
    expect(useKabinStore.getState().composerCliIds).toEqual(['gemini', 'claude', 'codex', 'agy']);

    store.setComposerMode('single');
    expect(useKabinStore.getState().composerCliIds).toEqual(['gemini']);
  });

  it('defaults to a ready agent and keeps the selection when a rescan changes readiness', () => {
    const store = useKabinStore.getState();
    expect(composerAgentIssue(useKabinStore.getState())).toBe('scanningAgents');
    store.setCLIs([]);
    expect(composerAgentIssue(useKabinStore.getState())).toBe('noReadyAgents');
    expect(useKabinStore.getState().composerCliIds).toEqual([]);
    store.setCLIs([agent('gemini', 'MissingAdapter'), agent('codex', 'Ready')]);
    expect(useKabinStore.getState().composerCliIds).toEqual(['codex']);
    store.setCLIs([agent('gemini', 'Ready'), agent('codex', 'AuthRequired')]);
    expect(useKabinStore.getState().composerCliIds).toEqual(['codex']);
    expect(composerAgentIssue(useKabinStore.getState())).toBe('selectedAgentUnavailable');
    store.setAgentScan('error');
    expect(composerAgentIssue(useKabinStore.getState())).toBe('scanFailed');
    store.setAgentScan('done');
    store.setComposerMode('fanout');
    store.toggleComposerCli('codex');
    expect(useKabinStore.getState().composerCliIds).toEqual([]);
    store.toggleComposerCli('gemini');
    expect(composerAgentIssue(useKabinStore.getState())).toBe(null);
  });

  it.each(['computer', 'browser', 'auto'] as const)('retains composer choices across repeated %s sends', (tool) => {
    const store = useKabinStore.getState();
    const task = {
      id: 'task', projectId: '', title: 'Task', mode: 'single' as const,
      cliIdsJson: '["codex"]', capabilityPreset: 'ask_all' as const, status: 'active', createdAt: 0, updatedAt: 0,
    };
    store.setCLIs([agent('agy', 'Ready'), agent('codex', 'Ready')]);
    store.toggleComposerCli('agy');
    store.setComposerTool(tool);
    store.setComposerPreset('full_access');
    for (const id of ['one', 'one', 'two']) {
      if (tool === 'auto') store.setActiveTurn(id, 'run-' + id);
      else store.selectConversation({ ...task, id }, 'send');
      expect(useKabinStore.getState()).toMatchObject({
        activeConversationId: id, composerTool: tool, composerCliIds: ['agy'], composerPreset: 'full_access',
      });
    }
    store.selectConversation(task);
    expect(useKabinStore.getState()).toMatchObject({
      composerTool: 'auto', composerCliIds: ['codex'], composerPreset: 'ask_all',
    });
  });

  it('keeps a live conversation bound and blocks historical or invalid saved configurations', () => {
    const store = useKabinStore.getState();
    const conversation = {
      id: 'conv-1', projectId: 'project-a', title: 'Saved chat', mode: 'single' as const,
      cliIdsJson: '["codex"]', capabilityPreset: 'ask_all' as const, status: 'active', createdAt: 0, updatedAt: 0,
    };
    store.setCLIs([agent('gemini', 'Ready'), agent('codex', 'NotInstalled')]);
    store.setConversations([{ ...conversation, canContinue: true }]);
    store.selectConversation(conversation);
    expect(useKabinStore.getState().activeTab).toBe('chat');
    expect(composerAgentIssue(useKabinStore.getState())).toBe('selectedAgentUnavailable');
    store.setCLIs([agent('gemini', 'Ready'), agent('codex', 'Ready')]);
    expect(composerAgentIssue(useKabinStore.getState())).toBe(null);
    store.setConversations([{ ...conversation, canContinue: false }]);
    expect(composerAgentIssue(useKabinStore.getState())).toBe('historicalConversation');
    store.setConversations([]);
    store.selectConversation({ ...conversation, cliIdsJson: '["codex","gemini"]' });
    expect(composerAgentIssue(useKabinStore.getState())).toBe('savedAgentInvalid');
    store.startNewConversation();
    expect(useKabinStore.getState().composerCliIds).toEqual(['gemini']);
  });

  it('supports General Chat without a project and applies Default ACP', () => {
    const store = useKabinStore.getState();
    store.setCLIs([agent('gemini', 'Ready'), agent('codex', 'Ready')]);
    store.setDefaultAcp({ cliId: 'codex', model: 'gpt-5', effort: 'high' });
    expect(useKabinStore.getState().composerCliIds).toEqual(['codex']);

    store.setProjects([{ id: 'p1', name: 'Repo', repoDir: 'e:/repo', pinned: false, lastOpenedAt: 1 }]);
    expect(useKabinStore.getState().selectedProjectId).toBe('p1');

    store.startNewConversation(null);
    expect(useKabinStore.getState().selectedProjectId).toBeNull();
    expect(useKabinStore.getState().composerCliIds).toEqual(['codex']);

    store.setProjects([{ id: 'p1', name: 'Repo', repoDir: 'e:/repo', pinned: false, lastOpenedAt: 2 }]);
    expect(useKabinStore.getState().selectedProjectId).toBeNull();
  });
});
