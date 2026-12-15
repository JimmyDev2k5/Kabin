(() => {
  if (globalThis.kabinBrowserPage) return;

  const selector = 'button, a[href], input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="button"], [role="link"], [role="textbox"], [role="searchbox"], [role="menuitem"]';
  // Each path can move independently inside the same 24px icon.
  const tray = ['M3 16v3q0 2 2 2h14q2 0 2-2v-3'];
  const stages = {
    read: ['Đọc trang', '#076455', '#87ffe1', [
      ['M1.5 12Q12 -3 22.5 12Q12 27 1.5 12Z'],
      ['M15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0', 'solid gaze'],
    ]],
    think: ['Đang suy nghĩ', '#5634a1', '#e1c5ff', [
      ['M9 19l-5 3 1-5a8 8 0 0 1-3-6Q2 3 12 3t10 8q0 8-10 8Z'],
      ...[7, 12, 17].map(x => [`M${x} 11h.01`, 'dot']),
    ]],
    fill: ['Đang nhập', '#204eaa', '#a4deff', [
      ['M2 7h10M2 12h7M2 17h10'], ['M16 4h5m-2.5 0v16M16 20h5', 'accent blink'],
    ]],
    click: ['Đang bấm', '#096252', '#94ffda', [
      ['M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0', 'solid press'],
      ['M12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M5 19l2-2M17 7l2-2', 'accent burst'],
    ]],
    scroll: ['Đang cuộn', '#235681', '#9deaff', [
      ['M4 10V9Q4 2 12 2t8 7v6q0 7-8 7t-8-7Z'], ['M12 7v4', 'accent wheel'],
    ]],
    wait: ['Đang chờ', '#804311', '#ffdf96', [
      ['M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0'], ['M12 12V6', 'accent hand'], ['M12 12l4 2'],
    ]],
    download: ['Đang tải ảnh', '#086052', '#97ffdc', [tray, ['M12 3v12m-5-5 5 5 5-5', 'accent down']]],
    upload: ['Đang tải tệp lên', '#244ca2', '#a4deff', [tray, ['M12 16V4m-5 5 5-5 5 5', 'accent up']]],
    select: ['Đang chọn', '#086052', '#97ffdc', [
      ['M13 3H5q-2 0-2 2v14q0 2 2 2h14q2 0 2-2v-8'], ['M8 11l4 4L21 4', 'accent check'],
    ]],
    hover: ['Di chuột', '#445098', '#becfff', []],
    keypress: ['Nhấn phím', '#204eaa', '#a4deff', [
      ['M3 18v1q0 2 2 2h14q2 0 2-2v-1'], ['M5 3h14q2 0 2 2v9q0 2-2 2H5q-2 0-2-2V5q0-2 2-2ZM9 12l3-5 3 5', 'press'],
    ]],
    wait_for_selector: ['Chờ phần tử', '#804311', '#ffdf96', [
      ['M3 8V3h5m8 0h5v5m0 8v5h-5m-8 0H3v-5'], ['M4 12h16', 'accent scan'],
    ]],
    navigate: ['Mở trang', '#204eaa', '#a4deff', [
      ['M3 7h5m-6 5h4m-3 5h5'], ['M10 12h11m-6-6 6 6-6 6', 'accent fly'],
    ]],
    back: ['Quay lại', '#445098', '#becfff', [['M4 10h10q7 0 7 9M10 4l-6 6 6 6', 'return']]],
    screenshot: ['Chụp màn hình', '#5634a1', '#e1c5ff', [
      ['M2 8q0-2 2-2h3l2-3h6l2 3h3q2 0 2 2v10q0 2-2 2H4q-2 0-2-2Z'],
      ['M16 13a4 4 0 1 1-8 0 4 4 0 1 1 8 0', 'solid flash'],
    ]],
  };

  const cursorStyles = new CSSStyleSheet();
  cursorStyles.replaceSync(`
    .layer {
      position:fixed; inset:0 auto auto 0; margin:0; padding:0; border:0;
      background:transparent; overflow:visible; width:0; height:0; pointer-events:none;
    }
    .layer::backdrop { background:transparent; pointer-events:none }
    .cursor { position:absolute; width:0; height:0 }
    .marker {
      position:absolute; display:grid; place-items:center; width:32px; height:32px;
      border-radius:50%; color:white; background:linear-gradient(145deg,#fff2,transparent 65%),var(--tone);
      box-shadow:0 0 0 2px white,0 3px 10px #10153045;
    }
    .arrow { display:none; width:24px; height:26px; filter:drop-shadow(0 2px 5px #163d32a0) }
    .moving .arrow, .hover .arrow { display:block }
    .moving .marker, .hover .marker { display:none }
    .moving .badge { visibility:hidden }
    .badge {
      position:absolute; display:flex; align-items:center; gap:7px; direction:ltr;
      box-sizing:border-box; width:max-content; max-width:calc(100vw - 12px);
      padding:5px 11px; border-radius:18px; color:white;
      font:600 12px/18px system-ui; white-space:nowrap;
      background:linear-gradient(115deg,#ffffff12,transparent 55%,#0002),var(--tone);
      box-shadow:inset 0 0 0 1px #ffffff42,0 2px 5px #10153030,0 6px 16px #10153024;
    }
    .badge span { overflow:hidden; text-overflow:ellipsis }
    .badge b { padding-right:8px; border-right:1px solid #ffffff4d }
    .icon {
      width:22px; height:22px; fill:none; stroke:currentColor;
      stroke-width:2.1; stroke-linecap:round; stroke-linejoin:round;
    }
    .icon path { transform-origin:center }
    .accent,.dot { stroke:var(--light) }
    .solid { fill:var(--light); stroke:none; transform-box:fill-box }
    .dot { stroke-width:3.4 }
    @media (prefers-reduced-motion:no-preference) {
      .eye { animation:lid 3.6s infinite }
      .gaze { animation:look 1.8s ease-in-out infinite }
      .dot { animation:bounce 1.15s ease-in-out infinite }
      .dot:nth-child(3) { animation-delay:130ms }
      .dot:nth-child(4) { animation-delay:260ms }
      .blink { animation:pulse 950ms infinite }
      .press { animation:press 850ms infinite }
      .burst { animation:burst 850ms ease-out infinite }
      .wheel { animation:wheel 1s infinite }
      .hand { animation:spin 2.4s linear infinite }
      .up { animation:lift 1s ease-in-out infinite }
      .down { animation:drop 1s ease-in-out infinite }
      .check { stroke-dasharray:24; animation:draw 1.4s infinite }
      .scan { animation:scan 850ms ease-in-out infinite alternate }
      .fly { animation:fly 900ms infinite }
      .return { animation:fly 900ms infinite reverse }
      .flash { animation:flash 900ms infinite }
    }
    @keyframes lid { 89%,97% { transform:scaleY(1) } 93% { transform:scaleY(.11) } }
    @keyframes look { 0%,100% { transform:translateX(-3px) } 30%,45% { transform:translateX(3px) } 60%,84% { transform:translateX(0) } }
    @keyframes bounce { 0%,55%,100% { opacity:.65 } 26% { transform:translateY(-2.5px); opacity:1 } }
    @keyframes pulse { 50% { opacity:.18 } }
    @keyframes press { 20% { transform:translateY(2px) scale(.87) } 48% { transform:none } }
    @keyframes burst { 0% { transform:scale(.4) } 65% { transform:scale(1.1); opacity:.3 } }
    @keyframes wheel { 70% { transform:translateY(6px); opacity:.55 } }
    @keyframes spin { to { transform:rotate(360deg) } }
    @keyframes lift { 0%,100% { transform:translateY(3px); opacity:.45 } 55%,80% { transform:translateY(-1px); opacity:1 } }
    @keyframes drop { 0% { transform:translateY(-2px) } 65%,100% { transform:translateY(2px) } 100% { opacity:.3 } }
    @keyframes draw { 0%,100% { stroke-dashoffset:14; opacity:.6 } 35%,85% { stroke-dashoffset:0 } }
    @keyframes scan { from { transform:translateY(-5px) } to { transform:translateY(5px) } }
    @keyframes fly { 0%,100% { transform:translateX(-2px); opacity:.7 } 55% { transform:translateX(1px) } }
    @keyframes flash { 30% { transform:scale(1.5) } 60% { transform:scale(.4); opacity:.4 } }
  `);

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
  let cursor;
  let layer;
  let travel;
  let marker;
  let badge;
  let caption;
  let symbol;
  let thinkTimer;
  let readStarted;
  let arrowPath;

  const clean = (text, size) => (text ?? '').replace(/\s+/g, ' ').trim().slice(0, size);
  const label = (node) => clean(node.getAttribute('aria-label') ||
    node.getAttribute('aria-labelledby')?.split(/\s+/).map((id) => document.getElementById(id)?.textContent).join(' ') || node.getAttribute('title') ||
    node.getAttribute('data-tooltip') ||
    node.getAttribute('placeholder') || node.getAttribute('data-placeholder') ||
    (node.labels ? Array.from(node.labels, (item) => item.innerText).join(' ') : '') ||
    (node.isContentEditable ? '' : node.innerText) ||
    node.querySelector?.('img[alt]')?.getAttribute('alt') ||
    node.querySelector?.('svg title')?.textContent ||
    node.getAttribute('data-testid')?.replace(/[-_]+/g, ' '), 160);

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

  function visibleTextFrom(root, budget) {
    if (!root || budget.scanned >= 8000 || budget.text.length >= 16000) return;
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    const range = document.createRange();
    for (let node = walk.nextNode(); node && budget.scanned < 8000 && budget.text.length < 16000; node = walk.nextNode()) {
      budget.scanned++;
      const parent = node.parentElement;
      if (!node.data.trim() || !parent || parent.closest('script, style, noscript, textarea, [contenteditable]') || !visible(parent)) continue;
      range.selectNodeContents(node);
      const bounds = range.getBoundingClientRect();
      if (bounds.bottom > 0 && bounds.top < innerHeight && bounds.right > 0 && bounds.left < innerWidth) {
        budget.text += clean(node.data, 1000) + '\n';
      }
    }
    for (const el of root.querySelectorAll('*')) {
      if (budget.scanned >= 8000 || budget.text.length >= 16000) break;
      if (el.shadowRoot) visibleTextFrom(el.shadowRoot, budget);
    }
  }

  function visibleText() {
    if (!document.body) return '';
    const budget = { scanned: 0, text: '' };
    visibleTextFrom(document.body, budget);
    return budget.text.slice(0, 16000);
  }

  function isSensitiveField(node) {
    const hints = [node.getAttribute('autocomplete'), node.getAttribute('type'), label(node)].join(' ');
    return /password|passcode|one-time-code|\botp\b|credit.card|cc-|cvv|cvc|mật khẩu|mã xác minh|số thẻ/i.test(hints);
  }

  function controlState(node, kind) {
    const parts = [];
    if (node.getAttribute('aria-selected') === 'true') parts.push('selected');
    if (node.getAttribute('aria-checked') === 'true' || node.checked === true) parts.push('checked');
    const expanded = node.getAttribute('aria-expanded');
    if (expanded === 'true' || expanded === 'false') parts.push(`expanded=${expanded}`);
    if (kind === 'upload') {
      const accept = clean(node.getAttribute('accept'), 60);
      if (accept) parts.push(`accept=${accept}`);
      const container = node.closest('[role="dialog"], form, section, [data-testid]');
      const hint = container ? clean(container.getAttribute('aria-label') || container.getAttribute('data-testid'), 60) : '';
      if (hint) parts.push(`in=${hint}`);
    }
    if (kind === 'fill' && !isSensitiveField(node)) {
      const val = clean(node.isContentEditable ? node.innerText : node.value, 120);
      if (val) parts.push(`value=${val}`);
    }
    return parts.join(', ');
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
    const seen = new Set();
    const pushNode = (node) => {
      if (seen.has(node) || elements.length >= 64) return;
      const description = describe(node);
      if (!description) return;
      if (description.kind === 'upload') {
        seen.add(node);
        elements.push({ node, ...description, state: controlState(node, description.kind) });
        return;
      }
      const rect = node.getBoundingClientRect();
      const inView = rect.bottom > 0 && rect.top < innerHeight && rect.right > 0 && rect.left < innerWidth;
      if (inView) {
        seen.add(node);
        elements.push({ node, ...description, state: controlState(node, description.kind) });
      }
    };
    for (const dialog of document.querySelectorAll('[role="dialog"], [aria-modal="true"]')) {
      if (!visible(dialog)) continue;
      for (const node of collectNodes(dialog)) {
        pushNode(node);
        if (elements.length >= 64) break;
      }
      if (elements.length >= 64) break;
    }
    if (elements.length < 64) {
      for (const node of collectNodes(document)) {
        pushNode(node);
        if (elements.length >= 64) break;
      }
    }
    return {
      revision, url: location.href,
      title: clean(document.title, 160), text: visibleText(),
      controls: elements.map(({ kind, label, state }, index) => (state ? { id: index + 1, kind, label, state } : { id: index + 1, kind, label })),
      images: Array.from(document.images).filter((image) => {
        if (!visible(image) || image.naturalWidth < 128 || image.naturalHeight < 128) return false;
        const rect = image.getBoundingClientRect();
        return rect.bottom > 0 && rect.top < innerHeight && rect.right > 0 && rect.left < innerWidth;
      }).slice(-8).map((image) => ({ label: clean(image.alt, 100), width: image.naturalWidth, height: image.naturalHeight })),
      scrollY: Math.round(scrollY),
    };
  }

  // Browser dialogs and popovers paint above every z-index. Re-stack our
  // non-interactive layer when a site opens another one above it.
  function raiseCursor(event) {
    if (!layer?.isConnected || !layer.showPopover) return;
    if (event?.type === 'toggle' && (event.newState !== 'open' || !event.target.matches('dialog, [popover]'))) return;
    try {
      if (layer.matches(':popover-open')) layer.hidePopover();
      layer.showPopover();
    } catch {
      layer.removeAttribute('popover');
    }
  }

  function moveCursor(x, y) {
    const left = Math.round(x) + 'px';
    const top = Math.round(y) + 'px';
    const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
    // A new stage may arrive while travelling to the same destination.
    if (!reduced && cursor.style.left === left && cursor.style.top === top) return;
    const from = cursor.style.left && cursor.getBoundingClientRect();
    travel?.cancel();
    travel = undefined;
    cursor.style.left = left;
    cursor.style.top = top;
    cursor.classList.remove('moving');
    if (!from || reduced) return;
    const dx = from.left - Math.round(x);
    const dy = from.top - Math.round(y);
    if (!dx && !dy) return;
    cursor.classList.add('moving');
    travel = cursor.animate([
      { transform: 'translate(' + dx + 'px,' + dy + 'px)' },
      { transform: 'translate(0,0)' },
    ], { duration: 160, easing: 'ease-out' });
    travel.onfinish = (event) => {
      if (event.target !== travel) return;
      cursor.classList.remove('moving');
      travel = undefined;
    };
  }

  function showPointer(x, y, nextStage = stage, hold = false) {
    clearTimeout(thinkTimer);
    stage = nextStage;
    cursorX = x;
    cursorY = y;
    if (!visualsAllowed) return;
    clearTimeout(pointerTimer);
    if (!pointer?.isConnected) {
      pointer = document.createElement('div');
      pointer.dataset.kabinPointer = '';
      pointer.setAttribute('aria-hidden', 'true');
      pointer.style.cssText = 'all:initial!important;position:fixed!important;z-index:2147483647!important;pointer-events:none!important';
      layer = document.createElement('div');
      layer.className = 'layer';
      if (layer.showPopover) layer.popover = 'manual';
      cursor = document.createElement('div');
      cursor.className = 'cursor';
      marker = document.createElement('div');
      marker.className = 'marker';
      const shadow = pointer.attachShadow({ mode: 'closed' });
      shadow.adoptedStyleSheets = [cursorStyles];
      const arrow = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
      arrowPath = document.createElementNS(arrow.namespaceURI, 'path');
      badge = document.createElement('span');
      caption = document.createElement('span');
      symbol = document.createElementNS(arrow.namespaceURI, 'svg');
      arrow.setAttribute('viewBox', '0 0 24 26');
      arrow.setAttribute('class', 'arrow');
      arrowPath.setAttribute('d', 'M2 2l20 12-9 1-4 9L2 2Z');
      arrowPath.setAttribute('stroke', '#e7f8ee');
      arrowPath.setAttribute('stroke-width', '2');
      arrowPath.setAttribute('stroke-linejoin', 'round');
      arrow.append(arrowPath);
      symbol.setAttribute('viewBox', '0 0 24 24');
      badge.className = 'badge';
      const brand = document.createElement('b');
      brand.textContent = 'Kabin';
      marker.append(symbol);
      badge.append(brand, caption);
      cursor.append(arrow, marker, badge);
      layer.append(cursor);
      shadow.append(layer);
      document.documentElement.append(pointer);
      raiseCursor();
      document.addEventListener('toggle', raiseCursor, true);
      document.addEventListener('fullscreenchange', raiseCursor);
    }
    if (pointer.dataset.phase !== stage) {
      if (stage === 'read') readStarted = performance.now();
      const [name, color, light, shapes] = stages[stage] ?? stages.read;
      pointer.dataset.phase = stage;
      cursor.classList.toggle('hover', stage === 'hover');
      caption.textContent = name;
      cursor.style.setProperty('--tone', color);
      cursor.style.setProperty('--light', light);
      symbol.setAttribute('class', stage === 'read' ? 'icon eye' : 'icon');
      symbol.replaceChildren(...shapes.map(([d, classes]) => {
        const path = document.createElementNS(symbol.namespaceURI, 'path');
        path.setAttribute('d', d);
        if (classes) path.setAttribute('class', classes);
        return path;
      }));
      arrowPath.setAttribute('fill', color);
      if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
        badge.animate([{ opacity: .75, transform: 'translateY(2px) scale(.96)' }, { opacity: 1, transform: 'none' }],
          { duration: 180, easing: 'ease-out' });
      }
    }
    marker.style.left = Math.max(2 - x, Math.min(-16, innerWidth - x - 34)) + 'px';
    marker.style.top = Math.max(2 - y, Math.min(-16, innerHeight - y - 34)) + 'px';
    const width = badge.offsetWidth;
    const offset = x + 16 + width <= innerWidth - 6 ? 16 : -width - 16;
    badge.style.left = Math.max(6 - x, offset) + 'px';
    badge.style.top = y > innerHeight - 62 ? '-40px' : '24px';
    moveCursor(x, y);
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
    // Fast observations can finish in a single frame. Defer only the visual change.
    if (nextStage === 'think' && pointer?.dataset.phase === 'read') {
      const remaining = 520 - (performance.now() - readStarted);
      if (remaining > 0) {
        clearTimeout(thinkTimer);
        thinkTimer = setTimeout(() => showPointer(nextX, nextY, nextStage), remaining);
        return;
      }
    }
    showPointer(nextX, nextY, nextStage);
  }

  function clearPointer() {
    clearTimeout(pointerTimer);
    clearTimeout(thinkTimer);
    document.removeEventListener('toggle', raiseCursor, true);
    document.removeEventListener('fullscreenchange', raiseCursor);
    travel?.cancel();
    travel = undefined;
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

  function deepContains(container, target) {
    for (let cur = target; cur; cur = cur.parentNode ?? cur.host) {
      if (cur === container) return true;
    }
    return false;
  }

  function deepElementFromPoint(x, y) {
    let hit = document.elementFromPoint(x, y);
    while (hit?.shadowRoot) {
      const inner = hit.shadowRoot.elementFromPoint(x, y);
      if (!inner || inner === hit) break;
      hit = inner;
    }
    return hit;
  }

  function targetFor(action, observedRevision) {
    const entry = elements[action.target - 1];
    if (observedRevision !== revision || !entry) return;
    // Hover targets an existing visible control, never a hidden file input.
    if (action.kind === 'hover' ? entry.kind === 'upload' : action.kind !== entry.kind) return;
    if (!entry.node.isConnected) {
      const matches = [];
      for (const node of collectNodes(document)) {
        const d = describe(node);
        if (d?.kind === entry.kind && d?.label === entry.label) matches.push(node);
      }
      if (matches.length !== 1) return;
      entry.node = matches[0];
    }
    const current = describe(entry.node);
    if (current?.kind !== entry.kind || current.label !== entry.label) return;
    let rect = entry.node.getBoundingClientRect();
    if (action.kind === 'upload') {
      const x = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width / 2));
      const y = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2));
      return { ...entry, x, y };
    }
    if (rect.top < 0 || rect.bottom > innerHeight || rect.left < 0 || rect.right > innerWidth) {
      entry.node.scrollIntoView({ behavior: 'instant', block: 'nearest', inline: 'nearest' });
      rect = entry.node.getBoundingClientRect();
    }
    for (const fy of [.5, .25, .75]) {
      for (const fx of [.5, .25, .75]) {
        const x = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width * fx));
        const y = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height * fy));
        if (deepContains(entry.node, deepElementFromPoint(x, y)) || action.kind === 'download') return { ...entry, x, y };
      }
    }
    if (rect.width > 0 && rect.height > 0 && visible(entry.node)) {
      const x = Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width / 2));
      const y = Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2));
      const hit = deepElementFromPoint(x, y);
      const dialog = hit?.closest?.('[role="dialog"], [aria-modal="true"]');
      if (!dialog || deepContains(dialog, entry.node)) {
        return { ...entry, x, y };
      }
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
      showPointer(cursorX, cursorY, action.kind);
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
      showPointer(cursorX, cursorY, action.kind);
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
