import type { computeruse, main } from '../../wailsjs/go/models';
import { Pause, Play, Square, Sparkles } from 'lucide-react';
import { ComputerMark } from './ComputerMark';
import { useEffect, useRef, useState, type FormEvent, type RefObject } from 'react';
import { AttachmentList } from '../features/chat/AttachmentList';
import { maxAttachmentBytes, maxAttachments, readPromptAttachment } from '../features/chat/attachments';
import { STTClient } from '../features/stt/sttClient';
import { availabilityText, useText } from '../i18n';
import { composerAgentIssue, maxFanOutAgents, useKabinStore } from '../stores/useKabinStore';
import type { AgentPromptOptions, AvailabilityStatus, BrowserTask, ChatTurn, DefaultACPConfig, PromptAttachment, PromptPreference, STTConfig } from '../types/kabin';
import { ChoiceSelect } from './ChoiceSelect';
import { Icon } from './Icon';
import { PromptOptionsPanel } from './PromptOptionsPanel';

interface PromptComposerProps {
  computer?: computeruse.Snapshot | null;
  desktop?: main.ComputerReadiness | null;
  explicit?: boolean;
  vi?: boolean;
  onComputer?: (action: string) => Promise<void>;
  onComputerSettings?: () => void;
  onToggleComputer?: () => Promise<void>;
  onExplicit?: () => void;
  hidden?: boolean;
  browserTask: BrowserTask | null;
  canRouteBrowser: boolean;
  onGetSTTConfig?: () => Promise<STTConfig>;
  forceBrowser?: boolean;
  onToggleForceBrowser?: () => void;
  onShowBrowserPermission: (id: string) => Promise<void>;
  onResolveBrowserPermission?: (id: string, decision: 'allow_once' | 'deny') => Promise<void>;
  draft: string;
  setDraft: (draft: string) => void;
  attachments: PromptAttachment[];
  setAttachments: (files: PromptAttachment[]) => void;
  preferences: Record<string, PromptPreference>;
  onPreference: (id: string, value: PromptPreference) => void;
  fetchPromptOptions: (id: string, model: string) => Promise<AgentPromptOptions>;
  defaultAcp?: DefaultACPConfig | null;
  onSetDefault?: (cfg: DefaultACPConfig) => Promise<void> | void;
  inputRef: RefObject<HTMLTextAreaElement>;
  onSend: (prompt: string) => Promise<void>;
  onCancel: () => Promise<void>;
  onApply: () => Promise<void>;
  allowApply: boolean;
  onSelectProject: () => void;
  onManageAgents: () => void;
  onStartFresh: () => void;
  pickingProject: boolean;
  projectError: string | null;
  historyLoading: boolean;
  connectingAgents: boolean;
  updatingAgent: boolean;
  retryTurn?: ChatTurn;
  onRefreshAgents: () => Promise<void>;
}

const runningStatuses = ['Snapshotting', 'FanOut', 'WaitingWorkers', 'OverlapCheck'];
type Action = 'send' | 'stop' | 'apply' | 'browser';
type STTState = 'idle' | 'warming' | 'listening' | 'finalizing' | 'countdown';

function joinDraft(base: string, addition: string): string {
  const trimmed = addition.trim();
  if (!trimmed) return base;
  if (!base.trim()) return trimmed;
  return /\s$/.test(base) ? base + trimmed : `${base} ${trimmed}`;
}

