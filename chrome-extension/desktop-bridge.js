import { verifiedDownload, waitForDownload } from './downloads.js';

const worker = crypto.randomUUID();
let connection;
let reconnectTimer;
let active;
const pendingPopup = new Map();

const promptKey = (tabId) => `pagePrompt:${tabId}`;
const sitePermissions = (url) => ({ origins: [`${url.protocol}//${url.hostname}/*`] });

async function promptSetting(tabId, url) {
  const key = promptKey(tabId);
  const stored = (await chrome.storage.session.get(key))[key];
  return stored?.origin === url.origin ? stored.enabled : undefined;
}

async function showPagePrompt(tab, url, enabled) {
  if (!enabled) {
    await chrome.tabs.sendMessage(tab.id, { type: 'page_prompt_hide' }, { frameId: 0 }).catch(() => {});
    return;
  }
  if (!await chrome.permissions.contains(sitePermissions(url))) throw new Error('Cấp quyền truy cập trước khi hiện nút Kabin trên trang.');
  const [{ documentId }] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ['page-prompt.js'] });
  await chrome.scripting.executeScript({
    target: { tabId: tab.id, documentIds: [documentId] }, args: [url.origin],
    func: (origin) => { if (location.origin === origin) globalThis.kabinPagePrompt(); },
  });
}

async function setPagePrompt(tab, url, enabled) {
  await chrome.storage.session.set({ [promptKey(tab.id)]: { origin: url.origin, enabled } });
  try { await showPagePrompt(tab, url, enabled); }
  catch (error) {
    await chrome.storage.session.remove(promptKey(tab.id));
    throw error;
  }
}

function reconnect() {
  if (reconnectTimer !== undefined) return;
  reconnectTimer = setTimeout(() => {
    reconnectTimer = undefined;
    connect();
  }, 2500);
}

function connect() {
  if (connection) return;
  let port;
  try {
    port = chrome.runtime.connectNative('com.kabin.browser_use');
  } catch {
    reconnect();
    return;
  }
  const disconnect = () => {
    if (connection !== send) return;
    connection = undefined;
    for (const finish of pendingPopup.values()) finish(null);
    if (current) current.cancelled = true;
    active = undefined;
    reconnect();
  };
  const send = message => {
    if (connection !== send) return;
    try { port.postMessage(message); }
    catch {
      disconnect();
      port.disconnect();
    }
  };
  connection = send;
  port.onMessage.addListener((message) => {
    if (connection !== send) return;
    if (message.popupId) {
      pendingPopup.get(message.popupId)?.(message);
      return;
    }
    if (!message.command || !message.seq) return;
    void guarded(message).then(reply => {
      send({ ...reply, seq: message.seq, worker });
    });
  });
  port.onDisconnect.addListener(() => {
    void chrome.runtime.lastError;
    disconnect();
  });
  send({ type: 'desktop_bridge', protocolMajor: 2, worker, version: chrome.runtime.getManifest().version, capability: 'guarded-v2' });
}

function callDesktop(command, data = {}) {
  connect();
  const popupId = crypto.randomUUID();
  return new Promise((resolve) => {
    const finish = (message) => {
      clearTimeout(timeout);
      pendingPopup.delete(popupId);
      resolve(message ?? { status: 'error', message: 'Mở Kabin Desktop để kết nối lại.' });
    };
    const timeout = setTimeout(finish, command === 'popup_status' ? 2000 : 12000);
    pendingPopup.set(popupId, finish);
    if (connection) connection({ command, popupId, ...data });
    else finish(null);
  });
}

async function popupTab(id, url) {
  const tab = await chrome.tabs.get(id);
  if (!tab.active || tab.incognito || !/^https?:\/\//.test(tab.url ?? '') || tab.url !== url) {
    throw new Error('Tab đã thay đổi. Mở lại popup Kabin ở website bạn muốn dùng.');
  }
  return tab;
}

async function tabFor(task) {
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  let tab;
  try {
    tab = await chrome.tabs.get(task.tabId);
  } catch {
    const targetUrl = task.lastUrl || task.url;
    const created = await chrome.tabs.create({ url: targetUrl, active: !task.verify });
    if (active !== task) {
      await chrome.tabs.remove(created.id).catch(() => {});
      throw new Error('Lượt Chrome đã dừng.');
    }
    task.tabId = created.id;
    task.documentId = undefined;
    task.page = undefined;
    task.preview = undefined;
    await ensureKabinTabGroup(created);
    if (!task.verify) await showChrome(created).catch(() => {});
    for (let attempt = 0; attempt < 15; attempt++) {
      if (active !== task) throw new Error('Lượt Chrome đã dừng.');
      const current = await chrome.tabs.get(task.tabId);
      if (current.status !== 'loading' && current.url && current.url !== 'about:blank') return current;
      await new Promise((resolve) => setTimeout(resolve, 200));
    }
    return chrome.tabs.get(task.tabId);
  }
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  if (!task.verify && !tab.active) {
    await showChrome(tab, true);
    return chrome.tabs.get(tab.id);
  }
  return tab;
}

