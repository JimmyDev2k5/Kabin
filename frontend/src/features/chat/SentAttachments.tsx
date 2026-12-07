import { useEffect, useRef, useState } from 'react';
import type { AttachmentPreview } from '../../types/kabin';
import { AttachmentList } from './AttachmentList';

type Props = {
  runId: string;
  names: string[];
  hasPreviews?: boolean;
  fetchPreviews: (runId: string) => Promise<AttachmentPreview[]>;
};

export function SentAttachments({ runId, names, hasPreviews, fetchPreviews }: Props) {
  const container = useRef<HTMLDivElement>(null);
  const [previews, setPreviews] = useState<AttachmentPreview[]>([]);

  useEffect(() => {
    if (!hasPreviews || !container.current) return;
    let mounted = true;
    const observer = new IntersectionObserver((entries) => {
      if (!mounted || !entries.some((entry) => entry.isIntersecting)) return;
      observer.disconnect();
      void fetchPreviews(runId).then((files) => {
        if (mounted) setPreviews(files);
      }).catch(console.error);
    });
    observer.observe(container.current);
    return () => {
      mounted = false;
      observer.disconnect();
    };
  }, [runId, hasPreviews, fetchPreviews]);

  return (
    <div className="sent-attachments" ref={container}>
      <AttachmentList files={previews.length ? previews : names.map((name) => ({ name }))}
        canPreview={previews.length > 0} />
    </div>
  );
}
