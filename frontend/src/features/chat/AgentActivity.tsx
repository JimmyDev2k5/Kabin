import { useEffect, useId, useRef, useState } from 'react';
import { BrainCircuit, Feather } from 'lucide-react';
import { Icon } from '../../components/Icon';
import { MotionDisclosure } from '../../components/MotionDisclosure';
import { useText, type Message } from '../../i18n';
import type { ChatReply } from '../../types/kabin';
import { describeTool, recentTools, type Tool } from './toolActivity';
import { ChatMarkdown } from './ChatMarkdown';

interface Props {
  name: string;
  phase: Message;
  active: boolean;
  currentTool?: Tool;
  tools: readonly Tool[];
  plan: NonNullable<ChatReply['plan']>;
  startedAt?: number;
  endedAt?: number;
  onInspect: () => void;
}

function Elapsed({ since, until, asSummary }: { since: number; until?: number; asSummary: boolean }) {
  const t = useText();
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (until !== undefined) return;
    setNow(Date.now());
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [since, until]);
  const total = Math.max(0, Math.floor(((until ?? now) - since) / 1000));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor(total / 60) % 60;
  const seconds = total % 60;
  const time = t(hours ? 'chatDurationHours' : minutes ? 'chatDurationMinutes' : 'chatDurationSeconds',
    { hours, minutes, seconds });
  return <time className={asSummary ? undefined : 'chat-elapsed'} dateTime={`PT${total}S`}>
    {asSummary ? t('chatWorked', { time }) : time}
  </time>;
}

function StepStatus({ status, active, reason }: { status: string; active: boolean; reason?: string }) {
  const t = useText();
  const label: Message = status === 'completed' ? 'done' : status === 'failed' ?
    reason === 'permission_denied' ? 'chatPermissionDenied' : 'error' :
    !active ? 'chatStepUnfinished' : status === 'in_progress' ? 'running' : 'chatStepPending';
  return <span className="chat-step-status" data-status={label} title={t(label)}>
    {label === 'done' ? <><Icon name="check" /><span className="sr-only">{t(label)}</span></> : t(label)}
  </span>;
}

function ToolStep({ tool, active, full }: { tool: Tool; active: boolean; full: boolean }) {
  const t = useText();
  const { Glyph, label, motion } = describeTool(tool);
  const running = active && (tool.status === 'in_progress' || tool.status === 'pending');
  const title = tool.title || tool.kind;
  return <li data-live={running}>
    {tool.note && <div className="step-note">
      {full ? <ChatMarkdown text={tool.note} /> : <span>{tool.note.split('\n', 1)[0].replace(/^(?:#+ |[-*] )|\*\*|`/g, '')}</span>}
    </div>}
    <div className="step-row">
      <span className="step-glyph" data-motion={motion}><Glyph aria-hidden="true" /></span>
      <div className="step-description">
        <strong>{t(label)}</strong>
        {title && title.toLowerCase() !== t(label).toLowerCase() && <span title={title}>{title}</span>}
      </div>
      <StepStatus status={tool.status} active={active} reason={tool.reason} />
    </div>
  </li>;
}

export function AgentActivity({ name, phase, active, currentTool, tools, plan, startedAt, endedAt, onInspect }: Props) {
  const t = useText();
  const [open, setOpen] = useState(true);
  const [full, setFull] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const detailsId = useId();
  const count = tools.length + plan.length;
  const hasDuration = startedAt !== undefined && (active || endedAt !== undefined);
  const showWorkTime = phase === 'done' && hasDuration;
  const phaseIcon = phase === 'failed' ? 'alert' : phase === 'waitingPermission' ? 'shield' :
    phase === 'awaitingClarification' ? 'message' : phase === 'done' ? 'check' :
      phase === 'cancelled' || phase === 'chatWorkInterrupted' ? 'stopsquare' : 'sparkles';
  const busy = active && phase !== 'waitingPermission' && phase !== 'awaitingClarification';
  const toolCount = t(tools.length === 1 ? 'chatSingleTool' : 'chatToolCount', { count: tools.length });
  const focus = plan.find((step) => step.status === 'in_progress') ??
    plan.find((step) => step.status === 'pending') ?? plan[plan.length - 1];
  const shownPlan = !full && focus && (tools.length || plan.length > 3) ? [focus] : plan;
  const shownTools = full ? tools : recentTools(tools, currentTool);
  const hasMoreSteps = tools.length > 3 || plan.length > (tools.length ? 1 : 3);
  const canExpand = hasMoreSteps || tools.some((tool) => tool.note || (tool.title?.length ?? 0) > 48);

  const label = <>
    <span className="chat-phase-icon" data-phase={phase}>
      {phase === 'chatWorking' ? <BrainCircuit aria-hidden="true" /> :
        phase === 'chatWriting' ? <Feather aria-hidden="true" /> : <Icon name={phaseIcon} />}
    </span>
    <span className="chat-phase-label">
      {showWorkTime ? <Elapsed since={startedAt} until={endedAt} asSummary /> : t(phase)}
    </span>
    {busy && <span className="phase-dots" aria-hidden="true"><i /><i /><i /></span>}
    {hasDuration && !showWorkTime && <Elapsed since={startedAt} until={endedAt} asSummary={false} />}
    {tools.length > 0 && <span className="chat-tool-count">{toolCount}</span>}
  </>;

  return <div className="chat-progress" data-busy={busy} onKeyDown={(event) => {
    if (event.key === 'Escape' && open && count) {
      event.stopPropagation();
      setOpen(false);
      trigger.current?.focus();
    }
  }}>
    <span className="sr-only" role="status">{name} · {t(phase)} {currentTool && active && (currentTool.title || t(describeTool(currentTool).label))}</span>
    {count ? (
      <button ref={trigger} type="button" className="chat-phase" aria-expanded={open} aria-controls={detailsId}
        onClick={() => {
          if (!open) onInspect();
          setOpen(!open);
        }}>
        {label}
        <Icon name="chevron" className="chat-phase-chevron" />
        <span className="sr-only">{t('chatActivityDetails')}</span>
      </button>
    ) : <div className="chat-phase">{label}</div>}
    {count > 0 && <MotionDisclosure id={detailsId} open={open} className="chat-activity-details">
      {shownPlan.length > 0 && <ol className="plan-lines" aria-label={t('chatWorkingPlan')}>
        {shownPlan.map((step) => <li key={plan.indexOf(step)}>
          <Icon name="listChecks" /><span>{step.text}</span>
          <StepStatus status={step.status} active={active} />
        </li>)}
      </ol>}
      {tools.length > 0 && <ol className="tool-lines" data-full={full} aria-label={t('chatToolActivity')}>
        {shownTools.map((tool) => <ToolStep key={tool.id} tool={tool} active={active} full={full} />)}
      </ol>}
      {canExpand && <button className="step-toggle" type="button" aria-expanded={full} onClick={() => {
        if (!full) onInspect();
        setFull(!full);
      }}><Icon name="chevron" />{t(full ? 'chatFewerSteps' : hasMoreSteps ? 'chatAllSteps' : 'chatActivityDetails', { count })}</button>}
    </MotionDisclosure>}
  </div>;
}