export function PromptComposer({
  computer, desktop, explicit, vi, onComputer, onComputerSettings, onToggleComputer, onExplicit,
  hidden, browserTask, canRouteBrowser, onGetSTTConfig, forceBrowser = false, onToggleForceBrowser, onShowBrowserPermission, onResolveBrowserPermission, draft, setDraft, attachments, setAttachments, preferences, onPreference, fetchPromptOptions, defaultAcp, onSetDefault,
  inputRef, onSend, onCancel, onApply, allowApply, onSelectProject,
  onManageAgents, onStartFresh, pickingProject, projectError,
  historyLoading, connectingAgents, updatingAgent, retryTurn, onRefreshAgents,
}: PromptComposerProps) {
  const t = useText();
  const [pending, setPending] = useState<Action | null>(null);
  const pendingRef = useRef(false);
  const [error, setError] = useState<string | null>(null);
  const [sendError, setSendError] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const [panel, setPanel] = useState<'tools' | 'agent' | 'models' | null>(null);
  const [readingFiles, setReadingFiles] = useState(false);
  const [sttState, setSttState] = useState<STTState>('idle');
  const sttClientRef = useRef<STTClient | null>(null);
  const baseDraftRef = useRef('');
  const countdownTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  const controls = useRef<HTMLDivElement>(null);
  const toolsTrigger = useRef<HTMLButtonElement>(null);
  const agentTrigger = useRef<HTMLButtonElement>(null);
  const modelsTrigger = useRef<HTMLButtonElement>(null);
  const project = useKabinStore((s) => s.projects.find((p) => p.id === s.selectedProjectId));
  const activeConversationId = useKabinStore((s) => s.activeConversationId);
  const runStatus = useKabinStore((s) => s.runStatus);
  const mode = useKabinStore((s) => s.composerMode);
  const profile = useKabinStore((s) => s.composerProfile);
  const cliIds = useKabinStore((s) => s.composerCliIds);
  const preset = useKabinStore((s) => s.composerPreset);
  const clis = useKabinStore((s) => s.clis);
  const scan = useKabinStore((s) => s.agentScan);
  const retryCLIs = retryTurn?.replies.filter((reply) => reply.status !== 'Done').map((reply) => reply.cliId);
  const agentIssue = useKabinStore((state) => composerAgentIssue(state, retryCLIs));
  const codingIssue = !project && agentIssue === 'historicalConversation' ? null : agentIssue;
  const setMode = useKabinStore((s) => s.setComposerMode);
  const toggleCli = useKabinStore((s) => s.toggleComposerCli);
  const setPreset = useKabinStore((s) => s.setComposerPreset);

  const ownComputerTask = computer?.conversationId === activeConversationId;
  const isRunning = Boolean(computer) || Boolean(browserTask) || runningStatuses.includes(runStatus);
  const locked = Boolean(activeConversationId) && mode === 'fanout';
  const isFanOut = mode === 'fanout';
  const hasContent = Boolean(draft.trim() || attachments.length);
  const canRouteComputer = desktop?.enabled && explicit && !project && !forceBrowser;
  const canDispatch = (canRouteBrowser || canRouteComputer) && Boolean(draft.trim()) && !attachments.length && !retryTurn;
  const canSend = hasContent && !pending && !readingFiles && !isRunning && !historyLoading && !updatingAgent &&
    (canDispatch || !agentIssue);
  const canStartFresh = codingIssue === 'historicalConversation' || codingIssue === 'savedAgentInvalid';
  const canManageAgents = agentIssue === 'noReadyAgents' || agentIssue === 'selectedAgentUnavailable' || agentIssue === 'scanFailed';
  const selected = cliIds.map((id) => clis.find((cli) => cli.id === id) ?? {
    id, name: id, status: 'NotInstalled' as AvailabilityStatus,
  });
  const choices = locked ? selected : [
    ...clis.filter((cli) => cli.status === 'Ready'),
    ...clis.filter((cli) => cli.status !== 'Ready' && (cli.status !== 'NotInstalled' || cliIds.includes(cli.id))),
    ...selected.filter((cli) => !clis.some((found) => found.id === cli.id)),
  ];
  const ready = scan === 'done' && selected.length > 0 && selected.every((cli) => cli.status === 'Ready');
  const pickerLabel = selected.length === 0 ? t(isFanOut ? 'chooseAgents' : 'chooseAgent')
    : isFanOut ? t('agentCount', { count: selected.length }) : profile?.name ?? selected[0].name;
  const modelAgents = selected.filter((cli) => cli.status === 'Ready');
  const preference = cliIds.length === 1 ? preferences[cliIds[0]] : undefined;
  const plannerSelected = desktop?.planner && (desktop.preferences.autoCodex || cliIds.length === 1 && cliIds[0] === 'codex' &&
    preference?.model === 'gpt-6.2-sol' && preference.effort === 'medium');
  const modelLabel = [preference?.modelName, preference?.effortName].filter(Boolean).join(' · ') || t('modelAndEffort');

  useEffect(() => {
    if (!panel) return;
    const closeOutside = (event: Event) => {
      if (event.target instanceof Node && !controls.current?.contains(event.target)) setPanel(null);
    };
    document.addEventListener('pointerdown', closeOutside);
    document.addEventListener('focusin', closeOutside);
    return () => {
      document.removeEventListener('pointerdown', closeOutside);
      document.removeEventListener('focusin', closeOutside);
    };
  }, [panel]);

  useEffect(() => {
    const input = inputRef.current;
    if (!input || hidden || CSS.supports('field-sizing', 'content')) return;
    const resize = () => {
      input.style.height = 'auto';
      input.style.height = `${input.scrollHeight}px`;
    };
    resize();
    let width = input.clientWidth;
    const observer = new ResizeObserver(() => {
      if (input.clientWidth === width) return;
      width = input.clientWidth;
      resize();
    });
    observer.observe(input);
    return () => observer.disconnect();
  }, [draft, hidden, expanded, inputRef]);

  useEffect(() => () => {
    sttClientRef.current?.dispose();
    if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
  }, []);

  useEffect(() => {
    if (isRunning && sttState === 'countdown') {
      if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
      countdownTimerRef.current = null;
      setSttState('idle');
    }
  }, [isRunning, sttState]);

  const runAction = async (action: Action, invoke: () => Promise<void>) => {
    if (pendingRef.current) return;
    pendingRef.current = true;
    setPending(action);
    setError(null);
    setSendError(false);
    setPanel(null);
    try {
      await invoke();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSendError(action === 'send');
    } finally {
      pendingRef.current = false;
      setPending(null);
    }
  };

  const runTool = (action: () => void) => {
    setPanel(null);
    toolsTrigger.current?.focus();
    action();
  };

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (canSend) void runAction('send', () => onSend(draft.trim()));
  };

  const addFiles = async (files: File[]) => {
    if (!files.length) return;
    setError(null);
    setSendError(false);
    const total = [...attachments, ...files].reduce((size, file) => size + file.size, 0);
    if (files.length + attachments.length > maxAttachments || total > maxAttachmentBytes) {
      setError(t('attachmentLimit'));
      return;
    }
    setReadingFiles(true);
    try {
      setAttachments([...attachments, ...await Promise.all(files.map(readPromptAttachment))]);
    } catch {
      setError(t('attachmentFormatError'));
    } finally {
      setReadingFiles(false);
    }
  };

  const issue = !isRunning && (updatingAgent ? 'agentUpdating' : (!canDispatch || sendError) && codingIssue);
  const displayedError = error ?? projectError;
  const hasRetry = Boolean((retryTurn || sendError || activeConversationId && canManageAgents && !canDispatch) &&
    hasContent && !isRunning && !canStartFresh);
  const retryAfterDispatch = retryTurn?.status !== 'Failed' || retryTurn.replies.some((reply) =>
    reply.status === 'Done' || reply.errorStage === 'session/prompt');

  const editor = desktop?.editor;
  const typeExample = vi ? `Gõ vào ${editor}: Xin chào` : `Type into ${editor}: Hello`;
  const countExample = vi ? `Đếm từ tài liệu đang mở trong ${editor}` : `Count words open document in ${editor}`;
  const localAI = editor === 'Notepad' && !desktop?.preferences.disableAI;
  const examples = desktop?.preferences.editor ? [
    [vi ? 'Mở ứng dụng' : 'Open editor', vi ? `Mở ${editor}` : `Open ${editor}`],
    [vi ? 'Gõ văn bản' : 'Type text', typeExample],
    [vi ? 'Đếm từ' : 'Count words', countExample],
    [vi ? 'Lưu ghi chú' : 'Save note', vi ? 'Lưu ghichu.txt: Xin chào' : 'Save note.txt: Hello'],
    [vi ? 'Chuỗi lệnh' : 'Batch', `${vi ? 'Chuỗi lệnh' : 'Batch'}:\n${typeExample}\n${countExample}`],
  ] : [];
  if (localAI && desktop) {
    const tasks = [
      !desktop.preferences.disableCalculator && (vi ? 'tính 24 nhân 7' : 'calculate 24 times 7'),
      !desktop.preferences.disablePaint && (vi ? 'mở Paint chọn bút chì' : 'select the pencil in Paint'),
      !desktop.preferences.disableExplorer && (vi ? 'mở thư mục Tải xuống' : 'open Downloads'),
    ].filter(Boolean);
    if (!desktop.preferences.disableWord) examples.unshift([vi ? 'Word · 100 từ' : 'Word · 100 words', vi ? 'Mở Word và viết 100 từ về một buổi sáng ở Sài Gòn' : 'Open Word and write 100 words about a morning in Saigon']);
    if (tasks.length) examples.unshift([vi ? 'Thử AI' : 'Try AI', (vi ? 'Giúp mình ' : 'Please ') + tasks.join(vi ? ', rồi ' : ', then ')]);
  }
  return (
    <div className="composer-dock" hidden={hidden}>
      <form className="composer-frame" data-expanded={expanded} onSubmit={submit} aria-label={t('promptComposer')}>
        {desktop?.enabled && explicit && !computer && <div className="cu-hint">
          <div className="cu-heading">
            <ComputerMark /><strong>Computer Use</strong>
            <button type="button" className="cu-settings-link" onClick={onComputerSettings}>
              <Icon name="settings" />{vi ? 'Cài đặt' : 'Settings'}</button>
          </div>
          {desktop.blocked ? (vi ? 'Đang chờ xác minh thao tác trước.' : 'Previous action unresolved.') :
           !desktop.available && desktop.editor === 'Notepad' ? (vi ? 'Mở khóa Windows và quay lại phiên desktop thường.' : 'Unlock Windows and return to the interactive desktop.') :
           !desktop.available ? (vi ? 'Cần cấp quyền cho Kabin trên macOS.' : 'Kabin needs macOS permissions.') :
           localAI ? (vi ? 'Mô tả việc bạn muốn làm. Duyệt kế hoạch của Qwen trước khi chạy.' : 'Describe your task and review Qwen’s plan before running it.') :
           !desktop.preferences.editor ? (vi ? 'Đã tắt trình soạn thảo.' : 'Editor control is off.') :
           (vi ? `Gõ vào ${desktop.editor}: Xin chào · Dùng trang trắng mới.` :
             `Type into ${desktop.editor}: Hello · Use a new blank document.`)}
          {desktop.available && examples.length > 0 && !desktop.blocked && !hasContent && !isRunning &&
            !pending && sttState === 'idle' && !retryTurn && <div className="cu-examples">
              {examples.map(([label, command]) => <button type="button" key={label} title={command}
                onClick={() => {
                  setDraft(command);
                  setError(null);
                  setSendError(false);
                  inputRef.current?.focus();
                }}>{(label === 'Thử AI' || label === 'Try AI') && <Sparkles aria-hidden="true" />}{label}</button>)}
            </div>}
          {/^(chuỗi lệnh|chuoi lenh|batch):/i.test(draft.trimStart()) && <small>{vi ?
            '2–8 lệnh chạy lần lượt. Shift + Enter để thêm dòng. Gặp lỗi sẽ dừng.' :
            '2–8 commands in order. Shift + Enter adds a line. Stops on error.'}</small>}
          {desktop.trial && <small>{vi ? 'Thử ACP với Antigravity bằng lệnh “ACP demo”. Chỉ dùng văn bản mẫu Hello Kabin.' :
            'Select Antigravity and type “ACP demo” to run the Hello Kabin sample.'}</small>}
          <small>{plannerSelected ? (vi ? 'Codex nhận yêu cầu AI và văn bản bạn chỉ định.' :
            'Codex receives AI requests and the text you specify.') :
            localAI ? (vi ? 'AI chạy trên máy qua Ollama. Lệnh mẫu chạy trực tiếp.' : 'Local AI via Ollama. Exact commands run directly.') :
            (vi ? 'Lệnh cục bộ.' : 'Local commands.')}
            {vi ? ' Di chuột hoặc nhấn phím để tiếp quản. Không chụp màn hình.' :
              ' Move the pointer or press a key to take over. No screenshots.'}</small>
        </div>}
        {computer && onComputer && <div className="browser-task-status cu-status">
          <ComputerMark /><span role="status"><strong>Computer Use</strong>{computer.message}</span>
          {ownComputerTask && computer.preview && <pre>{computer.preview}</pre>}
          {computer.approval && !ownComputerTask && <span>{vi ? 'Mở cuộc trò chuyện gốc để xem và xác nhận.' :
            'Return to the original chat to review this action.'}</span>}
          {(computer.approval ? !ownComputerTask || !computer.preview ? [] : [['deny', vi ? 'Từ chối' : 'Deny'], ['allow', vi ? 'Cho phép một lần' : 'Allow once']] :
            [[computer.phase === 'paused' ? 'resume' : 'pause', computer.phase === 'paused' ?
              (vi ? 'Tiếp tục' : 'Resume') : (vi ? 'Tạm dừng' : 'Pause')]]).map(([key, label]) =>
            <button key={key} type="button" className="composer-control" disabled={!!pending}
              onClick={() => void runAction('browser', () => onComputer(key))}>
              {key === 'pause' && <Pause aria-hidden="true" />}{key === 'resume' && <Play aria-hidden="true" />}{label}</button>)}
          <button type="button" className="composer-control cu-stop" onClick={() => void onComputer('stop')}>
            <Square aria-hidden="true" />{vi ? 'Dừng' : 'Stop'}</button>
        </div>}
        {browserTask && <div className="browser-task-status"><Icon name="globe" />
          <span role="status">{browserTask.phase === 'permission' ? t('browserSitePermission', { host: browserTask.host }) :
            browserTask.phase === 'confirm_action' ? t('browserConfirmAction', {
              target: browserTask.confirmTarget || browserTask.confirmUrl || browserTask.host,
              action: browserTask.confirmAction || 'action',
            }) :
            browserTask.message || t('browserOpening')}</span>
          {browserTask.phase === 'permission' && <button type="button" className="composer-control context-action"
            disabled={Boolean(pending)} onClick={() => void runAction('browser', () => onShowBrowserPermission(browserTask.id))}>
            {t('browserShowPermission')}
          </button>}
          {browserTask.phase === 'confirm_action' && onResolveBrowserPermission && <>
            <button type="button" className="composer-control context-action"
              disabled={Boolean(pending)} onClick={() => void runAction('browser', () => onResolveBrowserPermission(browserTask.id, 'allow_once'))}>
              {t('browserAllowOnce')}
            </button>
            <button type="button" className="composer-control"
              disabled={Boolean(pending)} onClick={() => void runAction('browser', () => onResolveBrowserPermission(browserTask.id, 'deny'))}>
              {t('browserDeny')}
            </button>
          </>}
        </div>}
        <input type="file" ref={fileInput} hidden multiple onChange={(event) => {
          const files = Array.from(event.target.files ?? []);
          event.target.value = '';
          void addFiles(files);
        }} />
        {attachments.length > 0 && <div className="composer-attachments">
          <AttachmentList files={attachments} removeDisabled={isRunning || pending === 'send' || readingFiles}
            onRemove={(index) => setAttachments(attachments.filter((_, item) => item !== index))} />
        </div>}

        <label htmlFor="prompt-input" className="sr-only">{t('prompt')}</label>
        <textarea
          id="prompt-input"
          ref={inputRef}
          rows={1}
          value={draft}
          readOnly={pending === 'send' || isRunning || readingFiles || sttState === 'listening' || sttState === 'finalizing'}
          onChange={(event) => {
            if (sttState === 'countdown') {
              if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
              countdownTimerRef.current = null;
              setSttState('idle');
            }
            setDraft(event.target.value);
            setError(null);
            setSendError(false);
          }}
          onKeyDown={(event) => {
            if (sttState === 'countdown' && event.key === 'Escape') {
              event.preventDefault();
              if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
              countdownTimerRef.current = null;
              setSttState('idle');
              return;
            }
            if (event.key === 'Escape' && expanded) {
              setExpanded(false);
              return;
            }
            if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing || event.keyCode === 229) return;
            event.preventDefault();
            if (sttState === 'countdown') {
              if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
              countdownTimerRef.current = null;
              setSttState('idle');
            }
            if (canSend) event.currentTarget.form?.requestSubmit();
          }}
          placeholder={t('promptPlaceholder')}
          aria-describedby={issue ? 'prompt-hint composer-availability' : 'prompt-hint'}
        />

        {sttState === 'countdown' && (
          <div className="stt-countdown" role="status">
            <span>{t('sttCountdown')}</span>
            <button type="button" onClick={() => {
              if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
              countdownTimerRef.current = null;
              setSttState('idle');
              if (canSend) void runAction('send', () => onSend(draft.trim()));
            }}>{t('sttSendNow')}</button>
            <button type="button" onClick={() => {
              if (countdownTimerRef.current) clearTimeout(countdownTimerRef.current);
              countdownTimerRef.current = null;
              setSttState('idle');
              inputRef.current?.focus();
            }}>{t('sttCancel')}</button>
          </div>
        )}

        {displayedError && <p className="composer-error" role="alert">{displayedError}</p>}
        {hasRetry && (
          <div className="composer-availability">
            <span role="status">{t(retryTurn && retryAfterDispatch ? 'retryAfterDispatch' : 'draftReadyToRetry')}</span>
            <button type="button" disabled={Boolean(pending) || readingFiles || updatingAgent} onClick={() => void runAction('send', async () => {
              if (composerAgentIssue(useKabinStore.getState(), retryCLIs)) await onRefreshAgents();
              if (!composerAgentIssue(useKabinStore.getState(), retryCLIs)) await onSend(draft.trim());
            })}>{t('retry')}</button>
          </div>
        )}
        {issue && (
          <div className="composer-availability">
            <span id="composer-availability" role="status">{t(issue === 'noReadyAgents' && connectingAgents ? 'connectingAgents' : issue)}</span>
            {canManageAgents && <button type="button" onClick={onManageAgents}>{t('manageAgents')}</button>}
            {canStartFresh && <button type="button" onClick={() => { setError(null); onStartFresh(); }}>{t('newConversation')}</button>}
          </div>
        )}
        <div className="composer-toolbar">
          <div className="composer-options" ref={controls} onKeyDown={(event) => {
            if (event.key !== 'Escape' || !panel) return;
            event.stopPropagation();
            setPanel(null);
            (panel === 'tools' ? toolsTrigger : panel === 'agent' ? agentTrigger : modelsTrigger).current?.focus();
          }}>
            <button type="button" className="composer-control tools-trigger" ref={toolsTrigger}
              aria-label={t('promptTools')} title={t('promptTools')} aria-expanded={panel === 'tools'}
              aria-controls="composer-tools" onClick={() => setPanel(panel === 'tools' ? null : 'tools')}>
              <Icon name="plus" />
            </button>
            <div id="composer-tools" className="composer-popover tools-popover menu-surface" role="group"
              aria-label={t('promptTools')} hidden={panel !== 'tools'} {...(panel !== 'tools' ? { inert: '' } : {})}>
              <button type="button" className="menu-row" disabled={isRunning || pending === 'send' || readingFiles}
                onClick={() => runTool(() => fileInput.current?.click())}>
                <Icon name="paperclip" />{t('attachFiles')}
              </button>
              {project ? (
                <div className="tool-repository" title={project.repoDir}>
                  <Icon name="folder" /><span>{project.name}</span>
                </div>
              ) : (
                <button type="button" className="menu-row" disabled={pickingProject}
                  onClick={() => runTool(onSelectProject)}>
                  <Icon name="folder" />{t(pickingProject ? 'opening' : 'chooseRepository')}
                </button>
              )}
              {desktop && onToggleComputer && <button type="button" className="menu-row" aria-pressed={desktop.enabled}
                disabled={isRunning || pending === 'send' || Boolean(project)}
                onClick={() => { setPanel(null); void runAction('browser', onToggleComputer); }}>
                <ComputerMark />Computer Use<span className="browser-switch" aria-hidden="true" />
              </button>}
              {canRouteBrowser && onToggleForceBrowser && (
                <button type="button" className="menu-row" aria-pressed={forceBrowser}
                  disabled={isRunning || pending === 'send'} onClick={() => runTool(onToggleForceBrowser)}>
                  <Icon name="globe" />{t('browserModeToggle')}
                  <span className="browser-switch" aria-hidden="true" />
                </button>
              )}
              <button type="button" className="menu-row" aria-controls="prompt-input" aria-expanded={expanded}
                onClick={() => runTool(() => { setExpanded(value => !value); inputRef.current?.focus(); })}>
                <Icon name={expanded ? 'minimize' : 'maximize'} />{t(expanded ? 'collapsePrompt' : 'expandPrompt')}
              </button>
            </div>
            <div className="composer-picker">
              <button type="button" ref={agentTrigger} className="composer-control agent-trigger"
                aria-expanded={panel === 'agent'} aria-controls="composer-agents"
                aria-label={ready ? `${pickerLabel} · ${t('ready')}` : pickerLabel} title={pickerLabel}
                disabled={pending === 'send'} onClick={() => setPanel(panel === 'agent' ? null : 'agent')}>
                <Icon name="bot" />
                <span className="agent-trigger-label">{profile ? pickerLabel : pickerLabel.replace(/\s+CLI$/i, '')}</span>
                {ready && <span className="agent-ready" aria-hidden="true"><i /></span>}
                <Icon name="chevron" className="control-chevron" />
              </button>
              <div id="composer-agents" className="composer-popover menu-surface" hidden={panel !== 'agent'}
                {...(panel !== 'agent' ? { inert: '' } : {})} role="group" aria-label={t('agentPicker')}>
                <h2><span className="text-accent">{t(isFanOut ? 'chooseAgents' : 'chooseAgent')}</span></h2>
                {!locked && <fieldset className="agent-mode">
                  <legend className="sr-only">{t('mode')}</legend>
                  <div className="mode-options">
                    {(['single', 'fanout'] as const).map((option) => (
                      <label key={option} className="agent-mode-option menu-row">
                        <input type="radio" className="sr-only" name="composer-mode" value={option}
                          checked={mode === option} disabled={isRunning} onChange={() => setMode(option)} />
                        <Icon name={option === 'single' ? 'bot' : 'branch'} />
                        <span>{t(option)}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>}
                {locked ? <p>{t('agentLocked')}</p> : isFanOut && <p>{t('fanoutHint')}</p>}
                {profile && <p>{t('profileChatSelection', { name: profile.name })}</p>}
                {!locked && scan !== 'done' && <p>{t(scan === 'scanning' ? 'scanningAgents' : 'scanFailed')}</p>}
                {choices.length === 0 && scan === 'done' && <p>{t('noAgents')}</p>}
                <div className="agent-choices">
                  {choices.map((cli) => {
                    const checked = cliIds.includes(cli.id) && !profile;
                    const canSelect = !locked && (isFanOut && checked ||
                      scan === 'done' && cli.status === 'Ready' && (!isFanOut || cliIds.length < maxFanOutAgents));
                    return (
                      <button key={cli.id} type="button" className="cli-option menu-row" aria-pressed={checked} disabled={!canSelect}
                        onClick={() => {
                          toggleCli(cli.id);
                          if (!isFanOut) {
                            setPanel(null);
                            agentTrigger.current?.focus();
                          }
                        }}>
                        <span className="cli-option-check">{checked && <Icon name="check" />}</span>
                        <span className="cli-option-name">{cli.name}</span>
                        <span className="agent-state" data-state={scan === 'done' ? cli.status : undefined}>
                          <i />{t(scan === 'done' ? availabilityText[cli.status] ?? 'unavailable' : scan === 'scanning' ? 'scanning' : 'probeFailed')}
                        </span>
                      </button>
                    );
                  })}
                </div>
                <button className="agent-manage" type="button" onClick={() => {
                  agentTrigger.current?.focus();
                  setPanel(null);
                  onManageAgents();
                }}><Icon name="terminal" />{t('manageAgents')}<Icon name="arrowRight" /></button>
              </div>
            </div>

            <div className="composer-picker composer-model-picker">
              <button type="button" className="composer-control" ref={modelsTrigger} disabled={isRunning || pending === 'send' || modelAgents.length === 0}
                aria-expanded={panel === 'models'} aria-controls="composer-models"
                aria-label={modelLabel} title={modelLabel} onClick={() => setPanel(panel === 'models' ? null : 'models')}>
                <Icon name="sparkles" /><span className="agent-trigger-label">{preference?.modelName ?? t('model')}</span>
                {preference?.effortName && <span className="composer-effort" aria-hidden="true">{preference.effortName}</span>}
                <Icon name="chevron" className="control-chevron" />
              </button>
              <PromptOptionsPanel open={panel === 'models'} agents={modelAgents} preferences={preferences}
                onPreference={onPreference} fetchOptions={fetchPromptOptions}
                defaultAcp={defaultAcp} onSetDefault={onSetDefault} />
            </div>
            {desktop?.enabled && !project && !forceBrowser && <button type="button" className="composer-control composer-browser"
              aria-pressed={explicit} title="Computer Use" disabled={isRunning || !!pending} onClick={onExplicit}>
              <ComputerMark /><span>Computer Use</span>{explicit && <Icon name="close" />}
            </button>}
            {canRouteBrowser && onToggleForceBrowser && forceBrowser && (
              <button type="button" className="composer-control composer-browser" aria-pressed="true"
                aria-label={t('browserModeToggle')} title={t('disableBrowserMode')}
                disabled={isRunning || pending === 'send'} onClick={onToggleForceBrowser}>
                <Icon name="globe" /><span>{t('browserModeToggle')}</span><Icon name="close" />
              </button>
            )}
          </div>

          <div className="composer-actions">
            <div className="composer-permission" data-preset={preset}>
              <ChoiceSelect label={t('permissions')} value={preset} sidebar icon="shield" iconOnly
                compactLabel={t(preset === 'full_access' ? 'fullAccessShort' : preset === 'worktree_edits' ? 'worktreeEditsShort' : 'askAllShort')}
                disabled={isRunning || pending === 'send'}
                onChange={(value) => {
                  if (value === 'ask_all' || value === 'worktree_edits' || (value === 'full_access' && canRouteBrowser)) setPreset(value);
                }} options={[
                  { value: 'ask_all', label: t('askAll'), detail: t('askAllDetail') },
                  { value: 'worktree_edits', label: t('worktreeEdits'), detail: t('worktreeEditsDetail') },
                  {
                    value: 'full_access',
                    label: t('fullAccess'),
                    detail: t(canRouteBrowser ? 'fullAccessBrowserDetail' : 'fullAccessUnavailable'),
                    disabled: !canRouteBrowser,
                  },
                ]} />
            </div>
            {onGetSTTConfig && (
              <button
                type="button"
                className={`composer-control composer-mic${sttState === 'listening' || sttState === 'warming' ? ' active' : ''}`}
                aria-pressed={sttState === 'listening' || sttState === 'warming'}
                aria-label={t(sttState === 'listening' || sttState === 'warming' ? 'sttStop' : 'sttMic')}
                title={t(sttState === 'warming' ? 'sttWarming' : sttState === 'listening' ? 'sttListening' : sttState === 'finalizing' ? 'sttFinalizing' : 'sttMic')}
                disabled={isRunning || pending === 'send' || readingFiles || sttState === 'warming' || sttState === 'finalizing'}
                onClick={() => {
                  if (countdownTimerRef.current) {
                    clearTimeout(countdownTimerRef.current);
                    countdownTimerRef.current = null;
                  }
                  if (sttState === 'listening') {
                    setSttState('finalizing');
                    sttClientRef.current?.stop();
                    return;
                  }
                  if (sttState === 'warming' || sttState === 'finalizing') {
                    return;
                  }
                  if (sttState === 'countdown') {
                    setSttState('idle');
                  }
                  setError(null);
                  setSendError(false);
                  baseDraftRef.current = draft;
                  setSttState('warming');
                  const initialPrompt = `${project?.name ? `Dự án ${project.name}. ` : ''}Mở Gemini, Google Flow, Kabin, Wails, tạo ảnh, tạo video, sửa code TypeScript, React, Python.`.slice(0, 200);
                  void (async () => {
                    try {
                      const cfg = await onGetSTTConfig();
                      if (!cfg.ready) {
                        setSttState('idle');
                        setError(cfg.error || 'Dịch vụ Speech-to-Text chưa sẵn sàng.');
                        return;
                      }
                      const client = sttClientRef.current ?? new STTClient();
                      sttClientRef.current = client;
                      await client.start(cfg, initialPrompt, {
                        onState: (next) => {
                          if (next === 'listening') setSttState('listening');
                          else if (next === 'finalizing') setSttState('finalizing');
                          else if (next === 'idle') setSttState((cur) => cur === 'countdown' ? cur : 'idle');
                        },
                        onPartial: (text) => setDraft(joinDraft(baseDraftRef.current, text)),
                        onSegment: (text) => {
                          baseDraftRef.current = joinDraft(baseDraftRef.current, text);
                          setDraft(baseDraftRef.current);
                        },
                        onFinal: (text) => {
                          const finalDraft = joinDraft(baseDraftRef.current, text);
                          setDraft(finalDraft);
                          const st = useKabinStore.getState();
                          const liveCanDispatch = (canRouteBrowser || canRouteComputer) && Boolean(finalDraft.trim()) && !attachments.length && !retryTurn;
                          const liveIssue = composerAgentIssue(st, retryCLIs);
                          const liveRunning = Boolean(browserTask) || runningStatuses.includes(st.runStatus);
                          const liveCanSend = Boolean(finalDraft.trim()) && !pendingRef.current && !readingFiles && !liveRunning && !historyLoading && !updatingAgent && (liveCanDispatch || !liveIssue);
                          if (liveCanSend) {
                            setSttState('countdown');
                            countdownTimerRef.current = setTimeout(() => {
                              countdownTimerRef.current = null;
                              setSttState('idle');
                              void runAction('send', () => onSend(finalDraft.trim()));
                            }, 1000);
                          } else {
                            setSttState('idle');
                          }
                        },
                        onError: (msg) => {
                          setSttState('idle');
                          setError(msg);
                        },
                      });
                    } catch (err) {
                      setSttState('idle');
                      setError(err instanceof Error ? err.message : String(err));
                    }
                  })();
                }}
              >
                <Icon name={sttState === 'listening' || sttState === 'warming' ? 'micOff' : 'mic'} />
              </button>
            )}
            {activeConversationId && allowApply && Boolean(project?.repoDir) && runStatus === 'ReadyForApply' && !canStartFresh && (
              <button type="button" className="apply-action" disabled={Boolean(pending)}
                aria-label={t(pending === 'apply' ? 'applying' : 'applyChanges')} title={t('applyChanges')}
                onClick={() => void runAction('apply', onApply)}>
                {pending === 'apply' ? <span className="action-spinner" /> : <Icon name="check" />}
                <span className="apply-action-label">{t('applyShort')}</span>
              </button>
            )}
            {isRunning ? (
              <button type="button" className="send-action stop-action" disabled={Boolean(pending)}
                onClick={() => void runAction('stop', onCancel)} aria-label={t('stopRun')} title={t('stopRun')}>
                {pending === 'stop' ? <span className="action-spinner" /> : <Icon name="stopsquare" />}
              </button>
            ) : (
              <button type="submit" className="send-action" disabled={!canSend} aria-label={t('sendPrompt')}
                title={t(issue || 'sendWithEnter')}>
                {pending === 'send' ? <span className="action-spinner" /> : <Icon name="arrowUp" />}
              </button>
            )}
          </div>
        </div>
      </form>
      <div className="sr-only" id="prompt-hint">
        <span><kbd>Enter</kbd> {t('enterToSend')}.</span>{' '}<span><kbd>Shift</kbd> + <kbd>Enter</kbd> {t('enterForNewline')}.</span>
      </div>
    </div>
  );
}
