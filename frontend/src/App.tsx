import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react';
import { CliSetupModal } from './components/CliSetupModal';
import { Icon, type IconName } from './components/Icon';
import { PermissionBanner } from './components/PermissionBanner';
import { PromptComposer } from './components/PromptComposer';
import { Sidebar } from './components/Sidebar';
import { ChatPanel } from './features/chat/ChatPanel';
import { ConversationView } from './features/chat/ConversationView';
import { useChatHistory, useDrafts, usePromptPreferences } from './features/chat/useChat';
import { AuditDashboard } from './features/dashboard/AuditDashboard';
import { useAgentProfiles, type AgentProfilesBridge } from './features/agents/useAgentProfiles';
import type { CodingGraphRun } from './features/workflow/codingGraph';
import { useContentDemo, type ContentDemoBridge } from './features/workflow/useContentDemo';
import { composerAgentIssue, useKabinStore, type ActiveTab } from './stores/useKabinStore';
import { runStatusText, translate, useLanguage, useText, type Locale, type Message } from './i18n';
import type {
  AgentProfile,
  AuditPage,
  AttachmentPreview,
  BrowserTask,
  DefaultACPConfig,
  AgentStatus,
  AgentPromptOptions,
  ChatPage,
  CLIStatus,
  ConversationRecord,
  FileDiffPage,
  OfficeAgentProfile,
  PendingPermission,
  PermissionDecision,
  ProjectRecord,
  PromptAttachment,
  SendPromptReq,
  SendPromptResult,
  StreamDelta,
  TelemetrySnapshot,
} from './types/kabin';

interface WailsAppBridge extends ContentDemoBridge, AgentProfilesBridge {
  DiscoverCLIs?: () => Promise<CLIStatus[]>;
  InstallAdapter?: (id: string) => Promise<void>;
  UpdateAgent?: (id: string) => Promise<void>;
  CancelRun?: (runId: string) => Promise<void>;
  RespondPermission?: (reqId: string, decision: PermissionDecision) => Promise<void>;
  GetRunAudit?: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  ListRunDiffs?: (runId: string, agentId: string, after: number) => Promise<FileDiffPage>;
  GetRunDiff?: (runId: string, diffId: number) => Promise<string>;
  ApplyWorkerDiff?: (runId: string, agentId: string) => Promise<void>;
  SelectRepoDir?: () => Promise<string>;
  SelectRepoDirForLanguage?: (locale: Locale) => Promise<string>;
  ListProjects?: () => Promise<ProjectRecord[]>;
  PinProject?: (repoDir: string) => Promise<ProjectRecord>;
  ListConversations?: (projectId: string) => Promise<ConversationRecord[]>;
  GetChatHistory?: (conversationId: string, before: number) => Promise<ChatPage>;
  GetChatAttachmentPreviews?: (runId: string) => Promise<AttachmentPreview[] | null>;
  GetChatGeneratedFilePreview?: (runId: string, agentId: string, id: number) => Promise<AttachmentPreview>;
  GetLatestBrowserChatUpdate?: () => Promise<{ id: number; conversationId: string; runId: string } | null>;
  DispatchBrowserPrompt?: (prompt: string, preferredAgents: string[], forceBrowser: boolean, conversationId: string) => Promise<BrowserTask | null>;
  GetDefaultACP?: () => Promise<DefaultACPConfig | null>;
  SetDefaultACP?: (cfg: DefaultACPConfig) => Promise<void>;
  DeleteConversation?: (convId: string) => Promise<void>;
  ClearAllChats?: () => Promise<void>;
  GetBrowserTask?: () => Promise<BrowserTask | null>;
  StopBrowserTask?: (id: string) => Promise<void>;
  ShowBrowserPermission?: (id: string) => Promise<void>;
  ResolveBrowserPermission?: (id: string, decision: string) => Promise<void>;
  SendPrompt?: (req: SendPromptReq) => Promise<SendPromptResult>;
  GetAgentPromptOptions?: (cliId: string, model: string) => Promise<AgentPromptOptions>;
  ApplyConversation?: (convId: string) => Promise<void>;
}

const getAppBridge = (): WailsAppBridge =>
  ((window as unknown as { go?: { main?: { App?: WailsAppBridge } } }).go?.main?.App) ?? {};

const OfficeScene = lazy(() =>
  import('./features/office3d/OfficeScene').then((module) => ({ default: module.OfficeScene })),
);
const AgentProfilesView = lazy(() =>
  import('./features/agents/AgentProfilesView').then((module) => ({ default: module.AgentProfilesView })),
);
const PipelineView = lazy(() =>
  import('./features/workflow/PipelineView').then((module) => ({ default: module.PipelineView })),
);
const ContentPipeline = lazy(() =>
  import('./features/workflow/ContentDemo').then((module) => ({ default: module.ContentPipeline })),
);
const ContentPreview = lazy(() =>
  import('./features/workflow/ContentDemo').then((module) => ({ default: module.ContentPreview })),
);

interface RunInspection {
  conversationId: string | null;
  runId: string;
  auditAgent?: string | null;
  auditView?: 'activity' | 'changes';
}

const workspaceViews: { id: ActiveTab; label: Message; icon: IconName }[] = [
  { id: 'chat', label: 'chat', icon: 'message' },
  { id: 'office3d', label: 'office', icon: 'cube' },
  { id: 'pipeline', label: 'pipeline', icon: 'branch' },
  { id: 'preview', label: 'preview', icon: 'file' },
  { id: 'audit', label: 'audit', icon: 'audit' },
];

