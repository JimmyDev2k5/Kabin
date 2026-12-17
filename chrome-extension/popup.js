const find = (id) => document.getElementById(id);
const access = find('access');
const cursor = find('cursor');
const pagePrompt = find('page-prompt');
const prompt = find('prompt');
const read = find('read');
const preview = find('preview');
const send = find('send');
const feedback = find('feedback');
const connection = find('connection');

// A running Chrome can keep the old worker after an unpacked extension's
// files are upgraded in place. Only reload for this known protocol upgrade.
if (chrome.runtime.getManifest().version === '0.9.0') {
  const installed = await fetch(chrome.runtime.getURL('manifest.json'), { cache: 'no-store' })
    .then(response => response.json()).catch(() => null);
  if (installed?.version === '0.10.0') {
    connection.textContent = 'Đang cập nhật kết nối…';
    chrome.runtime.reload();
  }
}
const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
const url = !tab?.incognito && /^https?:\/\//.test(tab?.url ?? '') ? new URL(tab.url) : null;
const permission = url ? { origins: [`${url.protocol}//${url.hostname}/*`] } : null;

let granted = false;
let connected = false;
let busy = false;

function notice(message = '', error = false) {
  feedback.textContent = message;
  feedback.toggleAttribute('data-error', error);
  feedback.hidden = !message;
}

function render() {
  access.hidden = !permission;
  access.disabled = busy;
  access.toggleAttribute('data-granted', granted);
  access.querySelector('span').textContent = granted ? 'Thu hồi' : 'Cấp quyền';
  if (url) {
    access.setAttribute('aria-label', `${granted ? 'Thu hồi quyền của' : 'Cấp quyền cho'} ${url.host}`);
    find('scope').textContent = granted ? 'Đã cấp quyền truy cập' : 'Chỉ đọc tab hiện tại';
    prompt.placeholder = granted ? 'Bạn muốn Kabin làm gì trên trang này?' : 'Cấp quyền cho trang để gửi yêu cầu.';
  }
  read.disabled = !url || busy;
  pagePrompt.disabled = !granted || busy;
  find('page-prompt-hint').textContent = granted ? 'Giao việc từ góc dưới bên phải' : url ? 'Cấp quyền truy cập để bật' : 'Hiện trên trang đã cấp quyền';
  prompt.disabled = !url || busy;
  send.disabled = !granted || !prompt.value.trim() || busy;
  send.title = url && !granted ? 'Cấp quyền cho trang để gửi yêu cầu' : '';
  find('shortcut').hidden = !granted;
}

async function updateAccess() {
  granted = permission ? await chrome.permissions.contains(permission) : false;
  pagePrompt.checked = granted && Boolean((await call('popup_page_prompt_status', { tabId: tab.id, url: tab.url }).catch(() => null))?.enabled);
  render();
}

async function call(type, extra = {}) {
  const result = await chrome.runtime.sendMessage({ type, ...extra });
  if (result?.status !== 'ready') throw new Error(result?.message || 'Kabin chưa phản hồi. Mở lại popup và thử lại.');
  return result;
}

let checking;
let statusTimer;
function checkConnection() {
  if (!checking) {
    clearTimeout(statusTimer);
    checking = refreshStatus().finally(() => {
      checking = undefined;
      statusTimer = setTimeout(checkConnection, connected ? 5000 : 2000);
    });
  }
  return checking;
}

async function refreshStatus() {
  find('retry').disabled = true;
  find('retry').textContent = 'Đang thử…';
  try {
    await call('popup_status');
    connected = true;
  } catch {
    connected = false;
  }
  connection.textContent = connected ? 'Đã kết nối' : 'Chưa kết nối';
  connection.dataset.state = connected ? 'ready' : 'offline';
  find('offline').hidden = connected;
  find('retry').disabled = false;
  find('retry').textContent = 'Kết nối lại';
}

async function perform(work) {
  if (busy) return;
  busy = true;
  notice();
  render();
  try { await work(); }
  catch (error) { notice(error.message, true); }
  finally {
    busy = false;
    render();
  }
}

find('site').textContent = url?.host || 'Tab này chưa hỗ trợ Kabin';
if (url) find('site').title = url.host;
else {
  find('scope').textContent = 'Mở một trang web để bắt đầu.';
  prompt.placeholder = 'Chuyển sang trang web bạn muốn thao tác.';
}

