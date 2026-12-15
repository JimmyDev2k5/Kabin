import { useId, type ReactNode } from 'react';
import { KabinBot } from '../../components/KabinBot';

interface Props {
  name: string;
  phase: 'active' | 'waiting' | 'failed' | 'settled';
  actions?: ReactNode;
  children: ReactNode;
}

export function ChatResponse({ name, phase, children, actions }: Props) {
  const nameId = useId();
  return (
    <section className="chat-message" aria-labelledby={nameId}>
      <div className="chat-reply" data-phase={phase}>
        <header className="chat-reply-header">
          <span className="chat-agent-avatar"><KabinBot /></span>
          <strong id={nameId}>{name}</strong>
        </header>
        <div className="chat-reply-body">{children}</div>
      </div>
      {actions}
    </section>
  );
}
