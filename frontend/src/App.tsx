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
import { PipelineView } from './features/workflow/PipelineView';
import { composerAgentIssue, useKabinStore, type ActiveTab } from './stores/useKabinStore';
import { runStatusText, translate, useLanguage, useText, type Locale, type Message } from './i18n';
import type {
  AuditPage,
  AttachmentPreview,
  AgentStatus,
  AgentPromptOptions,
  ChatPage,
  CLIStatus,
  ConversationRecord,
  PendingPermission,
  PermissionDecision,
  ProjectRecord,
  PromptAttachment,
  SendPromptReq,
  SendPromptResult,
  StreamDelta,
  TelemetrySnapshot,
} from './types/kabin';

interface WailsAppBridge {
  DiscoverCLIs?: () => Promise<CLIStatus[]>;
  InstallAdapter?: (id: string) => Promise<void>;
  UpdateAgent?: (id: string) => Promise<void>;
  CancelRun?: (runId: string) => Promise<void>;
  RespondPermission?: (reqId: string, decision: PermissionDecision) => Promise<void>;
  GetRunAudit?: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  ApplyWorkerDiff?: (runId: string, agentId: string) => Promise<void>;
  SelectRepoDir?: () => Promise<string>;
  SelectRepoDirForLanguage?: (locale: Locale) => Promise<string>;
  ListProjects?: () => Promise<ProjectRecord[]>;
  PinProject?: (repoDir: string) => Promise<ProjectRecord>;
  ListConversations?: (projectId: string) => Promise<ConversationRecord[]>;
  GetChatHistory?: (conversationId: string, before: number) => Promise<ChatPage>;
  GetChatAttachmentPreviews?: (runId: string) => Promise<AttachmentPreview[] | null>;
  SendPrompt?: (req: SendPromptReq) => Promise<SendPromptResult>;
  GetAgentPromptOptions?: (cliId: string, model: string) => Promise<AgentPromptOptions>;
  ApplyConversation?: (convId: string) => Promise<void>;
}

const getAppBridge = (): WailsAppBridge =>
  ((window as unknown as { go?: { main?: { App?: WailsAppBridge } } }).go?.main?.App) ?? {};

const OfficeScene = lazy(() =>
  import('./features/office3d/OfficeScene').then((module) => ({ default: module.OfficeScene })),
);

const workspaceViews: { id: ActiveTab; label: Message; icon: IconName }[] = [
  { id: 'chat', label: 'chat', icon: 'message' },
  { id: 'office3d', label: 'office', icon: 'cube' },
  { id: 'pipeline', label: 'pipeline', icon: 'branch' },
  { id: 'audit', label: 'audit', icon: 'audit' },
];

const chatSelectionKey = 'kabin.chat.lastSelection';
const draftScope = (projectId: string | null, conversationId: string | null) =>
  `${projectId ?? 'no-project'}/${conversationId ?? 'new'}`;

const fetchChat = async (id: string, before: number) => {
  const fetch = getAppBridge().GetChatHistory;
  if (!fetch) throw new Error('Chat history is unavailable');
  return fetch(id, before);
};