const chatSelectionKey = 'kabin.chat.lastSelection';
const browserUpdateKey = 'kabin.chat.lastBrowserImport';
const draftScope = (projectId: string | null, conversationId: string | null) =>
  `${projectId ?? 'no-project'}/${conversationId ?? 'new'}`;

const fetchChat = async (id: string, before: number) => {
  const fetch = getAppBridge().GetChatHistory;
  if (!fetch) throw new Error('Chat history is unavailable');
  return fetch(id, before);
};

const fetchChatAttachmentPreviews = async (runId: string) =>
  await getAppBridge().GetChatAttachmentPreviews?.(runId) ?? [];

const fetchGeneratedFile = async (runId: string, agentId: string, id: number) => {
  const fetch = getAppBridge().GetChatGeneratedFilePreview;
  if (!fetch) throw new Error('Generated file previews are unavailable');
  return fetch(runId, agentId, id);
};

const fetchPromptOptions = async (cliId: string, model: string) => {
  const fetch = getAppBridge().GetAgentPromptOptions;
  if (!fetch) throw new Error('Agent settings are unavailable');
  return fetch(cliId, model);
};

const emptyAttachments: PromptAttachment[] = [];
const clarificationAnswerStatuses = new Set(['ReadyForApply', 'Done', 'Failed']);

