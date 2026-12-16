const grant = document.querySelector('#grant');
const status = document.querySelector('#status');
const site = document.querySelector('#permission-site');
const taskId = new URL(location.href).searchParams.get('task');

function showGrant(origin, permission, fromChat) {
  const host = new URL(origin).host;
  const name = host === 'gemini.google.com' ? 'Gemini' : host;
  site.hidden = false;
  site.textContent = host;
  status.textContent = fromChat
    ? `Kabin cần quyền đọc và thao tác trên ${name} để tiếp tục yêu cầu từ Chat. Chrome lưu quyền này cho những lượt sau.`
    : `Cấp quyền để Kabin thực hiện yêu cầu trên ${name} từ Chat.`;
  grant.textContent = `Cho phép truy cập ${name}`;
  grant.hidden = false;
  grant.addEventListener('click', async () => {
    grant.disabled = true;
    status.removeAttribute('data-error');
    try {
      if (await chrome.permissions.request({ origins: [permission] })) {
        grant.hidden = true;
        status.textContent = fromChat ? 'Đã cấp quyền. Kabin đang mở website…' : `Đã cấp quyền cho ${name}. Bạn có thể giao việc từ Chat Kabin.`;
      } else {
        status.textContent = 'Chrome đang chờ bạn cho phép truy cập. Bạn có thể thử lại.';
      }
    } catch {
      status.textContent = 'Chrome chưa cấp quyền cho website này. Bạn có thể thử lại.';
      status.dataset.error = '';
    } finally {
      grant.disabled = false;
    }
  });
}

if (taskId) {
  document.body.classList.replace('launcher', 'permission-page');
  const task = await chrome.runtime.sendMessage({ type: 'desktop_permission', taskId }).catch(() => null);
  if (task) {
    document.querySelector('h1').lastChild.textContent = 'Cấp quyền cho Kabin';
    showGrant(task.origin, task.permission, true);
  } else {
    status.textContent = 'Lượt Chrome đã kết thúc. Gửi yêu cầu mới từ Chat Kabin.';
  }
} else {
  status.textContent = 'Gửi yêu cầu trong Chat Kabin để mở website.';
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  if (/^https?:\/\//i.test(tab?.url ?? '')) {
    const url = new URL(tab.url);
    const permission = `${url.protocol}//${url.hostname}/*`;
    if (!await chrome.permissions.contains({ origins: [permission] })) showGrant(url.origin, permission, false);
    else status.textContent = `Gửi yêu cầu cho ${url.host} từ Chat Kabin.`;
  }
}
