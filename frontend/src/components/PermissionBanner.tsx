import React from 'react';
import { useKabinStore } from '../stores/useKabinStore';
import type { PermissionDecision } from '../types/kabin';

interface PermissionBannerProps {
  onRespond: (reqId: string, decision: PermissionDecision) => Promise<void>;
}

export const PermissionBanner: React.FC<PermissionBannerProps> = ({ onRespond }) => {
  const pending = useKabinStore((s) => s.pendingPermissions);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);
  const setActiveTab = useKabinStore((s) => s.setActiveTab);

  if (pending.length === 0) {
    return null;
  }

  const current = pending[0];

  return (
    <div className="flex items-center justify-between gap-4 border-b border-amber-500/40 bg-amber-950/80 px-4 py-2 text-sm text-amber-100">
      <div className="flex items-center gap-3 overflow-hidden">
        <span className="rounded bg-amber-500 px-2 py-0.5 text-xs font-semibold text-slate-950">
          PERMISSION ({pending.length})
        </span>
        <span className="font-mono text-xs text-amber-300">{current.agentId}</span>
        <span className="truncate">
          {current.toolClass}: {current.command || current.targetPath || current.title || 'Action requested'}
        </span>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <button
          onClick={() => {
            setSelectedAgentId(current.agentId);
            setActiveTab('audit');
          }}
          className="rounded border border-amber-400/40 px-2.5 py-1 text-xs hover:bg-amber-900"
        >
          Inspect
        </button>
        <button
          onClick={() => void onRespond(current.id, 'AllowOnce')}
          className="rounded bg-emerald-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-emerald-500"
        >
          Allow Once
        </button>
        <button
          onClick={() => void onRespond(current.id, 'AllowSession')}
          className="rounded bg-sky-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-sky-500"
        >
          Allow Session
        </button>
        <button
          onClick={() => void onRespond(current.id, 'Deny')}
          className="rounded bg-rose-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-rose-500"
        >
          Deny
        </button>
      </div>
    </div>
  );
};
