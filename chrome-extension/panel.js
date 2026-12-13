import { downloadName, importDownload, waitForDownload } from './downloads.js';

const form = document.querySelector('#task');
const prompt = document.querySelector('#prompt');
const agent = document.querySelector('#agent');
const vision = document.querySelector('#vision');
const start = document.querySelector('#start');
const stop = document.querySelector('#stop');
const status = document.querySelector('#status');
const site = document.querySelector('#site');
const approval = document.querySelector('#approval');
const proposal = document.querySelector('#proposal');
const approve = document.querySelector('#approve');
const result = document.querySelector('#result');
const read = document.querySelector('#read');
const capture = document.querySelector('#capture');
const details = document.querySelector('#details');
const screenshot = document.querySelector('#screenshot');
const downloadChoice = document.querySelector('#download-choice');
const downloadFile = document.querySelector('#download-file');
const importFile = document.querySelector('#import-file');
const downloadStatus = document.querySelector('#download-status');
const selection = new URLSearchParams(location.search);
const sourceTabId = Number(selection.get('tab'));
const sourceWindowId = Number(selection.get('window'));

let task;

function updateStatus(message, error = false) {
  status.textContent = message;
  status.toggleAttribute('data-error', error);
}

function setControls(available) {
  start.disabled = read.disabled = capture.disabled = !available || Boolean(task);
  stop.disabled = !task;
  prompt.readOnly = Boolean(task);
  vision.disabled = Boolean(task);
  agent.disabled = Boolean(task);
}

async function webTab() {
  if (!sourceTabId || !sourceWindowId) throw new Error('Mở tab website rồi bấm biểu tượng Kabin để cấp quyền.');
  const [tab] = await chrome.tabs.query({ active: true, windowId: sourceWindowId });
  if (tab?.id !== sourceTabId || !/^https?:\/\//i.test(tab.url ?? '')) {
    throw new Error('Mở tab đã chọn hoặc bấm biểu tượng Kabin để dùng tab khác.');
  }
  return tab;
}

async function initTab() {
  if (task) return;
  try {
    const tab = await webTab();
    site.textContent = new URL(tab.url).host;
    setControls(true);
    updateStatus('Sẵn sàng trên tab này.');
  } catch (error) {
    site.textContent = '';
    setControls(false);
    updateStatus(error.message, true);
  }
}

async function taskTab(current) {
  const tab = await webTab();
  if (current !== task || tab.id !== current.tabId || tab.windowId !== current.windowId || new URL(tab.url).origin !== current.origin) {
    throw new Error('Tab đã thay đổi. Bấm biểu tượng Kabin trên tab bạn muốn dùng.');
  }
  return tab;
}

async function pageCall(tabId, documentId, name, args = []) {
  const [injection] = await chrome.scripting.executeScript({
    target: { tabId, documentIds: [documentId] },
    func: (method, parameters) => globalThis.kabinBrowserPage[method](...parameters),
    args: [name, args],
  });
  return injection.result;
}

async function readTab(tab) {
  const [{ documentId }] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ['page.js'] });
  return { documentId, page: await pageCall(tab.id, documentId, 'observe') };
}

function clearDiagnostics() {
  details.hidden = true;
  screenshot.hidden = true;
  screenshot.removeAttribute('src');
}

function finish(current, message, error = false, answer = '') {
  if (task !== current) return;
  task = undefined;
  approval.hidden = true;
  downloadChoice.hidden = true;
  current.port.disconnect();
  if (current.documentId) void pageCall(current.tabId, current.documentId, 'clearPointer').catch(() => {});
  setControls(true);
  updateStatus(message, error);
  result.textContent = answer;
  result.hidden = !answer;
}

async function captureJpeg(tab) {
  const data = await chrome.tabs.captureVisibleTab(tab.windowId, { format: 'jpeg', quality: 55 });
  const source = await (await fetch(data)).blob();
  const picture = await createImageBitmap(source);
  try {
    const scale = Math.min(1, 960 / picture.width, 720 / picture.height);
    const canvas = document.createElement('canvas');
    canvas.width = Math.round(picture.width * scale);
    canvas.height = Math.round(picture.height * scale);
    canvas.getContext('2d').drawImage(picture, 0, 0, canvas.width, canvas.height);
    return canvas.toDataURL('image/jpeg', 0.65).split(',', 2)[1];
  } finally {
    picture.close();
  }
}

