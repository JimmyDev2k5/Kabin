import { useId, useLayoutEffect, useRef, useState } from 'react';
import { useText } from '../i18n';
import type { ConversationRecord } from '../types/kabin';
import { Icon } from './Icon';

export type DeleteTarget = { kind: 'one'; chat: ConversationRecord } | { kind: 'all' };

interface Props {
  target: DeleteTarget;
  onCancel: () => void;
  onConfirm: (target: DeleteTarget) => Promise<void>;
}

export function DeleteChatDialog({ target, onCancel, onConfirm }: Props) {
  const t = useText();
  const titleId = useId();
  const descriptionId = useId();
  const dialog = useRef<HTMLDialogElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const [status, setStatus] = useState<'ready' | 'pending' | 'error'>('ready');
  const busy = status === 'pending';
  const chat = target.kind === 'one' ? target.chat : null;

  useLayoutEffect(() => {
    const element = dialog.current!;
    element.showModal();
    cancel.current?.focus();
    return () => element.close();
  }, []);

  const confirm = async () => {
    if (busy) return;
    setStatus('pending');
    try {
      await onConfirm(target);
    } catch {
      setStatus('error');
    }
  };

  return (
    <dialog ref={dialog} className="delete-dialog" role="alertdialog"
      aria-labelledby={titleId} aria-describedby={descriptionId} aria-busy={busy}
      onKeyDown={event => event.stopPropagation()}
      onCancel={event => {
        event.preventDefault();
        if (!busy) onCancel();
      }}
      onClick={event => {
        if (!busy && event.target === event.currentTarget) onCancel();
      }}>
      <div className="delete-dialog-content">
        <header>
          <span className="delete-symbol"><Icon name="trash" /></span>
          <h2 id={titleId}>{t(chat ? 'confirmDeleteConversation' : 'confirmClearAllChats')}</h2>
          <button type="button" className="icon-button" disabled={busy} aria-label={t('deleteCancel')} onClick={onCancel}>
            <Icon name="close" />
          </button>
        </header>
        <div id={descriptionId}>
          {chat && <div className="delete-chat-name">
            <Icon name="message" /><bdi>{chat.title.trim() || t('newChat')}</bdi>
          </div>}
          <p>{t(chat ? 'deleteChatNotice' : 'deleteAllNotice')}
            {(!chat || (chat.projectId && chat.status !== 'applied')) && ' ' + t('deleteWorkspaceNotice')}
          </p>
        </div>
        {status === 'error' && <p role="alert">{t('deleteChatsFailed')}</p>}
        <footer>
          <button type="button" ref={cancel} disabled={busy} onClick={onCancel}>{t('deleteCancel')}</button>
          <button type="button" className="delete-confirm" disabled={busy} onClick={() => void confirm()}>
            {t(busy ? 'deletingChats' : chat ? 'deleteOne' : 'deleteAll')}
          </button>
        </footer>
      </div>
    </dialog>
  );
}
