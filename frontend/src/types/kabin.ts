export type AgentStatus =
  | 'Idle'
  | 'Thinking'
  | 'Coding'
  | 'WaitingPermission'
  | 'Done'
  | 'Error';

export type PermissionDecision = 'AllowOnce' | 'AllowSession' | 'Deny';
export type CapabilityPreset = 'ask_all' | 'worktree_edits';
export type AvailabilityStatus =
  | 'Ready'
  | 'AuthRequired'
  | 'MissingAdapter'
  | 'NotInstalled';

export interface CLIStatus {
  id: string;
  name: string;
  binary: string;
  resolvedPath?: string;
  acpArgs: string[];
  status: AvailabilityStatus;
  detail?: string;
  adapterPkg?: string;
  pinnedVersion?: string;
  phase: number;
}

export interface TelemetryAgentState {
  agentId: string;
  cliId: string;
  status: AgentStatus;
  activeTool?: string;
  hasPendingPermission: boolean;
  diffCount: number;
}

export interface TelemetrySnapshot {
  runId: string;
  runStatus: string;
  agents: Record<string, TelemetryAgentState>;
  overlappingFiles?: string[];
}

export interface StreamDelta {
  runId: string;
  agentId: string;
  seq: number;
  kind: string;
  payloadJson: string;
}

export interface PendingPermission {
  id: string;
  runId: string;
  agentId: string;
  sessionId: string;
  toolClass: string;
  targetPath?: string;
  command?: string;
  title?: string;
}

export interface AuditEvent {
  id: number;
  runId: string;
  agentId: string;
  kind: string;
  payloadJson: string;
  createdAt: number;
}

export interface AuditPage {
  events: AuditEvent[];
  nextCursor: number;
  hasMore: boolean;
}

export interface WorkerSpec {
  agentId: string;
  cliId: string;
  prompt: string;
}

export interface RunSpec {
  repoDir: string;
  workers: WorkerSpec[];
  capabilityPreset: CapabilityPreset;
}
