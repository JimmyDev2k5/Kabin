import React, { useEffect, useRef, useState } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { useKabinStore } from '../../stores/useKabinStore';
import type { AuditEvent, AuditPage } from '../../types/kabin';

interface AuditDashboardProps {
  onFetchAudit: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  onApplyDiff: (runId: string, agentId: string) => Promise<void>;
}

export const AuditDashboard: React.FC<AuditDashboardProps> = ({
  onFetchAudit,
  onApplyDiff,
}) => {
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const overlappingFiles = useKabinStore((s) => s.overlappingFiles);
  const agentsById = useKabinStore((s) => s.agentsById);

  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [applyStatus, setApplyStatus] = useState<string | null>(null);
  const parentRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!activeRunId) {
      setEvents([]);
      return;
    }
    let cancelled = false;
    void onFetchAudit(activeRunId, 0, 200).then((page) => {
      if (!cancelled) {
        setEvents(page.events);
      }
    });
    return () => {
      cancelled = true;
    };
  }, [activeRunId, onFetchAudit]);

  const filtered = selectedAgentId
    ? events.filter((e) => e.agentId === selectedAgentId)
    : events;

  const rowVirtualizer = useVirtualizer({
    count: filtered.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 68,
    overscan: 8,
  });

  const handleApply = async () => {
    if (!activeRunId || !selectedAgentId) return;
    setApplyStatus(null);
    try {
      await onApplyDiff(activeRunId, selectedAgentId);
      setApplyStatus(`Applied ${selectedAgentId} diff to target branch.`);
    } catch (err) {
      setApplyStatus(`Apply failed: ${String(err)}`);
    }
  };

  return (
    <div className="flex h-full flex-col bg-slate-950">
      <div className="flex items-center justify-between border-b border-slate-800 px-4 py-2.5">
        <div className="text-sm font-semibold text-slate-100">
          Audit &amp; Diffs {selectedAgentId ? `• ${selectedAgentId}` : ''}
        </div>
        {activeRunId && selectedAgentId && agentsById[selectedAgentId]?.diffCount > 0 && (
          <button
            onClick={() => void handleApply()}
            className="rounded bg-emerald-600 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-500"
          >
            Apply to Target Branch
          </button>
        )}
      </div>

      {overlappingFiles.length > 0 && (
        <div className="border-b border-amber-500/30 bg-amber-950/30 px-4 py-2 text-xs text-amber-200">
          Overlapping files across workers: {overlappingFiles.join(', ')}
        </div>
      )}

      {applyStatus && (
        <div className="border-b border-slate-800 bg-slate-900 px-4 py-1.5 text-xs text-slate-200">
          {applyStatus}
        </div>
      )}

      <div ref={parentRef} className="flex-1 overflow-auto p-4">
        {filtered.length === 0 ? (
          <p className="text-xs text-slate-500">No persisted audit events yet.</p>
        ) : (
          <div
            style={{
              height: `${rowVirtualizer.getTotalSize()}px`,
              width: '100%',
              position: 'relative',
            }}
          >
            {rowVirtualizer.getVirtualItems().map((virtualRow) => {
              const ev = filtered[virtualRow.index];
              return (
                <div
                  key={ev.id}
                  style={{
                    position: 'absolute',
                    top: 0,
                    left: 0,
                    width: '100%',
                    transform: `translateY(${virtualRow.start}px)`,
                  }}
                  className="pb-2"
                >
                  <div className="rounded border border-slate-800 bg-slate-900/70 p-2 font-mono text-xs">
                    <div className="flex justify-between text-[10px] text-slate-500">
                      <span>
                        {ev.agentId} • {ev.kind}
                      </span>
                      <span>#{ev.id}</span>
                    </div>
                    <div className="mt-1 truncate text-slate-300">{ev.payloadJson}</div>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
};
