import { ScreenAI } from './features/chat/ScreenAI';
import type { computeruse, main } from '../wailsjs/go/models';
import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react';
import { ComputerSettings } from './features/computer-use/ComputerSettings';
import { CliSetupModal } from './components/CliSetupModal';
import { DeleteChatDialog, type DeleteTarget } from './components/DeleteChatDialog';
import { Icon, type IconName } from './components/Icon';
import { PermissionBanner } from './components/PermissionBanner';
import { PromptComposer } from './components/PromptComposer';
import { Appearance } from './components/Appearance';
import { PromptStarters } from './features/chat/Welcome';
import { Sidebar } from './components/Sidebar';
import { ChatPanel } from './features/chat/ChatPanel';
import { ConversationView } from './features/chat/ConversationView';
import { useChatHistory, useDrafts, usePromptPreferences } from './features/chat/useChat';
import { useAgentProfiles, type AgentProfilesBridge } from './features/agents/useAgentProfiles';
import { composerAgentIssue, useKabinStore, type ActiveTab } from './stores/useKabinStore';
import { runStatusText, translate, useLanguage, useText, type Locale, type Message } from './i18n';
import type {
  AgentProfile,
  AttachmentPreview,
  BrowserTask,
  DefaultACPConfig,
  AgentStatus,
  AgentPromptOptions,
  ChatPage,
  CLIStatus,
  ConversationRecord,
  OfficeAgentProfile,
  PendingPermission,
  PermissionDecision,
  ProjectRecord,
  PromptAttachment,
  SendPromptReq,
  SendPromptResult,
  StreamDelta,
  STTConfig,
  TelemetrySnapshot,
} from './types/kabin';

