import { Background, Controls, Handle, Position, ReactFlow, type Edge, type Node, type NodeProps } from '@xyflow/react';
import '@xyflow/react/dist/base.css';
import { useState } from 'react';
import { Icon, type IconName } from '../../components/Icon';
import { runStatusText, useLanguage, useText, type Message } from '../../i18n';
import type { CLIStatus, PendingPermission } from '../../types/kabin';
import { buildCodingGraph, type CodingGraphRun, type CodingStage, type GraphState } from './codingGraph';

interface RunChoice {
  runId: string;
  prompt: string;
  startedAt?: number;
}

interface Props {
  run?: CodingGraphRun;
  clis: CLIStatus[];
  runs: RunChoice[];
  selectedRunId: string;
  permissions: PendingPermission[];
  onSelectRun: (runId: string) => void;
  onOpenChat: () => void;
  onStop?: () => Promise<void>;
  onPermission: (request: PendingPermission) => void;
  onReview: (runId: string, agentId?: string) => void;
}

const stateLabel: Record<GraphState, Message> = {
  pending: 'pipelineQueue', running: 'running', waiting: 'waitingPermission', done: 'done',
  failed: 'failed', stopped: 'cancelled', ready: 'readyForApply', unknown: 'pipelineUnknown',
};

const stateIcon: Record<GraphState, IconName> = {
  pending: 'pause', running: 'activity', waiting: 'shield', done: 'check',
  failed: 'alert', stopped: 'stopsquare', ready: 'arrowRight', unknown: 'activity',
};

const stageLabel: Record<CodingStage['kind'], Message> = {
  setup: 'prepareWorktrees', agent: 'agentWork', overlap: 'pipelineCheckOverlaps', review: 'reviewChanges',
};

const stageIcon: Record<CodingStage['kind'], IconName> = {
  setup: 'layers', agent: 'bot', overlap: 'branch', review: 'audit',
};

type FlowNode = Node<{ stage: CodingStage; title: string; detail?: string; status: string }, 'coding'>;

function RunNode({ data, selected }: NodeProps<FlowNode>) {
  const { stage, title, detail, status } = data;
  return (
    <div className="run-node" data-state={stage.state} data-selected={selected}>
      {stage.kind !== 'setup' && <Handle type="target" position={Position.Left} isConnectable={false} />}
      <span className="run-node-icon"><Icon name={stageIcon[stage.kind]} /></span>
      <strong className="run-node-title">{title}</strong>
      <span className="run-node-status"><Icon name={stateIcon[stage.state]} />{status}</span>
      {detail && <span className="run-node-detail">{detail}</span>}
      {stage.kind !== 'review' && <Handle type="source" position={Position.Right} isConnectable={false} />}
    </div>
  );
}

const nodeTypes = { coding: RunNode };
const fitOptions = { padding: 20, maxZoom: 1 };

