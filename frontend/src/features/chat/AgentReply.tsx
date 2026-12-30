import { useDeferredValue } from 'react';
import { Icon } from '../../components/Icon';
import { useText, type Message } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { AttachmentPreview, ChatReply, ChatTurn, PendingPermission, StreamDelta } from '../../types/kabin';
import { AgentActivity, Elapsed } from './AgentActivity';
import { AttachmentList } from './AttachmentList';
import { MessageActions } from './MessageActions';
import { ChatMarkdown } from './ChatMarkdown';
import { ClarificationCard } from './ClarificationCard';
import { ChatResponse } from './ChatResponse';

interface Props {
  reply: ChatReply;
  turn: ChatTurn;
  name: string;
  live: boolean;
  permissions: PendingPermission[];
  onPermission: (request: PendingPermission) => void;
  fetchGeneratedFile: (runId: string, agentId: string, id: number) => Promise<AttachmentPreview>;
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
  const tail = deltas.filter((event) => event.runId === runId && event.agentId === reply.agentId &&
    (event.auditId ?? 0) > (reply.lastMessageId ?? 0) &&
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

export function AgentReply({ reply, turn, name, live, permissions, onPermission, fetchGeneratedFile, onInspectActivity, onManageAgents, onAnswer }: Props) {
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
  const files = reply.files ?? [];
  const latestTools = [...tools].reverse();
  const currentTool = latestTools.find((tool) => tool.status === 'in_progress') ??
    latestTools.find((tool) => tool.status === 'pending');
  const waiting = permissions.length > 0;
  const active = live && reply.status !== 'Error' && reply.status !== 'Done';
  const noReplyAfterToolFailure = !active && !text.trim() && !files.length && tools.some((tool) => tool.status === 'failed');
  const failed = (reply.status === 'Error' || noReplyAfterToolFailure) && turn.status !== 'Cancelled' && turn.status !== 'Interrupted';
  let phase: Message = 'done';
  if (waiting) phase = 'waitingPermission';
  else if (turn.status === 'Cancelled') phase = 'cancelled';
  else if (turn.status === 'Interrupted') phase = 'chatWorkInterrupted';
  else if (failed) phase = 'failed';
  else if (clarification) phase = 'awaitingClarification';
  else if (active) phase = currentTool ? 'chatUsingTool' : text ? 'chatWriting' : 'chatWorking';
  const access = reply.errorReason ? accessError[reply.errorReason] : undefined;
  // Computer Use already provides the specific failure in its final message.
  const hasComputerError = reply.agentId === turn.runId + '-computer' && !!text.trim();
  const errorText = access ?? (reply.errorReason === 'tool_failed' || noReplyAfterToolFailure ? 'chatToolFailedWithoutReply'
    : reply.errorReason === 'prompt_config' ? 'promptConfigFailed'
    : reply.errorReason === 'image_unsupported' ? 'attachmentImageUnsupported'
    : reply.errorStage === 'session/prompt' ? 'chatReplyFailed' : 'chatConnectionFailed');
  if (!live && !text && !clarification && !tools.length && !plan.length && !files.length && !reply.thought && !failed) return null;

  const startedAt = turn.replies.length === 1 ? turn.startedAt : undefined;
  const showDuration = phase === 'done' && startedAt !== undefined && turn.endedAt !== undefined;
  return (
    <ChatResponse name={name} phase={waiting || clarification ? 'waiting' : failed ? 'failed' : active ? 'active' : 'settled'}
      actions={!active && !clarification && (text || showDuration) && (
        <MessageActions side="reply" text={text} timestamp={turn.endedAt ?? turn.startedAt}
          duration={showDuration && <Elapsed since={startedAt} until={turn.endedAt} asSummary />} />
      )}>
      <AgentActivity name={name} phase={phase} active={active} currentTool={currentTool} tools={tools} plan={plan}
        startedAt={startedAt} endedAt={turn.endedAt}
        onInspect={onInspectActivity} />
      {!!permissions.length && <div className="chat-permissions">
        {permissions.map((request) => <button key={request.id} type="button" onClick={() => onPermission(request)}>
          <Icon name="shield" /><span>{request.title || t('pipelinePermission')}</span><Icon name="arrowRight" />
        </button>)}
      </div>}
      {clarification && <ClarificationCard clarification={clarification} onAnswer={onAnswer} />}
      {text && !clarification && !(active && hasClarificationPrefix) && <>
        {(tools.length > 0 || plan.length > 0) && <h2 className="answer-heading">
          <Icon name="sparkles" />{t('chatAnswer')}
        </h2>}
        <div className="chat-answer" data-streaming={phase === 'chatWriting'}>
          <ChatMarkdown text={active ? deferredText : text} compactLinks={!active} />
        </div>
      </>}
      {!!files.length && <div className="chat-generated-files">
        <h2>{t('chatGeneratedFiles')}</h2>
        <AttachmentList files={files} label="chatGeneratedFiles"
          loadPreview={(index) => fetchGeneratedFile(turn.runId, reply.agentId, files[index].id)} />
      </div>}
      {failed && !hasComputerError && <div className="chat-error-note">
        <span>{t(errorText)}</span>
        {access && access !== 'chatRateLimited' && <button type="button" className="cli-info" onClick={onManageAgents}>
          {t(access === 'chatSignInRequired' ? 'manageAgents' : 'chooseAnotherAgent')}
        </button>}
      </div>}
    </ChatResponse>
  );
}