interface WailsAppBridge extends AgentProfilesBridge {
  CaptureRegion?: () => Promise<string>;
  SetComputerPreference?: (key: string, value: boolean) => Promise<void>;
  SetupComputerChrome?: () => Promise<string>;
  OpenComputerPermission?: (kind: string) => Promise<void>;
  GetComputerUseReadiness?: () => Promise<main.ComputerReadiness>;
  ShowComputerMini?: () => Promise<void>;
  SetComputerUseEnabled?: (enabled: boolean) => Promise<void>;
  GetComputerTask?: (id: string) => Promise<computeruse.Snapshot | null>;
  StartComputerTask?: (req: computeruse.Request) => Promise<computeruse.Snapshot>;
  RouteComputerPrompt?: (req: computeruse.Request) => Promise<string>;
  PauseComputerTask?: (id: string) => Promise<void>;
  ResumeComputerTask?: (id: string, revision: number) => Promise<void>;
  StopComputerTask?: (id: string) => Promise<void>;
  ResolveComputerApproval?: (id: string, revision: number, token: string, allow: boolean) => Promise<void>;
  DiscoverCLIs?: () => Promise<CLIStatus[]>;
  InstallAdapter?: (id: string) => Promise<void>;
  UpdateAgent?: (id: string) => Promise<void>;
  CancelRun?: (runId: string) => Promise<void>;
  RespondPermission?: (reqId: string, decision: PermissionDecision) => Promise<void>;
  SelectRepoDir?: () => Promise<string>;
  SelectRepoDirForLanguage?: (locale: Locale) => Promise<string>;
  ListProjects?: () => Promise<ProjectRecord[]>;
  PinProject?: (repoDir: string) => Promise<ProjectRecord>;
  ListConversations?: (projectId: string) => Promise<ConversationRecord[]>;
  GetChatHistory?: (conversationId: string, before: number) => Promise<ChatPage>;
  GetChatAttachmentPreviews?: (runId: string) => Promise<AttachmentPreview[] | null>;
  GetChatGeneratedFilePreview?: (runId: string, agentId: string, id: number) => Promise<AttachmentPreview>;
  GetLatestBrowserChatUpdate?: () => Promise<{ id: number; conversationId: string; runId: string } | null>;
  GetSTTConfig?: () => Promise<STTConfig>;
  DispatchBrowserPrompt?: (prompt: string, preferredAgents: string[], forceBrowser: boolean, conversationId: string, autoApprove: boolean) => Promise<BrowserTask | null>;
  GetDefaultACP?: () => Promise<DefaultACPConfig | null>;
  SetDefaultACP?: (cfg: DefaultACPConfig) => Promise<void>;
  DeleteConversation?: (convId: string) => Promise<void>;
  RenameConversation?: (convId: string, title: string) => Promise<void>;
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
const workspaceViews: { id: ActiveTab; label: Message; icon: IconName }[] = [
  { id: 'chat', label: 'chat', icon: 'message' },
  { id: 'office3d', label: 'office', icon: 'cube' },
];

const chatSelectionKey = 'kabin.chat.lastSelection';
const browserUpdateKey = 'kabin.chat.lastBrowserImport';
// Some desktop webviews expose getRandomValues but omit randomUUID on custom URL schemes.
const computerRequestId = () => typeof crypto.randomUUID === 'function'
  ? crypto.randomUUID()
  : Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join('');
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
  const chatDrawerOpen = useKabinStore((s) => s.chatDrawerOpen);
  const runStatus = useKabinStore((s) => s.runStatus);
  const activeRunId = useKabinStore((s) => s.activeRunId);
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
  const [welcomeIndex, setWelcomeIndex] = useState(0);
  const [deleteTarget, setDeleteTarget] = useState<DeleteTarget | null>(null);
  const [permissionRequest, setPermissionRequest] = useState<{ id: string; conversationId: string | null }>();
  const [computer, setComputer] = useState<computeruse.Snapshot | null>(null);
  const [computerSettings, setComputerSettings] = useState(false);
  const [desktopError, setDesktopError] = useState('');
  const desktopRevision = useRef(0);
  const refreshDesktop = useCallback(async () => {
    const seq = ++desktopRevision.current;
    try {
      const value = await getAppBridge().GetComputerUseReadiness!();
      if (seq === desktopRevision.current) {
        setDesktop(value);
        setDesktopError('');
      }
      return value;
    } catch (error) {
      if (seq === desktopRevision.current) setDesktopError(String(error));
      throw error;
    }
  }, []);
  const [desktop, setDesktop] = useState<main.ComputerReadiness | null>(null);
  const composerTool = useKabinStore((s) => s.composerTool);
  const setComposerTool = useKabinStore((s) => s.setComposerTool);
  const explicit = composerTool === 'computer' && !selectedProjectId;
  const forceBrowser = composerTool === 'browser';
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
  const runningBrowserChat = browserTask?.running && browserTask.conversationId === activeConversationId;
  const chat = useChatHistory(activeConversationId, activeRunId, runStatus === 'WaitingWorkers' || !!runningBrowserChat || !!computer?.running, fetchChat);
  const reloadChat = chat.reload;
  const lastTurn = chat.recent?.turns[0];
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
          if (sendingScopes.current.has(draftScope(state.selectedProjectId, state.activeConversationId))) return;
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
    const offMini = rt.EventsOn('kabin:mini-open', (id) => {
      if (typeof id !== 'string') return;
      if (!id) {
        setComputerSettings(true);
        void refreshDesktop().catch(console.warn);
        return;
      }
      setComputerSettings(false);
      void refreshConversations().then(() => {
        const target = useKabinStore.getState().conversations.find(c => c.id === id);
        if (target) {
          selectConversation(target, 'send');
          reloadChat();
        }
      }).catch(console.error);
    });
    const offTitle = rt.EventsOn('kabin:conversation-title', () => {
      void refreshConversations().catch(console.error);
    });
    return () => {
      offTel?.();
      offStream?.();
      offPerm?.();
      offTitle?.();
      offMini?.();
    };
  }, [applyTelemetry, appendStreamDelta, enqueuePermission, refreshConversations, refreshDesktop, reloadChat, selectConversation]);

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

  useEffect(() => {
    let alive = true;
    const api = getAppBridge();
    if (!api.GetComputerTask) return;
    const refresh = async () => {
      const v = await api.GetComputerTask!('');
      if (alive) setComputer(old => old?.runId === v?.runId && (old?.revision ?? 0) >= (v?.revision ?? 0) ? old : v);
    };
    const readiness = () => void refreshDesktop().catch(() => {});
    const poll = computerSettings ? window.setInterval(readiness, 2200) : undefined;
    readiness();
    window.addEventListener('focus', readiness);
    void refresh().catch(console.warn);
    const timer = window.setInterval(() => void refresh().catch(console.warn), computer?.running ? 220 : 1600);
    return () => {
      alive = false;
      window.clearInterval(timer);
      window.clearInterval(poll);
      window.removeEventListener('focus', readiness);
    };
  }, [computer?.running, computerSettings, refreshDesktop]);

  useEffect(() => {
    if (computer && !computer.running && computer.conversationId === activeConversationId) reloadChat();
  }, [computer, activeConversationId, reloadChat]);

  const configureComputer = async (key: string, value: boolean) => {
    const api = getAppBridge();
    if (key === 'enabled') {
      await api.SetComputerUseEnabled!(value);
      setComposerTool(value && !desktop?.mini && !selectedProjectId ? 'computer' : 'auto');
    } else {
      await api.SetComputerPreference!(key, value);
    }
    return refreshDesktop();
  };
  const showMini = async () => {
    await getAppBridge().ShowComputerMini!();
    setComputerSettings(false);
  };
  const toggleComputer = async () => {
    const next = await configureComputer('enabled', !desktop?.enabled);
    if (next.enabled && !next.available) setComputerSettings(true);
  };
  const handleComputer = async (action: string) => {
    if (!computer) return;
    const api = getAppBridge();
    const { runId, revision, approval } = computer;
    if (action === 'stop') await api.StopComputerTask?.(runId);
    if (action === 'pause') await api.PauseComputerTask?.(runId);
    if (action === 'resume') await api.ResumeComputerTask?.(runId, revision);
    if (approval && computer.conversationId === activeConversationId && computer.preview && (action === 'allow' || action === 'deny')) {
      await api.ResolveComputerApproval?.(runId, revision, approval, action === 'allow');
    }
    setComputer(await api.GetComputerTask!(''));
  };
  const submission = useRef<computeruse.Request | null>(null);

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
        if (!activeConversationId?.startsWith('conv-screen-') && !clarificationRunId && !retry && explicit && desktop?.enabled && prompt) {
          if (sentAttachments.length || proj) throw new Error(language === 'vi'
            ? 'Dùng Computer Use trong Chat không có dự án và tệp đính kèm.' : 'Use Computer Use in General Chat without attachments.');
          const agent = composerCliIds.length === 1 ? composerCliIds[0] : '';
          const previous = submission.current;
          const req = previous?.prompt === prompt && previous.conversationId === (activeConversationId ?? '') ? previous : {
            prompt, agent, generation: (await bridge.GetComputerUseReadiness!()).generation, explicit,
            conversationId: activeConversationId ?? '', id: computerRequestId(), locale: language,
            model: preferences[agent]?.model ?? '', effort: preferences[agent]?.effort ?? '',
          };
          if (previous === req || await bridge.RouteComputerPrompt!(req) !== 'existing') {
            submission.current = req;
            let task;
            try { task = await bridge.StartComputerTask!(req); }
            catch (err) {
              if (typeof err === 'string') submission.current = null;
              throw err;
            }
            submission.current = null;
            setComputer(task);
            setDrafts(saved => saved[scope]?.text.trim() === prompt ? { ...saved, [scope]: { text: '' } } : saved);
            await refreshConversations().catch(console.warn);
            const next = useKabinStore.getState();
            const target = next.conversations.find(c => c.id === task.conversationId);
            if (target && draftScope(next.selectedProjectId, next.activeConversationId) === scope) selectConversation(target, 'send');
            return;
          }
        }
        if (!activeConversationId?.startsWith('conv-screen-') && !clarificationRunId && !retry && prompt && sentAttachments.length === 0) {
          const task = await bridge.DispatchBrowserPrompt?.(
            prompt,
            composerCliIds,
            forceBrowser,
            activeConversationId ?? '',
            composerPreset === 'worktree_edits' || composerPreset === 'full_access',
          );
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
                (!selectedProjectId || next.selectedProjectId === selectedProjectId)) selectConversation(created, 'send');
            return;
          }
        }
        if (!bridge.SendPrompt) throw new Error(translate(language, 'desktopPrompt'));
        const retryCLIs = retry?.replies.filter((reply) => reply.status !== 'Done').map((reply) => reply.cliId);
        const issue = composerAgentIssue(state, retryCLIs);
        if (issue) throw new Error(translate(language, issue));
        res = await bridge.SendPrompt({
          conversationId: activeConversationId ?? undefined,
          agentProfileId: activeConversationId?.startsWith('conv-screen-') || activeConversationId && state.composerMode !== 'single' ? undefined : state.composerProfile?.id,
          retryRunId: retry?.runId,
          projectId: proj?.id ?? '',
          repoDir: proj?.repoDir ?? '',
          mode: composerMode,
          cliIds: composerCliIds,
          capabilityPreset: composerPreset === 'full_access' ? 'worktree_edits' : composerPreset,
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
    [desktop, explicit, forceBrowser, attachments, draft, preferences, retryTurn, scope, setActiveTab, setActiveTurn, setDrafts, refreshProjects, refreshConversations, selectConversation],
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

  const focusPermission = (request: PendingPermission) => {
    setPermissionRequest({ id: request.id, conversationId: activeConversationId });
    requestAnimationFrame(() => document.getElementById('kabin-permission-banner')?.focus());
  };

  const handleApplyConversation = useCallback(async () => {
    if (!activeConversationId) return;
    await getAppBridge().ApplyConversation?.(activeConversationId);
    await refreshConversations();
  }, [activeConversationId, refreshConversations]);

  const agentsOpen = activeTab === 'agents';
  const showRightDrawer = chatDrawerOpen && !agentsOpen;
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
    setWelcomeIndex(index => index + 1);
    startNewConversation(projectId);
    setActiveTab('chat');
    requestAnimationFrame(() => promptRef.current?.focus());
  };

  const deleteChats = async (target: DeleteTarget) => {
    const bridge = getAppBridge();
    if (target.kind === 'all') {
      if (!bridge.ClearAllChats) throw new Error('ClearAllChats unavailable');
      await bridge.ClearAllChats();
    } else {
      if (!bridge.DeleteConversation) throw new Error('DeleteConversation unavailable');
      await bridge.DeleteConversation(target.chat.id);
    }
    const state = useKabinStore.getState();
    if (target.kind === 'all' || state.activeConversationId === target.chat.id) {
      startNewConversation(state.selectedProjectId);
    }
    // A failed list refresh must not prompt the user to repeat a completed deletion.
    setConversations(target.kind === 'all' ? [] : state.conversations.filter(chat => chat.id !== target.chat.id));
    setDeleteTarget(null);
    void refreshConversations().catch(() => {});
  };

  const handleSetDefaultACP = useCallback(async (cfg: DefaultACPConfig) => {
    await getAppBridge().SetDefaultACP?.(cfg);
    setDefaultAcp(cfg);
  }, [setDefaultAcp]);

  const welcome = activeTab === 'chat' && !activeConversationId && !browserTask?.running && !showRightDrawer;
  return (
    <div className="app-shell">
      <Sidebar onAddProject={() => void handleAddProject()} onOpenCLIs={() => openAgents()}
        onComputerSettings={() => setComputerSettings(true)}
        pickingProject={pickingProject} onNewConversation={startFresh}
        onRequestDelete={setDeleteTarget} />
      {computerSettings && <ComputerSettings desktop={desktop} vi={locale === 'vi'} error={desktopError}
        onClose={() => setComputerSettings(false)} refresh={refreshDesktop} configure={configureComputer} showMini={showMini}
        permission={kind => getAppBridge().OpenComputerPermission!(kind)}
        setupChrome={() => getAppBridge().SetupComputerChrome!()} />}
      {deleteTarget && <DeleteChatDialog target={deleteTarget} onCancel={() => setDeleteTarget(null)}
        onConfirm={deleteChats} />}

      <div className="workspace-shell" data-view={activeTab} data-welcome={welcome}>
        {activeTab === 'chat' && <div className="sky" aria-hidden="true">
          {welcome && <><i /><i /><i /><i /><i /><i /></>}
        </div>}
        <header className="workspace-header">
          <nav className="workspace-nav" aria-label={t('workspaceViews')}>
            {workspaceViews.map(({ id, label, icon }) => (
              <button
                key={id}
                type="button"
                aria-label={t(label)} title={t(label)}
                aria-current={activeTab === id ? 'page' : undefined}
                onClick={() => setActiveTab(id)}
              >
                <Icon name={icon} /><span>{t(label)}</span>
              </button>
            ))}
          </nav>

          <div className="workspace-actions">
            <ScreenAI vi={locale==='vi'} preferences={preferences} refresh={refreshConversations} reloadChat={reloadChat} />
            <Appearance />
            {!agentsOpen && <span className="run-status" role="status" data-status={awaitingClarification ? 'AwaitingClarification' : runStatus}>
              <i />{friendlyStatus}
            </span>}
            {!agentsOpen && (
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
          onInspect={({ agentId }) => {
            if (agentsOpen) setActiveTab('chat');
            useKabinStore.getState().setSelectedAgentId(agentId);
            if (!chatDrawerOpen) toggleChatDrawer();
          }} />

        <div className="workspace-body">
          <main className="workspace-main" aria-label={t('workspace')}>
            {activeTab === 'chat' && <ConversationView
              welcomeIndex={welcomeIndex}
              conversation={conversation} hasConversation={activeConversationId !== null} clis={clis}
              recent={chat.recent} archive={chat.archive} failure={chat.failure}
              nextBefore={chat.nextBefore} loadOlder={chat.loadOlder} reload={chat.reload}
              fetchPreviews={fetchChatAttachmentPreviews}
              fetchGeneratedFile={fetchGeneratedFile}
              onAnswerClarification={awaitingClarification ? (runId, question, answer) =>
                handleSendPrompt(t('clarificationPrompt', { question, answer }), runId) : undefined}
              onEditPrompt={(prompt) => {
                setDraft(prompt);
                promptRef.current?.focus();
              }}
              onManageAgents={() => openAgents()}
              onPermission={focusPermission}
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
            {activeTab === 'agents' && (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('profileLoading')}</div>}>
                <AgentProfilesView key={selectedProjectId ?? ''} agents={profiles}
                  initial={profiles.items?.find((item) => item.profile.id === editableProfile?.profile.id)}
                  roomName={currentProject?.name} clis={clis} canChat={Boolean(currentProject)}
                  onConnections={() => setCliModalOpen(true)} onOffice={() => setActiveTab('office3d')} onChat={chatWithProfile} />
              </Suspense>
            )}
          </main>

          {showRightDrawer && <ChatPanel onClose={() => {
            toggleChatDrawer();
            activityTrigger.current?.focus();
          }} />}
        </div>

        <PromptComposer
          key={scope}
          captureRegion={getAppBridge().CaptureRegion}
          onScreenDraft={(image, instruction) => {
            setComposerTool('auto');
            const text = [draft, instruction].filter(Boolean).join('\n');
            setDrafts(saved => ({ ...saved, [scope]: { text, attachments: [...attachments, image] } }));
          }}
          hidden={agentsOpen}
          browserTask={browserTask?.running ? browserTask : null}
          canRouteBrowser={Boolean(getAppBridge().DispatchBrowserPrompt)}
          onGetSTTConfig={getAppBridge().GetSTTConfig ? () => getAppBridge().GetSTTConfig!() : undefined}
          computer={computer?.running ? computer : null}
          desktop={desktop}
          vi={locale === 'vi'}
          explicit={explicit}
          onComputer={handleComputer}
          onToggleComputer={toggleComputer}
          onComputerSettings={() => setComputerSettings(true)}
          onExplicit={() => {
            if (!desktop?.mini) return setComposerTool(explicit ? 'auto' : 'computer');
            void showMini().catch(error => {
              setDesktopError(String(error));
              setComputerSettings(true);
            });
          }}
          forceBrowser={forceBrowser}
          onToggleForceBrowser={() => setComposerTool(forceBrowser ? 'auto' : 'browser')}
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
            if (computer?.running) await handleComputer('stop');
            else if (browserTask?.running) await getAppBridge().StopBrowserTask?.(browserTask.id);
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
        {welcome && <div className="welcome-bottom">
          {!draft && !attachments.length && <PromptStarters key={welcomeIndex} session={welcomeIndex} choose={(text) => {
            if (promptRef.current?.readOnly) return;
            setDraft(text);
            requestAnimationFrame(() => {
              promptRef.current?.focus();
              promptRef.current?.setSelectionRange(text.length, text.length);
            });
          }} />}
        </div>}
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
