import { useEffect, useRef, useState } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { Icon } from '../../components/Icon';
import { useText } from '../../i18n';
import type { AuditEvent, AuditPage, FileDiffEntry, FileDiffPage } from '../../types/kabin';

interface AuditDashboardProps {
  runId?: string;
  agentId: string | null;
  overlaps: string[];
  status?: string;
  initialView: 'activity' | 'changes';
  historical: boolean;
  canApply: boolean;
  onFetchAudit: (runId: string, cursor: number, limit: number) => Promise<AuditPage>;
  onApplyDiff: (runId: string, agentId: string) => Promise<void>;
  onListDiffs: (runId: string, agentId: string, after: number) => Promise<FileDiffPage>;
  onFetchDiff: (runId: string, diffId: number) => Promise<string>;
}

function AuditChanges({ runId, agentId, status, onListDiffs, onFetchDiff }: Pick<AuditDashboardProps,
  'agentId' | 'status' | 'onListDiffs' | 'onFetchDiff'> & { runId: string }) {
  const t = useText();
  const [page, setPage] = useState<FileDiffPage>();
  const [chosen, setChosen] = useState<FileDiffEntry>();
  const [patch, setPatch] = useState<{ id: number; text: string }>();
  const [failure, setFailure] = useState<'list' | 'patch'>();
  const [morePending, setMorePending] = useState(false);
  const pageGeneration = useRef(0);

  useEffect(() => {
    const generation = ++pageGeneration.current;
    setFailure(undefined);
    void onListDiffs(runId, agentId ?? '', 0).then((next) => {
      if (pageGeneration.current === generation) setPage(next);
    }).catch(() => {
      if (pageGeneration.current === generation) setFailure('list');
    });
    return () => { pageGeneration.current++; };
  }, [runId, agentId, status, onListDiffs]);

  useEffect(() => {
    if (!chosen) return;
    let cancelled = false;
    void onFetchDiff(runId, chosen.id).then((text) => {
      if (!cancelled) setPatch({ id: chosen.id, text });
    }).catch(() => {
      if (!cancelled) setFailure('patch');
    });
    return () => { cancelled = true; };
  }, [runId, chosen, onFetchDiff]);

  const loadMore = async () => {
    if (!page?.nextAfter || morePending) return;
    const generation = pageGeneration.current;
    setMorePending(true);
    try {
      const next = await onListDiffs(runId, agentId ?? '', page.nextAfter);
      if (pageGeneration.current === generation) setPage({ ...next, files: [...page.files, ...next.files] });
    } catch {
      if (pageGeneration.current === generation) setFailure('list');
    } finally {
      setMorePending(false);
    }
  };

  if (!page?.files.length) {
    return <p className="audit-empty-message" role={failure ? 'alert' : 'status'}>
      {t(failure ? 'auditLoadError' : page ? 'auditNoChanges' : 'loadingChat')}
    </p>;
  }

  return (
    <div className="audit-diff-browser">
      <div className="audit-diff-list" aria-label={t('auditChanges')}>
        {page.files.map((file) => (
          <button key={file.id} type="button" aria-pressed={chosen?.id === file.id}
            onClick={() => {
              setFailure(undefined);
              if (chosen?.id !== file.id || failure === 'patch') setChosen({ ...file });
            }}>
            <Icon name="file" /><span>{file.filePath}{!agentId && <small>{file.agentId}</small>}</span>
            <small>{file.status}</small>
          </button>
        ))}
        {!!page.nextAfter && <button type="button" disabled={morePending} onClick={() => void loadMore()}>{t('auditLoadMore')}</button>}
        {failure === 'list' && <p role="alert">{t('auditLoadError')}</p>}
      </div>
      <div className="audit-diff-content">
        {chosen ? <>
          <h2>{chosen.filePath}</h2>
          {failure === 'patch' ? <p role="alert">{t('auditLoadError')}</p> : patch?.id === chosen.id
            ? <pre tabIndex={0} aria-label={chosen.filePath}>{patch.text || t('auditNoChanges')}</pre>
            : <p role="status">{t('loadingChat')}</p>}
        </> : <p>{t('auditChooseFile')}</p>}
      </div>
    </div>
  );
}

