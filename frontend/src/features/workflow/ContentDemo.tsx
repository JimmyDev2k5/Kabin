import { Background, Controls, Handle, MarkerType, Position, ReactFlow, type Edge, type Node, type NodeProps } from '@xyflow/react';
import '@xyflow/react/dist/base.css';
import { Icon, type IconName } from '../../components/Icon';
import { useText, type Message } from '../../i18n';
import { CopyChatText } from '../chat/ChatMarkdown';
import type { ContentDemoState, DemoError, DemoRun, DemoStep } from './useContentDemo';
import './contentDemo.css';

const runLabels: Record<DemoRun['status'], Message> = {
  running: 'running', approved: 'demoPass', needs_review: 'demoReviewLimit',
  failed: 'failed', cancelled: 'cancelled', interrupted: 'demoInterrupted',
};
const errorLabels: Partial<Record<DemoError, Message>> = {
  provider: 'demoProviderError', invalid_reply: 'demoInvalidReply', timeout: 'demoTimeout',
  sign_in: 'demoSignIn', quota: 'demoQuota', billing: 'demoBilling', rate_limit: 'demoRate', storage: 'demoStorageError',
};
type GraphStatus = DemoStep | 'pending' | 'waiting';
const stepLabels: Record<GraphStatus, Message> = {
  pending: 'pipelineQueue', running: 'running', done: 'done', failed: 'failed', waiting: 'demoReviewLimit', stopped: 'cancelled',
};
const stepIcons: Record<GraphStatus, IconName> = {
  pending: 'pause', running: 'activity', done: 'check', failed: 'alert', waiting: 'alert', stopped: 'stopsquare',
};

function latestDraft(run?: DemoRun | null) {
  return run?.rounds.slice().reverse().find((round) => round.draft);
}

type EditorialNode = Node<{ title: string; status: string; state: GraphStatus; icon: IconName }, 'editorial'>;
const nodeTypes = { editorial: EditorialStage };
const fitOptions = { padding: 0.14, maxZoom: 1.12 };

function EditorialStage({ id, data }: NodeProps<EditorialNode>) {
  return (
    <div className="run-node" data-state={data.state}>
      {id !== 'topic' && id !== 'revise' && <Handle type="target" position={Position.Left} isConnectable={false} />}
      {id === 'audit' && <Handle type="target" id="recheck" position={Position.Bottom} style={{ left: '68%' }} isConnectable={false} />}
      {id === 'revise' && <Handle type="target" id="revisionIn" position={Position.Top} style={{ left: '32%' }} isConnectable={false} />}
      <span className="run-node-icon"><Icon name={data.icon} /></span>
      <strong className="run-node-title">{data.title}</strong>
      <span className="run-node-status"><Icon name={stepIcons[data.state]} />{data.status}</span>
      {id !== 'preview' && id !== 'revise' && <Handle type="source" position={Position.Right} isConnectable={false} />}
      {id === 'audit' && <Handle type="source" id="revise" position={Position.Bottom} style={{ left: '32%' }} isConnectable={false} />}
      {id === 'revise' && <Handle type="source" id="revisionOut" position={Position.Top} style={{ left: '68%' }} isConnectable={false} />}
    </div>
  );
}