function PipelineCanvas({ run, clis, permissions, onPermission, onReview }: Pick<Props,
  'clis' | 'permissions' | 'onPermission' | 'onReview'> & { run: CodingGraphRun }) {
  const t = useText();
  const { stages, edges: connections } = buildCodingGraph(run);
  const [selected, setSelected] = useState<string>();
  const step = stages.find((stage) => stage.id === selected) ??
    stages.find((stage) => stage.state === 'waiting' || stage.state === 'running') ??
    stages.find((stage) => stage.kind === 'review' && stage.state === 'ready') ?? stages[0];

  const label = (stage: CodingStage) => {
    const cliId = stage.agent?.cliId;
    return cliId ? (clis.find((cli) => cli.id === cliId)?.name ?? cliId) : t(stageLabel[stage.kind]);
  };
  const getStatus = (stage: CodingStage) => stage.kind === 'overlap' && stage.state === 'waiting'
    ? t('overlapsCount', { count: run.overlaps?.length ?? 0 }) : t(stateLabel[stage.state]);
  const nodes: FlowNode[] = stages.map((stage) => ({
    id: stage.id,
    position: { x: stage.column * 228, y: stage.row * 128 },
    type: 'coding',
    selected: step.id === stage.id,
    ariaLabel: `${label(stage)} · ${getStatus(stage)}`,
    data: {
      stage,
      title: label(stage),
      status: getStatus(stage),
      detail: stage.agent?.diffCount === undefined ? undefined : t('diffsCount', { count: stage.agent.diffCount }),
    },
  }));
  const edges: Edge[] = connections.map(([source, target]) => ({
    id: `${source}>${target}`, source, target, type: 'smoothstep', selectable: false, focusable: false,
    className: [source, target].includes(step.id) ? 'run-edge-selected' : undefined,
  }));
  const requests = step.agent ? permissions.filter((request) =>
    request.runId === run.id && request.agentId === step.agent?.agentId) : [];
  const canReview = step.kind === 'agent' || step.kind === 'review' || step.kind === 'overlap';

  return (
    <div className="run-layout">
      <section className="run-canvas" aria-label={t('pipelineCanvas')}>
        <ReactFlow key={nodes.map((node) => node.id).join('|')} nodes={nodes} edges={edges} nodeTypes={nodeTypes}
          fitView fitViewOptions={fitOptions} minZoom={0.25} maxZoom={1.6}
          nodesDraggable={false} nodesConnectable={false} edgesReconnectable={false} edgesFocusable={false}
          onNodeClick={(_, node) => setSelected(node.id)}
          onNodesChange={(changes) => {
            const selection = changes.getByType('select').find((change) => change.selected);
            if (selection) setSelected(selection.id);
          }}
          ariaLabelConfig={{
            'node.a11yDescription.default': t('pipelineSteps'),
            'controls.ariaLabel': t('pipelineCanvas'),
            'controls.zoomIn.ariaLabel': t('pipelineZoomIn'),
            'controls.zoomOut.ariaLabel': t('pipelineZoomOut'),
            'controls.fitView.ariaLabel': t('pipelineFit'),
          }}>
          <Background gap={24} size={1.25} color="var(--flow-grid)" />
          <Controls showInteractive={false} />
        </ReactFlow>
      </section>
      <aside className="run-inspector">
        <div className="run-inspector-selection">
          <span className="run-node-icon"><Icon name={stageIcon[step.kind]} /></span>
          <div>
            <h2>{label(step)}</h2>
            <p data-state={step.state} className="run-node-status"><Icon name={stateIcon[step.state]} />{getStatus(step)}</p>
          </div>
        </div>
        {step.kind === 'setup' && <p>{t('prepareDescription')}</p>}
        {step.kind === 'review' && <p>{t('reviewBeforeApply')}</p>}
        {step.agent?.diffCount !== undefined && <p>{t('diffsCount', { count: step.agent.diffCount })}</p>}
        {step.kind === 'overlap' && (run.overlaps === undefined
          ? <p>{t('pipelineOverlapUnknown')}</p>
          : run.overlaps.length > 0 ? <ul className="run-overlaps">{run.overlaps.map((file) => <li key={file}>{file}</li>)}</ul>
            : <p>{t('pipelineNoOverlap')}</p>)}
        {requests.map((request) => <button key={request.id} type="button" className="run-inspector-action run-permission"
          onClick={() => onPermission(request)}>
          <Icon name="shield" /><span>{request.title || t('pipelinePermission')}</span><Icon name="arrowRight" />
        </button>)}
        {canReview && <button type="button" className="run-inspector-action" onClick={() => onReview(run.id, step.agent?.agentId)}>
          <Icon name="audit" /><span>{t('pipelineOpenDiffs')}</span><Icon name="arrowRight" />
        </button>}
        <nav className="run-stage-list" aria-label={t('pipelineSteps')}>
          {stages.map((stage) => <button key={stage.id} type="button" aria-pressed={stage.id === step.id}
            onClick={() => setSelected(stage.id)}>
            <Icon name={stageIcon[stage.kind]} /><span>{label(stage)}</span>
            <span className="sr-only">{getStatus(stage)}</span>
            <i data-state={stage.state} />
          </button>)}
        </nav>
      </aside>
    </div>
  );
}

export function PipelineView({ run, clis, runs, selectedRunId, permissions, onSelectRun, onOpenChat, onStop, onPermission, onReview }: Props) {
  const t = useText();
  const locale = useLanguage((state) => state.locale);
  const [stopping, setStopping] = useState(false);
  const [stopFailed, setStopFailed] = useState<string>();
  const runDate = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
  const stop = async () => {
    if (!run || !onStop || stopping) return;
    setStopFailed(undefined);
    setStopping(true);
    try { await onStop(); }
    catch { setStopFailed(run.id); }
    finally { setStopping(false); }
  };
  return (
    <div className="workspace-detail coding-pipeline">
      <header className="detail-intro run-intro">
        <div>
          <h1>{t('runPipeline')}</h1>
          <p>{t('pipelineDescription')}</p>
        </div>
        {!!runs.length && (
          <label className="run-picker">
            <span>{t('pipelineRunPicker')}</span>
            <select value={selectedRunId} onChange={(event) => onSelectRun(event.target.value)}>
              <option value="">{t('pipelineLatestRun')}</option>
              {runs.map((choice) => <option key={choice.runId} value={choice.runId}>
                {choice.startedAt ? runDate.format(choice.startedAt) : t('pipelineEarlierRun')}
                {choice.prompt && ` · ${choice.prompt.replace(/\s+/g, ' ').slice(0, 52)}`}
              </option>)}
            </select>
          </label>
        )}
      </header>
      {run ? <>
        <div className="run-overview">
          <span className="run-status" data-status={run.status}><i />{t(runStatusText[run.status] ?? 'pipelineUnknown')}</span>
          <span><Icon name="bot" />{t('pipelineAgentsCount', { count: run.agents.length })}</span>
          <button type="button" onClick={onOpenChat}><Icon name="message" />{t('pipelineOpenChat')}</button>
          {onStop && <button type="button" disabled={stopping} onClick={() => void stop()}>
            <Icon name="stopsquare" />{t('pipelineStopRun')}
          </button>}
          {stopFailed === run.id && <span role="alert">{t('pipelineStopError')}</span>}
        </div>
        <PipelineCanvas key={run.id} run={run} clis={clis} permissions={permissions} onPermission={onPermission} onReview={onReview} />
      </> : (
        <div className="run-empty">
          <span><Icon name="branch" /></span>
          <p>{t('startRun')}</p>
          <button type="button" className="run-inspector-action" onClick={onOpenChat}>
            <Icon name="message" /><span>{t('pipelineOpenChat')}</span><Icon name="arrowRight" />
          </button>
        </div>
      )}
    </div>
  );
}