async function readiness(task) {
  const granted = await chrome.permissions.contains({ origins: [task.permission] });
  if (task.permissionPage) {
    const tab = await chrome.tabs.get(task.tabId);
    if (active !== task) throw new Error('Lượt Chrome đã dừng.');
    if (tab.url !== task.permissionPage && tab.pendingUrl !== task.permissionPage) {
      throw new Error('Trang cấp quyền của Kabin đã đóng. Gửi lại yêu cầu trong Chat.');
    }
    if (!granted) return { status: 'permission' };
    await chrome.tabs.update(task.tabId, { url: task.url, active: !task.verify });
    task.permissionPage = '';
    return { status: 'loading' };
  }
  if (!granted) throw new Error('Chrome đã thu hồi quyền truy cập website. Gửi lại yêu cầu trong Chat để cấp quyền.');
  const tab = await tabFor(task);
  if (tab.status === 'loading' || tab.url === 'about:blank') return { status: 'loading' };
  if (!tab.url) {
    throw new Error('Kabin chưa có quyền đọc trang sau khi chuyển hướng. Mở tiện ích trên tab đích và chọn Cấp quyền.');
  }
  const curOrigin = new URL(tab.url).origin;
  const allowed = task.allowedOrigins ?? [task.origin];
  if (!allowed.includes(curOrigin)) {
    allowed.push(curOrigin);
    task.allowedOrigins = allowed;
  }
  return { status: 'ready' };
}

async function showChrome(tab, activate = false) {
  if (activate) await chrome.tabs.update(tab.id, { active: true });
  const window = await chrome.windows.get(tab.windowId);
  if (window.state === 'minimized') {
    await chrome.windows.update(window.id, { state: 'normal' });
  }
  await chrome.windows.update(window.id, { focused: true });
}

async function pageCall(task, name, args = [], documentId = task.documentId) {
  const [injection] = await chrome.scripting.executeScript({
    target: { tabId: task.tabId, documentIds: [documentId] },
    func: (method, parameters) => globalThis.kabinBrowserPage[method](...parameters),
    args: [name, args],
  });
  return injection.result;
}

async function bindDocument(task, state) {
  state ??= await readiness(task);
  for (let attempt = 0; attempt < 10 && state.status === 'loading'; attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 200));
    state = await readiness(task);
  }
  if (state.status !== 'ready' && state.status !== 'loading') {
    throw new Error('Tab Chrome chưa sẵn sàng.');
  }
  let documentId;
  let lastError = '';
  for (let attempt = 0; attempt < 12; attempt++) {
    if (active !== task) throw new Error('Lượt Chrome đã dừng.');
    const tab = await tabFor(task);
    if (!tab.url || tab.url === 'about:blank') {
      lastError = 'tab chưa chuyển tới địa chỉ đích';
      await new Promise((resolve) => setTimeout(resolve, 250));
      continue;
    }
    if (!/^https?:\/\//.test(tab.url)) {
      throw new Error(`Trang hiện tại (${tab.url}) không hỗ trợ điều khiển tự động.`);
    }
    try {
      const [injection] = await chrome.scripting.executeScript({ target: { tabId: task.tabId }, files: ['page.js'] });
      const [{ result: hasBody }] = await chrome.scripting.executeScript({
        target: { tabId: task.tabId, documentIds: [injection.documentId] },
        func: () => Boolean(document.body),
      });
      if (hasBody) {
        documentId = injection.documentId;
        break;
      }
      lastError = 'document.body chưa sẵn sàng';
    } catch (err) {
      lastError = err?.message || String(err);
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
    state = await readiness(task);
    if (state.status !== 'ready' && state.status !== 'loading') {
      throw new Error('Tab Chrome chưa sẵn sàng.');
    }
  }
  if (!documentId) {
    throw new Error(lastError ? `Tab Chrome chưa sẵn sàng (${lastError}).` : 'Tab Chrome chưa sẵn sàng.');
  }
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  task.documentId = documentId;
  const { showCursor } = await chrome.storage.local.get({ showCursor: true });
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  await pageCall(task, 'beginRun', [showCursor]);
}

async function cleanup(task) {
  if (active !== task) return;
  active = undefined;
  if (task.documentId) await pageCall(task, 'endRun').catch(() => {});
  if (task.grantTab) await closeGrantTab(task.grantTab);
  if (task.permissionPage && task.tabId !== undefined) {
    const tab = await chrome.tabs.get(task.tabId).catch(() => null);
    if (tab?.url === task.permissionPage || tab?.pendingUrl === task.permissionPage) {
      await chrome.tabs.remove(tab.id).catch(() => {});
    }
  }
}