function ContentGraph({ run }: { run?: DemoRun | null }) {
  const t = useText();
  const activeRound = run?.rounds.slice().reverse().find((round) => round.audit || round.write);
  const revisions = run?.rounds.slice(1).filter((round) => round.write) ?? [];
  const lastRevision = revisions[revisions.length - 1];
  const audited = run?.status === 'approved' || run?.status === 'needs_review';
  const node = (id: string, label: Message, icon: IconName, x: number, y: number, state: GraphStatus = 'pending'): EditorialNode => ({
    id, type: 'editorial', position: { x, y }, selectable: false, focusable: false,
    data: { title: t(label), icon, state, status: t(stepLabels[state]) },
  });
  const nodes = [
    node('topic', 'demoTopic', 'file', 0, 65, run ? 'done' : 'pending'),
    node('write', 'demoWrite', 'bot', 215, 0, run?.rounds[0]?.write),
    node('checklist', 'demoPrepare', 'listChecks', 215, 130, run?.prepare),
    node('audit', 'demoAudit', 'shield', 430, 28, activeRound?.audit),
    node('revise', 'demoRevise', 'refresh', 430, 166, lastRevision?.write),
    node('preview', 'preview', 'file', 655, 28, audited ? (run?.status === 'approved' ? 'done' : 'waiting') :
      run && run.status !== 'running' && latestDraft(run) ? 'waiting' : 'pending'),
  ];
  const edge = (source: string, target: string, active = false, extra?: Partial<Edge>): Edge => ({
    id: `${source}-${target}`, source, target, type: 'smoothstep', selectable: false, focusable: false,
    className: active ? 'run-edge-selected' : undefined,
    markerEnd: { type: MarkerType.ArrowClosed, color: active ? '#347a67' : '#91a89b', width: 15, height: 15 },
    ...extra,
  });
  const edges = [
    edge('topic', 'write', run?.rounds[0]?.write === 'running'),
    edge('topic', 'checklist', run?.prepare === 'running'),
    edge('write', 'audit', activeRound?.number === 1 && activeRound.audit === 'running'),
    edge('checklist', 'audit', activeRound?.number === 1 && activeRound.audit === 'running'),
    edge('audit', 'preview', audited),
    edge('audit', 'revise', lastRevision?.write === 'running', { sourceHandle: 'revise', targetHandle: 'revisionIn' }),
    edge('revise', 'audit', Boolean(lastRevision?.audit), { sourceHandle: 'revisionOut', targetHandle: 'recheck' }),
  ];
  return (
    <div className="run-canvas demo-graph" aria-label={t('pipelineCanvas')}>
      <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} fitView fitViewOptions={fitOptions}
        minZoom={0.25} maxZoom={1.6} nodesDraggable={false} nodesConnectable={false} edgesReconnectable={false}
        ariaLabelConfig={{
          'controls.ariaLabel': t('pipelineCanvas'), 'controls.zoomIn.ariaLabel': t('pipelineZoomIn'),
          'controls.zoomOut.ariaLabel': t('pipelineZoomOut'), 'controls.fitView.ariaLabel': t('pipelineFit'),
        }}>
        <Background gap={24} size={1.25} color="var(--flow-grid)" />
        <Controls showInteractive={false} />
      </ReactFlow>
    </div>
  );
}

function DemoBadge({ state, label }: { state: GraphStatus; label?: Message }) {
  const t = useText();
  return <span className="demo-badge" data-state={state}><Icon name={stepIcons[state]} />{t(label ?? stepLabels[state])}</span>;
}

function DemoStatus({ run }: { run?: DemoRun | null }) {
  const state = run?.status;
  return <span role="status"><DemoBadge
    state={state === 'approved' ? 'done' : state === 'needs_review' ? 'waiting' :
      state === 'cancelled' || state === 'interrupted' ? 'stopped' : state ?? 'pending'}
    label={state ? runLabels[state] : 'demoPending'} /></span>;
}

function RunError({ run }: { run?: DemoRun | null }) {
  const t = useText();
  const message = run?.error && errorLabels[run.error];
  return message ? <p role="alert" className="demo-error">{t(message)}</p> : null;
}

