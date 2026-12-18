import { create } from 'zustand';
import type {
  AgentProfile,
  CapabilityPreset,
  CLIStatus,
  ConversationMode,
  ConversationRecord,
  DefaultACPConfig,
  PendingPermission,
  PermissionDecision,
  ProjectRecord,
  StreamDelta,
  TelemetryAgentState,
  TelemetrySnapshot,
} from '../types/kabin';

export type ActiveTab = 'chat' | 'office3d' | 'agents';
export const maxFanOutAgents = 4;
export type AgentScan = 'scanning' | 'done' | 'error';

interface KabinState {
  activeTab: ActiveTab;
  sidebarOpen: boolean;
  chatDrawerOpen: boolean;

  projects: ProjectRecord[];
  selectedProjectId: string | null;
  conversations: ConversationRecord[];
  activeConversationId: string | null;

  composerTool: 'auto' | 'computer' | 'browser';
  composerMode: ConversationMode;
  composerCliIds: string[];
  composerPreset: CapabilityPreset;
  composerAgentChoiceMade: boolean;
  composerProfile: Pick<AgentProfile, 'id' | 'name' | 'cliId'> | null;
  defaultAcp: DefaultACPConfig | null;

  activeRunId: string | null;
  runStatus: string;
  selectedAgentId: string | null;
  agentsById: Record<string, TelemetryAgentState>;
  overlappingFiles: string[];
  streamsByAgent: Record<string, StreamDelta[]>;
  lastSeq: number;
  snapshots: TelemetrySnapshot[];
  pendingPermissions: PendingPermission[];
  clis: CLIStatus[];
  agentScan: AgentScan;

  setActiveTab: (tab: ActiveTab) => void;
  toggleSidebar: () => void;
  toggleChatDrawer: () => void;
  setProjects: (projects: ProjectRecord[]) => void;
  selectProject: (projectId: string | null) => void;
  setConversations: (conversations: ConversationRecord[]) => void;
  selectConversation: (conv: ConversationRecord | null, source?: 'history' | 'send') => void;
  startNewConversation: (projectId?: string | null) => void;
  setDefaultAcp: (cfg: DefaultACPConfig | null) => void;
  setComposerTool: (tool: KabinState['composerTool']) => void;
  setComposerMode: (mode: ConversationMode) => void;
  toggleComposerCli: (cliId: string) => void;
  chooseComposerProfile: (profile: AgentProfile) => void;
  setComposerPreset: (preset: CapabilityPreset) => void;
  setSelectedAgentId: (agentId: string | null) => void;
  setCLIs: (clis: CLIStatus[]) => void;
  setAgentScan: (status: AgentScan) => void;
  setActiveTurn: (conversationId: string, runId: string) => void;
  applyTelemetry: (snap: TelemetrySnapshot) => void;
  appendStreamDelta: (delta: StreamDelta) => void;
  enqueuePermission: (req: PendingPermission) => void;
  resolvePermissionLocally: (reqId: string, _decision: PermissionDecision) => void;
}

const defaultAgents = (clis: CLIStatus[], defaultAcp?: DefaultACPConfig | null) => {
  if (defaultAcp?.cliId && clis.some((cli) => cli.id === defaultAcp.cliId && cli.status === 'Ready')) {
    return [defaultAcp.cliId];
  }
  const ready = clis.find((cli) => cli.status === 'Ready');
  return ready ? [ready.id] : [];
};

const freshComposer = (clis: CLIStatus[], defaultAcp?: DefaultACPConfig | null) => ({
  composerTool: 'auto' as const,
  composerMode: 'single' as const,
  composerCliIds: defaultAgents(clis, defaultAcp),
  composerPreset: 'ask_all' as const,
  composerAgentChoiceMade: false,
  composerProfile: null,
});