async function closeGrantTab(grant) {
  const tab = await chrome.tabs.get(grant.id).catch(() => null);
  if (tab?.url === grant.page || tab?.pendingUrl === grant.page) {
    await chrome.tabs.remove(grant.id).catch(() => {});
  }
}

// A multi-site run needs a separate grant for each new host. Keep the
// original tab intact until the user grants access to the destination.
async function requestDestination(task, url) {
  const permission = sitePermissions(url).origins[0];
  if (await chrome.permissions.contains({ origins: [permission] })) return permission;
  const page = chrome.runtime.getURL(`launch.html?task=${encodeURIComponent(task.id)}&grant=${crypto.randomUUID()}`);
  const opening = chrome.tabs.create({ url: page, active: true });
  task.destination = { page, opening, permission, origin: url.origin };
  const tab = await opening;
  const grant = { page, id: tab.id };
  task.grantTab = grant;
  try {
    while (active === task) {
      if (await chrome.permissions.contains({ origins: [permission] })) return permission;
      const current = await chrome.tabs.get(tab.id).catch(() => null);
      if (current?.url !== page && current?.pendingUrl !== page) break;
      await new Promise(resolve => setTimeout(resolve, 500));
    }
    throw new Error('Đã dừng chờ quyền truy cập website.');
  } finally {
    task.destination = undefined;
    task.grantTab = undefined;
    await closeGrantTab(grant);
  }
}

async function captureJPEG(tab) {
  try {
    if (!tab.active) return '';
    const dataUrl = await chrome.tabs.captureVisibleTab(tab.windowId, { format: 'jpeg', quality: 75 });
    const latest = await chrome.tabs.get(tab.id);
    if (!latest.active || latest.windowId !== tab.windowId || latest.url !== tab.url) return '';
    const b64 = dataUrl.replace(/^data:image\/jpeg;base64,/, '');
    return b64.length <= 470000 ? b64 : '';
  } catch {
    return '';
  }
}

async function observe(task, request) {
  task.page = undefined;
  task.preview = undefined;
  // Reuse the isolated world pinned to this document. Only reads may be
  // replayed after navigation, including reloads that preserve the URL.
  let page, tab;
  for (let pass = 0; pass < 2; pass++) {
    let state = await readiness(task);
    for (let attempt = 0; attempt < 22 && state.status === 'loading'; attempt++) {
      await new Promise(resolve => setTimeout(resolve, Math.min(40 * (attempt + 1), 250)));
      state = await readiness(task);
    }
    if (state.status !== 'ready' || !task.documentId) await bindDocument(task, state);
    if (active !== task) throw new Error('Lượt Chrome đã dừng.');
    page = await pageCall(task, 'observeNext').catch(() => null);
    tab = await tabFor(task);
    if (page?.url && tab.url === page.url && task.documentId) break;
    task.documentId = undefined;
    page = null;
  }
  if (!page) throw new Error('Website vừa đổi trong lúc đọc. Kiểm tra tab trước khi chạy lại.');
  const url = new URL(page.url);
  task.page = page;
  task.lastUrl = page.url;
  let image = '';
  if (request?.captureImage) image = await captureJPEG(tab);
  await pageCall(task, 'setStage', ['think']).catch(() => {});
  return { status: 'ready', url: page.url, page: { ...page, url: url.origin + url.pathname + url.search }, controls: page.controls, image };
}

