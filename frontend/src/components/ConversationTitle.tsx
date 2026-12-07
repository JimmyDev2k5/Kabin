import type { SyntheticEvent } from 'react';

export function measureConversationTitle({ currentTarget }: SyntheticEvent<HTMLElement>) {
  const text = currentTarget.querySelector<HTMLElement>('.conversation-title-text');
  if (!text) return;
  const distance = text.scrollWidth - text.clientWidth;
  text.dataset.overflow = String(distance > 0);
  text.style.setProperty('--title-offset', `${-distance}px`);
  text.style.setProperty('--title-duration', `${Math.max(650, distance * 14)}ms`);
}

export function ConversationTitle({ title }: { title: string }) {
  return (
    <span className="conversation-title">
      <span className="conversation-title-text" key={title}>{title}</span>
    </span>
  );
}
