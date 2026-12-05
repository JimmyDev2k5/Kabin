import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react';
import { CliSetupModal } from './components/CliSetupModal';
import { Icon, type IconName } from './components/Icon';
import { PermissionBanner } from './components/PermissionBanner';
import { PromptComposer } from './components/PromptComposer';
import { Sidebar } from './components/Sidebar';
import { WorkspaceWelcome } from './components/WorkspaceWelcome';
import { ChatPanel } from './features/chat/ChatPanel';
import { AuditDashboard } from './features/dashboard/AuditDashboard';
import { PipelineView } from './features/workflow/PipelineView';
import { composerAgentIssue, useKabinStore, type ActiveTab } from './stores/useKabinStore';
import { runStatusText, translate, useLanguage, useText, type Locale, type Message } from './i18n';
import type {
  AuditPage,
  CLIStatus,
  ConversationRecord,
  PendingPermission,
  PermissionDecision,
  ProjectRecord,
  SendPromptReq,
  SendPromptResult,
  StreamDelta,
  TelemetrySnapshot,
} from './types/kabin';

interface WailsAppBridge {
  DiscoverCLIs?: () => Promise<CLIStatus[]>;
  InstallAdapter?: (id: string) => Promise<void>;
  CancelRun?: (runId: string) => Promise<void>;
  RespondPermission?: (reqId: string, decision: PermissionDecision) => Promise<void>;
  GetRunAudit?: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  ApplyWorkerDiff?: (runId: string, agentId: string) => Promise<void>;
  SelectRepoDir?: () => Promise<string>;
  SelectRepoDirForLanguage?: (locale: Locale) => Promise<string>;
  ListProjects?: () => Promise<ProjectRecord[]>;
  PinProject?: (repoDir: string) => Promise<ProjectRecord>;
  ListConversations?: (projectId: string) => Promise<ConversationRecord[]>;
  SendPrompt?: (req: SendPromptReq) => Promise<SendPromptResult>;
  ApplyConversation?: (convId: string) => Promise<void>;
}

const getAppBridge = (): WailsAppBridge =>
  ((window as unknown as { go?: { main?: { App?: WailsAppBridge } } }).go?.main?.App) ?? {};

const OfficeScene = lazy(() =>
  import('./features/office3d/OfficeScene').then((module) => ({ default: module.OfficeScene })),
);

const workspaceViews: { id: ActiveTab; label: Message; icon: IconName }[] = [
  { id: 'office3d', label: 'office', icon: 'cube' },
  { id: 'pipeline', label: 'pipeline', icon: 'branch' },
  { id: 'audit', label: 'audit', icon: 'audit' },
];