async function observe(current, feedback = '') {
  if (task !== current) return;
  const tab = await taskTab(current);
  current.phase = 'reading';
  updateStatus('Đang đọc tab…');
  const { documentId, page } = await readTab(tab);
  const image = current.vision && current.supportsImages ? await captureJpeg(tab).catch(() => '') : '';
  const latest = await taskTab(current);
  if (latest.url !== page.url) throw new Error('Trang vừa thay đổi. Kiểm tra lại tab trước khi tiếp tục.');
  current.documentId = documentId;
  current.page = page;
  current.phase = 'planning';
  updateStatus(current.vision && !image ? 'AI đang chọn bước tiếp theo từ nội dung văn bản.' : 'AI đang chọn bước tiếp theo…');
  // The model needs the origin and path. Queries and fragments stay in Chrome.
  const url = new URL(page.url);
  current.port.postMessage({ type: 'observation', page: { ...page, url: url.origin + url.pathname }, image, feedback });
}

async function apply(current, action) {
  if (task !== current) return;
  const tab = await taskTab(current);
  if (tab.url !== current.page.url) throw new Error('Trang đã đổi trước khi thao tác. Kiểm tra tab rồi gửi lại prompt.');
  current.phase = 'applying';
  const downloading = action.kind === 'download';
  updateStatus(action.kind === 'fill' ? 'Kabin đang nhập văn bản…' : downloading || action.kind === 'click' ? 'Kabin đang bấm trên trang…' : 'Kabin đang cuộn…');
  const started = Date.now();
  const outcome = await pageCall(tab.id, current.documentId, 'apply', [action, current.page.revision]);
  if (task !== current) return;
  if (downloading && outcome.ok) {
    updateStatus('Đang chờ Chrome tải ảnh xong…');
    const download = await waitForDownload(current.origin, started, () => task === current);
    if (task !== current) return;
    if (download.image) return publishDownload(current, download.image);
    if (download.candidates?.length) {
      current.candidates = download.candidates;
      current.phase = 'download-choice';
      downloadFile.replaceChildren(...download.candidates.map((item) => new Option(downloadName(item), String(item.id))));
      downloadChoice.hidden = false;
      updateStatus('Chọn đúng ảnh vừa tải để Kabin đưa vào Chat.');
      return;
    }
    return finish(current, 'Chưa xác nhận được ảnh tải xong. Kiểm tra mục Downloads trong Chrome.', true);
  }
  if (action.kind === 'click' && outcome.ok) await new Promise((resolve) => setTimeout(resolve, 450));
  await observe(current, outcome.message);
}

async function publishDownload(current, item) {
  if (task !== current) return;
  current.phase = 'importing';
  updateStatus('Đang đưa ảnh vào Chat Kabin…');
  try {
    const name = await importDownload(item, current);
    if (task !== current) return;
    downloadStatus.textContent = `Đã đưa ${name} vào Chat Kabin.`;
    downloadStatus.hidden = false;
    finish(current, 'Đã tải ảnh và lưu bản xem trước.', false);
  } catch (error) {
    if (task !== current) return;
    current.candidates = [item];
    current.phase = 'download-choice';
    downloadFile.replaceChildren(new Option(downloadName(item), String(item.id)));
    downloadChoice.hidden = false;
    updateStatus(error.message, true);
  }
}

async function handleMessage(current, message) {
  if (task !== current) return;
  if (message.type === 'error') return finish(current, message.message, true);
  if (message.type === 'ready' && current.phase === 'connecting') {
    current.supportsImages = Boolean(message.images);
    return observe(current);
  }
  if (message.type !== 'action' || current.phase !== 'planning') return;
  const action = message.action;
  if (action.kind === 'click' && current.page.controls.some((item) => item.id === action.target && item.kind === 'download')) {
    action.kind = 'download';
  }
  if (action.kind === 'done' || action.kind === 'ask_user') {
    return finish(current, action.kind === 'done' ? 'Kết thúc lượt.' : 'Đang chờ bạn thao tác trên Chrome.', false, action.text);
  }
  if (action.kind === 'wait') {
    current.phase = 'waiting';
    updateStatus('Đang chờ website cập nhật…');
    await new Promise((resolve) => setTimeout(resolve, action.seconds * 1000));
    return observe(current, 'Đã chờ website cập nhật.');
  }
  if (action.kind === 'click' || action.kind === 'download') {
    const tab = await taskTab(current);
    if (tab.url !== current.page.url) throw new Error('Trang đã đổi. Kiểm tra tab rồi gửi lại prompt.');
    const preview = await pageCall(tab.id, current.documentId, 'preview', [action, current.page.revision]);
    if (task !== current) return;
    if (!preview.ok) return observe(current, preview.message);
    current.phase = 'approval';
    current.pending = action;
    proposal.textContent = action.kind === 'download'
      ? `Kabin muốn dùng “${preview.label}” để tải ảnh và đưa vào Chat Kabin.`
      : `Kabin muốn bấm “${preview.label}” trên ${new URL(current.origin).host}.`;
    approval.hidden = false;
    updateStatus('Chờ bạn duyệt thao tác bấm.');
    return;
  }
  if (action.kind === 'scroll' || action.kind === 'fill') return apply(current, action);
  finish(current, 'Model trả về thao tác mà Kabin chưa hỗ trợ.', true);
}

