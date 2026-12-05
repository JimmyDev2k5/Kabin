import { create } from 'zustand';
import type {
  CLIStatus,
  PendingPermission,
  PermissionDecision,
  StreamDelta,
  TelemetryAgentState,
  TelemetrySnapshot,
} from '../types/kabin';

export type ActiveTab = 'office3d' | 'pipeline' | 'audit';

interface KabinState {
  activeTab: ActiveTab;
  activeRunId: string | null;
  runStatus: string;
  selectedAgentId: string | null;
  agentsById: Record<string, TelemetryAgentState>;
  overlappingFiles: string[];
  streamsByAgent: Record<string, StreamDelta[]>;
  lastSeq: number;
  pendingPermissions: PendingPermission[];
  clis: CLIStatus[];

  setActiveTab: (tab: ActiveTab) => void;
  setSelectedAgentId: (agentId: string | null) => void;
  setCLIs: (clis: CLIStatus[]) => void;
  applyTelemetry: (snap: TelemetrySnapshot) => void;
  appendStreamDelta: (delta: StreamDelta) => void;
  enqueuePermission: (req: PendingPermission) => void;
  resolvePermissionLocally: (reqId: string, _decision: PermissionDecision) => void;
}

export const useKabinStore = create<KabinState>((set) => ({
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

  setActiveTab: (tab) => set({ activeTab: tab }),
  setSelectedAgentId: (agentId) => set({ selectedAgentId: agentId }),
  setCLIs: (clis) => set({ clis }),

  applyTelemetry: (snap) =>
    set((state) => {
      const firstId = Object.keys(snap.agents)[0] ?? null;
      return {
        activeRunId: snap.runId,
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
      if (delta.seq <= state.lastSeq) {
        return state;
      }
      const existing = state.streamsByAgent[delta.agentId] ?? [];
      return {
        lastSeq: delta.seq,
        streamsByAgent: {
          ...state.streamsByAgent,
          [delta.agentId]: [...existing, delta],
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
