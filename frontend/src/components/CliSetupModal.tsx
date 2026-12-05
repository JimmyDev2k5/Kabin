import { useEffect, useRef, useState } from 'react';
import { availabilityText, useText } from '../i18n';
import { useKabinStore } from '../stores/useKabinStore';
import { Icon } from './Icon';

interface CliSetupModalProps {
  open: boolean;
  onClose: () => void;
  onRefresh: () => Promise<void>;
  onInstallAdapter: (id: string) => Promise<void>;
}

export function CliSetupModal({ open, onClose, onRefresh, onInstallAdapter }: CliSetupModalProps) {
  const t = useText();
  const dialog = useRef<HTMLDialogElement>(null);
  const clis = useKabinStore((s) => s.clis);
  const scan = useKabinStore((s) => s.agentScan);
  const [pending, setPending] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const element = dialog.current;
    if (!element) return;
    if (open && !element.open) element.showModal();
    if (!open && element.open) element.close();
  }, [open]);

  const run = async (id: string, action: () => Promise<void>) => {
    setPending(id);
    setError(null);
    try {
      await action();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setPending(null);
    }
  };

  return (
    <dialog ref={dialog} className="cli-dialog" aria-labelledby="cli-dialog-title" onCancel={(event) => {
      event.preventDefault();
      onClose();
    }}>
      <header className="cli-dialog-header">
        <h2 id="cli-dialog-title"><Icon name="bot" /> {t('manageAgents')}</h2>
        <button type="button" className="activity-toggle" disabled={pending !== null || scan === 'scanning'}
          onClick={() => void run('refresh', onRefresh)}>
          <Icon name="refresh" />{t(scan === 'scanning' ? 'scanning' : 'rescan')}
        </button>
        <button type="button" className="icon-button" onClick={onClose} aria-label={t('closeAgentSettings')}>
          <Icon name="close" />
        </button>
      </header>
      {error && <p className="composer-error" role="alert">{t('agentSetupFailed')} {error}</p>}
      <div className="cli-dialog-list">
        {scan === 'scanning' && <p role="status">{t('scanningAgents')}</p>}
        {scan === 'error' && <p role="status">{t('scanFailed')}</p>}
        {scan === 'done' && <p>{t(clis.length === 0 ? 'noAgents' : 'readyExplanation')}</p>}
        {[...clis.filter((cli) => cli.status === 'Ready'), ...clis.filter((cli) => cli.status !== 'Ready')].map((cli) => (
          <div key={cli.id} className="cli-dialog-row">
            <div>
              <strong>{cli.name}</strong>
              <code>{cli.binary}</code>
              <span className="cli-status" data-status={scan === 'done' ? cli.status : undefined}>
                {t(scan === 'done' ? availabilityText[cli.status] ?? 'unavailable' : scan === 'scanning' ? 'scanning' : 'probeFailed')}
              </span>
              {cli.status === 'AuthRequired' && <p>{t('signInHelp')}</p>}
              {cli.detail && cli.status !== 'Ready' && <p>{cli.detail}</p>}
            </div>
            {cli.status === 'MissingAdapter' && cli.adapterPkg && (
              <button type="button" className="activity-toggle" disabled={pending !== null || scan === 'scanning'}
                onClick={() => void run(cli.id, () => onInstallAdapter(cli.id))}>
                {t(pending === cli.id ? 'installing' : 'installAdapter')}
              </button>
            )}
          </div>
        ))}
      </div>
    </dialog>
  );
}