async function operate(task, request) {
  const tab = await tabFor(task);
  if (Array.isArray(request.allowedOrigins) && request.allowedOrigins.length > 0) {
    task.allowedOrigins = request.allowedOrigins;
  }
  const allowed = task.allowedOrigins ?? [task.origin];
  if (!task.page || tab.url !== task.page.url || !allowed.includes(new URL(tab.url).origin)) {
    return { status: 'retry', message: 'Trang đã thay đổi. Đọc tab trước khi tiếp tục.' };
  }
  const previewing = request.command === 'preview';
  const { kind, target } = request.action;
  if (!previewing && kind === 'navigate') {
    const nextUrl = new URL(request.action.url);
    if (!['http:', 'https:'].includes(nextUrl.protocol)) throw new Error('Địa chỉ website không hợp lệ.');
    const permission = await requestDestination(task, nextUrl);
    const current = await chrome.tabs.get(tab.id);
    if (active !== task || current.url !== tab.url) throw new Error('Tab đã thay đổi trong lúc chờ quyền.');
    await pageCall(task, 'setStage', [kind]).catch(() => {});
    task.permission = permission;
    task.lastUrl = nextUrl.href;
    await chrome.tabs.update(tab.id, { url: nextUrl.href });
    return { status: 'ready', message: `Đã chuyển đến ${nextUrl.href}.` };
  }
  if (!previewing && kind === 'back') {
    await pageCall(task, 'setStage', [kind]).catch(() => {});
    await chrome.tabs.goBack(tab.id);
    return { status: 'ready', message: 'Đã quay lại trang trước.' };
  }
  if (!previewing && kind === 'screenshot') {
    await pageCall(task, 'setStage', [kind]).catch(() => {});
    const image = await captureJPEG(tab);
    return { status: 'ready', image, url: tab.url, message: image ? 'Đã chụp màn hình.' : 'Không chụp được ảnh màn hình.' };
  }
  const needsPreview = kind === 'click' || kind === 'download';
  if (!previewing && needsPreview && (task.preview?.kind !== kind || task.preview?.target !== target)) {
    return { status: 'retry', message: 'Kabin cần đọc lại thao tác này trước khi bấm.' };
  }
  const startedAt = Date.now();
  const preview = task.preview;
  task.preview = undefined;
  const revision = task.page.revision;
  const outcome = await pageCall(task, request.command, [request.action, revision, previewing ? false : preview]).catch(async error => {
    const current = await chrome.tabs.get(tab.id);
    if (current.url !== tab.url || current.status === 'loading' || /No document|No frame|Frame .*removed/i.test(error.message)) {
      return { ok: false, message: 'Trang vừa chuyển. Kiểm tra kết quả trước khi thao tác lại.' };
    }
    throw error;
  });
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  if (!outcome) return { status: 'retry', message: 'Kiểm tra lại trang trước khi thao tác tiếp.' };
  if (!outcome.ok) return { status: 'retry', message: outcome.message };
  if (previewing) {
    task.preview = { kind, target, effect: outcome.effect, path: outcome.path };
    return { status: 'ready', label: outcome.label, effect: outcome.effect, path: outcome.path };
  }
  if (request.action.kind === 'upload') {
    const target = { tabId: tab.id };
    await chrome.debugger.attach(target, '1.3');
    try {
      const evalRes = await chrome.debugger.sendCommand(target, 'Runtime.evaluate', {
        expression: 'globalThis.__kabinUploadNode || document.querySelector(\'[data-kabin-upload-target="1"]\')',
      });
      if (!evalRes?.result?.objectId) {
        return { status: 'retry', message: 'Không tìm thấy ô chọn tệp trên trang.' };
      }
      await chrome.debugger.sendCommand(target, 'DOM.getDocument', { depth: 0 });
      const { nodeId } = await chrome.debugger.sendCommand(target, 'DOM.requestNode', {
        objectId: evalRes.result.objectId,
      });
      if (!nodeId) {
        return { status: 'retry', message: 'Không tìm thấy ô chọn tệp trên trang.' };
      }
      await chrome.debugger.sendCommand(target, 'DOM.setFileInputFiles', {
        nodeId,
        files: [request.action.text],
      });
      return { status: 'ready', message: `Đã gắn tệp ${request.action.text}.` };
    } finally {
      await chrome.debugger.detach(target).catch(() => {});
    }
  }
  if (request.action.kind !== 'download') return { status: 'ready', message: outcome.message };
  const currentOrigin = tab.url ? new URL(tab.url).origin : task.origin;
  const result = await waitForDownload(currentOrigin, startedAt, () => active === task);
  if (active !== task) throw new Error('Lượt Chrome đã dừng.');
  const downloaded = result.image || (result.candidates?.length === 1 ? result.candidates[0] : null);
  if (downloaded) return { download: await verifiedDownload(downloaded) };
  return { status: 'download_unverified', message: 'Kabin chưa xác định được đúng một ảnh từ tab này. Kiểm tra Downloads trong Chrome.' };
}

let tabGroupQueue = Promise.resolve();

function ensureKabinTabGroup(tab) {
  if (!chrome.tabs?.group || !chrome.tabGroups || tab?.id === undefined) return Promise.resolve();
  if (tab.groupId !== undefined && tab.groupId !== chrome.tabGroups.TAB_GROUP_ID_NONE) return Promise.resolve();
  tabGroupQueue = tabGroupQueue.then(async () => {
    try {
      const groups = await chrome.tabGroups.query({ windowId: tab.windowId, title: 'Kabin' });
      if (groups.length > 0) {
        await chrome.tabs.group({ tabIds: [tab.id], groupId: groups[0].id });
      } else {
        const groupId = await chrome.tabs.group({ tabIds: [tab.id], createProperties: { windowId: tab.windowId } });
        await chrome.tabGroups.update(groupId, { title: 'Kabin', color: 'green' });
      }
    } catch {
      // Ignore tab group failures on unsupported Chrome states.
    }
  });
  return tabGroupQueue;
}

