import type { ReactNode } from 'react';
import { Icon } from '../../components/Icon';
import { useLanguage, useText } from '../../i18n';
import { CopyChatText } from './ChatMarkdown';

function formatTurnTime(ms: number | undefined, locale: 'en' | 'vi'): { short: string; full: string } {
  if (!ms) return { short: '', full: '' };
  const date = new Date(ms);
  const loc = locale === 'vi' ? 'vi-VN' : 'en-US';
  const sameDay = date.toDateString() === new Date().toDateString();
  const short = sameDay
    ? date.toLocaleTimeString(loc, { hour: '2-digit', minute: '2-digit', hour12: false })
    : date.toLocaleDateString(loc, { day: '2-digit', month: '2-digit' }) + ' ' +
      date.toLocaleTimeString(loc, { hour: '2-digit', minute: '2-digit', hour12: false });
  return { short, full: date.toLocaleString(loc) };
}

interface Props {
  side: 'user' | 'reply';
  text: string;
  timestamp?: number;
  duration?: ReactNode;
  onEdit?: (text: string) => void;
}

export function MessageActions({ side, text, timestamp, duration, onEdit }: Props) {
  const t = useText();
  const locale = useLanguage((s) => s.locale);
  const time = formatTurnTime(timestamp, locale);
  if (!text && !time.short && !duration) return null;
  return (
    <footer className="message-actions" data-side={side}>
      {time.short && <span className="chat-turn-time" title={time.full}>{time.short}</span>}
      {text && <CopyChatText text={text} label={side === 'user' ? 'copyPrompt' : 'chatCopyReply'} iconOnly />}
      {duration && <span className="message-duration"><Icon name="check" />{duration}</span>}
      {text && onEdit && (
        <button type="button" aria-label={t('editPrompt')} title={t('editPrompt')} onClick={() => onEdit(text)}>
          <Icon name="pencil" />
        </button>
      )}
    </footer>
  );
}
