import React, { useState } from 'react';
import { useText } from '../i18n';
import { useKabinStore } from '../stores/useKabinStore';
import type { PendingPermission, PermissionDecision } from '../types/kabin';

interface PermissionBannerProps {
  requestId?: string;
  onInspect: (request: PendingPermission) => void;
  onRespond: (reqId: string, decision: PermissionDecision) => Promise<void>;
}

export const PermissionBanner: React.FC<PermissionBannerProps> = ({ requestId, onInspect, onRespond }) => {
  const t = useText();
  const requests = useKabinStore((s) => s.pendingPermissions);
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const [inFlight, setInFlight] = useState<string>();
  const [failedRequest, setFailedRequest] = useState<string>();

  const asked = requests.find((request) => request.id === requestId);
  const pending = requests.filter((request) => request.runId === (asked?.runId ?? activeRunId));
  const current = asked ?? pending[0];
  if (!current) return null;
  const respond = async (decision: PermissionDecision) => {
    setInFlight(current.id);
    setFailedRequest(undefined);
    try {
      await onRespond(current.id, decision);
    } catch {
      setFailedRequest(current.id);
    } finally {
      setInFlight(undefined);
    }
  };

  return (
    <div id="kabin-permission-banner" tabIndex={-1} aria-label={t('waitingPermission')}
      className="permission-banner animate-kabin-enter flex flex-wrap items-center justify-between gap-2 border-b border-amber-300 bg-amber-50 px-4 py-2 text-sm text-amber-950">
      <div className="flex min-w-0 flex-wrap items-center gap-3">
        <span className="rounded-md bg-amber-200 px-2 py-0.5 text-xs font-semibold text-amber-950">
          {t('permissionCount', { count: pending.length })}
        </span>
        <span className="font-mono text-xs font-semibold text-amber-800">{current.agentId}</span>
        <span className="min-w-0 whitespace-pre-wrap break-all text-xs">
          {current.command || current.targetPath || current.title || t('actionRequested')}
        </span>
      </div>
      <div className="flex flex-wrap items-center gap-1.5">
        <button
          onClick={() => onInspect(current)}
          className="rounded-lg border border-amber-300 bg-white px-2.5 py-1 text-xs font-medium text-amber-900 hover:bg-amber-100"
        >
          {t('agentActivity')}
        </button>
        {current.mode !== 'deny' && <button
          disabled={Boolean(inFlight)}
          onClick={() => void respond('AllowOnce')}
          className="rounded-lg bg-[var(--color-primary)] px-2.5 py-1 text-xs font-semibold text-white hover:bg-[var(--color-primary-hover)]"
        >
          {t('allowOnce')}
        </button>}
        {!current.mode && <button
          disabled={Boolean(inFlight)}
          onClick={() => void respond('AllowSession')}
          className="rounded-lg border border-[var(--color-outline)] bg-[var(--color-tint)] px-2.5 py-1 text-xs font-semibold text-[var(--color-primary)] hover:bg-[var(--color-tint-hover)]"
        >
          {t('allowSession')}
        </button>}
        <button
          disabled={Boolean(inFlight)}
          onClick={() => void respond('Deny')}
          className="rounded-lg bg-[var(--color-destructive)] px-2.5 py-1 text-xs font-semibold text-white hover:bg-rose-900"
        >
          {t('deny')}
        </button>
      </div>
      {failedRequest === current.id && <p className="w-full text-xs" role="alert">{t('permissionResponseFailed')}</p>}
    </div>
  );
};