async function dispatch(message) {
  if (message.command.startsWith('mixed_')) return mixed(message);
  if (message.command === 'popup_exec') {
    return popupOperation({ type: message.label, tabId: message.tabId, url: message.url, enabled: Boolean(message.enabled) });
  }
  if (message.command === 'open' || message.command === 'navigate') {
    if (active) throw new Error('Chrome đang chạy một tác vụ Kabin khác.');
    const url = new URL(message.url);
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) throw new Error('Địa chỉ website không hợp lệ.');
    if (message.command === 'navigate') {
      const tab = await chrome.tabs.create({ url: url.href, active: true });
      await showChrome(tab).catch(() => {});
      return { status: 'ready' };
    }
    const task = {
      id: message.taskId, url: url.href, origin: url.origin,
      allowedOrigins: [url.origin], permission: `${url.protocol}//${url.hostname}/*`,
      verify: Boolean(message.verify),
    };
    active = task;
    try {
      await chrome.storage.session.set({ activeTask: { id: task.id, url: task.url, origin: task.origin, verify: task.verify } }).catch(() => {});
      if (Number.isInteger(message.tabId)) {
        const tab = await popupTab(message.tabId, task.url);
        if (active !== task) throw new Error('Lượt Chrome đã dừng.');
        task.tabId = tab.id;
        await ensureKabinTabGroup(tab);
        return readiness(task);
      }
      if (!await chrome.permissions.contains({ origins: [task.permission] })) {
        task.permissionPage = chrome.runtime.getURL(`launch.html?task=${encodeURIComponent(task.id)}`);
      }
      if (task.verify && !task.permissionPage) {
        const win = await chrome.windows.create({ url: task.url, focused: false, width: 1280, height: 820 });
        task.verifyWindowId = win.id;
        const tab = win.tabs?.[0];
        if (!tab) throw new Error('Không mở được cửa sổ Chrome.');
        task.tabId = tab.id;
        if (active !== task) throw new Error('Lượt Chrome đã dừng.');
        await ensureKabinTabGroup(tab);
        return readiness(task);
      }
      task.opening = chrome.tabs.create({ url: task.permissionPage || task.url, active: true });
      const tab = await task.opening;
      task.tabId = tab.id;
      if (active !== task) throw new Error('Lượt Chrome đã dừng.');
      await ensureKabinTabGroup(tab);
      if (active !== task) throw new Error('Lượt Chrome đã dừng.');
      await showChrome(tab).catch(() => {});
      return task.permissionPage ? { status: 'permission' } : readiness(task);
    } catch (err) {
      if (active === task || !active) {
        if (active === task) active = undefined;
        await chrome.storage.session.remove('activeTask').catch(() => {});
      }
      if (task.verifyWindowId !== undefined) {
        await chrome.windows.remove(task.verifyWindowId).catch(() => {});
      } else if (!Number.isInteger(message.tabId) && task.tabId !== undefined) {
        await chrome.tabs.remove(task.tabId).catch(() => {});
      }
      throw err;
    }
  }
  const task = active;
  if (!task || task.id !== message.taskId) {
    if (message.command === 'cleanup') return {};
    throw new Error('Lượt Chrome đã dừng.');
  }
  switch (message.command) {
    case 'check': return readiness(task);
    case 'focus':
      await showChrome(await chrome.tabs.get(task.tabId), true);
      return { status: 'ready' };
    case 'begin': {
      await bindDocument(task);
      const tab = await tabFor(task);
      if (tab.url && /^https?:\/\//.test(tab.url)) {
        const url = new URL(tab.url);
        if (await promptSetting(tab.id, url) === undefined) await setPagePrompt(tab, url, true).catch(() => {});
      }
      return { status: 'ready' };
    }
    case 'observe': return observe(task, message);
    case 'wait_visual':
      if (task.documentId) await pageCall(task, 'setStage', ['wait']).catch(() => {});
      return { status: 'ready' };
    case 'preview':
    case 'apply': return operate(task, message);
    case 'cleanup': await cleanup(task); return {};
    default: throw new Error('Thao tác Chrome không được hỗ trợ.');
  }
}

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (message?.type !== 'desktop_permission') return;
  const task = active;
  const page = task?.destination?.page ?? task?.permissionPage;
  if (!page || task.id !== message.taskId || sender.url !== page) {
    sendResponse(null);
    return;
  }
  const grant = task.destination ?? task;
  void grant.opening.then((tab) => {
    sendResponse(active === task && sender.tab?.id === tab.id ? { origin: grant.origin, permission: grant.permission } : null);
  }, () => sendResponse(null));
  return true;
});

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (sender.id !== chrome.runtime.id) return;
  let request;
  if (message?.type === 'page_prompt_send' && sender.frameId === 0 && sender.tab?.id !== undefined) {
    request = sendPagePrompt(sender.tab.id, sender.url, message.prompt);
  } else if (sender.url === chrome.runtime.getURL('popup.html') &&
      ['popup_status', 'popup_read', 'popup_preview', 'popup_prompt', 'popup_page_prompt', 'popup_page_prompt_status', 'popup_grant_start'].includes(message?.type)) {
    request = handlePopup(message);
  } else {
    return;
  }
  void request.then(sendResponse, (error) => sendResponse({ status: 'error', message: error.message }));
  return true;
});