export function AuditDashboard({
  runId, agentId, overlaps, status, initialView, historical, canApply, onFetchAudit, onApplyDiff, onListDiffs, onFetchDiff,
}: AuditDashboardProps) {
  const t = useText();
  const [view, setView] = useState(initialView);
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [failed, setFailed] = useState(false);
  const [applying, setApplying] = useState(false);
  const [applyStatus, setApplyStatus] = useState<{ agent: string } | { error: string } | null>(null);
  const parentRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!runId || view !== 'activity') return;
    let cancelled = false;
    setFailed(false);
    void onFetchAudit(runId, 0, 200).then((page) => {
      if (!cancelled) setEvents(page.events);
    }).catch(() => {
      if (!cancelled) setFailed(true);
    });
    return () => { cancelled = true; };
  }, [runId, view, status, onFetchAudit]);

  const filtered = agentId ? events.filter((event) => event.agentId === agentId) : events;
  const rowVirtualizer = useVirtualizer({
    count: filtered.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 68,
    overscan: 8,
  });

  const handleApply = async () => {
    if (!runId || !agentId || !canApply || applying) return;
    setApplyStatus(null);
    setApplying(true);
    try {
      await onApplyDiff(runId, agentId);
      setApplyStatus({ agent: agentId });
    } catch (err) {
      setApplyStatus({ error: String(err) });
    } finally {
      setApplying(false);
    }
  };

  return (
    <div className="workspace-detail audit-view">
      <div className="detail-intro flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-accent">{t('audit')}</h1>
          <p>{agentId ? t(view === 'changes' ? 'auditChangesFor' : 'showingEvents', { agent: agentId }) : t('auditDescription')}</p>
        </div>
        {historical && <span className="run-status">{t('auditReadOnly')}</span>}
        {canApply && <button type="button" disabled={applying} onClick={() => void handleApply()} className="apply-action">
          {t('applyToBranch')}
        </button>}
      </div>
      {runId && (
        <div className="audit-switches" role="group" aria-label={t('audit')}>
          <button type="button" aria-pressed={view === 'changes'} onClick={() => setView('changes')}><Icon name="audit" />{t('auditChanges')}</button>
          <button type="button" aria-pressed={view === 'activity'} onClick={() => setView('activity')}><Icon name="activity" />{t('activity')}</button>
        </div>
      )}

      {overlaps.length > 0 && (
        <p className="audit-overlaps">{t('overlaps')} <span>{overlaps.join(', ')}</span></p>
      )}

      {applyStatus && (
        <p className="audit-empty-message" role="status">
          {'agent' in applyStatus ? t('applySucceeded', applyStatus) : `${t('applyFailed')} ${applyStatus.error}`}
        </p>
      )}

      {view === 'changes' && runId ? <AuditChanges
        runId={runId} agentId={agentId} status={status} onListDiffs={onListDiffs} onFetchDiff={onFetchDiff} />
        : <div ref={parentRef} className="audit-events">
          {failed ? <p className="audit-empty-message" role="alert">{t('auditLoadError')}</p> : filtered.length === 0 ? (
            <div className="audit-empty">
              <Icon name="audit" />
              <strong>{t('noAuditEvents')}</strong>
              <p>{t(runId ? 'noTurnEvents' : 'startForAudit')}</p>
            </div>
          ) : (
            <div style={{ height: `${rowVirtualizer.getTotalSize()}px`, width: '100%', position: 'relative' }}>
              {rowVirtualizer.getVirtualItems().map((row) => {
                const event = filtered[row.index];
                return (
                  <div key={event.id} style={{ position: 'absolute', top: 0, left: 0, width: '100%', transform: `translateY(${row.start}px)` }}
                    className="pb-2">
                    <div className="rounded-xl border border-[var(--color-border)] bg-[var(--color-card)] p-2.5 font-mono text-xs shadow-sm">
                      <div className="flex justify-between text-[10px] text-[var(--color-muted-foreground)]">
                        <span><span className="font-semibold text-[var(--color-primary)]">{event.agentId}</span> · {event.kind}</span>
                        <span>#{event.id}</span>
                      </div>
                      <div className="mt-1 truncate">{event.payloadJson}</div>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>}
    </div>
  );
}
