import { useEffect, useId, useRef, useState } from 'react';
import { Icon, type IconName } from '../../components/Icon';
import { MotionDisclosure } from '../../components/MotionDisclosure';
import { useText, type Message } from '../../i18n';
import type { ChatReply } from '../../types/kabin';

type Tool = NonNullable<ChatReply['tools']>[number];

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

const toolIcons = new Map<string, IconName>([
  ['read', 'file'], ['edit', 'code'], ['search', 'search'], ['execute', 'terminal'], ['fetch', 'globe'], ['think', 'activity'],
]);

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
  return <span className="chat-step-status" data-status={status}>{t(label)}</span>;
}

export function AgentActivity({ name, phase, active, currentTool, tools, plan, startedAt, endedAt, onInspect }: Props) {
  const t = useText();
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const detailsId = useId();
  const hasDetails = tools.length > 0 || plan.length > 0;
  const hasDuration = startedAt !== undefined && (active || endedAt !== undefined);
  const showWorkTime = phase === 'done' && hasDuration;
  const phaseIcon = phase === 'failed' ? 'alert' : phase === 'waitingPermission' ? 'shield' :
    phase === 'awaitingClarification' ? 'message' : phase === 'done' ? 'check' :
      phase === 'cancelled' || phase === 'chatWorkInterrupted' ? 'stopsquare' :
        phase === 'chatWriting' ? 'message' : 'activity';
  const toolCount = t(tools.length === 1 ? 'chatSingleTool' : 'chatToolCount', { count: tools.length });
  const preview = active && !open && phase !== 'chatWriting' && phase !== 'waitingPermission'
    ? currentTool?.title || plan.find((step) => step.status === 'in_progress')?.text
    : undefined;

  const label = <>
    <span className="chat-phase-icon"><Icon name={phaseIcon} /></span>
    <span className="chat-phase-label">
      {showWorkTime ? <Elapsed since={startedAt} until={endedAt} asSummary /> : t(phase)}
    </span>
    {active && phase !== 'waitingPermission' && <span className="chat-phase-pulse" aria-hidden="true" />}
    {hasDuration && !showWorkTime && <Elapsed since={startedAt} until={endedAt} asSummary={false} />}
  </>;

  return (
    <div className="chat-progress" data-active={active} onKeyDown={(event) => {
      if (event.key === 'Escape' && open) {
        event.stopPropagation();
        setOpen(false);
        trigger.current?.focus();
      }
    }}>
      <span className="sr-only" role="status">{name} · {t(phase)}</span>
      {hasDetails ? (
        <button ref={trigger} type="button" className="chat-phase" aria-expanded={open} aria-controls={detailsId}
          onClick={() => {
            if (!open) onInspect();
            setOpen(!open);
          }}>
          {label}
          {tools.length > 0 && <span className="chat-tool-count">{toolCount}</span>}
          <Icon name="chevron" className="chat-phase-chevron" />
          <span className="sr-only">{t('chatActivityDetails')}</span>
        </button>
      ) : <div className="chat-phase">{label}</div>}
      {preview && <div className="chat-tool-preview" title={preview}>
        <Icon name={currentTool ? toolIcons.get(currentTool.kind ?? '') ?? 'terminal' : 'listChecks'} />
        <span>{preview}</span>
      </div>}
      {hasDetails && <MotionDisclosure id={detailsId} open={open} className="chat-activity-details">
        {plan.length > 0 && <section aria-label={t('chatWorkingPlan')}>
          <div className="chat-activity-heading"><Icon name="listChecks" /><span>{t('chatWorkingPlan')}</span></div>
          <ol className="chat-activity-list" role="list">
            {plan.map((step, index) => <li key={`${index}-${step.text}`}>
              <span className="chat-step-marker" aria-hidden="true">{index + 1}</span>
              <span className="chat-step-name">{step.text}</span><StepStatus status={step.status} active={active} />
            </li>)}
          </ol>
        </section>}
        {tools.length > 0 && <section aria-label={t('chatToolActivity')}>
          <div className="chat-activity-heading"><Icon name="terminal" /><span>{t('chatToolActivity')}</span></div>
          <ul className="chat-activity-list" role="list">
            {tools.map((tool) => <li key={tool.id}>
              <span className="chat-step-marker"><Icon name={toolIcons.get(tool.kind ?? '') ?? 'terminal'} /></span>
              <span className="chat-step-name">{tool.title || t('chatTool')}</span>
              <StepStatus status={tool.status} active={active} reason={tool.reason} />
            </li>)}
          </ul>
        </section>}
      </MotionDisclosure>}
    </div>
  );
}
