import { useEffect, useRef, useState } from 'react';
import { Icon } from '../../components/Icon';
import { runStatusText, useText } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { ChatPage, CLIStatus, ConversationRecord } from '../../types/kabin';
import { AgentReply } from './AgentReply';

interface Props {
  conversation?: ConversationRecord;
  hasConversation: boolean;
  recent?: ChatPage;
  archive?: ChatPage;
  failure: string;
  nextBefore: number;
  clis: CLIStatus[];
  loadOlder: () => Promise<void>;
  reload: () => void;
  onManageAgents: () => void;
}

export function ConversationView({ conversation, hasConversation, recent, archive, failure, nextBefore, clis, loadOlder, reload, onManageAgents }: Props) {
  const t = useText();
  const scroller = useRef<HTMLDivElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const follow = useRef(true);
  const [showLatest, setShowLatest] = useState(false);
  const turns = [...(recent?.turns ?? []), ...(archive?.turns ?? [])].reverse();
  const mostRecent = recent?.turns[0];
  const pendingPermissions = useKabinStore((state) => state.pendingPermissions);

  useEffect(() => {
    follow.current = true;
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

  return (
    <section className="chat-page" aria-label={t('chat')}>
      <header className="chat-heading">
        <Icon name="message" />
        <h1 key={conversation?.id} className="text-enter">{conversation?.title || t('chat')}</h1>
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
        {nextBefore > 0 && <button className="chat-load-older" type="button" onClick={() => {
          follow.current = false;
          void loadOlder();
        }}>{t('olderMessages')}</button>}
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
            <article key={turn.runId} className="chat-turn">
              <div className="chat-user"><span>{t('chatYou')}</span><p>{turn.prompt}</p></div>
              {turn.legacyUncertain && <p className="chat-notice">{t('olderChatIncomplete')}</p>}
              {turn.replies.map((reply) => <AgentReply key={reply.agentId} reply={reply} turn={turn}
                live={live} name={clis.find((cli) => cli.id === reply.cliId)?.name ?? reply.cliId}
                waiting={live && pendingPermissions.some((request) =>
                  request.runId === turn.runId && request.agentId === reply.agentId)}
                onInspectActivity={() => { follow.current = false; }}
                onManageAgents={onManageAgents} />)}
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
