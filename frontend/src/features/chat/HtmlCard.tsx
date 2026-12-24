import { useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ChevronRight, CodeXml, Download, Eye, FileCode2, X } from 'lucide-react';
import { useLanguage } from '../../i18n';
import './html-card.css';

export function isHtmlPage(language: string | undefined, text: string) {
  return (
    (!language || /^(html?|xhtml)$/i.test(language)) &&
    /^\s*(?:<!--[\s\S]*?-->\s*)*(?:<!doctype\s+html\b|<html(?=[\s>]))/i.test(text)
  );
}

// Never expose the Wails bridge to generated documents or fetch external resources.
const previewHead = `<!doctype html><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; base-uri 'none'; form-action 'none'">`;

export function HtmlCard({ text, copy }: { text: string; copy: React.ReactNode }) {
  const vi = useLanguage((s) => s.locale === 'vi');
  const panel = useRef<HTMLDialogElement>(null);
  const [mode, setMode] = useState<'preview' | 'code'>();
  const [failed, setFailed] = useState(false);
  const open = () => {
    setMode('preview');
    setFailed(false);
    panel.current?.showModal();
  };
  async function save() {
    setFailed(false);
    try {
      const native = (
        window as Window & { go?: { main?: { App?: { SaveChatHTML?: (s: string) => Promise<void> } } } }
      ).go?.main?.App?.SaveChatHTML;
      if (native) return await native(text);
      const link = document.createElement('a');
      link.href = URL.createObjectURL(new Blob([text], { type: 'text/html;charset=utf-8' }));
      link.download = 'index.html';
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 1000);
    } catch {
      setFailed(true);
    }
  }
  const preview = vi ? 'Xem trước' : 'Preview';
  const code = vi ? 'Mã nguồn' : 'Source';
  return (
    <>
      <button type="button" className="html-card" aria-haspopup="dialog" onClick={open}>
        <FileCode2 size={21} />
        <span>
          <strong>index.html</strong>
          <small>
            HTML ·{' '}
            {text
              .trimEnd()
              .split('\n')
              .length.toLocaleString(vi ? 'vi' : 'en')}{' '}
            {vi ? 'dòng' : 'lines'}
          </small>
        </span>
        {preview}
        <ChevronRight size={16} />
      </button>
      {createPortal(
        <dialog
          className="html-view"
          ref={panel}
          aria-label="index.html"
          onClose={() => setMode(undefined)}
          onKeyDown={(e) => e.stopPropagation()}
        >
          <header>
            <strong>index.html</strong>
            <button type="button" aria-pressed={mode === 'preview'} onClick={() => setMode('preview')}>
              <Eye size={16} />
              {preview}
            </button>
            <button type="button" aria-pressed={mode === 'code'} onClick={() => setMode('code')}>
              <CodeXml size={16} />
              {code}
            </button>
            {copy}
            <button type="button" onClick={() => void save()}>
              <Download size={16} />
              {vi ? 'Lưu HTML' : 'Save HTML'}
            </button>
            <button type="button" aria-label={vi ? 'Đóng' : 'Close'} onClick={() => panel.current?.close()}>
              <X size={18} />
            </button>
          </header>
          {failed && <span role="alert">{vi ? 'Không thể lưu tệp HTML.' : 'Could not save HTML.'}</span>}
          {mode === 'code' && <pre tabIndex={0}>{text}</pre>}
          {mode === 'preview' && (
            <>
              <iframe title={preview} sandbox="" referrerPolicy="no-referrer" srcDoc={previewHead + text} />
              <footer>
                {vi
                  ? 'Bản xem trước tắt JavaScript và tài nguyên bên ngoài. Chỉ mở tệp đã lưu nếu bạn tin tưởng mã nguồn.'
                  : 'JavaScript and external resources are disabled in preview. Only open saved files you trust.'}
              </footer>
            </>
          )}
        </dialog>,
        document.body,
      )}
    </>
  );
}