export function composerAgentIssue(state: KabinState, retryCLIs?: string[]) {
  const { activeConversationId, conversations, composerCliIds, composerMode, clis, agentScan } = state;
  if (activeConversationId && conversations.find((conversation) => conversation.id === activeConversationId)?.canContinue === false) {
    return 'historicalConversation';
  }
  if (agentScan === 'scanning') return 'scanningAgents';
  if (agentScan === 'error') return 'scanFailed';
  if (activeConversationId && composerCliIds.length === 0) return 'savedAgentInvalid';
  if (composerCliIds.length === 0) return clis.some((cli) => cli.status === 'Ready') ? 'chooseAgent' : 'noReadyAgents';
  if (composerCliIds.length > (composerMode === 'single' ? 1 : maxFanOutAgents)) return 'selectedAgentUnavailable';
  if (!(retryCLIs ?? composerCliIds).every((id) => clis.some((cli) => cli.id === id && cli.status === 'Ready'))) {
    return 'selectedAgentUnavailable';
  }
  return null;
}

export const useKabinStore = create<KabinState>((set) => ({
  activeTab: 'chat',
  sidebarOpen: typeof window === 'undefined' || !window.matchMedia('(max-width: 580px)').matches,
  chatDrawerOpen: false,

  projects: [],
  selectedProjectId: null,
  conversations: [],
  activeConversationId: null,

  ...freshComposer([]),
  defaultAcp: null,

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

  setActiveTab: (tab) => set({ activeTab: tab }),
  toggleSidebar: () => set((s) => ({ sidebarOpen: !s.sidebarOpen })),
  toggleChatDrawer: () => set((s) => ({ chatDrawerOpen: !s.chatDrawerOpen })),

  setProjects: (projects) =>
    set((s) => ({
      projects,
      selectedProjectId:
        s.selectedProjectId === null
          ? (s.projects.length === 0 && !s.activeConversationId ? (projects[0]?.id ?? null) : null)
          : projects.some((p) => p.id === s.selectedProjectId)
            ? s.selectedProjectId
            : (projects[0]?.id ?? null),
    })),

  selectProject: (projectId) =>
    set((state) => state.selectedProjectId === projectId ? state : ({
      ...freshComposer(state.clis, state.defaultAcp),
      selectedProjectId: projectId,
      activeConversationId: null,
      activeRunId: null,
      agentsById: {},
      streamsByAgent: {},
      overlappingFiles: [],
      runStatus: 'Idle',
    })),

  setConversations: (conversations) => set({ conversations }),

  selectConversation: (conv, source = 'history') =>
    set(() => {
      if (!conv) {
        return { activeConversationId: null, composerProfile: null };
      }
      const view = {
        activeTab: 'chat' as const,
        selectedProjectId: conv.projectId || null,
        activeConversationId: conv.id,
        activeRunId: null,
        runStatus: 'Idle',
        selectedAgentId: null,
        agentsById: {},
        streamsByAgent: {},
        overlappingFiles: [],
      };
      // Task records describe the executor and its permissions, which may
      // differ from the user's current choices for the next message.
      if (source === 'send') return view;
      let parsedClis: string[] = [];
      try {
        const ids: unknown = JSON.parse(conv.cliIdsJson);
        const limit = conv.mode === 'single' ? 1 : maxFanOutAgents;
        if (Array.isArray(ids) && ids.length <= limit && new Set(ids).size === ids.length &&
          ids.every((id) => typeof id === 'string' && id.trim().length > 0)) {
          parsedClis = ids;
        }
      } catch {
        // The composer exposes a recovery action for malformed saved configuration.
      }
      return {
        ...view,
        composerTool: 'auto',
        composerMode: conv.mode,
        composerCliIds: parsedClis,
        composerPreset: conv.capabilityPreset,
        composerProfile: conv.agentProfile ?? null,
      };
    }),

  startNewConversation: (projectId) =>
    set((state) => ({
      ...freshComposer(state.clis, state.defaultAcp),
      selectedProjectId: projectId === undefined ? state.selectedProjectId : projectId,
      activeConversationId: null,
      activeRunId: null,
      runStatus: 'Idle',
      selectedAgentId: null,
      agentsById: {},
      overlappingFiles: [],
      streamsByAgent: {},
      lastSeq: 0,
    })),

  setComposerTool: (composerTool) => set({ composerTool }),
  setComposerMode: (mode) =>
    set((s) => ({
      composerMode: mode,
      composerProfile: mode === 'fanout' ? null : s.composerProfile,
      composerCliIds: mode === 'single' ? s.composerCliIds.slice(0, 1) : s.composerCliIds,
    })),

  toggleComposerCli: (cliId) =>
    set((s) => {
      if (s.composerMode === 'single') {
        return { composerCliIds: [cliId], composerAgentChoiceMade: true, composerProfile: null };
      }
      const exists = s.composerCliIds.includes(cliId);
      if (exists) {
        return { composerCliIds: s.composerCliIds.filter((id) => id !== cliId), composerAgentChoiceMade: true };
      }
      if (s.composerCliIds.length >= maxFanOutAgents) return s;
      return { composerCliIds: [...s.composerCliIds, cliId], composerAgentChoiceMade: true };
    }),

  chooseComposerProfile: ({ id, name, cliId }) => set({
    composerProfile: { id, name, cliId },
    composerMode: 'single',
    composerCliIds: [cliId],
    composerAgentChoiceMade: true,
  }),
  setComposerPreset: (preset) => set({ composerPreset: preset }),
  setSelectedAgentId: (agentId) => set({ selectedAgentId: agentId }),
  setDefaultAcp: (defaultAcp) => set((state) => ({
    defaultAcp,
    composerCliIds: !state.activeConversationId && !state.composerAgentChoiceMade
      ? defaultAgents(state.clis, defaultAcp)
      : state.composerCliIds,
  })),
  setCLIs: (clis) => set((state) => ({
    clis,
    agentScan: 'done',
    composerCliIds: !state.activeConversationId && !state.composerAgentChoiceMade && state.composerCliIds.length === 0
      ? defaultAgents(clis, state.defaultAcp) : state.composerCliIds,
  })),
  setAgentScan: (agentScan) => set({ agentScan }),

  setActiveTurn: (conversationId, runId) =>
    set((state) => {
      const snapshot = state.snapshots.find((snap) => snap.runId === runId);
      return {
        activeConversationId: conversationId,
        activeRunId: runId,
        runStatus: snapshot?.runStatus ?? (state.activeRunId === runId ? state.runStatus : 'WaitingWorkers'),
        agentsById: snapshot?.agents ?? {},
        selectedAgentId: Object.keys(snapshot?.agents ?? {})[0] ?? null,
        overlappingFiles: snapshot?.overlappingFiles ?? [],
        streamsByAgent: state.activeRunId === runId ? state.streamsByAgent : {},
      };
    }),

  applyTelemetry: (snap) =>
    set((state) => {
      const snapshots = [snap, ...state.snapshots.filter((one) => one.runId !== snap.runId)].slice(0, 12);
      const pendingPermissions = ['ReadyForApply', 'Done', 'Cancelled', 'Failed'].includes(snap.runStatus)
        ? state.pendingPermissions.filter((request) => request.runId !== snap.runId) : state.pendingPermissions;
      const initialStandaloneRun = !snap.conversationId && !state.activeRunId && !state.activeConversationId;
      if (!initialStandaloneRun && (snap.runId !== state.activeRunId ||
        (snap.conversationId && snap.conversationId !== state.activeConversationId))) return { snapshots, pendingPermissions };
      const firstId = Object.keys(snap.agents)[0] ?? null;
      return {
        activeRunId: snap.runId,
        snapshots,
        pendingPermissions,
        runStatus: snap.runStatus,
        agentsById: snap.agents,
        overlappingFiles: snap.overlappingFiles ?? [],
        selectedAgentId:
          state.selectedAgentId && snap.agents[state.selectedAgentId]
            ? state.selectedAgentId
            : firstId,
      };
    }),

  appendStreamDelta: (delta) =>
    set((state) => {
      if (delta.runId !== state.activeRunId || delta.seq <= state.lastSeq) {
        return state;
      }
      const existing = state.streamsByAgent[delta.agentId] ?? [];
      return {
        lastSeq: delta.seq,
        streamsByAgent: {
          ...state.streamsByAgent,
          [delta.agentId]: [...existing.slice(-199), delta],
        },
      };
    }),

  enqueuePermission: (req) =>
    set((state) => ({
      pendingPermissions: state.pendingPermissions.some((p) => p.id === req.id)
        ? state.pendingPermissions
        : [...state.pendingPermissions, req],
    })),

  resolvePermissionLocally: (reqId) =>
    set((state) => ({
      pendingPermissions: state.pendingPermissions.filter((p) => p.id !== reqId),
    })),
}));
