import { useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Icon } from '../../components/Icon';
import { useText, type Message } from '../../i18n';
import type { AttachmentPreview } from '../../types/kabin';
import { attachmentImageSource } from './attachments';

type Props = {
  files: AttachmentPreview[];
  canPreview?: boolean;
  label?: Message;
  loadPreview?: (index: number) => Promise<AttachmentPreview>;
  onRemove?: (index: number) => void;
  removeDisabled?: boolean;
};

export function AttachmentList({ files, canPreview = true, label = 'attachments', loadPreview, onRemove, removeDisabled }: Props) {
  const t = useText();
  const [opened, setOpened] = useState<{ file: AttachmentPreview; index: number } | null>(null);

  return (
    <>
      <ul className="attachment-list" aria-label={t(label)}>
        {files.map((file, index) => {
          const image = attachmentImageSource(file);
          const label = (
            <>
              <span className="attachment-thumbnail">
                {image ? <img src={image} alt="" /> : <Icon name={file.mimeType?.startsWith('image/') ? 'image' : 'file'} />}
              </span>
              <span className="attachment-name">{file.name}</span>
            </>
          );
          return (
            <li key={`${file.name}-${index}`} className="attachment-card">
              {canPreview ? (
                <button type="button" className="attachment-label" aria-haspopup="dialog"
                  aria-label={t('previewAttachment', { name: file.name })} title={file.name}
                  onClick={() => setOpened({ file, index })}>{label}</button>
              ) : <span className="attachment-label" title={file.name}>{label}</span>}
              {onRemove && <button type="button" className="attachment-remove icon-button" disabled={removeDisabled}
                aria-label={t('removeAttachment', { name: file.name })} onClick={() => onRemove(index)}>
                <Icon name="close" />
              </button>}
            </li>
          );
        })}
      </ul>
      {opened && <PreviewDialog file={opened.file}
        loadPreview={loadPreview && (() => loadPreview(opened.index))} onClose={() => setOpened(null)} />}
    </>
  );
}

function PreviewDialog({ file, loadPreview, onClose }: {
  file: AttachmentPreview;
  loadPreview?: () => Promise<AttachmentPreview>;
  onClose: () => void;
}) {
  const t = useText();
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const loader = useRef(loadPreview);
  const [loaded, setLoaded] = useState(loadPreview ? undefined : file);
  const [failed, setFailed] = useState(false);
  const image = loaded && attachmentImageSource(loaded);
  const mimeType = loaded?.mimeType ?? '';
  const media = loaded?.data && /^(audio\/(mpeg|wave)|video\/(mp4|webm)|application\/ogg)$/.test(mimeType)
    ? `data:${mimeType};base64,${loaded.data}` : undefined;
  const close = () => {
    dialog.current?.close();
    onClose();
  };

  useEffect(() => {
    if (dialog.current && !dialog.current.open) dialog.current.showModal();
    let mounted = true;
    void loader.current?.().then((result) => { if (mounted) setLoaded(result); }, () => { if (mounted) setFailed(true); });
    return () => { mounted = false; };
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
      {failed ? <p role="alert">{t('filePreviewFailed')}</p> : !loaded ? <p role="status">{t('filePreviewLoading')}</p>
        : image ? <img className="attachment-full-image" src={image} alt={file.name} onError={() => setFailed(true)} />
        : media ? (mimeType.startsWith('video/') ? <video className="attachment-full-image" controls src={media}
          aria-label={file.name} onError={() => setFailed(true)} /> : <audio controls src={media}
          aria-label={file.name} onError={() => setFailed(true)} />)
        : loaded.text ? <><pre tabIndex={0}>{loaded.text}</pre>{loaded.truncated && <p>{t('filePreviewTruncated')}</p>}</>
        : <p>{t(loaded.size ? 'filePreviewUnavailable' : 'emptyAttachment')}</p>}
    </dialog>,
    document.body,
  );
}
