import { useId, type ReactNode } from 'react';
import { Icon } from '../../components/Icon';

interface Props {
  name: string;
  phase: 'active' | 'waiting' | 'failed' | 'settled';
  children: ReactNode;
}

export function ChatResponse({ name, phase, children }: Props) {
  const nameId = useId();
  return (
    <section className="chat-reply" data-phase={phase} aria-labelledby={nameId}>
      <header className="chat-reply-header">
        <span className="chat-agent-avatar"><Icon name="bot" /></span>
        <strong id={nameId}>{name}</strong>
      </header>
      <div className="chat-reply-body">{children}</div>
    </section>
  );
}