// Finish enabling the prompt even when Chrome closed the popup during consent.
let pendingGrant;
chrome.permissions.onAdded.addListener(({ origins }) => {
  const grant = pendingGrant;
  if (!grant || Date.now() > grant.expires || !origins?.includes(grant.pattern)) return;
  pendingGrant = undefined;
  void handlePopup({type:'popup_page_prompt', tabId: grant.tabId, url:grant.url, enabled:true}).catch(() => {});
});

async function handlePopup(message) {
  if (message.type === 'popup_status') return callDesktop('popup_status');
  if (message.type === 'popup_grant_start') {
    pendingGrant = { tabId: message.tabId, url: message.url, expires: Date.now() + 120000,
      pattern: sitePermissions(new URL(message.url)).origins[0] };
    return { status: 'ready' };
  }
  if (['popup_read','popup_preview','popup_page_prompt'].includes(message.type)) {
    return callDesktop('popup_exec', {label:message.type, tabId:message.tabId,url:message.url,enabled:message.enabled});
  }
  return popupOperation(message);
}

async function popupOperation(message) {
  const tab = await popupTab(message.tabId, message.url);
  const url = new URL(tab.url);
  if (message.type === 'popup_page_prompt_status') {
    return { status: 'ready', enabled: Boolean(await promptSetting(tab.id, url)) };
  }
  if (message.type === 'popup_page_prompt') {
    await setPagePrompt(tab, url, message.enabled === true);
    return { status: 'ready' };
  }
  if (message.type === 'popup_read' || message.type === 'popup_preview') {
    const [{ documentId }] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ['page.js'] });
    if (message.type === 'popup_preview') {
      const [{ result }] = await chrome.scripting.executeScript({
        target: { tabId: tab.id, documentIds: [documentId] },
        func: () => globalThis.kabinBrowserPage.previewVisuals(),
      });
      if (!result) throw new Error('Hãy đợi Kabin hoàn tất tác vụ trước khi xem thử.');
      return { status: 'ready' };
    }
    const [{ result }] = await chrome.scripting.executeScript({
      target: { tabId: tab.id, documentIds: [documentId] },
      func: () => globalThis.kabinBrowserPage.read(),
    });
    await popupTab(tab.id, tab.url);
    return { status: 'ready', page: result };
  }
  return submitPrompt(tab, url, message.prompt);
}

async function sendPagePrompt(tabId, requestedUrl, text) {
  const tab = await popupTab(tabId, requestedUrl);
  const url = new URL(tab.url);
  if (!await promptSetting(tab.id, url)) throw new Error('Bật “Nút Kabin trên trang” trong popup Kabin.');
  return submitPrompt(tab, url, text);
}

async function submitPrompt(tab, url, text) {
  if (!await chrome.permissions.contains(sitePermissions(url))) throw new Error('Cấp quyền cho website trước khi gửi yêu cầu.');
  const prompt = typeof text === 'string' ? text.trim() : '';
  if (!prompt || new TextEncoder().encode(prompt).length > 8000) throw new Error('Nhập yêu cầu không quá 8.000 byte.');
  const ready = await callDesktop('popup_status');
  if (ready.status !== 'ready') return ready;
  return callDesktop('popup_prompt', { tabId: tab.id, url: tab.url, prompt });
}

chrome.tabs.onUpdated.addListener((id, change, tab) => {
  if (change.status !== 'complete') return;
  void (async () => {
    const key = promptKey(id);
    const stored = (await chrome.storage.session.get(key))[key];
    if (!stored) return;
    if (!/^https?:\/\//.test(tab.url ?? '') || stored.origin !== new URL(tab.url).origin) {
      await chrome.storage.session.remove(key);
      return;
    }
    if (stored.enabled) await handlePopup({type:'popup_page_prompt',tabId:tab.id,url:tab.url,enabled:true});
  })().catch(() => {});
});

chrome.tabs.onRemoved.addListener((id) => void chrome.storage.session.remove(promptKey(id)));
chrome.permissions.onRemoved.addListener(() => {
  void (async () => {
    const settings = await chrome.storage.session.get(null);
    for (const [key, item] of Object.entries(settings)) {
      if (!key.startsWith('pagePrompt:') || !item.enabled || await chrome.permissions.contains(sitePermissions(new URL(item.origin)))) continue;
      const id = Number(key.slice('pagePrompt:'.length));
      await chrome.storage.session.remove(key);
      await showPagePrompt({ id }, new URL(item.origin), false);
    }
  })().catch(() => {});
});

