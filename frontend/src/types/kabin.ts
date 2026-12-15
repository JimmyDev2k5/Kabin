export type AgentStatus =
  | 'Idle'
  | 'Thinking'
  | 'Coding'
  | 'WaitingPermission'
  | 'Done'
  | 'Error';

export type PermissionDecision = 'AllowOnce' | 'AllowSession' | 'Deny';
export type CapabilityPreset = 'ask_all' | 'worktree_edits' | 'full_access';
export type ConversationMode = 'single' | 'fanout';
export type AvailabilityStatus =
  | 'Ready'
  | 'AuthRequired'
  | 'MissingAdapter'
  | 'NeedsRuntime'
  | 'UpdateRequired'
  | 'ProbeFailed'
  | 'NotInstalled';

export interface ProjectRecord {
  id: string;
  name: string;
  repoDir: string;
  pinned: boolean;
  lastOpenedAt: number;
}

export interface ConversationRecord {
  id: string;
  projectId: string;
  title: string;
  mode: ConversationMode;
  cliIdsJson: string;
  capabilityPreset: CapabilityPreset;
  status: string;
  createdAt: number;
  updatedAt: number;
  canContinue?: boolean;
  agentProfile?: AgentProfile;
}

export type AgentColor = 'mint' | 'sky' | 'violet' | 'amber';

export interface AgentProfile {
  id: string;
  name: string;
  role: string;
  cliId: string;
  instructions: string;
  color: AgentColor;
}

export interface OfficeAgentProfile {
  profile: AgentProfile;
  assigned: boolean;
}

export interface CLIStatus {
  id: string;
  name: string;
  binary: string;
  resolvedPath?: string;
  version?: string;
  updateMethod?: 'direct' | 'store' | 'guide';
  acpArgs: string[];
  status: AvailabilityStatus;
  detail?: string;
  adapterPkg?: string;
  pinnedVersion?: string;
  phase: number;
}

export interface TelemetryAgentState {
  agentId: string;
  profileId?: string;
  displayName?: string;
  cliId: string;
  status: AgentStatus;
  activeTool?: string;
  hasPendingPermission: boolean;
  diffCount: number;
}

export interface TelemetrySnapshot {
  runId: string;
  conversationId?: string;
  runStatus: string;
  agents: Record<string, TelemetryAgentState>;
  overlappingFiles?: string[];
}

export interface StreamDelta {
  runId: string;
  agentId: string;
  seq: number;
  auditId?: number;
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
  mode?: 'once' | 'deny';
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

export interface FileDiffEntry {
  id: number;
  agentId: string;
  filePath: string;
  status: string;
}

export interface FileDiffPage {
  files: FileDiffEntry[];
  nextAfter: number;
}

export interface ChatTurn {
  runId: string;
  status: string;
  prompt: string;
  attachments?: string[];
  hasAttachmentPreviews?: boolean;
  legacyUncertain?: boolean;
  startedAt?: number;
  endedAt?: number;
  replies: ChatReply[];
}

export interface ChatReply {
  agentId: string;
  cliId: string;
  status: string;
  text: string;
  errorStage?: string;
  errorReason?: string;
  lastMessageId?: number;
  thought?: boolean;
  tools?: { id: string; note?: string; title?: string; kind?: string; status: string; reason?: string }[];
  plan?: { text: string; status: string }[];
  clarification?: ClarificationQuestion;
  files?: GeneratedFileCard[];
}

export interface ClarificationQuestion {
  question: string;
  options: { label: string; description?: string }[];
}

export interface ChatPage {
  turns: ChatTurn[];
  nextBefore: number;
}

export interface SendPromptReq {
  conversationId?: string;
  agentProfileId?: string;
  retryRunId?: string;
  projectId: string;
  repoDir: string;
  mode: ConversationMode;
  cliIds: string[];
  capabilityPreset: CapabilityPreset;
  prompt: string;
  locale?: 'en' | 'vi';
  selections?: Record<string, PromptSelection>;
  attachments?: PromptAttachment[];
}

export interface PromptSelection {
  model?: string;
  effort?: string;
}

export interface PromptPreference extends PromptSelection {
  modelName?: string;
  effortName?: string;
}

export interface PromptSelector {
  current: string;
  choices: { value: string; name: string }[];
}

export interface AgentPromptOptions {
  model?: PromptSelector;
  effort?: PromptSelector;
  images: boolean;
}

export interface AttachmentPreview {
  name: string;
  text?: string;
  mimeType?: string;
  data?: string;
  size?: number;
  truncated?: boolean;
}

export interface GeneratedFileCard {
  id: number;
  name: string;
  size: number;
  mimeType: string;
}

export interface PromptAttachment extends AttachmentPreview {
  size: number;
}

export interface SendPromptResult {
  conversationId: string;
  runId: string;
}

export interface DefaultACPConfig {
  cliId: string;
  model?: string;
  effort?: string;
}

export interface BrowserTask {
  id: string;
  conversationId: string;
  runId: string;
  host: string;
  running: boolean;
  fromExtension?: boolean;
  phase: 'connecting' | 'permission' | 'confirm_action' | 'working' | 'done' | 'stopped' | 'error';
  message?: string;
  confirmAction?: string;
  confirmTarget?: string;
  confirmUrl?: string;
}

export interface STTConfig {
  wsUrl: string;
  token: string;
  model: string;
  device?: string;
  ready: boolean;
  error?: string;
}
