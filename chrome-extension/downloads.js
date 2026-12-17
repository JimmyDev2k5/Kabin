const imageType = /^(image\/(png|jpeg|gif|webp|bmp|x-ms-bmp))$/i;
const imageExtension = /\.(png|jpe?g|gif|webp|bmp)$/i;

function urlOrigin(value) {
  try { return new URL(value).origin; } catch { return ''; }
}

function isImage(item) {
  return imageType.test(item.mime) || imageExtension.test(item.filename) || imageExtension.test(item.url.split(/[?#]/, 1)[0]);
}

function fromWebsite(item, origin) {
  return [item.referrer, item.url, item.finalUrl].some((url) => urlOrigin(url) === origin);
}

export async function waitForDownload(origin, started, running) {
  const startedAfter = new Date(started).toISOString();
  for (const deadline = Date.now() + 60000; running() && Date.now() < deadline;) {
    const recent = await chrome.downloads.search({ startedAfter, orderBy: ['-startTime'], limit: 30 });
    const images = recent.filter((item) => !item.incognito && isImage(item));
    const complete = images.filter((item) => item.state === 'complete' && item.danger === 'safe' && item.exists);
    const scoped = images.filter((item) => fromWebsite(item, origin));
    const matching = complete.filter((item) => fromWebsite(item, origin));
    if (matching.length === 1 && scoped.length === 1) return { image: matching[0] };
    if (matching.length > 0 && !scoped.some((item) => item.state === 'in_progress')) return { candidates: matching };
    if (scoped.length === 0 && complete.length > 0 && !images.some((item) => item.state === 'in_progress') && Date.now() - started >= 1500) {
      if (complete.length === 1) return { image: complete[0] };
      return { candidates: complete };
    }
    if (scoped.length > 0 && matching.length === 0 && scoped.every((item) => item.state === 'interrupted')) return {};
    await new Promise((resolve) => setTimeout(resolve, 600));
  }
  return {};
}

export function downloadName(item) {
  return item.filename.split(/[\\/]/).at(-1);
}

export async function verifiedDownload(item) {
  const [completed] = await chrome.downloads.search({ id: item.id });
  if (!completed || completed.state !== 'complete' || completed.danger !== 'safe' || !completed.exists ||
      completed.filename !== item.filename || !isImage(completed)) {
    throw new Error('Ảnh chưa tải xong hoặc file đã thay đổi.');
  }
  return {
    downloadId: completed.id, path: completed.filename,
    size: completed.fileSize > 0 ? completed.fileSize : completed.totalBytes,
  };
}

export async function importDownload(item, task) {
  const download = await verifiedDownload(item);
  const response = await chrome.runtime.sendNativeMessage('com.kabin.browser_use', {
    type: 'import_image', prompt: task.prompt, agent: task.agent,
    download: { ...download, taskId: task.id, origin: task.origin },
  });
  if (response?.type !== 'imported') throw new Error(response?.message || 'Kabin host chưa xác nhận đã nhập ảnh.');
  return downloadName(item);
}
