import { useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Icon } from '../../components/Icon';
import { useText } from '../../i18n';
import type { AttachmentPreview } from '../../types/kabin';
import { attachmentImageSource } from './attachments';

type Props = {
  files: AttachmentPreview[];
  canPreview?: boolean;
  onRemove?: (index: number) => void;
  removeDisabled?: boolean;
};

export function AttachmentList({ files, canPreview = true, onRemove, removeDisabled }: Props) {
  const t = useText();
  const [opened, setOpened] = useState<AttachmentPreview | null>(null);

  return (
    <>
      <ul className="attachment-list" aria-label={t('attachments')}>
        {files.map((file, index) => {
          const image = attachmentImageSource(file);
          const label = (
            <>
              <span className="attachment-thumbnail">
                {image ? <img src={image} alt="" /> : <Icon name="file" />}
              </span>
              <span className="attachment-name">{file.name}</span>
            </>
          );
          return (
            <li key={`${file.name}-${index}`} className="attachment-card">
              {canPreview ? (
                <button type="button" className="attachment-label" aria-haspopup="dialog"
                  aria-label={t('previewAttachment', { name: file.name })} title={file.name}
                  onClick={() => setOpened(file)}>{label}</button>
              ) : <span className="attachment-label" title={file.name}>{label}</span>}
              {onRemove && <button type="button" className="attachment-remove icon-button" disabled={removeDisabled}
                aria-label={t('removeAttachment', { name: file.name })} onClick={() => onRemove(index)}>
                <Icon name="close" />
              </button>}
            </li>
          );
        })}
      </ul>
      {opened && <PreviewDialog file={opened} onClose={() => setOpened(null)} />}
    </>
  );
}

function PreviewDialog({ file, onClose }: { file: AttachmentPreview; onClose: () => void }) {
  const t = useText();
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const image = attachmentImageSource(file);
  const close = () => {
    dialog.current?.close();
    onClose();
  };

  useEffect(() => {
    if (dialog.current && !dialog.current.open) dialog.current.showModal();
  }, []);

  return createPortal(
    <dialog ref={dialog} className="attachment-dialog" aria-labelledby={titleId} onCancel={(event) => {
      event.preventDefault();
      close();
    }}>
      <header>
        <h2 id={titleId} title={file.name}>{file.name}</h2>
        <button type="button" className="icon-button" aria-label={t('closeAttachmentPreview')} onClick={close}>
          <Icon name="close" />
        </button>
      </header>
      {image ? <img className="attachment-full-image" src={image} alt={file.name} />
        : file.text ? <pre tabIndex={0}>{file.text}</pre> : <p>{t('emptyAttachment')}</p>}
    </dialog>,
    document.body,
  );
}