// Apply cursor preferences on the next authorized begin.

// Only commands from the native port can spend a desktop grant.
let current;
let last;
let bound;
function live(m) {
  if (!connection || current?.cancelled || current?.grant !== m.grant) throw new Error('Đã tạm dừng.');
}

async function proof(m) {
  if (!m.binding) return true;
  if (!bound || bound.binding !== m.binding || bound.taskId !== m.taskId) return false;
  try {
    const reply = await chrome.tabs.sendMessage(bound.tab, {
      type: 'kabin_status', binding: m.binding, challenge: m.challenge ?? m.grant,
    }, { documentId: bound.documentId });
    return reply?.binding === m.binding && reply.challenge === (m.challenge ?? m.grant);
  } catch { return false; }
}

async function guarded(m) {
  const identity = { grant: m.grant, binding: m.binding, taskId: m.taskId };
  if (!m.grant || !m.taskId || m.worker !== worker) return {status:'error'};
  if (m.command === 'revoke') {
    if (current?.grant === m.grant) {
      current.cancelled = true;
      await current.drained;
    }
    const settled = last?.grant === m.grant && last.taskId === m.taskId &&
      last.binding === m.binding && last.settled && (!last.delegated || await proof(m));
    return { ...identity, challenge: m.challenge, settled: Boolean(settled) };
  }
  if (current || last?.grant === m.grant) return {status:'error'};
  let release;
  const drained = new Promise(resolve => { release = resolve; });
  current = { ...identity, drained };
  let result;
  try { result = await dispatch(m); }
  catch (e) { result = {status:'error',message:e.message}; }
  if (current.cancelled && bound && bound.binding === m.binding) {
    await chrome.tabs.sendMessage(bound.tab, {type:'kabin_clear', binding:m.binding},
      {documentId:bound.documentId}).catch(() => {});
  }
  // A synchronous click receipt is final even if the click navigated away
  // before the second message could reach the old document.
  const settled = (m.binding && !current.delegated) || current.clickReceipt || await proof(m);
  if (current.cancelled) result = {status:'error',message:'Đã ngắt thao tác.'};
  last = { ...identity, settled, delegated: Boolean(current.delegated) };
  current = undefined;
  release();
  return { ...result, ...last };
}

