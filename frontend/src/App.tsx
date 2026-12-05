import React, { useCallback, useEffect, useState } from 'react';
import { CliSetupModal } from './components/CliSetupModal';
import { PermissionBanner } from './components/PermissionBanner';
import { ChatPanel } from './features/chat/ChatPanel';
import { AuditDashboard } from './features/dashboard/AuditDashboard';
import { OfficeScene } from './features/office3d/OfficeScene';
import { PipelineView } from './features/workflow/PipelineView';
import { useKabinStore } from './stores/useKabinStore';
import type {
  AuditPage,
  CLIStatus,
  PendingPermission,
  PermissionDecision,
  RunSpec,
  StreamDelta,
  TelemetrySnapshot,
} from './types/kabin';

interface WailsAppBridge {
  DiscoverCLIs?: () => Promise<CLIStatus[]>;
  InstallAdapter?: (id: string) => Promise<void>;
  StartRun?: (spec: RunSpec) => Promise<string>;
  CancelRun?: (runId: string) => Promise<void>;
  RespondPermission?: (reqId: string, decision: PermissionDecision) => Promise<void>;
  GetRunAudit?: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  ApplyWorkerDiff?: (runId: string, agentId: string) => Promise<void>;
}

const getAppBridge = (): WailsAppBridge =>
  ((window as unknown as { go?: { main?: { App?: WailsAppBridge } } }).go?.main?.App) ?? {};

export function App() {
  const activeTab = useKabinStore((s) => s.activeTab);
  const runStatus = useKabinStore((s) => s.runStatus);
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const setActiveTab = useKabinStore((s) => s.setActiveTab);
  const setCLIs = useKabinStore((s) => s.setCLIs);
  const applyTelemetry = useKabinStore((s) => s.applyTelemetry);
  const appendStreamDelta = useKabinStore((s) => s.appendStreamDelta);
  const enqueuePermission = useKabinStore((s) => s.enqueuePermission);
  const resolvePermissionLocally = useKabinStore((s) => s.resolvePermissionLocally);

  const [cliModalOpen, setCliModalOpen] = useState(false);

  const refreshCLIs = useCallback(async () => {
    const bridge = getAppBridge();
    if (!bridge.DiscoverCLIs) return;
    const list = await bridge.DiscoverCLIs();
    setCLIs(list ?? []);
  }, [setCLIs]);

  useEffect(() => {
    void refreshCLIs();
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
  }, [refreshCLIs, applyTelemetry, appendStreamDelta, enqueuePermission]);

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

  return (
    <div className="flex h-screen flex-col bg-slate-950 text-slate-100">
      <header className="flex items-center justify-between border-b border-slate-800 px-4 py-2.5">
        <div className="flex items-center gap-4">
          <span className="text-sm font-bold tracking-wide text-slate-100">KABIN</span>
          <nav className="flex gap-1">
            {(
              [
                ['office3d', '3D Office'],
                ['pipeline', 'Pipeline'],
                ['audit', 'Audit & Chat'],
              ] as const
            ).map(([id, label]) => (
              <button
                key={id}
                onClick={() => setActiveTab(id)}
                className={`rounded-md px-3 py-1 text-xs font-medium transition ${
                  activeTab === id
                    ? 'bg-sky-600 text-white'
                    : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
                }`}
              >
                {label}
              </button>
            ))}
          </nav>
        </div>

        <div className="flex items-center gap-2">
          <span className="font-mono text-xs text-slate-400">{runStatus}</span>
          {activeRunId && (
            <button
              onClick={() => void getAppBridge().CancelRun?.(activeRunId)}
              className="rounded border border-rose-500/40 px-2.5 py-1 text-xs text-rose-300 hover:bg-rose-950"
            >
              Cancel Run
            </button>
          )}
          <button
            onClick={() => setCliModalOpen(true)}
            className="rounded border border-slate-700 px-2.5 py-1 text-xs text-slate-200 hover:bg-slate-800"
          >
            CLIs &amp; Adapters
          </button>
        </div>
      </header>

      <PermissionBanner onRespond={handleRespondPermission} />

      <main className="flex-1 overflow-hidden">
        {activeTab === 'office3d' && <OfficeScene />}
        {activeTab === 'pipeline' && <PipelineView />}
        {activeTab === 'audit' && (
          <div className="grid h-full grid-cols-1 md:grid-cols-2">
            <ChatPanel />
            <AuditDashboard
              onFetchAudit={handleFetchAudit}
              onApplyDiff={handleApplyDiff}
            />
          </div>
        )}
      </main>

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