function reportError(current, error) {
  const message = error.message;
  const changed = /^(Tab |Trang |Mở tab )/.test(message);
  finish(current, changed ? message : 'Kabin không thao tác được trên tab. Bấm lại biểu tượng Kabin trên tab đó và thử lại.', true);
}

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (task || start.disabled || !prompt.value.trim()) return;
  setControls(false);
  try {
    const tab = await webTab();
    const port = chrome.runtime.connectNative('com.kabin.browser_use');
    const current = {
      port, tabId: tab.id, windowId: tab.windowId, origin: new URL(tab.url).origin,
      phase: 'connecting', vision: vision.checked,
      id: crypto.randomUUID(), agent: agent.value, prompt: prompt.value.trim(),
    };
    task = current;
    setControls(true);
    result.hidden = true;
    downloadStatus.hidden = true;
    clearDiagnostics();
    updateStatus(`Đang kết nối ${agent.selectedOptions[0].textContent}…`);
    port.onMessage.addListener((message) => void handleMessage(current, message).catch((error) => reportError(current, error)));
    port.onDisconnect.addListener(() => {
      const disconnected = chrome.runtime.lastError?.message ?? '';
      const message = /not found|forbidden|access/i.test(disconnected)
        ? 'Chrome chưa kết nối được Kabin host. Chạy setup-host.ps1 rồi mở lại extension.'
        : 'Kết nối với Kabin host đã ngắt.';
      finish(current, message, true);
    });
    port.postMessage({ type: 'start', agent: current.agent, prompt: current.prompt });
  } catch {
    if (task) finish(task, 'Không kết nối được Kabin host.', true);
    else {
      setControls(true);
      updateStatus('Không kết nối được Kabin host. Kiểm tra tab và cài đặt.', true);
    }
  }
});

approve.addEventListener('click', () => {
  const current = task;
  if (current?.phase !== 'approval') return;
  approval.hidden = true;
  current.phase = 'applying';
  void apply(current, current.pending).catch((error) => reportError(current, error));
});

importFile.addEventListener('click', () => {
  const current = task;
  if (current?.phase !== 'download-choice') return;
  const item = current.candidates.find((candidate) => candidate.id === Number(downloadFile.value));
  if (!item) return;
  downloadChoice.hidden = true;
  void publishDownload(current, item);
});

stop.addEventListener('click', () => {
  if (task) finish(task, 'Đã dừng. Bạn có thể tiếp tục thao tác trên Chrome.');
});

chrome.tabs.onActivated.addListener(({ tabId, windowId }) => {
  if (windowId !== sourceWindowId) return;
  if (task?.windowId === windowId && task.tabId !== tabId) {
    finish(task, 'Đã dừng vì bạn chuyển tab. Bấm lại biểu tượng Kabin để dùng tab mới.');
    site.textContent = '';
    setControls(false);
    return;
  }
  if (!task) {
    clearDiagnostics();
    void initTab();
  }
});

chrome.tabs.onRemoved.addListener((tabId) => {
  if (task?.tabId === tabId) {
    finish(task, 'Đã dừng vì tab đã đóng.');
    site.textContent = '';
    setControls(false);
  }
});

chrome.tabs.onUpdated.addListener((tabId, change) => {
  if (task?.tabId !== tabId || !change.url) return;
  if (new URL(change.url).origin !== task.origin) {
    finish(task, 'Đã dừng vì website đã thay đổi. Bấm lại biểu tượng Kabin để cấp quyền.');
    site.textContent = '';
    setControls(false);
  }
});

window.addEventListener('pagehide', () => {
  if (task) finish(task, 'Đã đóng bảng điều khiển.');
});

async function runDiagnostic(callback) {
  setControls(false);
  try {
    const tab = await webTab();
    await callback(tab);
  } catch {
    updateStatus('Bấm lại biểu tượng Kabin trên tab website rồi thử lại.', true);
  } finally {
    setControls(true);
  }
}

read.addEventListener('click', () => void runDiagnostic(async (tab) => {
  const { page } = await readTab(tab);
  if ((await webTab()).id !== tab.id) return;
  details.textContent = [page.title, page.text.split('\n')[0]].filter(Boolean).join('\n');
  details.hidden = false;
  updateStatus('Đã đọc tab.');
}));

capture.addEventListener('click', () => void runDiagnostic(async (tab) => {
  const image = await chrome.tabs.captureVisibleTab(tab.windowId, { format: 'png' });
  if ((await webTab()).id !== tab.id) return;
  screenshot.src = image;
  screenshot.hidden = false;
  updateStatus('Đã chụp vùng đang hiển thị.');
}));

void initTab();

