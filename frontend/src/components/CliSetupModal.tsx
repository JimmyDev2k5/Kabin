import React from 'react';
import { useKabinStore } from '../stores/useKabinStore';

interface CliSetupModalProps {
  open: boolean;
  onClose: () => void;
  onRefresh: () => Promise<void>;
  onInstallAdapter: (id: string) => Promise<void>;
}

const statusColors: Record<string, string> = {
  Ready: 'bg-emerald-500/20 text-emerald-300 border-emerald-500/40',
  AuthRequired: 'bg-amber-500/20 text-amber-300 border-amber-500/40',
  MissingAdapter: 'bg-sky-500/20 text-sky-300 border-sky-500/40',
  NotInstalled: 'bg-slate-800 text-slate-400 border-slate-700',
};

export const CliSetupModal: React.FC<CliSetupModalProps> = ({
  open,
  onClose,
  onRefresh,
  onInstallAdapter,
}) => {
  const clis = useKabinStore((s) => s.clis);

  if (!open) {
    return null;
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
      <div className="w-full max-w-xl rounded-xl border border-slate-800 bg-slate-900 p-5 shadow-2xl">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-base font-semibold text-slate-100">
            Local Subscription CLIs &amp; Adapters
          </h2>
          <div className="flex gap-2">
            <button
              onClick={() => void onRefresh()}
              className="rounded border border-slate-700 px-2.5 py-1 text-xs text-slate-200 hover:bg-slate-800"
            >
              Re-scan
            </button>
            <button
              onClick={onClose}
              className="rounded border border-slate-700 px-2.5 py-1 text-xs text-slate-300 hover:bg-slate-800"
            >
              Close
            </button>
          </div>
        </div>

        <div className="space-y-2.5">
          {clis.map((cli) => (
            <div
              key={cli.id}
              className="flex items-center justify-between rounded-lg border border-slate-800 bg-slate-950/70 px-3.5 py-2.5"
            >
              <div>
                <div className="flex items-center gap-2">
                  <span className="font-medium text-slate-100">{cli.name}</span>
                  <span className="font-mono text-xs text-slate-500">({cli.binary})</span>
                  <span
                    className={`rounded border px-1.5 py-0.5 text-[11px] ${
                      statusColors[cli.status] ?? statusColors.NotInstalled
                    }`}
                  >
                    {cli.status}
                  </span>
                </div>
                {cli.detail && <p className="mt-0.5 text-xs text-slate-400">{cli.detail}</p>}
              </div>

              {cli.status === 'MissingAdapter' && cli.adapterPkg && (
                <button
                  onClick={() => void onInstallAdapter(cli.id)}
                  className="rounded bg-sky-600 px-3 py-1 text-xs font-medium text-white hover:bg-sky-500"
                >
                  Install Adapter
                </button>
              )}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};
