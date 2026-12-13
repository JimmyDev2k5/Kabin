const find = (id) => document.getElementById(id);
const access = find('access');
const cursor = find('cursor');
const pagePrompt = find('page-prompt');
const prompt = find('prompt');
const read = find('read');
const send = find('send');
const feedback = find('feedback');
const connection = find('connection');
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
  access.querySelector('span').textContent = granted ? 'Thu hồi' : 'Cấp quyền';
  if (url) {
    access.setAttribute('aria-label', `${granted ? 'Thu hồi quyền của' : 'Cấp quyền cho'} ${url.host}`);
    find('scope').textContent = granted ? 'Đã cấp quyền cho website' : 'Quyền tạm cho tab hiện tại';
  }
  read.disabled = !url || busy;
  pagePrompt.disabled = !granted || busy;
  find('page-prompt-hint').textContent = granted ? 'Giao việc từ góc dưới của tab' : 'Cấp quyền website để bật';
  prompt.disabled = !url || busy;
  send.disabled = !url || !prompt.value.trim() || busy;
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

async function checkConnection() {
  try {
    await call('popup_status');
    connected = true;
  } catch {
    connected = false;
  }
  connection.lastChild.textContent = connected ? 'Đã kết nối' : 'Kabin Desktop chưa kết nối';
  connection.dataset.state = connected ? 'ready' : 'offline';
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

find('site').textContent = url?.host || 'Tab này không được hỗ trợ';
if (url) find('site').title = url.host;
else find('scope').textContent = 'Mở một website trong tab Chrome.';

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
    notice('Đã cấp quyền và hiện nút prompt trên trang.');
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
  find('reading-text').textContent = result.page.text || 'Chưa có văn bản hiển thị trong vùng này.';
  find('reading').hidden = false;
}));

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
