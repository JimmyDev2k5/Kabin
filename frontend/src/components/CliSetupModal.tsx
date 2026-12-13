import { useEffect, useRef, useState } from 'react';
import { availabilityText, useText, type Message } from '../i18n';
import { useKabinStore } from '../stores/useKabinStore';
import type { CLIStatus } from '../types/kabin';
import { Icon } from './Icon';

const guides: Record<string, { install: string; signIn?: string; access: string }> = {
  gemini: { install: 'https://geminicli.com/docs/get-started/installation/', signIn: 'https://geminicli.com/docs/get-started/authentication/', access: 'https://geminicli.com/' },
  claude: { install: 'https://code.claude.com/docs/en/setup', signIn: 'https://code.claude.com/docs/en/authentication', access: 'https://code.claude.com/docs/en/authentication' },
  codex: { install: 'https://learn.chatgpt.com/docs/cli', access: 'https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan' },
  opencode: { install: 'https://opencode.ai/docs/', access: 'https://opencode.ai/docs/models/' },
  agy: { install: 'https://antigravity.google/docs/getting-started/', signIn: 'https://antigravity.google/docs/cli/acp/', access: 'https://antigravity.google/pricing' },
};

const statusHelp: Partial<Record<CLIStatus['status'], Message>> = {
  AuthRequired: 'signInHelp',
  MissingAdapter: 'adapterPrepareHint',
  NeedsRuntime: 'agentNodeHint',
  NotInstalled: 'agentInstallHint',
  ProbeFailed: 'scanFailed',
  UpdateRequired: 'agentUpdateHint',
};

function externalGuide(url: string) {
  const native = (window as Window & { runtime?: { BrowserOpenURL?: (url: string) => void } }).runtime?.BrowserOpenURL;
  if (native) native(url);
  else window.open(url, '_blank', 'noopener,noreferrer');
}

interface CliSetupModalProps {
  open: boolean;
  onClose: () => void;
  setup: Record<string, { pending?: boolean; error?: string }>;
  onConnect: (id?: string) => Promise<void>;
  onUpdate: (id: string) => Promise<void>;
  onUseAgent: (id: string) => void;
  updatingAgent: string | null;
}