export function App() {
  const locale = useLanguage((s) => s.locale);
  const t = useText();
  const activeTab = useKabinStore((s) => s.activeTab);
  const [pipelineMode, setPipelineMode] = useState<'coding' | 'content'>('coding');
  const contentDemo = useContentDemo(getAppBridge);
  const chatDrawerOpen = useKabinStore((s) => s.chatDrawerOpen);
  const runStatus = useKabinStore((s) => s.runStatus);
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const snapshots = useKabinStore((s) => s.snapshots);
  const activeAgents = useKabinStore((s) => s.agentsById);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const pendingPermissions = useKabinStore((s) => s.pendingPermissions);
  const activeConversationId = useKabinStore((s) => s.activeConversationId);
  const selectedProjectId = useKabinStore((s) => s.selectedProjectId);
  const currentProject = useKabinStore((s) => s.projects.find((project) => project.id === s.selectedProjectId));
  const profiles = useAgentProfiles(getAppBridge, selectedProjectId ?? '');
  const hasProjects = useKabinStore((s) => s.projects.length > 0);
  const conversation = useKabinStore((s) => s.conversations.find((c) => c.id === s.activeConversationId));
  const clis = useKabinStore((s) => s.clis);
  const selectConversation = useKabinStore((s) => s.selectConversation);

  const setActiveTab = useKabinStore((s) => s.setActiveTab);
  const startNewConversation = useKabinStore((s) => s.startNewConversation);
  const toggleSidebar = useKabinStore((s) => s.toggleSidebar);
  const toggleChatDrawer = useKabinStore((s) => s.toggleChatDrawer);
  const setProjects = useKabinStore((s) => s.setProjects);
  const selectProject = useKabinStore((s) => s.selectProject);
  const setConversations = useKabinStore((s) => s.setConversations);
  const setCLIs = useKabinStore((s) => s.setCLIs);
  const defaultAcp = useKabinStore((s) => s.defaultAcp);
  const setDefaultAcp = useKabinStore((s) => s.setDefaultAcp);
  const setAgentScan = useKabinStore((s) => s.setAgentScan);
  const setActiveTurn = useKabinStore((s) => s.setActiveTurn);
  const applyTelemetry = useKabinStore((s) => s.applyTelemetry);
  const appendStreamDelta = useKabinStore((s) => s.appendStreamDelta);
  const enqueuePermission = useKabinStore((s) => s.enqueuePermission);
  const resolvePermissionLocally = useKabinStore((s) => s.resolvePermissionLocally);

  const [cliModalOpen, setCliModalOpen] = useState(false);
  const [editableProfile, setEditableProfile] = useState<OfficeAgentProfile>();
  const [agentSetup, setAgentSetup] = useState<Record<string, { pending?: boolean; error?: string }>>({});
  const [updatingAgent, setUpdatingAgent] = useState<string | null>(null);
  const [drafts, setDrafts] = useDrafts();
  const [inspection, setInspection] = useState<RunInspection>();
  const [permissionRequest, setPermissionRequest] = useState<{ id: string; conversationId: string | null }>();
  const [revealChatRun, setRevealChatRun] = useState<string>();
  const [browserTask, setBrowserTask] = useState<BrowserTask | null>(null);
  const [preferences, setPreferences] = usePromptPreferences();
  const scope = draftScope(selectedProjectId, activeConversationId);
  const entry = drafts[scope];
  const savedText = entry?.text ?? '';
  const submitted = entry?.submitted;
  const [initialSelectionLoaded, setInitialSelectionLoaded] = useState(false);
  const restoreSelection = useRef(false);
  const conversationListRequest = useRef(0);
  const sendingScopes = useRef(new Set<string>());
  const chat = useChatHistory(activeConversationId, activeRunId, runStatus === 'WaitingWorkers', fetchChat);
  const reloadChat = chat.reload;
  const lastTurn = chat.recent?.turns[0];
  const turnsByRun = new Map([...(chat.archive?.turns ?? []), ...(chat.recent?.turns ?? [])].map((turn) => [turn.runId, turn]));
  const inspected = inspection?.conversationId === activeConversationId ? inspection : undefined;
  const runId = inspected?.runId ?? activeRunId ?? lastTurn?.runId;
  const historicalTurn = runId ? turnsByRun.get(runId) : undefined;
  const snapshot = snapshots.find((item) => item.runId === runId);
  const overlaps = snapshot && ['ReadyForApply', 'Done'].includes(snapshot.runStatus)
    ? (snapshot.overlappingFiles ?? []) : undefined;
  const shownRun: CodingGraphRun | undefined = runId ? {
    id: runId,
    status: runId === activeRunId ? runStatus : historicalTurn?.status ?? snapshot?.runStatus ?? 'Unknown',
    agents: snapshot ? Object.values(snapshot.agents) : historicalTurn
      ? historicalTurn.replies.map((reply) => ({ agentId: reply.agentId, cliId: reply.cliId, status: reply.status }))
      : runId === activeRunId ? Object.values(activeAgents) : [],
    overlaps,
  } : undefined;
  const auditAgent = inspected?.auditAgent === undefined
    ? (runId === activeRunId ? selectedAgentId : null) : inspected.auditAgent;
  const retryTurn = submitted !== undefined && lastTurn?.runId === entry?.runId &&
    (!savedText || savedText.trim() === submitted) && ['Failed', 'Interrupted', 'Cancelled'].includes(lastTurn?.status ?? '')
    ? lastTurn : undefined;
  const draft = retryTurn ? savedText || submitted || '' : savedText.trim() === submitted ? '' : savedText;
  const attachments = (retryTurn ? entry?.submittedAttachments : entry?.attachments) ?? emptyAttachments;
  const setDraft = useCallback((text: string) => {
    setDrafts((saved) => ({ ...saved, [scope]: { text, attachments } }));
  }, [attachments, scope, setDrafts]);
  const setAttachments = (files: PromptAttachment[]) => {
    setDrafts((saved) => ({ ...saved, [scope]: { text: draft, attachments: files } }));
  };
  const [pickingProject, setPickingProject] = useState(false);
  const [projectError, setProjectError] = useState<string | null>(null);
  const promptRef = useRef<HTMLTextAreaElement>(null);
  const activityTrigger = useRef<HTMLButtonElement>(null);
  const scanTask = useRef<Promise<CLIStatus[]> | null>(null);
  const connectTask = useRef<Promise<void> | null>(null);
  const agentUpdateInProgress = useRef(false);
  const autoAttempts = useRef(new Set<string>());
  const lastAgentScan = useRef(0);

  useEffect(() => {
    if (!initialSelectionLoaded || !selectedProjectId) return;
    try { localStorage.setItem(chatSelectionKey, JSON.stringify({ projectId: selectedProjectId, conversationId: activeConversationId })); }
    catch { /* A blocked storage policy leaves navigation usable. */ }
  }, [initialSelectionLoaded, selectedProjectId, activeConversationId]);

  useEffect(() => {
    if (!activeConversationId || !lastTurn) return;
    const state = useKabinStore.getState();
    const sameRun = state.activeRunId === lastTurn.runId;
    if (!state.activeRunId || (sameRun && state.runStatus !== lastTurn.status)) {
      const agents = Object.fromEntries(lastTurn.replies.map((reply) => [reply.agentId, {
        agentId: reply.agentId, cliId: reply.cliId,
        profileId: conversation?.agentProfile?.id, displayName: conversation?.agentProfile?.name,
        status: (lastTurn.status === 'Interrupted' ? 'Error' : reply.status) as AgentStatus,
        diffCount: 0, hasPendingPermission: false,
      }]));
      useKabinStore.setState({
        activeRunId: lastTurn.runId, runStatus: lastTurn.status,
        ...(sameRun && Object.keys(state.agentsById).length > 0 ? {} : { agentsById: agents, selectedAgentId: Object.keys(agents)[0] ?? null }),
      });
    }
    setDrafts((saved) => {
      const entry = saved[scope];
      if (entry?.runId !== lastTurn.runId || !['ReadyForApply', 'Done'].includes(lastTurn.status)) return saved;
      return { ...saved, [scope]: { text: entry.text.trim() === entry.submitted ? '' : entry.text, attachments: entry.attachments } };
    });
  }, [activeConversationId, conversation?.agentProfile, entry?.runId, lastTurn, scope, setDrafts]);

  const refreshCLIs = useCallback(() => {
    if (scanTask.current) return scanTask.current;
    setAgentScan('scanning');
    const task = Promise.resolve().then(async () => {
      const fn = getAppBridge().DiscoverCLIs;
      if (!fn) throw new Error(translate(useLanguage.getState().locale, 'scanFailed'));
      const found = (await fn()) ?? [];
      setCLIs(found);
      return found;
    }).catch((err: unknown) => {
      setAgentScan('error');
      throw err;
    }).finally(() => {
      scanTask.current = null;
      lastAgentScan.current = Date.now();
    });
    scanTask.current = task;
    return task;
  }, [setCLIs, setAgentScan]);

  const connectAgents = useCallback((id?: string, automatic = false) => {
    if (connectTask.current) return connectTask.current;
    const task = (async () => {
      const found = await refreshCLIs();
      const install = getAppBridge().InstallAdapter;
      if (!install) return;
      const candidates = found.filter((agent) => agent.status === 'MissingAdapter' &&
        agent.adapterPkg && (!id || agent.id === id) && (!automatic || !autoAttempts.current.has(agent.id)));
      for (const agent of candidates) {
        autoAttempts.current.add(agent.id);
        setAgentSetup((setup) => ({ ...setup, [agent.id]: { pending: true } }));
        try {
          await install(agent.id);
          setAgentSetup((setup) => ({ ...setup, [agent.id]: {} }));
        } catch (error) {
          setAgentSetup((setup) => ({ ...setup, [agent.id]: { error: String(error) } }));
        }
        await refreshCLIs();
      }
    })().finally(() => { connectTask.current = null; });
    connectTask.current = task;
    return task;
  }, [refreshCLIs]);

  const refreshProjects = useCallback(async () => {
    const fn = getAppBridge().ListProjects;
    if (!fn) return;
    const projects = (await fn()) ?? [];
    setProjects(projects);
    if (!restoreSelection.current) {
      try {
        const saved = JSON.parse(localStorage.getItem(chatSelectionKey) ?? '{}');
        if (projects.some((p) => p.id === saved.projectId)) selectProject(saved.projectId);
      } catch { /* The default project can still be selected. */ }
    }
  }, [selectProject, setProjects]);

  const refreshConversations = useCallback(async () => {
    const fn = getAppBridge().ListConversations;
    if (!fn) return;
    const request = ++conversationListRequest.current;
    const conversations = (await fn('')) ?? [];
    const state = useKabinStore.getState();
    if (request !== conversationListRequest.current) return;
    setConversations(conversations);
    if (!restoreSelection.current) {
      restoreSelection.current = true;
      try {
        const saved = JSON.parse(localStorage.getItem(chatSelectionKey) ?? '{}');
        const previous = conversations.find((conv) => conv.id === saved.conversationId && (conv.projectId || null) === (saved.projectId || null));
        if (previous && (previous.projectId || null) === state.selectedProjectId && !state.activeConversationId) selectConversation(previous);
      } catch { /* A malformed selection can be replaced by normal navigation. */ }
      setInitialSelectionLoaded(true);
    }
  }, [selectConversation, setConversations]);

  useEffect(() => {
    const getTask = getAppBridge().GetBrowserTask;
    if (!getTask) return;
    let disposed = false;
    let timer = 0;
    const poll = async () => {
      let running = false;
      try {
        const next = await getTask();
        if (disposed) return;
        running = Boolean(next?.running);
        setBrowserTask((previous) => JSON.stringify(previous) === JSON.stringify(next) ? previous : next);
      } catch { /* Retry after the desktop bridge becomes available. */ }
      finally {
        if (!disposed) timer = window.setTimeout(() => void poll(), running ? 450 : 1500);
      }
    };
    void poll();
    return () => { disposed = true; window.clearTimeout(timer); };
  }, []);

  useEffect(() => {
    if (browserTask && !browserTask.running && browserTask.conversationId === activeConversationId) reloadChat();
  }, [activeConversationId, browserTask, reloadChat]);

  const extensionConversation = browserTask?.fromExtension ? browserTask.conversationId : undefined;
  useEffect(() => {
    if (!extensionConversation) return;
    let disposed = false;
    void (async () => {
      const previous = useKabinStore.getState().activeConversationId;
      await refreshProjects();
      await refreshConversations();
      const state = useKabinStore.getState();
      const conversation = state.conversations.find((item) => item.id === extensionConversation);
      if (!disposed && conversation && previous === state.activeConversationId && state.runStatus !== 'WaitingWorkers') {
        selectConversation(conversation);
      }
    })().catch(console.error);
    return () => { disposed = true; };
  }, [extensionConversation, refreshProjects, refreshConversations, selectConversation]);

  useEffect(() => {
    const fetch = getAppBridge().GetLatestBrowserChatUpdate;
    if (!fetch) return;
    let disposed = false;
    let timer = 0;
    let seen = '';
    try { seen = localStorage.getItem(browserUpdateKey) ?? ''; } catch { /* The current window still tracks updates. */ }
    const check = async () => {
      try {
        if (useKabinStore.getState().runStatus === 'WaitingWorkers') return;
        const update = await fetch();
        if (!update || disposed) return;
        const key = `${update.runId}:${update.id}`;
        if (key === seen) return;
        await refreshProjects();
        await refreshConversations();
        const state = useKabinStore.getState();
        if (disposed || state.runStatus === 'WaitingWorkers') return;
        const conversation = state.conversations.find((item) => item.id === update.conversationId);
        if (!conversation) return;
        if (state.activeConversationId === conversation.id) {
          setActiveTab('chat');
          reloadChat();
        } else {
          selectConversation(conversation);
        }
        seen = key;
        try { localStorage.setItem(browserUpdateKey, key); } catch { /* Retain the cursor until this window closes. */ }
      } catch { /* The native host and desktop database may be starting. */ }
      finally {
        if (!disposed) timer = window.setTimeout(() => void check(), 1500);
      }
    };
    void check();
    return () => { disposed = true; window.clearTimeout(timer); };
  }, [refreshProjects, refreshConversations, reloadChat, selectConversation, setActiveTab]);

  useEffect(() => {
    void connectAgents(undefined, true).catch(() => {});
    const onFocus = () => {
      if (!agentUpdateInProgress.current && Date.now() - lastAgentScan.current > 4000) {
        void connectAgents(undefined, true).catch(() => {});
      }
    };
    window.addEventListener('focus', onFocus);
    return () => window.removeEventListener('focus', onFocus);
  }, [connectAgents]);

  useEffect(() => {
    void refreshProjects().catch(console.error);
  }, [refreshProjects]);

  useEffect(() => {
    document.documentElement.lang = locale;
    const title = translate(locale, 'title');
    document.title = title;
    (window as unknown as { runtime?: { WindowSetTitle?: (title: string) => void } }).runtime?.WindowSetTitle?.(title);
  }, [locale]);

  useEffect(() => {
    void refreshConversations().catch(console.error);
  }, [refreshConversations]);

  useEffect(() => {
    const getDefault = getAppBridge().GetDefaultACP;
    if (!getDefault) return;
    void getDefault().then((cfg) => {
      if (!cfg) return;
      setDefaultAcp(cfg);
      if (cfg.cliId && (cfg.model || cfg.effort)) {
        setPreferences((saved) => saved[cfg.cliId] ? saved : {
          ...saved,
          [cfg.cliId]: {
            model: cfg.model || undefined,
            modelName: cfg.model || undefined,
            effort: cfg.effort || undefined,
            effortName: cfg.effort || undefined,
          },
        });
      }
    }).catch(() => {});
  }, [setDefaultAcp, setPreferences]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'b') {
        e.preventDefault();
        toggleSidebar();
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'l') {
        e.preventDefault();
        toggleChatDrawer();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [toggleSidebar, toggleChatDrawer]);

  useEffect(() => {
    const rt = (window as unknown as {
      runtime?: { EventsOn?: (name: string, cb: (data: unknown) => void) => () => void };
    }).runtime;
    if (!rt?.EventsOn) return;

    const offTel = rt.EventsOn('kabin:telemetry', (d) =>
      applyTelemetry(d as TelemetrySnapshot),
    );
    const offStream = rt.EventsOn('kabin:stream', (d) =>
      appendStreamDelta(d as StreamDelta),
    );
    const offPerm = rt.EventsOn('kabin:permission', (d) =>
      enqueuePermission(d as PendingPermission),
    );
    const offTitle = rt.EventsOn('kabin:conversation-title', () => {
      void refreshConversations().catch(console.error);
    });
    return () => {
      offTel?.();
      offStream?.();
      offPerm?.();
      offTitle?.();
    };
  }, [applyTelemetry, appendStreamDelta, enqueuePermission, refreshConversations]);

  const handleAddProject = async () => {
    if (pickingProject) return;
    setPickingProject(true);
    setProjectError(null);
    try {
      const bridge = getAppBridge();
      if (!bridge.PinProject || (!bridge.SelectRepoDir && !bridge.SelectRepoDirForLanguage)) {
        throw new Error(t('desktopRepository'));
      }
      const dir = bridge.SelectRepoDirForLanguage
        ? await bridge.SelectRepoDirForLanguage(locale) : await bridge.SelectRepoDir?.();
      if (!dir) return;
      const project = await bridge.PinProject(dir);
      const unassigned = draftScope(null, null);
      setDrafts((saved) => {
        const entry = saved[unassigned];
        const target = draftScope(project.id, null);
        if ((!entry?.text && !entry?.attachments?.length) || saved[target]?.text || saved[target]?.attachments?.length) return saved;
        return { ...saved, [unassigned]: { text: '' }, [target]: entry };
      });
      await refreshProjects();
      selectProject(project.id);
      promptRef.current?.focus();
    } catch (err) {
      setProjectError(err instanceof Error ? err.message : String(err));
    } finally {
      setPickingProject(false);
    }
  };

  const [forceBrowser, setForceBrowser] = useState(false);

  const handleSendPrompt = useCallback(
    async (prompt: string, clarificationRunId?: string) => {
      const bridge = getAppBridge();
      const state = useKabinStore.getState();
      const language = useLanguage.getState().locale;
      const { projects, selectedProjectId, activeConversationId, composerMode, composerCliIds, composerPreset } =
        state;
      const currentScope = draftScope(selectedProjectId, activeConversationId);
      if (clarificationRunId && (currentScope !== scope || !activeConversationId || clarificationRunId !== state.activeRunId ||
          !clarificationAnswerStatuses.has(state.runStatus))) {
        throw new Error(translate(language, 'clarificationExpired'));
      }
      if (currentScope !== scope) return;
      if (agentUpdateInProgress.current) throw new Error(translate(language, 'agentUpdating'));
      const retry = !clarificationRunId && retryTurn && retryTurn.runId === state.activeRunId && draft.trim() === prompt
        ? retryTurn : undefined;
      if (sendingScopes.current.has(scope)) throw new Error(translate(language, 'promptSending'));
      const sentAttachments = clarificationRunId ? emptyAttachments : attachments;
      sendingScopes.current.add(scope);
      const proj = projects.find((p) => p.id === selectedProjectId);
      let res: SendPromptResult;
      try {
        if (!clarificationRunId && !retry && prompt && sentAttachments.length === 0) {
          const task = await bridge.DispatchBrowserPrompt?.(prompt, composerCliIds, forceBrowser, activeConversationId ?? '');
          if (task) {
            setBrowserTask(task);
            setDrafts((saved) => saved[scope]?.text.trim() === prompt ? { ...saved, [scope]: { text: '' } } : saved);
            const current = useKabinStore.getState();
            const follow = draftScope(current.selectedProjectId, current.activeConversationId) === scope;
            await refreshProjects().catch(console.error);
            await refreshConversations().catch(console.error);
            const next = useKabinStore.getState();
            const created = next.conversations.find((entry) => entry.id === task.conversationId);
            if (follow && created && next.activeConversationId === activeConversationId &&
                (!selectedProjectId || next.selectedProjectId === selectedProjectId)) selectConversation(created);
            return;
          }
        }
        if (!bridge.SendPrompt) throw new Error(translate(language, 'desktopPrompt'));
        const retryCLIs = retry?.replies.filter((reply) => reply.status !== 'Done').map((reply) => reply.cliId);
        const issue = composerAgentIssue(state, retryCLIs);
        if (issue) throw new Error(translate(language, issue));
        res = await bridge.SendPrompt({
          conversationId: activeConversationId ?? undefined,
          agentProfileId: activeConversationId && state.composerMode !== 'single' ? undefined : state.composerProfile?.id,
          retryRunId: retry?.runId,
          projectId: proj?.id ?? '',
          repoDir: proj?.repoDir ?? '',
          mode: composerMode,
          cliIds: composerCliIds,
          capabilityPreset: composerPreset,
          selections: Object.fromEntries(composerCliIds.filter((id) => preferences[id]).map((id) => [id, {
            model: preferences[id].model, effort: preferences[id].effort,
          }])),
          attachments: sentAttachments,
          prompt,
          locale: language,
        });
      } finally {
        sendingScopes.current.delete(scope);
      }
      const current = useKabinStore.getState();
      if (current.selectedProjectId === (proj?.id ?? null) && current.activeConversationId === activeConversationId) {
        setActiveTurn(res.conversationId, res.runId);
        setActiveTab('chat');
      }
      setDrafts((saved) => {
        const from = draftScope(proj?.id ?? null, activeConversationId);
        const to = draftScope(proj?.id ?? null, res.conversationId);
        const text = saved[from]?.text ?? '';
        const unsubmitted = !clarificationRunId && text.trim() === prompt ? '' : text;
        const accepted = { runId: res.runId, submitted: prompt, submittedAttachments: sentAttachments };
        const remaining = !clarificationRunId && saved[from]?.attachments === sentAttachments ? undefined : saved[from]?.attachments;
        if (from === to) return { ...saved, [to]: { ...accepted, text: unsubmitted, attachments: remaining } };
        return { ...saved, [from]: { text: unsubmitted, attachments: remaining }, [to]: { ...saved[to], ...accepted, text: saved[to]?.text ?? '' } };
      });
      void refreshConversations().catch(console.error);
    },
    [attachments, draft, preferences, retryTurn, scope, setActiveTab, setActiveTurn, setDrafts, refreshProjects, refreshConversations, selectConversation],
  );

  const handleRespondPermission = useCallback(
    async (reqId: string, decision: PermissionDecision) => {
      const respond = getAppBridge().RespondPermission;
      if (!respond) throw new Error('Permission controls are unavailable');
      await respond(reqId, decision);
      resolvePermissionLocally(reqId, decision);
    },
    [resolvePermissionLocally],
  );

  const handleFetchAudit = useCallback(async (runId: string, cursor: number, limit: number) => {
    const fn = getAppBridge().GetRunAudit;
    if (!fn) return { events: [], nextCursor: 0, hasMore: false };
    return fn(runId, cursor, limit);
  }, []);

  const handleListDiffs = useCallback(async (runId: string, agentId: string, after: number) => {
    const list = getAppBridge().ListRunDiffs;
    if (!list) throw new Error('Saved changes are unavailable');
    return list(runId, agentId, after);
  }, []);

  const handleFetchDiff = useCallback(async (runId: string, diffId: number) => {
    const get = getAppBridge().GetRunDiff;
    if (!get) throw new Error('Saved patch is unavailable');
    return get(runId, diffId);
  }, []);

  const inspectRun = (id: string, tab: 'pipeline' | 'audit', agent?: string, view?: 'activity' | 'changes') => {
    if (tab === 'pipeline') setPipelineMode('coding');
    setInspection({ conversationId: activeConversationId, runId: id, auditAgent: agent ?? null, auditView: view });
    setActiveTab(tab);
  };

  const focusPermission = (request: PendingPermission) => {
    setPermissionRequest({ id: request.id, conversationId: activeConversationId });
    requestAnimationFrame(() => document.getElementById('kabin-permission-banner')?.focus());
  };

  const handleApplyDiff = useCallback(async (runId: string, agentId: string) => {
    await getAppBridge().ApplyWorkerDiff?.(runId, agentId);
  }, []);

  const handleApplyConversation = useCallback(async () => {
    if (!activeConversationId) return;
    await getAppBridge().ApplyConversation?.(activeConversationId);
    await refreshConversations();
  }, [activeConversationId, refreshConversations]);

  const contentScreen = activeTab === 'agents' || activeTab === 'preview' || (activeTab === 'pipeline' && pipelineMode === 'content');
  const showRightDrawer = chatDrawerOpen && activeTab !== 'audit' && !contentScreen;
  const awaitingClarification = Boolean(lastTurn && lastTurn.runId === activeRunId && conversation?.canContinue !== false &&
    clarificationAnswerStatuses.has(runStatus) && lastTurn.replies.some((reply) => reply.clarification));
  const statusKey = awaitingClarification ? 'awaitingClarification' : runStatusText[runStatus];
  const friendlyStatus = statusKey ? t(statusKey) : runStatus;
  const openAgents = (profile?: OfficeAgentProfile) => {
    setEditableProfile(profile);
    setActiveTab('agents');
  };
  const chatWithProfile = (profile: AgentProfile) => {
    startNewConversation();
    useKabinStore.getState().chooseComposerProfile(profile);
    setActiveTab('chat');
    requestAnimationFrame(() => promptRef.current?.focus());
  };
  const updateAgent = async (id: string) => {
    const update = getAppBridge().UpdateAgent;
    if (agentUpdateInProgress.current || !update) {
      throw new Error(t('agentUpdateFailed'));
    }
    agentUpdateInProgress.current = true;
    setUpdatingAgent(id);
    try {
      await update(id);
    } finally {
      await refreshCLIs().catch(() => {});
      agentUpdateInProgress.current = false;
      setUpdatingAgent(null);
    }
  };
  const startFresh = (projectId?: string | null) => {
    startNewConversation(projectId);
    setActiveTab('chat');
    requestAnimationFrame(() => promptRef.current?.focus());
  };

  const handleDeleteConversation = useCallback(async (convId: string) => {
    if (!window.confirm(translate(locale, 'confirmDeleteConversation'))) return;
    await getAppBridge().DeleteConversation?.(convId);
    const state = useKabinStore.getState();
    if (state.activeConversationId === convId) {
      startNewConversation(state.selectedProjectId);
    }
    await refreshConversations();
  }, [locale, refreshConversations, startNewConversation]);

  const handleClearAllChats = useCallback(async () => {
    if (!window.confirm(translate(locale, 'confirmClearAllChats'))) return;
    await getAppBridge().ClearAllChats?.();
    startNewConversation(useKabinStore.getState().selectedProjectId);
    await refreshConversations();
  }, [locale, refreshConversations, startNewConversation]);

  const handleSetDefaultACP = useCallback(async (cfg: DefaultACPConfig) => {
    await getAppBridge().SetDefaultACP?.(cfg);
    setDefaultAcp(cfg);
  }, [setDefaultAcp]);

  return (
    <div className="app-shell">
      <Sidebar onAddProject={() => void handleAddProject()} onOpenCLIs={() => openAgents()}
        pickingProject={pickingProject} onNewConversation={startFresh}
        onDeleteConversation={(convId) => void handleDeleteConversation(convId)}
        onClearAllChats={() => void handleClearAllChats()} />

      <div className="workspace-shell">
        <header className="workspace-header">
          <nav className="workspace-nav" aria-label={t('workspaceViews')}>
            {workspaceViews.map(({ id, label, icon }) => (
              <button
                key={id}
                type="button"
                aria-label={t(label)}
                aria-current={activeTab === id ? 'page' : undefined}
                onClick={() => setActiveTab(id)}
              >
                <Icon name={icon} /><span>{t(label)}</span>
              </button>
            ))}
          </nav>

          <div className="workspace-actions">
            {!contentScreen && <span className="run-status" role="status" data-status={awaitingClarification ? 'AwaitingClarification' : runStatus}>
              <i />{friendlyStatus}
            </span>}
            {activeTab !== 'audit' && !contentScreen && (
              <button
                type="button" ref={activityTrigger} onClick={toggleChatDrawer}
                className="activity-toggle" aria-label={t('activity')} aria-expanded={showRightDrawer}
                aria-controls={showRightDrawer ? 'activity-drawer' : undefined} title={t('toggleActivity')}
              >
                <Icon name="activity" /><span>{t('activity')}</span>
              </button>
            )}
          </div>
        </header>

        <PermissionBanner requestId={permissionRequest?.conversationId === activeConversationId ? permissionRequest.id : undefined}
          onRespond={handleRespondPermission}
          onInspect={(request) => inspectRun(request.runId, 'audit', request.agentId, 'activity')} />

        <div className="workspace-body">
          <main className="workspace-main" aria-label={t('workspace')}>
            {activeTab === 'chat' && <ConversationView
              conversation={conversation} hasConversation={activeConversationId !== null} clis={clis}
              recent={chat.recent} archive={chat.archive} failure={chat.failure}
              nextBefore={chat.nextBefore} loadOlder={chat.loadOlder} reload={chat.reload}
              fetchPreviews={fetchChatAttachmentPreviews}
              fetchGeneratedFile={fetchGeneratedFile}
              onAnswerClarification={awaitingClarification ? (runId, question, answer) =>
                handleSendPrompt(t('clarificationPrompt', { question, answer }), runId) : undefined}
              onManageAgents={() => openAgents()}
              onInspectRun={(id) => inspectRun(id, 'pipeline')}
              onPermission={focusPermission}
              revealRunId={revealChatRun}
              onRunRevealed={() => setRevealChatRun(undefined)}
            />}
            {activeTab === 'office3d' && (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('loadingOffice')}</div>}>
                <OfficeScene key={selectedProjectId ?? ''} members={profiles.items?.filter((item) => item.assigned) ?? []}
                  onManage={openAgents} onChat={currentProject ? chatWithProfile : undefined} onDraft={(prompt) => {
                  setDraft(prompt);
                  promptRef.current?.focus();
                }} />
              </Suspense>
            )}
            {activeTab === 'pipeline' && (
              <div className="pipeline-workspace">
                <div className="audit-switches pipeline-switch" role="group" aria-label={t('pipeline')}>
                  <button type="button" aria-pressed={pipelineMode === 'coding'} onClick={() => setPipelineMode('coding')}>
                    <Icon name="code" />{t('demoCoding')}
                  </button>
                  <button type="button" aria-pressed={pipelineMode === 'content'} onClick={() => setPipelineMode('content')}>
                    <Icon name="listChecks" />{t('demoMode')}
                  </button>
                </div>
                <div className="pipeline-surface">
                  <Suspense fallback={<div className="workspace-loading" role="status">{t('pipeline')}</div>}>
                    {pipelineMode === 'content' ? (
                      <ContentPipeline demo={contentDemo} onPreview={() => setActiveTab('preview')} />
                    ) : (
                      <PipelineView run={shownRun} runs={Array.from(turnsByRun.values()).sort((a, b) =>
                        (b.startedAt ?? 0) - (a.startedAt ?? 0))} selectedRunId={inspected?.runId ?? ''}
                        clis={clis} permissions={pendingPermissions}
                        onSelectRun={(id) => setInspection(id ? { runId: id, conversationId: activeConversationId } : undefined)}
                        onOpenChat={() => {
                          setRevealChatRun(historicalTurn?.runId);
                          setActiveTab('chat');
                          if (!historicalTurn) requestAnimationFrame(() => promptRef.current?.focus());
                        }}
                        onStop={shownRun && runId === activeRunId && ['Snapshotting', 'FanOut', 'WaitingWorkers', 'OverlapCheck'].includes(shownRun.status)
                          ? async () => { await getAppBridge().CancelRun?.(shownRun.id); } : undefined}
                        onPermission={focusPermission} onReview={(id, agent) => inspectRun(id, 'audit', agent, 'changes')} />
                    )}
                  </Suspense>
                </div>
              </div>
            )}
            {activeTab === 'preview' && (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('preview')}</div>}>
                <ContentPreview demo={contentDemo} onPipeline={() => { setPipelineMode('content'); setActiveTab('pipeline'); }} />
              </Suspense>
            )}
            {activeTab === 'agents' && (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('profileLoading')}</div>}>
                <AgentProfilesView key={selectedProjectId ?? ''} agents={profiles}
                  initial={profiles.items?.find((item) => item.profile.id === editableProfile?.profile.id)}
                  roomName={currentProject?.name} clis={clis} canChat={Boolean(currentProject)}
                  onConnections={() => setCliModalOpen(true)} onOffice={() => setActiveTab('office3d')} onChat={chatWithProfile} />
              </Suspense>
            )}
            {activeTab === 'audit' && (
              <AuditDashboard
                key={`${runId ?? ''}:${auditAgent ?? ''}:${inspected?.auditView ?? ''}`}
                runId={runId} agentId={auditAgent} overlaps={overlaps ?? []} status={shownRun?.status}
                historical={Boolean(historicalTurn && (runId !== activeRunId || !snapshot))}
                initialView={inspected?.auditView ?? 'activity'}
                canApply={Boolean(snapshot && runId === activeRunId && snapshot.runStatus === 'ReadyForApply' &&
                  auditAgent && snapshot.agents[auditAgent]?.diffCount > 0)}
                onFetchAudit={handleFetchAudit}
                onApplyDiff={handleApplyDiff}
                onListDiffs={handleListDiffs}
                onFetchDiff={handleFetchDiff}
              />
            )}
          </main>

          {showRightDrawer && <ChatPanel onClose={() => {
            toggleChatDrawer();
            activityTrigger.current?.focus();
          }} />}
        </div>

        <PromptComposer
          key={scope}
          hidden={activeTab === 'pipeline' || activeTab === 'preview' || activeTab === 'agents'}
          browserTask={browserTask?.running ? browserTask : null}
          canRouteBrowser={Boolean(getAppBridge().DispatchBrowserPrompt)}
          forceBrowser={forceBrowser}
          onToggleForceBrowser={() => setForceBrowser((prev) => !prev)}
          onShowBrowserPermission={async (id) => { await getAppBridge().ShowBrowserPermission?.(id); }}
          onResolveBrowserPermission={async (id, decision) => { await getAppBridge().ResolveBrowserPermission?.(id, decision); }}
          draft={draft}
          setDraft={setDraft}
          attachments={attachments}
          setAttachments={setAttachments}
          preferences={preferences}
          onPreference={(id, choice) => setPreferences((saved) => ({ ...saved, [id]: choice }))}
          fetchPromptOptions={fetchPromptOptions}
          defaultAcp={defaultAcp}
          onSetDefault={handleSetDefaultACP}
          inputRef={promptRef}
          onSend={handleSendPrompt}
          onCancel={async () => {
            if (browserTask?.running) await getAppBridge().StopBrowserTask?.(browserTask.id);
            else if (activeRunId) await getAppBridge().CancelRun?.(activeRunId);
          }}
          onApply={handleApplyConversation}
          allowApply={Boolean(lastTurn && lastTurn.runId === activeRunId && lastTurn.status !== 'WaitingWorkers' && !awaitingClarification)}
          onSelectProject={() => void handleAddProject()}
          onManageAgents={() => openAgents()}
          onStartFresh={startFresh}
          pickingProject={pickingProject}
          projectError={projectError}
          historyLoading={activeConversationId !== null && !chat.recent && !chat.failure}
          connectingAgents={Object.values(agentSetup).some((agent) => agent.pending)}
          updatingAgent={updatingAgent !== null}
          retryTurn={retryTurn}
          onRefreshAgents={async () => { await refreshCLIs(); }}
        />
      </div>

      <CliSetupModal
        open={cliModalOpen}
        onClose={() => setCliModalOpen(false)}
        setup={agentSetup}
        onConnect={connectAgents}
        onUpdate={updateAgent}
        updatingAgent={updatingAgent}
        onUseAgent={(id) => {
          const state = useKabinStore.getState();
          if (state.activeConversationId || state.composerMode !== 'single') startNewConversation();
          useKabinStore.getState().toggleComposerCli(id);
          setActiveTab('chat');
          setCliModalOpen(false);
          requestAnimationFrame(() => promptRef.current?.focus());
        }}
      />
    </div>
  );
}

export default App;
