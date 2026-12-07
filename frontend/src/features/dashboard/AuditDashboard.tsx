import React, { useEffect, useRef, useState } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { Icon } from '../../components/Icon';
import { useText } from '../../i18n';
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
  const t = useText();
  const activeRunId = useKabinStore((s) => s.activeRunId);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const overlappingFiles = useKabinStore((s) => s.overlappingFiles);
  const agentsById = useKabinStore((s) => s.agentsById);

  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [applyStatus, setApplyStatus] = useState<{ agent: string } | { error: string } | null>(null);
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
      setApplyStatus({ agent: selectedAgentId });
    } catch (err) {
      setApplyStatus({ error: String(err) });
    }
  };

  return (
    <div className="workspace-detail audit-view">
      <div className="detail-intro flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-accent">{t('audit')}</h1>
          <p>{selectedAgentId ? t('showingEvents', { agent: selectedAgentId }) : t('auditDescription')}</p>
        </div>
        {activeRunId && selectedAgentId && agentsById[selectedAgentId]?.diffCount > 0 && (
          <button
            onClick={() => void handleApply()}
            className="apply-action"
          >
            {t('applyToBranch')}
          </button>
        )}
      </div>

      {overlappingFiles.length > 0 && (
        <div className="border-b border-amber-300 bg-amber-50 px-4 py-2 text-xs text-amber-900">
          {t('overlaps')}: <span className="font-mono">{overlappingFiles.join(', ')}</span>
        </div>
      )}

      {applyStatus && (
        <div className="rounded-lg border border-[var(--color-border)] bg-[var(--color-muted)] px-4 py-2 text-xs" role="status">
          {'agent' in applyStatus ? t('applySucceeded', applyStatus) : `${t('applyFailed')} ${applyStatus.error}`}
        </div>
      )}

      <div ref={parentRef} className="audit-events">
        {filtered.length === 0 ? (
          <div className="audit-empty">
            <Icon name="audit" />
            <strong>{t('noAuditEvents')}</strong>
            <p>{t(activeRunId ? 'noTurnEvents' : 'startForAudit')}</p>
          </div>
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
                  <div className="rounded-xl border border-[var(--color-border)] bg-[var(--color-card)] p-2.5 font-mono text-xs shadow-sm">
                    <div className="flex justify-between text-[10px] text-[var(--color-muted-foreground)]">
                      <span>
                        <span className="font-semibold text-[var(--color-primary)]">{ev.agentId}</span> • {ev.kind}
                      </span>
                      <span>#{ev.id}</span>
                    </div>
                    <div className="mt-1 truncate">{ev.payloadJson}</div>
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