export function CliSetupModal({ open, onClose, setup, onConnect, onUpdate, onUseAgent, updatingAgent }: CliSetupModalProps) {
  const t = useText();
  const dialog = useRef<HTMLDialogElement>(null);
  const clis = useKabinStore((s) => s.clis);
  const scan = useKabinStore((s) => s.agentScan);
  const hasConversation = useKabinStore((s) => s.activeConversationId !== null);
  const runStatus = useKabinStore((s) => s.runStatus);
  const [requested, setRequested] = useState(false);
  const [updates, setUpdates] = useState<Record<string, { error?: string }>>({});
  const busy = requested || updatingAgent !== null || Object.values(setup).some((agent) => agent.pending);
  const turnRunning = ['Snapshotting', 'FanOut', 'WaitingWorkers', 'OverlapCheck'].includes(runStatus);

  useEffect(() => {
    const element = dialog.current;
    if (!element) return;
    if (open && !element.open) element.showModal();
    if (!open && element.open) element.close();
  }, [open]);

  const run = async (id?: string) => {
    setRequested(true);
    try {
      await onConnect(id);
    } catch {
      // Discovery reports failures in the shared status area.
    } finally {
      setRequested(false);
    }
  };

  const ready = clis.filter((cli) => cli.status === 'Ready');
  const attention = clis.filter((cli) => cli.status !== 'Ready' && cli.status !== 'NotInstalled');
  const missing = clis.filter((cli) => cli.status === 'NotInstalled');

  async function update(id: string) {
    try {
      await onUpdate(id);
      setUpdates((prev) => ({ ...prev, [id]: {} }));
    } catch (error) {
      setUpdates((prev) => ({ ...prev, [id]: { error: String(error) } }));
    }
  }

  function row(cli: CLIStatus) {
    const { pending, error } = setup[cli.id] ?? {};
    const updating = updatingAgent === cli.id;
    const updated = updates[cli.id];
    const guide = guides[cli.id];
    const link = cli.status === 'NeedsRuntime' ? { label: 'agentNodeGuide' as const, url: 'https://nodejs.org/en/download' } :
      cli.status === 'AuthRequired' && guide ? { label: 'agentSignInGuide' as const, url: guide.signIn ?? guide.install } :
      cli.status === 'NotInstalled' && guide ? { label: 'agentInstallGuide' as const, url: guide.install } :
      (cli.status === 'UpdateRequired' && cli.updateMethod !== 'direct' || updated?.error) && guide ?
        { label: 'agentUpdateGuide' as const, url: guide.install } : null;
    const help = error ? 'agentSetupRetryHint' : statusHelp[cli.status];
    const detail = updated?.error ?? error ?? cli.detail;
    return (
      <div key={cli.id} className="cli-dialog-row">
        <div>
          <div className="cli-row-heading">
            <strong>{cli.name}</strong>
            {cli.version && <span className="cli-version">v{cli.version}</span>}
            <span className="cli-status" data-status={pending || updating ? undefined : cli.status} role={pending || updating ? 'status' : undefined}>
              <i aria-hidden="true" />
              {t(updating ? 'agentUpdating' : pending ? 'connectingAgents' : availabilityText[cli.status])}
            </span>
          </div>
          {!pending && help && (
            <p>{t(help)}</p>
          )}
          {!updating && updated && <p role="status">{t(updated.error ? 'agentUpdateFailed' : 'agentUpdateChecked')}</p>}
          {!pending && detail && (updated?.error || cli.status !== 'Ready' && cli.status !== 'NotInstalled') && (
            <details className="cli-diagnostics">
              <summary>{t('agentDebugDetails')}</summary>
              <p>{detail}</p>
            </details>
          )}
          {guide && cli.status !== 'NotInstalled' && <button type="button" className="cli-info"
            onClick={() => externalGuide(guide.access)}>{t(cli.id === 'opencode' ? 'agentLocalModels' : 'agentLimits')}</button>}
        </div>
        <div className="cli-row-actions">
        {cli.status === 'Ready' && !turnRunning && (
          <button type="button" className="activity-toggle" disabled={updatingAgent !== null}
            onClick={() => onUseAgent(cli.id)}>
            {t(hasConversation ? 'useAgentInNewChat' : 'useAgent')}
          </button>
        )}
        {cli.status === 'MissingAdapter' && cli.adapterPkg && !pending && (
          <button type="button" className="activity-toggle" disabled={busy || scan === 'scanning'}
            onClick={() => void run(cli.id)}>{t(error ? 'retry' : 'connectAgents')}</button>
        )}
        {link && (
          <button type="button" className="activity-toggle" onClick={() => externalGuide(link.url)}>
            {t(link.label)} <Icon name="arrowRight" />
          </button>
        )}
        {cli.updateMethod === 'direct' && (
          <button type="button" className="activity-toggle" disabled={busy || turnRunning || scan === 'scanning'}
            onClick={() => void update(cli.id)}><Icon name="refresh" />{t('agentUpdate')}</button>
        )}
        {cli.updateMethod === 'store' && (
          <button type="button" className="activity-toggle" disabled={busy || turnRunning}
            onClick={() => externalGuide('ms-windows-store://downloadsandupdates')}>{t('agentStoreUpdate')}</button>
        )}
        </div>
      </div>
    );
  }

  return (
    <dialog ref={dialog} className="cli-dialog" aria-labelledby="cli-dialog-title" onCancel={(event) => {
      event.preventDefault();
      onClose();
    }}>
      <header className="cli-dialog-header">
        <h2 id="cli-dialog-title"><Icon name="bot" /> {t('profileManageConnections')}</h2>
        <button type="button" className="activity-toggle" disabled={busy || scan === 'scanning'}
          onClick={() => void run()}>
          <Icon name="refresh" />{t(updatingAgent ? 'agentUpdating' : busy ? 'connectingAgents' : scan === 'scanning' ? 'scanning' : 'connectAgents')}
        </button>
        <button type="button" className="icon-button" onClick={onClose} aria-label={t('closeAgentSettings')}>
          <Icon name="close" />
        </button>
      </header>
      <div className="cli-dialog-list">
        {scan === 'scanning' && <p role="status">{t('scanningAgents')}</p>}
        {scan === 'error' && <p role="status">{t('scanFailed')}</p>}
        {scan === 'done' && <p>{t(ready.length > 0 ? 'readyCount' : 'agentSetupHelp', { count: ready.length })}</p>}
        {clis.length > 0 && <p>{t('agentAccessNote')}</p>}
        {[...ready, ...attention].map(row)}
        {missing.length > 0 && (
          <details className="cli-more" open={ready.length + attention.length === 0}>
            <summary>{t('agentsNotInstalled', { count: missing.length })}</summary>
            <div>{missing.map(row)}</div>
          </details>
        )}
      </div>
    </dialog>
  );
}
