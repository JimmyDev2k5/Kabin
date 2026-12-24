import { useEffect, useRef } from 'react';
import { Languages, ScanText, MessageCircle, X } from 'lucide-react';
import { attachmentImageSource } from './attachments';
import type { PromptAttachment } from '../../types/kabin';
import './screen.css';

interface Props {
  image: PromptAttachment;
  vi?: boolean;
  close: () => void;
  choose: (instruction: string) => void;
}

export function ScreenPreview({ image, vi, close, choose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const node = dialog.current!;
    node.showModal();
    return () => node.close();
  }, []);
  return (
    <dialog className="screen-preview" ref={dialog} aria-labelledby="screen-title" onCancel={close}>
      <header>
        <strong id="screen-title">{vi ? 'Chụp ảnh đính kèm' : 'Attach screenshot'}</strong>
        <button type="button" onClick={close} aria-label={vi ? 'Hủy' : 'Cancel'}>
          <X size={17} />
        </button>
      </header>
      <img src={attachmentImageSource(image)} alt={vi ? 'Vùng đã chọn' : 'Selected region'} />
      <p>
        {vi
          ? 'Ảnh chỉ được gửi khi bạn bấm Gửi. Hãy chọn model hỗ trợ ảnh.'
          : 'The image stays here until you press Send. Choose a model that supports images.'}
      </p>
      <footer>
        <button type="button" onClick={() => choose('')}>
          <MessageCircle size={16} />
          {vi ? 'Hỏi AI' : 'Ask AI'}
        </button>
        <button
          type="button"
          onClick={() =>
            choose(
              vi
                ? 'Chép lại nguyên văn chữ trong ảnh vừa chụp, giữ xuống dòng. Đánh dấu [không rõ] ở phần khó đọc.'
                : 'Transcribe the latest screenshot verbatim, preserving line breaks. Mark unreadable text [unclear].',
            )
          }
        >
          <ScanText size={16} />
          {vi ? 'Lấy chữ (OCR)' : 'Extract text (OCR)'}
        </button>
        <button
          type="button"
          onClick={() =>
            choose(
              vi
                ? 'Dịch nội dung trong ảnh vừa chụp sang tiếng Việt, giữ bố cục và số liệu.'
                : 'Translate the latest screenshot into English, preserving layout and numbers.',
            )
          }
        >
          <Languages size={16} />
          {vi ? 'Dịch sang tiếng Việt' : 'Translate to English'}
        </button>
      </footer>
    </dialog>
  );
}
