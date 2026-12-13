import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ConversationTitle, measureConversationTitle } from '../../components/ConversationTitle';
import { Icon } from '../../components/Icon';
import { runStatusText, useText } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { AttachmentPreview, ChatPage, CLIStatus, ConversationRecord, PendingPermission } from '../../types/kabin';
import { AgentReply } from './AgentReply';
import { SentAttachments } from './SentAttachments';

interface Props {
  conversation?: ConversationRecord;
  hasConversation: boolean;
  recent?: ChatPage;
  archive?: ChatPage;
  failure: string;
  nextBefore: number;
  clis: CLIStatus[];
  loadOlder: () => Promise<void>;
  fetchPreviews: (runId: string) => Promise<AttachmentPreview[]>;
  fetchGeneratedFile: (runId: string, agentId: string, id: number) => Promise<AttachmentPreview>;
  reload: () => void;
  onManageAgents: () => void;
  onInspectRun: (runId: string) => void;
  onPermission: (request: PendingPermission) => void;
  revealRunId?: string;
  onRunRevealed: () => void;
  onAnswerClarification?: (runId: string, question: string, answer: string) => Promise<void>;
}

export function ConversationView({ conversation, hasConversation, recent, archive, failure, nextBefore, clis,
  loadOlder, fetchPreviews, fetchGeneratedFile, reload, onManageAgents, onAnswerClarification, onInspectRun, onPermission, revealRunId, onRunRevealed }: Props) {
  const t = useText();
  const scroller = useRef<HTMLDivElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const follow = useRef(true);
  const [showLatest, setShowLatest] = useState(false);
  const [loadingOlder, setLoadingOlder] = useState(false);
  const prependAnchor = useRef<{ element: HTMLElement; top: number }>();
  const turns = Array.from(new Map([...(archive?.turns ?? [])].reverse().concat([...(recent?.turns ?? [])].reverse())
    .map((turn) => [turn.runId, turn])).values());
  const firstRunId = turns[0]?.runId;
  const mostRecent = recent?.turns[0];
  const pendingPermissions = useKabinStore((state) => state.pendingPermissions);

  useEffect(() => {
    follow.current = true;
    prependAnchor.current = undefined;
    setShowLatest(false);
  }, [conversation?.id]);
  useEffect(() => {
    const pane = scroller.current;
    const thread = content.current;
    if (!pane || !thread) return;
    const resize = new ResizeObserver(() => {
      if (follow.current) pane.scrollTop = pane.scrollHeight;
      else setShowLatest(pane.scrollHeight - pane.scrollTop - pane.clientHeight >= 100);
    });
    resize.observe(thread);
    if (follow.current) pane.scrollTop = pane.scrollHeight;
    return () => resize.disconnect();
  }, [conversation?.id]);

  useLayoutEffect(() => {
    const pane = scroller.current;
    const anchor = prependAnchor.current;
    if (!pane || !anchor || !pane.contains(anchor.element)) return;
    pane.scrollTop += anchor.element.getBoundingClientRect().top - anchor.top;
    prependAnchor.current = undefined;
  }, [firstRunId]);

  useEffect(() => {
    if (!revealRunId) return;
    const article = document.getElementById(`chat-turn-${revealRunId}`);
    if (!article || !scroller.current?.contains(article)) return;
    follow.current = false;
    article.scrollIntoView({ block: 'start' });
    article.focus({ preventScroll: true });
    onRunRevealed();
  }, [revealRunId, firstRunId, onRunRevealed]);

  const showOlder = async () => {
    const pane = scroller.current;
    if (!pane || loadingOlder) return;
    follow.current = false;
    const viewportTop = pane.getBoundingClientRect().top;
    const element = Array.from(pane.querySelectorAll<HTMLElement>('.chat-turn')).find((turn) =>
      turn.getBoundingClientRect().bottom > viewportTop);
    if (element) prependAnchor.current = { element, top: element.getBoundingClientRect().top };
    setLoadingOlder(true);
    try {
      await loadOlder();
    } finally {
      setLoadingOlder(false);
    }
  };

  return (
    <section className="chat-page" aria-label={t('chat')}>
      <header className="chat-heading">
        <Icon name="message" />
        <h1 key={conversation?.id} className="text-enter text-accent"
          tabIndex={conversation?.title ? 0 : undefined} title={conversation?.title}
          onPointerEnter={measureConversationTitle} onFocus={measureConversationTitle}>
          <ConversationTitle title={conversation?.title || t('chat')} />
        </h1>
      </header>
      <div className="chat-history" ref={scroller} onScroll={({ currentTarget: el }) => {
        follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 100;
        setShowLatest(!follow.current);
      }}>
        <div className="chat-thread" ref={content}>
        {failure && <div className="chat-notice" role="alert">
          {t('chatHistoryError')} <button type="button" onClick={reload}>{t('retry')}</button>
        </div>}
        {hasConversation && !recent && !failure && <p className="chat-notice" role="status">{t('loadingChat')}</p>}
        {nextBefore > 0 && <button className="chat-load-older" type="button" disabled={loadingOlder}
          onClick={() => void showOlder()}>{t('olderMessages')}</button>}
        {turns.length === 0 && !failure && (!hasConversation || recent) && (
          <div className="chat-empty">
            <span><Icon name="message" /></span>
            <h2 className="text-accent">{t('chatEmptyTitle')}</h2>
            <p>{t('chatEmptyDescription')}</p>
          </div>
        )}
        {turns.map((turn) => {
          const live = turn.runId === mostRecent?.runId && turn.status === 'WaitingWorkers';
          return (
            <article key={turn.runId} id={`chat-turn-${turn.runId}`} tabIndex={-1} className="chat-turn">
              <div className="chat-user">
                <div className="chat-user-meta">
                  <span>{t('chatYou')}</span>
                  <button type="button" aria-label={t('chatOpenPipeline')} title={t('chatOpenPipeline')}
                    onClick={() => onInspectRun(turn.runId)}><Icon name="branch" /></button>
                </div>
                {turn.prompt && <p>{turn.prompt}</p>}
                {!!turn.attachments?.length && <SentAttachments runId={turn.runId} names={turn.attachments}
                  hasPreviews={turn.hasAttachmentPreviews} fetchPreviews={fetchPreviews} />}
              </div>
              {turn.legacyUncertain && <p className="chat-notice">{t('olderChatIncomplete')}</p>}
              {turn.replies.map((reply) => {
                const question = reply.clarification?.question;
                const onAnswer = turn === mostRecent && question && onAnswerClarification
                  ? (answer: string) => onAnswerClarification(turn.runId, question, answer) : undefined;
                return <AgentReply key={reply.agentId} reply={reply} turn={turn}
                  live={live} name={conversation?.agentProfile?.name ??
                    (reply.cliId === 'browser' ? 'Kabin' : clis.find((cli) => cli.id === reply.cliId)?.name ?? reply.cliId)}
                  permissions={live ? pendingPermissions.filter((request) =>
                    request.runId === turn.runId && request.agentId === reply.agentId) : []}
                  onPermission={onPermission}
                  fetchGeneratedFile={fetchGeneratedFile}
                  onInspectActivity={() => { follow.current = false; }}
                  onManageAgents={onManageAgents} onAnswer={onAnswer} />;
              })}
              {(live && turn.replies.length === 0 || (turn.status === 'Interrupted' || turn.status === 'Cancelled') &&
                turn.replies.every((reply) => !reply.text && !reply.thought && !reply.tools?.length && !reply.plan?.length)) && (
                <p className="chat-notice" role="status">{t(live ? 'chatPreparing' : runStatusText[turn.status] ?? 'idle')}</p>
              )}
            </article>
          );
        })}
        </div>
      </div>
      {showLatest && <button type="button" className="chat-jump" onClick={() => {
        follow.current = true;
        if (scroller.current) scroller.current.scrollTop = scroller.current.scrollHeight;
        setShowLatest(false);
      }}><Icon name="arrowDown" />{t('chatJumpToLatest')}</button>}
    </section>
  );
}
