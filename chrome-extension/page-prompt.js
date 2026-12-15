(() => {
  if (globalThis.kabinPagePrompt) return;

  const icon = (path, size = 20) => `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="${path}"/></svg>`;
  const promptIcon = `<img src="${chrome.runtime.getURL('icons/kabin-128.png')}" alt="" width="24" height="24">`;
  const host = document.createElement('div');
  host.dataset.kabinPrompt = '';
  host.style.cssText = 'all:initial!important;position:fixed!important;z-index:2147483645!important;right:20px!important;bottom:20px!important;';
  const shadow = host.attachShadow({ mode: 'closed' });
  shadow.innerHTML = `
    <style>
      :host { color-scheme: light; }
      * { box-sizing: border-box; }
      [hidden] { display: none !important; }
      button, textarea { font: inherit; }
      button { cursor: pointer; border: 0; }
      button:disabled { cursor: default; opacity: .6; }
      :focus-visible { outline: 2px solid #43876e; outline-offset: 3px; }
      #launch {
        display: grid; place-items: center; width: 49px; height: 49px; margin-left: auto;
        padding: 0; border: 1px solid #d9d3ff; border-radius: 17px; background: #fff;
        box-shadow: 0 5px 18px #31217338; transition: background .16s, transform .16s;
      }
      #launch img { width: 36px; height: 36px; }
      #launch:hover { background: #f6f3ff; transform: translateY(-2px); }
      #launch[aria-expanded="true"] { background: #ede8ff; }
      form {
        width: min(335px, calc(100vw - 40px)); margin: 0 0 10px; display: grid; gap: 10px;
        padding: 13px; background: #f9fcf5; color: #142d24; border: 1px solid #a5c7b5;
        border-radius: 17px; box-shadow: 0 8px 25px #142d2445; font: 14px/1.4 "Segoe UI", system-ui, sans-serif;
        animation: appear .17s ease-out both;
      }
      @keyframes appear { from { opacity: .4; transform: translateY(5px); } }
      header { display: flex; align-items: center; gap: 8px; color: #174e3e; }
      label { flex: 1; font-weight: 700; }
      #close { display: grid; place-items: center; min-width: 30px; min-height: 30px; border-radius: 8px; color: #174e3e; background: #e4f0e7; }
      textarea { width: 100%; min-height: 84px; max-height: 160px; resize: vertical; padding: 9px 10px; background: white; color: #142d24; border: 1px solid #b4cbbb; border-radius: 10px; }
      #submit { display: flex; align-items: center; gap: 6px; justify-content: center; min-height: 42px; border-radius: 10px; background: #175641; color: white; font-weight: 650; }
      #submit:hover:not(:disabled) { background: #103d2f; }
      p { margin: 0; font-size: 12px; color: #285645; }
      p[data-error] { color: #9b2537; }
      @media (prefers-reduced-motion: reduce) { *, *::before { animation: none !important; transition: none !important; } }
    </style>
    <form id="prompt-form" hidden>
      <header>${promptIcon}<label for="prompt">Giao việc cho Kabin trên tab này</label><button id="close" type="button" aria-label="Đóng ô prompt">${icon('m6 6 12 12M18 6 6 18', 16)}</button></header>
      <textarea id="prompt" rows="3" maxlength="2400" placeholder="Ví dụ tìm video học tiếng Anh" spellcheck="false"></textarea>
      <button id="submit" type="submit" disabled>${icon('M12 19V5m-6 6 6-6 6 6', 17)}Gửi vào Chat</button>
      <p id="status" role="status" hidden></p>
    </form>
    <button id="launch" type="button" aria-label="Mở ô prompt Kabin" title="Giao việc cho Kabin" aria-expanded="false" aria-controls="prompt-form">${promptIcon}</button>`;

  const form = shadow.getElementById('prompt-form');
  const launch = shadow.getElementById('launch');
  const input = shadow.getElementById('prompt');
  const submit = shadow.getElementById('submit');
  const status = shadow.getElementById('status');
  let sending = false;

  function toggle(open, focus = true) {
    form.hidden = !open;
    launch.setAttribute('aria-expanded', String(open));
    launch.setAttribute('aria-label', open ? 'Đóng ô prompt Kabin' : 'Mở ô prompt Kabin');
    if (focus) (open ? input : launch).focus();
  }

  function notice(message, error = false) {
    status.textContent = message;
    status.hidden = !message;
    status.toggleAttribute('data-error', error);
  }

  function refresh() {
    submit.disabled = sending || !input.value.trim();
    input.readOnly = sending;
  }

  launch.addEventListener('click', (event) => { if (event.isTrusted) toggle(form.hidden); });
  shadow.getElementById('close').addEventListener('click', (event) => { if (event.isTrusted) toggle(false); });
  form.addEventListener('keydown', (event) => {
    event.stopPropagation();
    if (event.key === 'Escape') {
      event.preventDefault();
      toggle(false);
    } else if (event.isTrusted && event.key === 'Enter' && (event.ctrlKey || event.metaKey) && !submit.disabled) {
      event.preventDefault();
      form.requestSubmit(submit);
    }
  });
  input.addEventListener('input', refresh);
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!event.isTrusted || sending || !input.value.trim()) return;
    sending = true;
    refresh();
    notice('Đang gửi đến Chat Kabin…');
    try {
      const result = await chrome.runtime.sendMessage({ type: 'page_prompt_send', prompt: input.value.trim() });
      if (result?.status !== 'ready') throw new Error(result?.message || 'Mở Kabin Desktop rồi gửi lại.');
      input.value = '';
      // Keep the website controls clear so the cursor can reach the next target.
      toggle(false, false);
      notice('Đã gửi. Xem tiến độ và kết quả trong Chat Kabin.');
    } catch (error) {
      notice(error.message, true);
    } finally {
      sending = false;
      refresh();
    }
  });

  chrome.runtime.onMessage.addListener((message, sender) => {
    if (sender.id === chrome.runtime.id && message?.type === 'page_prompt_hide') host.remove();
  });
  globalThis.kabinPagePrompt = () => {
    if (!host.isConnected) document.documentElement.append(host);
  };
})();