find('retry').addEventListener('click', checkConnection);
find('shortcut').textContent = navigator.platform.startsWith('Mac') ? '⌘ Enter' : 'Ctrl Enter';
prompt.addEventListener('keydown', event => {
  if (event.key !== 'Enter' || event.isComposing || !(event.metaKey || event.ctrlKey)) return;
  event.preventDefault();
  if (!send.disabled) find('composer').requestSubmit(send);
});

preview.hidden = !url;
preview.addEventListener('click', async () => {
  preview.disabled = true;
  try {
    await call('popup_preview', { tabId: tab.id, url: tab.url });
    preview.textContent = 'Đang xem…';
    setTimeout(() => {
      preview.disabled = false;
      preview.textContent = 'Xem thử';
    }, 3500);
  } catch (error) {
    preview.disabled = false;
    notice(error.message, true);
  }
});

cursor.checked = (await chrome.storage.local.get({ showCursor: true })).showCursor;
cursor.disabled = false;
cursor.addEventListener('change', async () => {
  const showCursor = cursor.checked;
  try { await chrome.storage.local.set({ showCursor }); }
  catch {
    cursor.checked = !showCursor;
    notice('Kabin chưa lưu được cài đặt con trỏ.', true);
  }
});

access.addEventListener('click', () => void perform(async () => {
  const wasGranted = granted;
  // Chrome on macOS may dismiss the popup when the permission sheet opens.
  // Send the tab identity first, without awaiting and losing the user gesture.
  if (!wasGranted) void call('popup_grant_start', { tabId: tab.id, url: tab.url }).catch(() => {});
  const changed = await (wasGranted ? chrome.permissions.remove(permission) : chrome.permissions.request(permission));
  await updateAccess();
  if (!changed) {
    notice(wasGranted ? 'Quyền này đang do Chrome quản lý. Kiểm tra quyền website trong Chi tiết tiện ích.' :
      'Chrome chưa cấp quyền cho website này.', true);
  } else if (wasGranted) {
    notice('Đã thu hồi quyền lưu cho các lượt sau.');
  } else {
    await call('popup_page_prompt', { tabId: tab.id, url: tab.url, enabled: true });
    pagePrompt.checked = true;
    notice('Đã cấp quyền và hiện nút Kabin trên trang.');
  }
}));

pagePrompt.addEventListener('change', () => {
  const enabled = pagePrompt.checked;
  void perform(async () => {
    try { await call('popup_page_prompt', { tabId: tab.id, url: tab.url, enabled }); }
    catch (error) {
      pagePrompt.checked = !enabled;
      throw error;
    }
  });
});

read.addEventListener('click', () => void perform(async () => {
  const result = await call('popup_read', { tabId: tab.id, url: tab.url });
  find('reading-title').textContent = result.page.title || 'Nội dung trang';
  find('reading-title').title = result.page.title || '';
  find('reading-text').textContent = result.page.text || 'Chưa có văn bản hiển thị trong vùng này.';
  find('reading').hidden = false;
  find('reading-text').scrollTop = 0;
  find('dismiss').focus({ preventScroll: true });
}));

find('dismiss').addEventListener('click', () => {
  find('reading').hidden = true;
  read.focus();
});

find('composer').addEventListener('submit', (event) => {
  event.preventDefault();
  const goal = prompt.value.trim();
  if (!goal) return;
  void perform(async () => {
    if (!granted) throw new Error('Bấm Cấp quyền để Kabin thực hiện yêu cầu trên website này.');
    notice('Đang gửi yêu cầu đến Chat Kabin…');
    if (!connected) await checkConnection();
    if (!connected) throw new Error('Mở Kabin Desktop rồi gửi lại yêu cầu.');
    await call('popup_prompt', { tabId: tab.id, url: tab.url, prompt: goal });
    prompt.value = '';
    notice('Đã gửi. Xem tiến độ và kết quả trong Chat Kabin.');
  });
});

prompt.addEventListener('input', () => { notice(); render(); });
chrome.permissions.onAdded.addListener(() => void updateAccess());
chrome.permissions.onRemoved.addListener(() => void updateAccess());
await updateAccess();
void checkConnection();
window.addEventListener('focus', () => void checkConnection());