const fetchChatAttachmentPreviews = async (runId: string) =>
  await getAppBridge().GetChatAttachmentPreviews?.(runId) ?? [];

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
  const setAgentScan = useKabinStore((s) => s.setAgentScan);
  const setActiveTurn = useKabinStore((s) => s.setActiveTurn);
  const applyTelemetry = useKabinStore((s) => s.applyTelemetry);
  const appendStreamDelta = useKabinStore((s) => s.appendStreamDelta);
  const enqueuePermission = useKabinStore((s) => s.enqueuePermission);
  const resolvePermissionLocally = useKabinStore((s) => s.resolvePermissionLocally);

  const [cliModalOpen, setCliModalOpen] = useState(false);
  const [agentSetup, setAgentSetup] = useState<Record<string, { pending?: boolean; error?: string }>>({});
  const [updatingAgent, setUpdatingAgent] = useState<string | null>(null);
  const [drafts, setDrafts] = useDrafts();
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
  }, [activeConversationId, entry?.runId, lastTurn, scope, setDrafts]);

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
        const previous = conversations.find((conv) => conv.id === saved.conversationId && conv.projectId === saved.projectId);
        if (previous && previous.projectId === state.selectedProjectId && !state.activeConversationId) selectConversation(previous);
      } catch { /* A malformed selection can be replaced by normal navigation. */ }
      setInitialSelectionLoaded(true);
    }
  }, [selectConversation, setConversations]);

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
    if (hasProjects) {
      void refreshConversations().catch(console.error);
    } else {
      setConversations([]);
    }
  }, [hasProjects, refreshConversations, setConversations]);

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

  const handleSendPrompt = useCallback(
    async (prompt: string, clarificationRunId?: string) => {
      const sendPrompt = getAppBridge().SendPrompt;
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
      const proj = projects.find((p) => p.id === selectedProjectId);
      if (!proj) throw new Error(translate(language, 'repositoryRequired'));
      if (!sendPrompt) throw new Error(translate(language, 'desktopPrompt'));
      if (agentUpdateInProgress.current) throw new Error(translate(language, 'agentUpdating'));
      const retry = !clarificationRunId && retryTurn && retryTurn.runId === state.activeRunId && draft.trim() === prompt
        ? retryTurn : undefined;
      const retryCLIs = retry?.replies.filter((reply) => reply.status !== 'Done').map((reply) => reply.cliId);
      const issue = composerAgentIssue(state, retryCLIs);
      if (issue) throw new Error(translate(language, issue));

      if (sendingScopes.current.has(scope)) throw new Error(translate(language, 'promptSending'));
      const sentAttachments = clarificationRunId ? emptyAttachments : attachments;
      sendingScopes.current.add(scope);
      let res: SendPromptResult;
      try {
        res = await sendPrompt({
          conversationId: activeConversationId ?? undefined,
          retryRunId: retry?.runId,
          projectId: proj.id,
          repoDir: proj.repoDir,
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
      if (current.selectedProjectId === proj.id && current.activeConversationId === activeConversationId) {
        setActiveTurn(res.conversationId, res.runId);
        setActiveTab('chat');
      }
      setDrafts((saved) => {
        const from = draftScope(proj.id, activeConversationId);
        const to = draftScope(proj.id, res.conversationId);
        const text = saved[from]?.text ?? '';
        const unsubmitted = !clarificationRunId && text.trim() === prompt ? '' : text;
        const accepted = { runId: res.runId, submitted: prompt, submittedAttachments: sentAttachments };
        const remaining = !clarificationRunId && saved[from]?.attachments === sentAttachments ? undefined : saved[from]?.attachments;
        if (from === to) return { ...saved, [to]: { ...accepted, text: unsubmitted, attachments: remaining } };
        return { ...saved, [from]: { text: unsubmitted, attachments: remaining }, [to]: { ...saved[to], ...accepted, text: saved[to]?.text ?? '' } };
      });
      void refreshConversations().catch(console.error);
    },
    [attachments, draft, preferences, retryTurn, scope, setActiveTab, setActiveTurn, setDrafts, refreshConversations],
  );

  const handleRespondPermission = useCallback(
    async (reqId: string, decision: PermissionDecision) => {
      await getAppBridge().RespondPermission?.(reqId, decision);
      resolvePermissionLocally(reqId, decision);
    },
    [resolvePermissionLocally],
  );

  const handleFetchAudit = useCallback(async (runId: string, cursor: number, limit: number) => {
    const fn = getAppBridge().GetRunAudit;
    if (!fn) return { events: [], nextCursor: 0, hasMore: false };
    return fn(runId, cursor, limit);
  }, []);

  const handleApplyDiff = useCallback(async (runId: string, agentId: string) => {
    await getAppBridge().ApplyWorkerDiff?.(runId, agentId);
  }, []);

  const handleApplyConversation = useCallback(async () => {
    if (!activeConversationId) return;
    await getAppBridge().ApplyConversation?.(activeConversationId);
    await refreshConversations();
  }, [activeConversationId, refreshConversations]);

  const showRightDrawer = chatDrawerOpen && activeTab !== 'audit';
  const awaitingClarification = Boolean(lastTurn && lastTurn.runId === activeRunId && conversation?.canContinue !== false &&
    clarificationAnswerStatuses.has(runStatus) && lastTurn.replies.some((reply) => reply.clarification));
  const statusKey = awaitingClarification ? 'awaitingClarification' : runStatusText[runStatus];
  const friendlyStatus = statusKey ? t(statusKey) : runStatus;
  const openAgents = () => setCliModalOpen(true);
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
  const startFresh = (projectId?: string) => {
    startNewConversation(projectId);
    setActiveTab('chat');
    requestAnimationFrame(() => promptRef.current?.focus());
  };

  return (
    <div className="app-shell">
      <Sidebar onAddProject={() => void handleAddProject()} onOpenCLIs={openAgents}
        pickingProject={pickingProject} onNewConversation={startFresh} />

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
            <span className="run-status" role="status" data-status={awaitingClarification ? 'AwaitingClarification' : runStatus}>
              <i />{friendlyStatus}
            </span>
            {activeTab !== 'audit' && (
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

        <PermissionBanner onRespond={handleRespondPermission} />

        <div className="workspace-body">
          <main className="workspace-main" aria-label={t('workspace')}>
            {activeTab === 'chat' && <ConversationView
              conversation={conversation} hasConversation={activeConversationId !== null} clis={clis}
              recent={chat.recent} archive={chat.archive} failure={chat.failure}
              nextBefore={chat.nextBefore} loadOlder={chat.loadOlder} reload={chat.reload}
              fetchPreviews={fetchChatAttachmentPreviews}
              onAnswerClarification={awaitingClarification ? (runId, question, answer) =>
                handleSendPrompt(t('clarificationPrompt', { question, answer }), runId) : undefined}
              onManageAgents={openAgents}
            />}
            {activeTab === 'office3d' && (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('loadingOffice')}</div>}>
                <OfficeScene onDraft={(prompt) => {
                  setDraft(prompt);
                  promptRef.current?.focus();
                }} />
              </Suspense>
            )}
            {activeTab === 'pipeline' && <PipelineView />}
            {activeTab === 'audit' && (
              <AuditDashboard
                onFetchAudit={handleFetchAudit}
                onApplyDiff={handleApplyDiff}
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
          draft={draft}
          setDraft={setDraft}
          attachments={attachments}
          setAttachments={setAttachments}
          preferences={preferences}
          onPreference={(id, choice) => setPreferences((saved) => ({ ...saved, [id]: choice }))}
          fetchPromptOptions={fetchPromptOptions}
          inputRef={promptRef}
          onSend={handleSendPrompt}
          onCancel={async () => {
            if (activeRunId) await getAppBridge().CancelRun?.(activeRunId);
          }}
          onApply={handleApplyConversation}
          allowApply={Boolean(lastTurn && lastTurn.runId === activeRunId && lastTurn.status !== 'WaitingWorkers' && !awaitingClarification)}
          onSelectProject={() => void handleAddProject()}
          onManageAgents={openAgents}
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