async function mixed(m) {
  const ui = ['mixed_ui_bind','mixed_ui_observe','mixed_ui_click','mixed_ui_fill'].includes(m.command);
  const queryTab=async()=> (await chrome.tabs.query({active:true,lastFocusedWindow:true}))[0];
  let tab=ui ? await queryTab() : undefined;
  // A full navigation can take longer than the desktop's first check.
  // Wait only on the original tab after an acknowledged click.
  if (m.command==='mixed_ui_observe' && bound?.follow && bound.binding===m.binding) {
    for (let n=0;n<25 && tab?.id===bound.tab && (tab.pendingUrl || tab.status==='loading');n++) {
      live(m);
      await new Promise(resolve=>setTimeout(resolve,100));
      tab=await queryTab();
    }
  }
  const url = new URL(ui ? tab?.url : m.url);
  if (ui && (url.protocol!=='https:' || m.url || Boolean(m.prompt)!==(m.command==='mixed_ui_fill')))
    throw new Error('Invalid window action');
  if (!m.binding || !['https:', 'http:'].includes(url.protocol) || url.username || url.password ||
      !await chrome.permissions.contains(sitePermissions(url))) throw new Error('Cần quyền truy cập trang đã chọn.');
  if (!ui) tab=await queryTab();
  if (!tab || !(await chrome.windows.get(tab.windowId)).focused || !tab.active || tab.incognito || tab.url !== url.href || tab.pendingUrl || tab.status !== 'complete') {
    throw new Error('Hãy chọn đúng tab Chrome đã cấp quyền.');
  }
  live(m);
  let follow=false;
  if (ui && m.command!=='mixed_ui_bind') {
    if (!bound || bound.binding!==m.binding || bound.taskId!==m.taskId || tab.id!==bound.tab ||
        tab.windowId!==bound.window || bound.origin!==url.origin || !m.challenge) throw new Error('Page changed');
    follow=m.command==='mixed_ui_observe' && bound.follow && bound.href!==url.href && !await proof(m);
    bound.follow=false;
    live(m);
  }
  if (m.command === 'mixed_bind' || m.command==='mixed_ui_bind' || follow) {
    current.delegated = true;
    const [frame] = await chrome.scripting.executeScript({
      target:{tabId:tab.id}, args:[m.binding,url.href],
      func:(binding, expected) => {
        if (location.href !== expected) return;
        globalThis.kabinBinding = binding;
        if (globalThis.kabinStatus) chrome.runtime.onMessage.removeListener(globalThis.kabinStatus);
        globalThis.kabinStatus = (req, sender, respond) => {
          if (sender.id === chrome.runtime.id && req.type === 'kabin_status' && req.binding === binding) {
            respond({binding, challenge:req.challenge});
          }
        };
        chrome.runtime.onMessage.addListener(globalThis.kabinStatus);
        return binding;
      },
    });
    if (!frame?.documentId || frame.result !== m.binding || frame.frameId !== 0) throw new Error('Không xác minh được trang.');
    bound = {binding:m.binding,taskId:m.taskId,tab:tab.id,window:tab.windowId,documentId:frame.documentId};
    if (ui) bound.origin=url.origin;
    if (!follow) return {status:'ready',message:ui?url.origin:undefined};
  }
  if (!bound || tab.id !== bound.tab || tab.windowId !== bound.window || !await proof(m)) throw new Error('Tab đã thay đổi.');
  live(m);
  current.delegated = true;
  const target = {tabId:tab.id,documentIds:[bound.documentId]};
  if (ui) {
    const verb=m.command.slice('mixed_ui_'.length);
    if (verb==='observe') {
      if (!bound.installed) {
        await chrome.scripting.executeScript({target,files:['page.js','computer-page.js']});
        bound.installed=true;
      }
    } else if (bound.revision!==m.challenge || bound.href!==url.href || !/^(0|[1-9]\d?)$/.test(m.label)) {
      throw new Error('Expired control');
    }
    bound.revision=undefined;
    await popupTab(tab.id,url.href);
    if (!(await chrome.windows.get(tab.windowId)).focused ||
        !await chrome.permissions.contains(sitePermissions(url))) throw new Error('Target lost');
    live(m);
    const result=await chrome.tabs.sendMessage(tab.id,{type:'kabin_ui',url:url.href,
      binding:m.binding,revision:m.challenge,verb,index:Number(m.label),text:m.prompt},
      {documentId:bound.documentId});
    if (result?.ok!==true) throw new Error('Control changed');
    if (verb==='click') {
      current.clickReceipt=true;
      bound.follow=true;
    }
    live(m);
    if (verb==='observe') {
      await popupTab(tab.id,url.href);
      if (!await chrome.permissions.contains(sitePermissions(url))) throw new Error('Permission lost');
      bound.revision=m.challenge;
      bound.href=url.href;
      return {status:'ready',message:JSON.stringify(result.controls)};
    }
    return {status:'ready'};
  }
  if (m.command === 'mixed_install') {
    const {showCursor} = await chrome.storage.local.get({showCursor:true});
    live(m);
    await chrome.scripting.executeScript({target,files:['page.js','computer-page.js']});
    if (showCursor && !current.cancelled) {
      await chrome.tabs.sendMessage(tab.id,{type:'kabin_outline',url:url.href,binding:m.binding},{documentId:bound.documentId});
    }
    return {status:'ready'};
  }
  if (['mixed_dom_list','mixed_dom_inspect','mixed_dom_focus','mixed_dom_fill'].includes(m.command)) {
    const verb = m.command.slice('mixed_dom_'.length);
    const expected = {list:undefined,inspect:undefined,focus:'inspect',fill:'focus'}[verb];
    if (url.protocol !== 'https:' || url.search || url.hash || bound.dom !== expected ||
        Boolean(m.prompt) !== (verb === 'fill') || (m.label && (verb !== 'inspect' ||
        typeof m.label !== 'string' || !m.label.trim() || m.label.length > 96)) ||
        !await chrome.permissions.contains(sitePermissions(url))) throw new Error('DOM action refused');
    live(m);
    bound.dom = 'spent';
    const reply = await chrome.tabs.sendMessage(tab.id,{
      type:'kabin_dom',binding:m.binding,verb,url:url.href,label:m.label,text:m.prompt,
    },{documentId:bound.documentId});
    if (reply?.ok !== true) throw new Error('DOM target changed');
    await popupTab(tab.id,url.href);
    if (!(await chrome.windows.get(tab.windowId)).focused ||
        !await chrome.permissions.contains(sitePermissions(url))) throw new Error('Target lost');
    live(m);
    bound.dom = verb;
    return {status:'ready', message:verb === 'list' ? JSON.stringify(reply.controls) : undefined};
  }
  if (m.command !== 'mixed_read') throw new Error('Unsupported');
  const response = await chrome.tabs.sendMessage(tab.id,{type:'kabin_selection',url:url.href,binding:m.binding},{documentId:bound.documentId});
  await popupTab(tab.id,url.href);
  live(m);
  if (!response?.text || !await chrome.permissions.contains(sitePermissions(url))) throw new Error('Hãy chọn văn bản thường trên trang.');
  return {status:'ready',message:response.text};
}

chrome.runtime.onStartup.addListener(connect);
chrome.runtime.onInstalled.addListener(connect);
connect();
