import type { AttachmentPreview, PromptAttachment } from '../../types/kabin';

export const maxAttachments = 5;
export const maxAttachmentBytes = 10 * 1024 * 1024;

const imageTypes = new Set(['image/png', 'image/jpeg', 'image/webp', 'image/gif']);

export function attachmentImageSource({ mimeType, data }: AttachmentPreview) {
  if (data && mimeType && (imageTypes.has(mimeType) || mimeType === 'image/bmp')) return `data:${mimeType};base64,${data}`;
}

export async function readPromptAttachment(file: File): Promise<PromptAttachment> {
  const contents = await file.arrayBuffer();
  const attachment = { name: file.name, size: contents.byteLength };
  if (imageTypes.has(file.type)) {
    const bytes = new Uint8Array(contents);
    let binary = '';
    for (let offset = 0; offset < bytes.length; offset += 8192) {
      binary += String.fromCharCode(...bytes.subarray(offset, offset + 8192));
    }
    return { ...attachment, mimeType: file.type, data: btoa(binary) };
  }
  const text = new TextDecoder('utf-8', { fatal: true }).decode(contents);
  if (text.includes('\0')) throw new Error('Unsupported attachment');
  return { ...attachment, text };
}
