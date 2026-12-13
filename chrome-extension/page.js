(() => {
  if (globalThis.kabinBrowserPage) return;

  const selector = 'button, a[href], input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="button"], [role="link"], [role="textbox"], [role="searchbox"], [role="menuitem"]';
  const stages = {
    read: ['Đọc trang', '#155a49', ['M3 12a9 9 0 1 0 18 0 9 9 0 1 0-18 0', 'M3.6 9h16.8', 'M3.6 15h16.8', 'M11.5 3a17 17 0 0 0 0 18', 'M12.5 3a17 17 0 0 1 0 18']],
    think: ['Chọn bước tiếp theo', '#51417c', ['M12 3l1.9 5.8a2 2 0 0 0 1.3 1.3L21 12l-5.8 1.9a2 2 0 0 0-1.3 1.3L12 21l-1.9-5.8a2 2 0 0 0-1.3-1.3L3 12l5.8-1.9a2 2 0 0 0 1.3-1.3Z']],
    fill: ['Đang nhập', '#234e83', ['M5 4h1a3 3 0 0 1 3 3 3 3 0 0 1 3-3h1', 'M13 20h-1a3 3 0 0 1-3-3 3 3 0 0 1-3 3H5', 'M5 16H4a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h1', 'M13 8h7a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-7', 'M9 7v10']],
    click: ['Đang bấm', '#155a49', ['M14 4.1 12 6', 'M5.1 8-2.9-.8', 'M6 12-1.9 2', 'M7.2 2.2 8 5.1', 'M9.037 9.69a.498.498 0 0 1 .653-.653l11 4.5a.5.5 0 0 1-.074.949l-4.349 1.041a1 1 0 0 0-.74.739l-1.04 4.35a.5.5 0 0 1-.95.074z']],
    scroll: ['Đang cuộn', '#155a49', ['m21 16-4 4-4-4', 'M17 20V4', 'm3 8 4-4 4 4', 'M7 4v16']],
    wait: ['Đang chờ', '#654b26', ['M21 12a9 9 0 1 1-6.219-8.56']],
    download: ['Đang tải ảnh', '#155a49', ['M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4', 'm7 10 5 5 5-5', 'M12 15V3']],
    upload: ['Đang tải tệp lên', '#155a49', ['M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4', 'M17 8l-5-5-5 5', 'M12 3v12']],
    select: ['Đang chọn', '#155a49', ['m7 15 5 5 5-5', 'm7 9 5-5 5 5']],
    hover: ['Đang di chuột', '#155a49', ['M4.037 4.688a.495.495 0 0 1 .651-.651l16 6.5a.5.5 0 0 1-.063.947l-6.124 1.58a2 2 0 0 0-1.438 1.435l-1.579 6.126a.5.5 0 0 1-.947.063z']],
  };
  let elements = [];
  let revision = 0;
  let pointer;
  let pointerTimer;
  let glow;
  let glowTimer;
  let visualsAllowed = true;
  let running = false;
  let stage = 'read';
  let cursorX = 25;
  let cursorY = 36;
  let badge;
  let caption;
  let symbol;
  let symbolAnim;
  let stagePath;
  let arrowPath;

  const clean = (text, size) => (text ?? '').replace(/\s+/g, ' ').trim().slice(0, size);
  const label = (node) => clean(node.getAttribute('aria-label') ||
    node.getAttribute('aria-labelledby')?.split(/\s+/).map((id) => document.getElementById(id)?.textContent).join(' ') || node.getAttribute('title') ||
    node.getAttribute('placeholder') || node.getAttribute('data-placeholder') ||
    (node.labels ? Array.from(node.labels, (item) => item.innerText).join(' ') : '') ||
    (node.isContentEditable ? '' : node.innerText), 160);

  function visible(node) {
    return node.isConnected && node.getClientRects().length !== 0 &&
      node.checkVisibility({ visibilityProperty: true }) && !node.closest('[inert], [aria-hidden="true"]');
  }

  function writable(node) {
    const hints = [node.getAttribute('autocomplete'), label(node)].join(' ');
    if (/password|passcode|one-time-code|\botp\b|credit.card|cc-|mật khẩu|mã xác minh|số thẻ/i.test(hints) || node.readOnly) return false;
    if (node.isContentEditable || node instanceof HTMLTextAreaElement) return true;
    return node instanceof HTMLInputElement && ['text', 'search', 'url'].includes(node.type);
  }

  function searchField(node) {
    return node.matches('input[type="search"], input[name="search_query"], [role="searchbox"]');
  }

  function describe(node) {
    if (node instanceof HTMLInputElement && node.type === 'file') {
      if (node.disabled || node.closest('[inert], [aria-disabled="true"]')) return;
      return { kind: 'upload', label: label(node) || 'Chọn tệp tải lên' };
    }
    if (!visible(node) || node.matches(':disabled, [aria-disabled="true"]') || node.closest('[aria-disabled="true"]')) return;
    if (node instanceof HTMLSelectElement) return { kind: 'select', label: label(node) || 'Danh sách chọn' };
    if (writable(node)) return { kind: 'fill', label: label(node) || (searchField(node) ? 'Ô tìm kiếm' : 'Ô nhập văn bản') };
    const name = label(node);
    if (node instanceof HTMLAnchorElement) {
      if (!['http:', 'https:'].includes(node.protocol)) return;
      return { kind: node.hasAttribute('download') ? 'download' : 'click', label: name || 'Liên kết' };
    }
    if (node.matches('button, [role="button"], [role="link"], [role="menuitem"], input[type="submit"], input[type="button"]')) {
      const downloads = /\bdownload\b|tải xuống|tải (?:ảnh|hình ảnh|tệp)|lưu ảnh/i.test(name);
      return { kind: downloads ? 'download' : 'click', label: name || 'Nút không có nhãn' };
    }
  }

  function visibleText() {
    if (!document.body) return '';
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    const range = document.createRange();
    let text = '';
    for (let node = walk.nextNode(), scanned = 0; node && scanned < 8000 && text.length < 16000; node = walk.nextNode(), scanned++) {
      const parent = node.parentElement;
      if (!node.data.trim() || !parent || parent.closest('script, style, noscript, textarea, [contenteditable]') || !visible(parent)) continue;
      range.selectNodeContents(node);
      const bounds = range.getBoundingClientRect();
      if (bounds.bottom > 0 && bounds.top < innerHeight && bounds.right > 0 && bounds.left < innerWidth) {
        text += clean(node.data, 1000) + '\n';
      }
    }
    return text.slice(0, 16000);
  }

  function collectNodes(root, out = []) {
    if (!root) return out;
    for (const node of root.querySelectorAll(selector)) {
      out.push(node);
    }
    for (const el of root.querySelectorAll('*')) {
      if (el.shadowRoot) collectNodes(el.shadowRoot, out);
    }
    return out;
  }

  function observe() {
    revision++;
    elements = [];
    for (const node of collectNodes(document)) {
      const description = describe(node);
      if (!description) continue;
      if (description.kind === 'upload') {
        elements.push({ node, ...description });
        if (elements.length === 64) break;
        continue;
      }
      const rect = node.getBoundingClientRect();
      const inView = rect.bottom > 0 && rect.top < innerHeight && rect.right > 0 && rect.left < innerWidth;
      if (inView) elements.push({ node, ...description });
      if (elements.length === 64) break;
    }
    return {
      revision, url: location.href,
      title: clean(document.title, 160), text: visibleText(),
      controls: elements.map(({ kind, label }, index) => ({ id: index + 1, kind, label })),
      images: Array.from(document.images).filter((image) => {
        if (!visible(image) || image.naturalWidth < 128 || image.naturalHeight < 128) return false;
        const rect = image.getBoundingClientRect();
        return rect.bottom > 0 && rect.top < innerHeight && rect.right > 0 && rect.left < innerWidth;
      }).slice(-8).map((image) => ({ label: clean(image.alt, 100), width: image.naturalWidth, height: image.naturalHeight })),
      scrollY: Math.round(scrollY),
    };
  }

  function showPointer(x, y, nextStage = stage, hold = false) {
    stage = nextStage;
    cursorX = x;
    cursorY = y;
    if (!visualsAllowed) return;
    clearTimeout(pointerTimer);
    if (!pointer?.isConnected) {
      symbolAnim?.cancel();
      symbolAnim = undefined;
      pointer = document.createElement('div');
      pointer.dataset.kabinPointer = '';
      pointer.setAttribute('aria-hidden', 'true');
      pointer.style.cssText = 'all:initial!important;position:fixed!important;z-index:2147483647!important;pointer-events:none!important';
      if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
        pointer.style.setProperty('transition', 'left 160ms ease-out, top 160ms ease-out', 'important');
      }
      const shadow = pointer.attachShadow({ mode: 'closed' });
      const arrow = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
      arrowPath = document.createElementNS(arrow.namespaceURI, 'path');
      badge = document.createElement('span');
      caption = document.createElement('span');
      symbol = document.createElementNS(arrow.namespaceURI, 'svg');
      arrow.setAttribute('viewBox', '0 0 24 26');
      arrow.style.cssText = 'display:block;width:24px;height:26px;filter:drop-shadow(0 2px 5px #163d32a0)';
      arrowPath.setAttribute('d', 'M2 2l20 12-9 1-4 9L2 2Z');
      arrowPath.setAttribute('stroke', '#e7f8ee');
      arrowPath.setAttribute('stroke-width', '2');
      arrowPath.setAttribute('stroke-linejoin', 'round');
      arrow.append(arrowPath);
      symbol.setAttribute('viewBox', '0 0 24 24');
      symbol.style.cssText = 'display:block;width:15px;height:15px;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round;transform-origin:center';
      badge.style.cssText = 'position:absolute;display:flex;align-items:center;gap:6px;white-space:nowrap;padding:4px 10px;border:1px solid #c2e5d0;border-radius:12px;color:#fff;font:600 12px system-ui;box-shadow:0 3px 9px #163d325b';
      badge.append(symbol, caption);
      shadow.append(arrow, badge);
      document.documentElement.append(pointer);
    }
    const [name, color, paths] = stages[stage] ?? stages.read;
    const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (pointer.dataset.phase !== stage && !reducedMotion) {
      badge.animate([{ opacity: .65, transform: 'scale(0.92)' }, { opacity: 1, transform: 'scale(1)' }], { duration: 210, easing: 'ease-out' });
    }
    const busyStage = stage === 'read' || stage === 'think' || stage === 'wait';
    if (busyStage && !reducedMotion && symbol) {
      if (pointer.dataset.phase !== stage || !symbolAnim || symbolAnim.playState !== 'running') {
        symbolAnim?.cancel();
        const frames = stage === 'wait'
          ? [{ transform: 'rotate(0deg)' }, { transform: 'rotate(360deg)' }]
          : stage === 'think'
            ? [{ transform: 'scale(1) rotate(0deg)', opacity: 1 }, { transform: 'scale(1.18) rotate(12deg)', opacity: 0.72 }, { transform: 'scale(1) rotate(0deg)', opacity: 1 }]
            : [{ transform: 'scale(1)', opacity: 1 }, { transform: 'scale(1.16)', opacity: 0.6 }, { transform: 'scale(1)', opacity: 1 }];
        symbolAnim = symbol.animate(frames, { duration: stage === 'wait' ? 900 : 1100, iterations: Infinity, easing: stage === 'wait' ? 'linear' : 'ease-in-out' });
      }
    } else {
      symbolAnim?.cancel();
      symbolAnim = undefined;
    }
    pointer.dataset.phase = stage;
    caption.textContent = `Kabin · ${name}`;
    badge.style.background = color;
    badge.style.left = x > innerWidth - 215 ? 'auto' : '17px';
    badge.style.right = x > innerWidth - 215 ? '8px' : 'auto';
    badge.style.top = y > innerHeight - 60 ? '-30px' : '24px';
    symbol.replaceChildren(...paths.map((d) => {
      const p = document.createElementNS(symbol.namespaceURI, 'path');
      p.setAttribute('d', d);
      return p;
    }));
    arrowPath.setAttribute('fill', color);
    pointer.style.setProperty('left', `${Math.round(x)}px`, 'important');
    pointer.style.setProperty('top', `${Math.round(y)}px`, 'important');
    if (!hold && !glow?.isConnected) pointerTimer = setTimeout(clearPointer, 1300);
  }

  function setStage(nextStage) {
    if (!running || !Object.hasOwn(stages, nextStage)) return;
    let nextX = cursorX;
    let nextY = cursorY;
    if (nextStage === 'think' && cursorX === 25 && cursorY === 36) {
      const firstInput = Array.from(document.querySelectorAll('input, textarea, [contenteditable]:not([contenteditable="false"])'))
        .find((node) => visible(node) && writable(node));
      if (firstInput) {
        const rect = firstInput.getBoundingClientRect();
        nextX = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width / 2));
        nextY = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2));
      } else {
        nextX = Math.round(innerWidth / 2);
        nextY = Math.round(innerHeight / 2);
      }
    }
    showPointer(nextX, nextY, nextStage);
  }

  function clearPointer() {
    clearTimeout(pointerTimer);
    symbolAnim?.cancel();
    symbolAnim = undefined;
    pointer?.remove();
    pointer = undefined;
  }

  function beginRun(enabled = true) {
    running = true;
    showRunVisuals(enabled);
  }

  function showRunVisuals(enabled) {
    visualsAllowed = enabled;
    if (!running || !enabled) {
      clearVisuals();
      return;
    }
    if (glow?.isConnected) return;
    glow = document.createElement('div');
    glow.dataset.kabinGlow = '';
    glow.setAttribute('aria-hidden', 'true');
    glow.style.cssText = 'all:initial!important;position:fixed!important;inset:0!important;z-index:2147483646!important;pointer-events:none!important';
    const shadow = glow.attachShadow({ mode: 'closed' });
    const border = document.createElement('div');
    border.style.cssText = 'position:absolute;inset:0;pointer-events:none;box-sizing:border-box;border:2px solid #60d6b1;box-shadow:inset 0 0 17px 3px #37b58980';
    shadow.append(border);
    document.documentElement.append(glow);
    showPointer(cursorX, cursorY);
    if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
      border.animate([{ opacity: .65 }, { opacity: 1 }, { opacity: .65 }], { duration: 2200, iterations: Infinity });
    }
    glowTimer = setTimeout(endRun, 9 * 60 * 1000);
  }

  function clearVisuals() {
    clearPointer();
    clearTimeout(glowTimer);
    glow?.remove();
    glow = undefined;
  }

  function endRun() {
    running = false;
    visualsAllowed = true;
    stage = 'read';
    cursorX = 25;
    cursorY = 36;
    clearVisuals();
  }

  function targetFor(action, observedRevision) {
    const entry = elements[action.target - 1];
    if (observedRevision !== revision || !entry || action.kind !== entry.kind) return;
    const current = describe(entry.node);
    if (current?.kind !== entry.kind || current.label !== entry.label) return;
    const rect = entry.node.getBoundingClientRect();
    if (action.kind === 'upload') {
      const x = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width / 2));
      const y = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2));
      return { ...entry, x, y };
    }
    for (const fraction of [.5, .25, .75]) {
      const x = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width * fraction));
      const y = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2));
      if (entry.node.contains(document.elementFromPoint(x, y)) || action.kind === 'download') return { ...entry, x, y };
    }
  }

  function clickDetails(entry) {
    const { node } = entry;
    const path = node instanceof HTMLAnchorElement ? node.pathname : '';
    let effect = '';
    if (node instanceof HTMLInputElement && node.type === 'password') effect = 'password';
    else if (node.getAttribute('autocomplete') === 'one-time-code') effect = 'otp';
    else if (path) effect = 'navigation';
    else if (node.matches('button[type="submit"], input[type="submit"]') && node.form?.querySelector('input[type="search"], input[name="search_query"], [role="searchbox"]')) effect = 'search';
    else if (node.matches('button[type="submit"], input[type="submit"]')) effect = 'submit';
    else if (node.matches('[role="tab"], summary') || node.getAttribute('aria-expanded') === 'false') effect = 'disclosure';
    return { label: entry.label, effect, path };
  }

  function preview(action, observedRevision, visual = true) {
    const entry = targetFor(action, observedRevision);
    if (!entry) return { ok: false, message: 'Phần tử đã đổi hoặc bị che. Đọc lại trang.' };
    if (visual) showPointer(entry.x, entry.y, action.kind, true);
    return { ok: true, ...clickDetails(entry) };
  }

  async function apply(action, observedRevision, expected) {
    if (action.kind === 'scroll') {
      showPointer(innerWidth / 2, innerHeight / 2, 'scroll');
      window.scrollBy({ top: action.pixels, behavior: 'instant' });
      return { ok: true, message: 'Đã cuộn trang.' };
    }
    if (action.kind === 'keypress') {
      const target = document.activeElement || document.body;
      const key = action.key || 'Enter';
      for (const type of ['keydown', 'keypress', 'keyup']) {
        target.dispatchEvent(new KeyboardEvent(type, { key, bubbles: true, cancelable: true }));
      }
      if (key === 'Enter' && target instanceof HTMLElement && target.form) {
        const submit = target.form.querySelector('button[type="submit"], input[type="submit"]');
        if (submit instanceof HTMLElement) submit.click();
      }
      return { ok: true, message: `Đã nhấn phím ${key}.` };
    }
    if (action.kind === 'wait_for_selector') {
      const deadline = Date.now() + 3000;
      while (Date.now() < deadline) {
        if (action.text && document.querySelector(action.text)) {
          return { ok: true, message: `Đã thấy phần tử ${action.text}.` };
        }
        await new Promise((r) => setTimeout(r, 150));
      }
      return { ok: false, message: `Không thấy phần tử ${action.text}.` };
    }
    let entry = targetFor(action, observedRevision);
    if (!entry) return { ok: false, message: 'Phần tử đã đổi hoặc bị che. Đọc lại trang.' };
    showPointer(entry.x, entry.y, action.kind);
    if (running && visualsAllowed && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
      await new Promise((resolve) => setTimeout(resolve, 185));
      if (!running) return { ok: false, message: 'Lượt thao tác đã dừng.' };
      entry = targetFor(action, observedRevision);
      if (!entry) return { ok: false, message: 'Phần tử đã đổi hoặc bị che. Đọc lại trang.' };
    }
    if (expected) {
      const details = clickDetails(entry);
      if (details.path !== expected.path || details.effect !== expected.effect) {
        return { ok: false, message: 'Kiểu thao tác hoặc liên kết đã đổi. Đọc lại trang.' };
      }
    }
    if (action.kind === 'hover') {
      entry.node.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
      entry.node.dispatchEvent(new MouseEvent('mouseenter', { bubbles: true }));
      return { ok: true, message: `Đã di chuột qua ${entry.label}.` };
    }
    if (action.kind === 'select' && entry.node instanceof HTMLSelectElement) {
      const want = (action.text ?? '').trim().toLowerCase();
      const option = Array.from(entry.node.options).find((o) => o.value.toLowerCase() === want || o.textContent.trim().toLowerCase() === want);
      if (!option) return { ok: false, message: `Không tìm thấy tùy chọn "${action.text}".` };
      entry.node.value = option.value;
      entry.node.dispatchEvent(new Event('input', { bubbles: true }));
      entry.node.dispatchEvent(new Event('change', { bubbles: true }));
      return { ok: true, message: `Đã chọn ${option.textContent.trim()}.` };
    }
    if (action.kind === 'upload') {
      document.querySelectorAll('[data-kabin-upload-target]').forEach((el) => el.removeAttribute('data-kabin-upload-target'));
      entry.node.setAttribute('data-kabin-upload-target', '1');
      globalThis.__kabinUploadNode = entry.node;
      return { ok: true, message: `Sẵn sàng gắn tệp vào ${entry.label}.` };
    }
    if (action.kind === 'click' || action.kind === 'download') {
      if (entry.node instanceof HTMLAnchorElement && entry.node.target === '_blank') {
        entry.node.target = '_self';
      }
      entry.node.click();
      return { ok: true, message: `Đã bấm ${entry.label}. Kiểm tra kết quả trên trang.` };
    }
    const node = entry.node;
    node.focus();
    if (node.isContentEditable) {
      const selection = getSelection();
      const range = document.createRange();
      range.selectNodeContents(node);
      selection.removeAllRanges();
      selection.addRange(range);
      if (!document.execCommand('insertText', false, action.text)) {
        return { ok: false, message: 'Trình soạn thảo này cần nhập trực tiếp.' };
      }
    } else {
      const prototype = node instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      Object.getOwnPropertyDescriptor(prototype, 'value').set.call(node, action.text);
      node.dispatchEvent(new InputEvent('input', { bubbles: true, composed: true, inputType: 'insertText', data: action.text }));
      if (node.value !== action.text) return { ok: false, message: 'Ô nhập chưa giữ nội dung mới. Đọc lại trang.' };
    }
    return { ok: true, message: `Đã nhập vào ${entry.label}. Chưa gửi.` };
  }

  function read() {
    return { title: clean(document.title, 180), text: visibleText() };
  }

  globalThis.kabinBrowserPage = { read, observe, preview, apply, clearPointer, beginRun, showRunVisuals, setStage, endRun };
})();
