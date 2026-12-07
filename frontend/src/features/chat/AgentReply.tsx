import { useDeferredValue } from 'react';
import { Icon } from '../../components/Icon';
import { useText, type Message } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { ChatReply, ChatTurn, StreamDelta } from '../../types/kabin';
import { AgentActivity } from './AgentActivity';
import { ChatMarkdown, CopyChatText } from './ChatMarkdown';
import { ClarificationCard } from './ClarificationCard';

interface Props {
  reply: ChatReply;
  turn: ChatTurn;
  name: string;
  live: boolean;
  waiting: boolean;
  onInspectActivity: () => void;
  onManageAgents: () => void;
  onAnswer?: (answer: string) => Promise<void>;
}

const accessError: Record<string, Message> = {
  billing: 'chatBillingBlocked',
  quota: 'chatQuotaReached',
  rate_limit: 'chatRateLimited',
  sign_in: 'chatSignInRequired',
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

export function AgentReply({ reply, turn, name, live, waiting, onInspectActivity, onManageAgents, onAnswer }: Props) {
  const t = useText();
  const deltas = useKabinStore((state) => live ? state.streamsByAgent[reply.agentId] : undefined);
  const text = appendLiveReply(reply, turn.runId, deltas);
  const deferredText = useDeferredValue(text);
  const clarification = reply.clarification;
  const marker = '```kabin-question';
  const streamed = deferredText.trimStart();
  const hasClarificationPrefix = marker.startsWith(streamed) || streamed.startsWith(marker + '\n') ||
    streamed.startsWith(marker + '\r');
  const tools = reply.tools ?? [];
  const plan = reply.plan ?? [];
  const currentTool = tools.find((tool) => tool.status === 'in_progress') ??
    tools.find((tool) => tool.status === 'pending');
  const active = live && reply.status !== 'Error' && reply.status !== 'Done';
  const noReplyAfterToolFailure = !active && !text.trim() && tools.some((tool) => tool.status === 'failed');
  const failed = (reply.status === 'Error' || noReplyAfterToolFailure) && turn.status !== 'Cancelled' && turn.status !== 'Interrupted';
  const phase: Message = active
    ? waiting ? 'waitingPermission' : currentTool ? 'chatUsingTool' : text ? 'chatWriting' : 'chatThinking'
    : failed ? 'failed' : turn.status === 'Cancelled' ? 'cancelled' :
      turn.status === 'Interrupted' ? 'chatWorkInterrupted' : 'done';
  const access = reply.errorReason ? accessError[reply.errorReason] : undefined;
  const errorText = access ?? (reply.errorReason === 'tool_failed' || noReplyAfterToolFailure ? 'chatToolFailedWithoutReply'
    : reply.errorReason === 'prompt_config' ? 'promptConfigFailed'
    : reply.errorReason === 'image_unsupported' ? 'attachmentImageUnsupported'
    : reply.errorStage === 'session/prompt' ? 'chatReplyFailed' : 'chatConnectionFailed');
  if (!live && !text && !clarification && !tools.length && !plan.length && !reply.thought && !failed) return null;

  return (
    <div className="chat-reply" data-phase={failed ? 'failed' : active ? waiting ? 'waiting' : 'active' : 'settled'}>
      <header className="chat-reply-header">
        <span className="chat-agent-avatar"><Icon name="bot" /></span>
        <strong>{name}</strong>
      </header>
      <AgentActivity name={name} phase={phase} active={active} currentTool={currentTool} tools={tools} plan={plan}
        startedAt={turn.replies.length === 1 ? turn.startedAt : undefined} endedAt={turn.endedAt}
        onInspect={onInspectActivity} />
      {clarification && <ClarificationCard clarification={clarification} onAnswer={onAnswer} />}
      {text && !clarification && !(active && hasClarificationPrefix) && (
        <div className="chat-answer" data-streaming={phase === 'chatWriting'}>
          <ChatMarkdown text={active ? deferredText : text} />
        </div>
      )}
      {failed && <div className="chat-error-note">
        <span>{t(errorText)}</span>
        {access && access !== 'chatRateLimited' && <button type="button" className="cli-info" onClick={onManageAgents}>
          {t(access === 'chatSignInRequired' ? 'manageAgents' : 'chooseAnotherAgent')}
        </button>}
      </div>}
      {text && !active && !clarification &&
        <footer className="chat-reply-actions"><CopyChatText text={text} label="chatCopyReply" /></footer>}
    </div>
  );
}