export function App() {
  const locale = useLanguage((s) => s.locale);
  const t = useText();
  const activeTab = useKabinStore((s) => s.activeTab);
  const chatDrawerOpen = useKabinStore((s) => s.chatDrawerOpen);
  const runStatus = useKabinStore((s) => s.runStatus);
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const activeConversationId = useKabinStore((s) => s.activeConversationId);
  const selectedProjectId = useKabinStore((s) => s.selectedProjectId);
  const hasAgents = useKabinStore((s) => Object.keys(s.agentsById).length > 0);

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
  const [draft, setDraft] = useState('');
  const [pickingProject, setPickingProject] = useState(false);
  const [projectError, setProjectError] = useState<string | null>(null);
  const promptRef = useRef<HTMLTextAreaElement>(null);
  const activityTrigger = useRef<HTMLButtonElement>(null);
  const scanTask = useRef<Promise<void> | null>(null);

  const refreshCLIs = useCallback(() => {
    if (scanTask.current) return scanTask.current;
    setAgentScan('scanning');
    const task = Promise.resolve().then(async () => {
      const fn = getAppBridge().DiscoverCLIs;
      if (!fn) throw new Error(translate(useLanguage.getState().locale, 'scanFailed'));
      setCLIs((await fn()) ?? []);
    }).catch((err: unknown) => {
      setAgentScan('error');
      throw err;
    }).finally(() => { scanTask.current = null; });
    scanTask.current = task;
    return task;
  }, [setCLIs, setAgentScan]);

  const refreshProjects = useCallback(async () => {
    const fn = getAppBridge().ListProjects;
    if (!fn) return;
    setProjects((await fn()) ?? []);
  }, [setProjects]);

  const refreshConversations = useCallback(async (projectId: string) => {
    const fn = getAppBridge().ListConversations;
    if (!fn) return;
    const conversations = (await fn(projectId)) ?? [];
    if (useKabinStore.getState().selectedProjectId === projectId) setConversations(conversations);
  }, [setConversations]);

  useEffect(() => {
    void refreshCLIs().catch(() => {});
    void refreshProjects().catch(console.error);
  }, [refreshCLIs, refreshProjects]);

  useEffect(() => {
    document.documentElement.lang = locale;
    const title = translate(locale, 'title');
    document.title = title;
    (window as unknown as { runtime?: { WindowSetTitle?: (title: string) => void } }).runtime?.WindowSetTitle?.(title);
  }, [locale]);

  useEffect(() => {
    if (selectedProjectId) {
      void refreshConversations(selectedProjectId);
    } else {
      setConversations([]);
    }
  }, [selectedProjectId, refreshConversations, setConversations]);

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
    return () => {
      offTel?.();
      offStream?.();
      offPerm?.();
    };
  }, [applyTelemetry, appendStreamDelta, enqueuePermission]);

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
    async (prompt: string) => {
      const bridge = getAppBridge();
      const state = useKabinStore.getState();
      const language = useLanguage.getState().locale;
      const { projects, selectedProjectId, activeConversationId, composerMode, composerCliIds, composerPreset } =
        state;
      const proj = projects.find((p) => p.id === selectedProjectId);
      if (!proj) throw new Error(translate(language, 'repositoryRequired'));
      if (!bridge.SendPrompt) throw new Error(translate(language, 'desktopPrompt'));
      const issue = composerAgentIssue(state);
      if (issue) throw new Error(translate(language, issue));

      const res = await bridge.SendPrompt({
        conversationId: activeConversationId ?? undefined,
        projectId: proj.id,
        repoDir: proj.repoDir,
        mode: composerMode,
        cliIds: composerCliIds,
        capabilityPreset: composerPreset,
        prompt,
      });
      const current = useKabinStore.getState();
      if (current.selectedProjectId === proj.id && current.activeConversationId === activeConversationId) {
        setActiveTurn(res.conversationId, res.runId);
      }
      setDraft((value) => value.trim() === prompt ? '' : value);
      void refreshConversations(proj.id).catch(console.error);
    },
    [setActiveTurn, refreshConversations],
  );

  const handleRespondPermission = useCallback(
    async (reqId: string, decision: PermissionDecision) => {
      resolvePermissionLocally(reqId, decision);
      await getAppBridge().RespondPermission?.(reqId, decision);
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
    if (selectedProjectId) {
      await refreshConversations(selectedProjectId);
    }
  }, [activeConversationId, selectedProjectId, refreshConversations]);

  const showRightDrawer = chatDrawerOpen && activeTab !== 'audit';
  const statusKey = runStatusText[runStatus];
  const friendlyStatus = statusKey ? t(statusKey) : runStatus;
  const openAgents = () => setCliModalOpen(true);
  const startFresh = () => {
    startNewConversation();
    setActiveTab('office3d');
    promptRef.current?.focus();
  };

  return (
    <div className="app-shell">
      <Sidebar onAddProject={() => void handleAddProject()} onOpenCLIs={openAgents}
        pickingProject={pickingProject} onNewConversation={() => {
          setDraft('');
          startFresh();
        }} />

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
            <span className="run-status" role="status" data-status={runStatus}>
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
            {activeTab === 'office3d' && (hasAgents ? (
              <Suspense fallback={<div className="workspace-loading" role="status">{t('loadingOffice')}</div>}>
                <OfficeScene />
              </Suspense>
            ) : (
              <WorkspaceWelcome onDraft={(prompt) => {
                setDraft(prompt);
                promptRef.current?.focus();
              }} />
            ))}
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
          draft={draft}
          setDraft={setDraft}
          inputRef={promptRef}
          onSend={handleSendPrompt}
          onCancel={async () => {
            if (activeRunId) await getAppBridge().CancelRun?.(activeRunId);
          }}
          onApply={handleApplyConversation}
          onSelectProject={() => void handleAddProject()}
          onManageAgents={openAgents}
          onStartFresh={startFresh}
          pickingProject={pickingProject}
          projectError={projectError}
        />
      </div>

      <CliSetupModal
        open={cliModalOpen}
        onClose={() => setCliModalOpen(false)}
        onRefresh={refreshCLIs}
        onInstallAdapter={async (id) => {
          await getAppBridge().InstallAdapter?.(id);
          await refreshCLIs();
        }}
      />
    </div>
  );
}

export default App;