export function ContentPipeline({ demo, onPreview }: { demo: ContentDemoState; onPreview: () => void }) {
  const { run, topic, setTopic, busy, error, start, stop } = demo;
  const t = useText();
  const running = run?.status === 'running';
  const stages = run?.rounds.filter((round) => round.write) ?? [];
  const canPreview = !running && Boolean(latestDraft(run));
  return (
    <section className="workspace-detail demo-page">
      <header className="detail-intro demo-intro">
        <div><h1>{t('demoTitle')}</h1><p>{t('demoDescription')}</p></div>
        <span className="demo-provider"><Icon name="bot" />{t('demoProvider')}</span>
      </header>
      <form className="demo-config" onSubmit={(event) => { event.preventDefault(); void start(); }}>
        <label htmlFor="content-demo-topic">{t('demoTopic')}</label>
        <input id="content-demo-topic" value={topic} onChange={(event) => setTopic(event.target.value)}
          maxLength={160} disabled={running || busy} required />
        {running
          ? <button type="button" className="demo-action" disabled={busy} onClick={() => void stop()}><Icon name="stopsquare" />{t('pipelineStopRun')}</button>
          : <button type="submit" className="demo-action demo-primary" disabled={busy || run === undefined || !topic.trim()}>
            <Icon name="play" />{t(busy ? 'demoStarting' : 'demoStart')}</button>}
      </form>
      {error && <p className="demo-error" role="alert">{t(error === 'start' ? 'demoStartError' : error === 'stop' ? 'pipelineStopError' : 'demoReadError')}</p>}
      <RunError run={run} />
      <div className="demo-board">
        <div className="demo-board-bar">
          <div><DemoStatus run={run} /><p>{run ? run.topic : t('demoParallel')}</p></div>
          {canPreview && <button type="button" className="demo-action demo-primary" onClick={onPreview}>
            {t('demoOpenPreview')}<Icon name="arrowRight" /></button>}
        </div>
        <ContentGraph run={run} />
      </div>
      {run && (
        <div className="demo-observations">
          <section className="demo-card">
            <div className="demo-section-title"><h2>{t('demoVersions')}</h2><span>{t('demoRevisions', { count: Math.max(0, stages.length - 1) })}</span></div>
            <ol className="demo-versions">
              {stages.map((round) => (
                <li key={round.number}>
                  <div className="demo-version-line">
                    <strong>{t('demoVersion', { number: round.number })}</strong>
                    <div><span>{t('demoWrite')}</span><DemoBadge state={round.write ?? 'pending'} /></div>
                    <div><span>{t('demoAudit')}</span><DemoBadge state={round.review?.verdict === 'revise' ? 'waiting' : round.audit ?? 'pending'}
                      label={round.review ? (round.review.verdict === 'pass' ? 'demoPass' : 'demoReviseVerdict') : undefined} /></div>
                  </div>
                  {!!round.review?.findings?.length && <details><summary>{t('demoFeedback')}</summary>
                    <ul className="demo-list">{round.review.findings.map((finding, i) => <li key={i}>{finding}</li>)}</ul>
                  </details>}
                </li>
              ))}
            </ol>
          </section>
          <section className="demo-card">
            <div className="demo-section-title"><h2>{t('demoChecklist')}</h2><DemoBadge state={run.prepare} /></div>
            {run.criteria?.length ? <ul className="demo-list">{run.criteria.map((item, i) => <li key={i}>{item}</li>)}</ul> : null}
          </section>
        </div>
      )}
    </section>
  );
}

export function ContentPreview({ demo, onPipeline }: { demo: ContentDemoState; onPipeline: () => void }) {
  const { run, error } = demo;
  const t = useText();
  const latest = latestDraft(run);
  const draft = run?.status === 'running' ? undefined : latest?.draft;
  const findings = latest?.review?.findings;
  return (
    <section className="workspace-detail demo-page demo-preview">
      <header className="detail-intro demo-intro">
        <div><h1>{t('preview')}</h1><p>{run?.topic ?? t('demoTitle')}</p></div>
        <button type="button" className="demo-action" onClick={onPipeline}><Icon name="branch" />{t('demoOpenPipeline')}</button>
      </header>
      {error === 'read' && <p className="demo-error" role="alert">{t('demoReadError')}</p>}
      <div className="demo-status-line"><DemoStatus run={run} />{draft && latest &&
        <span>{t('demoVersion', { number: latest.number })}</span>}</div>
      <RunError run={run} />
      {run?.status === 'needs_review' && <p className="demo-attention">{t('demoLimitDetail')}</p>}
      {draft ? (
        <article className="demo-article">
          <header>
            <div>
              {run?.status !== 'approved' && run?.status !== 'needs_review' && <p>{t('demoFallback')}</p>}
              <h2>{draft.title}</h2>
            </div>
            <CopyChatText text={`${draft.title}\n\n${draft.body}`} label="demoCopy" />
          </header>
          <p className="demo-article-body">{draft.body}</p>
        </article>
      ) : (
        <div className="run-empty demo-preview-empty"><span><Icon name="file" /></span>
          <p>{t(run?.status === 'running' || run === undefined ? 'demoPreviewPending' : run ? 'demoNoDraft' : 'demoPreviewEmpty')}</p>
        </div>
      )}
      {draft && !!findings?.length && <section className="demo-card">
        <h2>{t('demoFeedback')}</h2>
        <ul className="demo-list">{findings.map((finding, i) => <li key={i}>{finding}</li>)}</ul>
      </section>}
    </section>
  );
}
