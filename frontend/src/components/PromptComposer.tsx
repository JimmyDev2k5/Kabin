import { useEffect, useRef, useState, type FormEvent, type RefObject } from 'react';
import { availabilityText, useText } from '../i18n';
import { composerAgentIssue, maxFanOutAgents, useKabinStore } from '../stores/useKabinStore';
import type { AvailabilityStatus, ChatTurn } from '../types/kabin';
import { Icon } from './Icon';

interface PromptComposerProps {
  draft: string;
  setDraft: (draft: string) => void;
  inputRef: RefObject<HTMLTextAreaElement>;
  onSend: (prompt: string) => Promise<void>;
  onCancel: () => Promise<void>;
  onApply: () => Promise<void>;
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
type Action = 'send' | 'stop' | 'apply';

export function PromptComposer({
  draft, setDraft, inputRef, onSend, onCancel, onApply, onSelectProject,
  onManageAgents, onStartFresh, pickingProject, projectError,
  historyLoading, connectingAgents, updatingAgent, retryTurn, onRefreshAgents,
}: PromptComposerProps) {
  const t = useText();
  const [pending, setPending] = useState<Action | null>(null);
  const pendingRef = useRef(false);
  const [error, setError] = useState<string | null>(null);
  const [sendError, setSendError] = useState(false);
  const [panel, setPanel] = useState<'agent' | 'advanced' | null>(null);
  const controls = useRef<HTMLDivElement>(null);
  const agentTrigger = useRef<HTMLButtonElement>(null);
  const advancedTrigger = useRef<HTMLButtonElement>(null);
  const project = useKabinStore((s) => s.projects.find((p) => p.id === s.selectedProjectId));
  const activeConversationId = useKabinStore((s) => s.activeConversationId);
  const runStatus = useKabinStore((s) => s.runStatus);
  const mode = useKabinStore((s) => s.composerMode);
  const cliIds = useKabinStore((s) => s.composerCliIds);
  const preset = useKabinStore((s) => s.composerPreset);
  const clis = useKabinStore((s) => s.clis);
  const scan = useKabinStore((s) => s.agentScan);
  const retryCLIs = retryTurn?.replies.filter((reply) => reply.status !== 'Done').map((reply) => reply.cliId);
  const agentIssue = useKabinStore((state) => composerAgentIssue(state, retryCLIs));
  const setMode = useKabinStore((s) => s.setComposerMode);
  const toggleCli = useKabinStore((s) => s.toggleComposerCli);
  const setPreset = useKabinStore((s) => s.setComposerPreset);

  const isRunning = runningStatuses.includes(runStatus);
  const locked = Boolean(activeConversationId);
  const isFanOut = mode === 'fanout';
  const canSend = Boolean(project && draft.trim() && !pending && !isRunning && !agentIssue && !historyLoading && !updatingAgent);
  const canStartFresh = agentIssue === 'historicalConversation' || agentIssue === 'savedAgentInvalid';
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
    : isFanOut ? t('agentCount', { count: selected.length }) : selected[0].name;
  const advancedSummary = [isFanOut && t('fanout'), preset === 'worktree_edits' && t('worktreeEdits')].filter(Boolean).join(' · ');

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
    if (!inputRef.current) return;
    inputRef.current.style.height = 'auto';
    inputRef.current.style.height = `${inputRef.current.scrollHeight}px`;
  }, [draft, inputRef]);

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

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (canSend) void runAction('send', () => onSend(draft.trim()));
  };

  const issue = !isRunning && (updatingAgent ? 'agentUpdating' : agentIssue || (draft.trim() && !project ? 'repositoryRequired' : null));
  const displayedError = error ?? projectError;
  const hasRetry = Boolean((retryTurn || sendError || activeConversationId && canManageAgents) &&
    draft.trim() && project && !isRunning && !canStartFresh);
  const retryAfterDispatch = retryTurn?.status !== 'Failed' || retryTurn.replies.some((reply) =>
    reply.status === 'Done' || reply.errorStage === 'session/prompt');

  return (
    <div className="composer-dock">
      <form className="composer-frame" onSubmit={submit} aria-label={t('promptComposer')}>
        <div className="composer-context">
          {project ? (
            <span className="context-chip" title={project.repoDir}><Icon name="folder" /><span>{project.name}</span></span>
          ) : (
            <button type="button" className="context-chip context-action" onClick={onSelectProject} disabled={pickingProject}>
              <Icon name="folder" /> {t(pickingProject ? 'opening' : 'chooseRepository')} <Icon name="plus" />
            </button>
          )}
        </div>

        <label htmlFor="prompt-input" className="sr-only">{t('prompt')}</label>
        <textarea
          id="prompt-input"
          ref={inputRef}
          rows={2}
          value={draft}
          readOnly={pending === 'send' || isRunning}
          onChange={(event) => {
            setDraft(event.target.value);
            setError(null);
            setSendError(false);
          }}
          onKeyDown={(event) => {
            if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing || event.keyCode === 229) return;
            event.preventDefault();
            if (canSend) event.currentTarget.form?.requestSubmit();
          }}
          placeholder={t('promptPlaceholder')}
          aria-describedby={issue ? 'prompt-hint composer-availability' : 'prompt-hint'}
        />

        {displayedError && <p className="composer-error" role="alert">{displayedError}</p>}
        {hasRetry && (
          <div className="composer-availability">
            <span role="status">{t(retryTurn && retryAfterDispatch ? 'retryAfterDispatch' : 'draftReadyToRetry')}</span>
            <button type="button" disabled={Boolean(pending) || updatingAgent} onClick={() => void runAction('send', async () => {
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
            (panel === 'agent' ? agentTrigger : advancedTrigger).current?.focus();
          }}>
            <div className="composer-picker">
              <button type="button" ref={agentTrigger} className="composer-control agent-trigger"
                aria-expanded={panel === 'agent'} aria-controls={panel === 'agent' ? 'composer-agents' : undefined}
                disabled={pending === 'send'} onClick={() => setPanel(panel === 'agent' ? null : 'agent')}>
                <Icon name="bot" />
                <span className="agent-trigger-label">{pickerLabel}</span>
                {ready && <span className="agent-ready"><i />{t('ready')}</span>}
                <Icon name="chevron" className="control-chevron" />
              </button>
              {panel === 'agent' && (
                <div id="composer-agents" className="composer-popover menu-surface animate-kabin-enter" role="group" aria-label={t('agentPicker')}>
                  <h2>{t(isFanOut ? 'chooseAgents' : 'chooseAgent')}</h2>
                  {locked ? <p>{t('agentLocked')}</p> : isFanOut && <p>{t('fanoutHint')}</p>}
                  {!locked && scan !== 'done' && <p>{t(scan === 'scanning' ? 'scanningAgents' : 'scanFailed')}</p>}
                  {choices.length === 0 && scan === 'done' && <p>{t('noAgents')}</p>}
                  <div className="agent-choices">
                    {choices.map((cli) => {
                      const checked = cliIds.includes(cli.id);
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
              )}
            </div>

            <div className="composer-picker">
              <button type="button" ref={advancedTrigger} className="composer-control advanced-trigger"
                disabled={pending === 'send'} aria-expanded={panel === 'advanced'}
                aria-controls={panel === 'advanced' ? 'composer-advanced' : undefined}
                onClick={() => setPanel(panel === 'advanced' ? null : 'advanced')}>
                <Icon name="settings" /><span>{t('advanced')}</span>
                {advancedSummary && <span className="advanced-summary">{advancedSummary}</span>}
                <Icon name="chevron" className="control-chevron" />
              </button>
              {panel === 'advanced' && (
                <div id="composer-advanced" className="composer-popover advanced-popover menu-surface animate-kabin-enter" role="group" aria-label={t('advanced')}>
                  <h2>{t('advanced')}</h2>
                  {locked && <p>{t('agentLocked')}</p>}
                  <fieldset className="advanced-group" disabled={locked}>
                    <legend>{t('mode')}</legend>
                    <div className="mode-options">
                      {(['single', 'fanout'] as const).map((option) => (
                        <label key={option} className="advanced-option menu-row">
                          <input type="radio" className="sr-only" name="composer-mode" value={option}
                            checked={mode === option} onChange={() => setMode(option)} />
                          <Icon name={option === 'single' ? 'bot' : 'branch'} />
                          <span>{t(option)}</span>
                          {mode === option && <Icon name="check" className="advanced-check" />}
                        </label>
                      ))}
                    </div>
                  </fieldset>
                  <fieldset className="advanced-group" disabled={locked}>
                    <legend>{t('permissions')}</legend>
                    {([
                      ['ask_all', 'askAll', 'askAllDetail'],
                      ['worktree_edits', 'worktreeEdits', 'worktreeEditsDetail'],
                    ] as const).map(([option, label, detail]) => (
                      <label key={option} className="advanced-option permission-option menu-row">
                        <input type="radio" className="sr-only" name="composer-permissions" value={option}
                          checked={preset === option} aria-labelledby={`${option}-label`} aria-describedby={`${option}-detail`}
                          onChange={() => setPreset(option)} />
                        <span className="permission-copy">
                          <span id={`${option}-label`}>{t(label)}</span>
                          <small id={`${option}-detail`}>{t(detail)}</small>
                        </span>
                        {preset === option && <Icon name="check" className="advanced-check" />}
                      </label>
                    ))}
                  </fieldset>
                </div>
              )}
            </div>
          </div>

          <div className="composer-actions">
            {activeConversationId && runStatus === 'ReadyForApply' && !canStartFresh && (
              <button type="button" className="apply-action" disabled={Boolean(pending)}
                onClick={() => void runAction('apply', onApply)}>
                <Icon name="check" /> {t(pending === 'apply' ? 'applying' : 'applyChanges')}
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
      <div className="composer-hint" id="prompt-hint">
        <span><kbd>Enter</kbd> {t('enterToSend')}</span><i /><span><kbd>Shift</kbd> + <kbd>Enter</kbd> {t('enterForNewline')}</span>
      </div>
    </div>
  );
}
