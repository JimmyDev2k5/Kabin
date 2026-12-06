import { useDeferredValue, useEffect, useId, useState } from 'react';
import { Icon, type IconName } from '../../components/Icon';
import { useText, type Message } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { ChatReply, ChatTurn, StreamDelta } from '../../types/kabin';
import { ChatMarkdown, CopyChatText } from './ChatMarkdown';

interface Props {
  reply: ChatReply;
  turn: ChatTurn;
  name: string;
  live: boolean;
  waiting: boolean;
  onManageAgents: () => void;
}

const accessError: Record<string, Message> = {
  billing: 'chatBillingBlocked',
  quota: 'chatQuotaReached',
  rate_limit: 'chatRateLimited',
  sign_in: 'chatSignInRequired',
};

const toolIcons: Record<string, IconName> = {
  read: 'audit', edit: 'code', search: 'folder', execute: 'terminal', fetch: 'arrowRight', think: 'activity',
};

export function appendLiveReply(reply: ChatReply, runId: string, deltas?: StreamDelta[]) {
  if (!deltas?.length) return reply.text;
  const tail = deltas.filter((event) => event.runId === runId && (event.auditId ?? 0) > (reply.lastMessageId ?? 0) &&
    event.kind === 'acp_update' && event.payloadJson.includes('"agent_message_chunk"'));
  const seen = new Set<number>();
  let text = reply.text;
  for (const event of tail.sort((a, b) => (a.auditId ?? 0) - (b.auditId ?? 0))) {
    if (event.auditId === undefined || seen.has(event.auditId)) continue;
    seen.add(event.auditId);
    try {
      const update = JSON.parse(event.payloadJson);
      if (update.sessionUpdate === 'agent_message_chunk' && typeof update.content?.text === 'string') {
        text += update.content.text;
      }
    } catch { /* The next stored snapshot can recover a missed chunk. */ }
  }
  return text;
}

function Elapsed({ since, until, live }: { since: number; until?: number; live: boolean }) {
  const t = useText();
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!live) return;
    setNow(Date.now());
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [live, since]);
  const seconds = Math.max(0, Math.floor(((until ?? now) - since) / 1000));
  const time = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
  return <time className="chat-elapsed" dateTime={`PT${seconds}S`} aria-label={t('chatElapsed', { time })}>{time}</time>;
}

function StepStatus({ status, live }: { status: string; live: boolean }) {
  const t = useText();
  const label: Message = status === 'completed' ? 'done' : status === 'failed' ? 'error' :
    !live ? 'chatStepUnfinished' : status === 'in_progress' ? 'running' : 'chatStepPending';
  return <span className="chat-step-status" data-status={status}>{t(label)}</span>;
}

export function AgentReply({ reply, turn, name, live, waiting, onManageAgents }: Props) {
  const t = useText();
  const deltas = useKabinStore((state) => live ? state.streamsByAgent[reply.agentId] : undefined);
  const [expanded, setExpanded] = useState<boolean>();
  const activityId = useId();
  const text = appendLiveReply(reply, turn.runId, deltas);
  const deferredText = useDeferredValue(text);
  const tools = reply.tools ?? [];
  const plan = reply.plan ?? [];
  const activeTool = tools.find((tool) => tool.status === 'in_progress' || tool.status === 'pending');
  const failed = reply.status === 'Error' && turn.status !== 'Cancelled' && turn.status !== 'Interrupted';
  const active = live && reply.status !== 'Error' && reply.status !== 'Done';
  const phase: Message = active
    ? waiting ? 'waitingPermission' : activeTool ? 'chatUsingTool' : text ? 'chatWriting' : 'chatThinking'
    : failed ? 'failed' : turn.status === 'Cancelled' ? 'cancelled' :
      turn.status === 'Interrupted' ? 'chatInterrupted' : 'done';
  const access = reply.errorReason ? accessError[reply.errorReason] : undefined;
  const hasDetails = tools.length > 0 || plan.length > 0;
  const open = expanded ?? active;

  if (!live && !text && !hasDetails && !reply.thought && !failed) return null;

  const phaseLine = (
    <>
      <Icon name={failed ? 'bug' : waiting && active ? 'shield' : !active && phase === 'done' ? 'check' : 'activity'} />
      <span className="chat-phase-label" data-thinking={phase === 'chatThinking'} role={active ? 'status' : undefined}>{t(phase)}</span>
      {active && !waiting && <span className="chat-phase-dots" aria-hidden="true"><i /><i /><i /></span>}
      {tools.length > 0 && <span className="chat-tool-count">{t('chatToolCount', { count: tools.length })}</span>}
    </>
  );

  return (
    <div className="chat-reply" data-phase={failed ? 'failed' : active ? waiting ? 'waiting' : 'active' : 'settled'}>
      <header className="chat-reply-header">
        <span className="chat-agent-avatar"><Icon name="bot" /></span>
        <strong>{name}</strong>
        {turn.startedAt && turn.replies.length === 1 && (turn.endedAt || active) && (
          <Elapsed since={turn.startedAt} until={turn.endedAt} live={active} />
        )}
      </header>
      <div className="chat-progress">
        {hasDetails ? (
          <button type="button" className="chat-phase" aria-label={`${t('chatAgentActivity')} · ${t(phase)}`}
            aria-expanded={open} aria-controls={activityId}
            onClick={() => setExpanded(!open)}>
            {phaseLine}<Icon name="chevron" className="chat-phase-chevron" />
          </button>
        ) : <div className="chat-phase">{phaseLine}</div>}
        {hasDetails && <div className="chat-activity-details" id={activityId} hidden={!open}>
          {plan.length > 0 && <>
            <h3>{t('chatWorkingPlan')}</h3>
            <ol className="chat-activity-list">
              {plan.map((step, index) => <li key={`${index}-${step.text}`}>
                <span className="chat-step-marker">{index + 1}</span>
                <span className="chat-step-name">{step.text}</span><StepStatus status={step.status} live={active} />
              </li>)}
            </ol>
          </>}
          {tools.length > 0 && (
            <ul className="chat-activity-list" aria-label={t('chatAgentActivity')}>
              {tools.map((tool) => <li key={tool.id}>
                <span className="chat-step-marker"><Icon name={toolIcons[tool.kind ?? ''] ?? 'terminal'} /></span>
                <span className="chat-step-name">{tool.title || t('chatTool')}</span><StepStatus status={tool.status} live={active} />
              </li>)}
            </ul>
          )}
        </div>}
      </div>
      {text && (
        <div className="chat-answer" data-streaming={active && !waiting && !activeTool}>
          <ChatMarkdown text={active ? deferredText : text} />
        </div>
      )}
      {failed && <div className="chat-error-note">
        <span>{t(access ?? (reply.errorStage === 'session/prompt' ? 'chatReplyFailed' : 'chatConnectionFailed'))}</span>
        {access && access !== 'chatRateLimited' && <button type="button" className="cli-info" onClick={onManageAgents}>
          {t(access === 'chatSignInRequired' ? 'manageAgents' : 'chooseAnotherAgent')}
        </button>}
      </div>}
      {text && !active && <footer className="chat-reply-actions"><CopyChatText text={text} label="chatCopyReply" /></footer>}
    </div>
  );
}
