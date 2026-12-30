(() => {
  if (globalThis.kabinBrowserPage) return;

  const clickable = 'button, summary, [role="button"], [role="link"], [role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"], [role="tab"], [role="switch"], [role="checkbox"], [role="radio"], [role="option"], input:is([type="submit"], [type="button"], [type="radio"], [type="checkbox"])';
  const selector = clickable + ', a[href], input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="textbox"], [role="searchbox"]';
  const overlay = 'dialog[open], [role="dialog"], [aria-modal="true"], [role="menu"], [role="listbox"], [popover]';
  // Each path can move independently inside the same 24px icon.
  const tray = ['M3 16v3q0 2 2 2h14q2 0 2-2v-3'];
  const stages = {
    read: ['Đọc trang', '#05675a', '#affff0', [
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
    click: ['Đang bấm', '#05675a', '#affff0', [
      ['M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0', 'solid press'],
      ['M12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M5 19l2-2M17 7l2-2', 'accent burst'],
    ]],
    scroll: ['Đang cuộn', '#235681', '#9deaff', [
      ['M4 10V9Q4 2 12 2t8 7v6q0 7-8 7t-8-7Z'], ['M12 7v4', 'accent wheel'],
    ]],
    wait: ['Đang chờ', '#804311', '#ffdf96', [
      ['M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0'], ['M12 12V6', 'accent hand'], ['M12 12l4 2'],
    ]],
    download: ['Đang tải ảnh', '#05675a', '#affff0', [tray, ['M12 3v12m-5-5 5 5 5-5', 'accent down']]],
    upload: ['Đang tải tệp lên', '#244ca2', '#a4deff', [tray, ['M12 16V4m-5 5 5-5 5 5', 'accent up']]],
    select: ['Đang chọn', '#05675a', '#affff0', [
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
    .arrow { display:none; position:absolute; left:-2px; top:-2px; width:24px; height:26px; filter:drop-shadow(0 1.5px 2px #21144355) }
    .moving .arrow, .hover .arrow { display:block }
    .moving .marker, .hover .marker { display:none }
    .moving .badge { opacity:0; transition:none }
    .marker, .badge {
      position:absolute; color:white; background:var(--tone);
      background:linear-gradient(120deg,color-mix(in srgb,var(--tone),white 9%),var(--tone) 75%);
      box-shadow:0 2px 5px #17162d24,0 5px 14px #17162d20;
    }
    .marker {
      display:grid; place-items:center; width:32px; height:32px;
      border-radius:50%; outline:2px solid white;
    }
    .badge {
      display:flex; align-items:center; gap:7px; direction:ltr;
      box-sizing:border-box; width:max-content; max-width:calc(100vw - 12px);
      padding:5px 11px; border-radius:16px; font:600 12px/17px system-ui; white-space:nowrap;
      border:1px solid #ffffff40;
    }
    .badge span { overflow:hidden; text-overflow:ellipsis }
    .badge b { font-weight:800; padding-right:7px; border-right:1px solid #ffffff66 }
    .icon {
      width:21px; height:21px; fill:none; stroke:currentColor;
      stroke-width:2.1; stroke-linecap:round; stroke-linejoin:round;
    }
    .icon path { transform-origin:center }
    .accent,.dot { stroke:var(--light) }
    .solid { fill:var(--light); stroke:none; transform-box:fill-box }
    .dot { stroke-width:3.4 }
    @media (prefers-reduced-motion:no-preference) {
      .badge { transition:opacity 100ms ease-out }
      .pressing:not(.moving)::before {
        content:""; position:absolute; top:-20px; left:-20px; width:36px; height:36px;
        border:2px solid var(--tone); border-radius:50%; animation:ripple 340ms ease-out both;
      }
      .eye { animation:lid 3.6s infinite }
      .gaze { animation:look 1.8s ease-in-out infinite }
      .dot { animation:bounce 1.15s ease-in-out infinite }
      .dot:nth-child(3) { animation-delay:130ms }
      .dot:nth-child(4) { animation-delay:260ms }
      .blink { animation:pulse 950ms infinite }
      .press { animation:press 340ms }
      .burst { animation:burst 340ms ease-out }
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
    @keyframes ripple { from { transform:scale(.28); opacity:1 } to { transform:scale(1.18); opacity:0 } }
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

  // Keep the page transparent. Only the narrow strips at its edges animate.
  const frameStyles = new CSSStyleSheet();
  frameStyles.replaceSync(`
    .frame {
      position:absolute; inset:0; overflow:hidden; pointer-events:none;
      border-radius:12px;
      box-shadow:inset 0 0 10px 1px #8268fc38;
    }
    .frame::before {
      content:""; position:absolute; inset:0; border-radius:inherit; padding:2px;
      background:linear-gradient(115deg,#64cfff,#7164ff 32%,#bc86ff 57%,#8267ff 80%,#62baff);
      -webkit-mask:linear-gradient(#000 0 0) content-box,linear-gradient(#000 0 0);
      -webkit-mask-composite:xor;
    }
    .edge { position:absolute; inset:0; height:2px; overflow:hidden; }
    .edge:nth-child(2) { inset:auto 0 0; transform:rotate(180deg); }
    .edge:nth-child(n+3) { height:100%; width:2px; }
    .edge:nth-child(3) { left:auto; }
    .edge:nth-child(4) { transform:rotate(180deg); }
    @media (prefers-reduced-motion:no-preference) {
      .frame { animation:appear .22s ease-out both; }
      .edge::after {
        content:""; display:block; width:35%; height:100%;
        background:linear-gradient(90deg, transparent, #d5fbff85 46%, #fff 70%, transparent);
        animation:sweep 6s linear infinite;
      }
      .edge:nth-child(n+3)::after {
        width:100%; height:35%;
        background:linear-gradient(180deg, transparent, #e5e2ff88 46%, white 70%, transparent);
        animation-name:descend;
      }
      @keyframes appear { from { opacity:0 } to { opacity:1 } }
      @keyframes sweep { from { transform:translateX(-100%) } 55%,to { transform:translateX(290%) } }
      @keyframes descend { from,48% { transform:translateY(-100%) } to { transform:translateY(290%) } }
    }
    @media (forced-colors:active) { .frame { border:3px solid Highlight } }
  `);

  let elements = [];
  let revision = 0;
  let observedURL;
  let observedFocus;
  let pointer;
  let pointerTimer;
  let glow;
  let glowTimer;
  let previewTimer;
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
  let readTimer;
  let thinkAfterRead = false;
  let actionUntil = 0;
  let readStarted;

  const clean = (text, size) => (text ?? '').replace(/\s+/g, ' ').trim().slice(0, size);
  const label = (node) => clean(node.getAttribute('aria-label') ||
    node.getAttribute('aria-labelledby')?.split(/\s+/).map((id) => node.getRootNode().getElementById(id)?.textContent).join(' ').trim() || node.getAttribute('title') ||
    node.getAttribute('data-tooltip') ||
    node.getAttribute('placeholder') || node.getAttribute('data-placeholder') ||
    (node.labels ? Array.from(node.labels, (item) => item.innerText).join(' ') : '') ||
    (node.matches('input[type="submit"], input[type="button"]') ? node.value : '') ||
    (node.isContentEditable ? '' : node.innerText) ||
    node.querySelector?.('img[alt]')?.getAttribute('alt') ||
    node.querySelector?.('svg title')?.textContent ||
    node.getAttribute('data-testid')?.replace(/[-_]+/g, ' '), 160);

  function visible(node) {
    return node.isConnected && node.getClientRects().length !== 0 &&
      node.checkVisibility({ visibilityProperty: true, opacityProperty: true }) && !node.closest('[inert], [aria-hidden="true"]');
  }

  function writable(node) {
    if (node.readOnly || node.getAttribute('aria-readonly') === 'true' || isSensitiveField(node)) return false;
    if (node.isContentEditable || node instanceof HTMLTextAreaElement) return true;
    return node instanceof HTMLInputElement && ['text', 'search', 'url'].includes(node.type);
  }

  function searchField(node) {
    return node.matches('input[type="search"], input[name="search_query"], [role="searchbox"]');
  }

  function describe(node) {
    if (node instanceof HTMLInputElement && node.type === 'file') {
      if (node.matches(':disabled') || node.closest('[inert], [aria-disabled="true"]')) return;
      return { kind: 'upload', label: label(node) || 'Chọn tệp tải lên' };
    }
    if (!visible(node) || node.matches(':disabled, [aria-disabled="true"]') || node.closest('[aria-disabled="true"]')) return;
    if (node instanceof HTMLSelectElement) return { kind: 'select', label: label(node) || 'Danh sách chọn' };
    if ((node.isContentEditable || node instanceof HTMLTextAreaElement || node instanceof HTMLInputElement) && writable(node)) {
      return { kind: 'fill', label: label(node) || (searchField(node) ? 'Ô tìm kiếm' : 'Ô nhập văn bản') };
    }
    if (node instanceof HTMLInputElement && isSensitiveField(node)) return;
    const name = label(node);
    if (node instanceof HTMLAnchorElement) {
      if (!['http:', 'https:'].includes(node.protocol)) return;
      return { kind: node.hasAttribute('download') ? 'download' : 'click', label: name || 'Liên kết' };
    }
    if (node.matches(clickable)) {
      const downloads = /\bdownload\b|tải xuống|tải (?:ảnh|hình ảnh|tệp)|lưu ảnh/i.test(name);
      return { kind: downloads ? 'download' : 'click', label: name || 'Nút không có nhãn' };
    }
  }

  function visibleTextFrom(root, budget) {
    if (!root || budget.scanned >= 32000 || budget.text.length >= 16000) return;
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    const range = document.createRange();
    const width = innerWidth, height = innerHeight;
    for (let node = walk.nextNode(); node && budget.scanned < 32000 && budget.text.length < 16000; node = walk.nextNode()) {
      budget.scanned++;
      const parent = node.parentElement;
      if (!parent || !node.data.trim()) continue;
      // Filter off-screen text before walking ancestors or checking styles.
      const box = parent.getBoundingClientRect();
      if (box.height && (box.bottom <= 0 || box.top >= height || box.right <= 0 || box.left >= width)) continue;
      if (parent.closest('script, style, noscript, textarea, [contenteditable]') || !visible(parent)) continue;
      range.selectNodeContents(node);
      const bounds = range.getBoundingClientRect();
      if (bounds.bottom > 0 && bounds.top < height && bounds.right > 0 && bounds.left < width) {
        budget.text += clean(node.data, 1000) + '\n';
      }
    }
  }

  // Discover open shadow roots once per observation. A cached tree would miss
  // controls mounted by a SPA between two actions.
  function pageRoots() {
    const roots = [document];
    for (const root of roots) {
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT);
      for (let node = walker.nextNode(); node; node = walker.nextNode()) {
        if (node.shadowRoot) roots.push(node.shadowRoot);
      }
    }
    return roots;
  }

  function visibleText(roots = pageRoots()) {
    if (!document.body) return '';
    const budget = { scanned: 0, text: '' };
    for (const root of roots) visibleTextFrom(root === document ? document.body : root, budget);
    return budget.text.slice(0, 16000);
  }

  function isSensitiveField(node) {
    const hints = [node.getAttribute('autocomplete'), node.getAttribute('type'), label(node)].join(' ');
    return /password|passcode|one-time-code|\botp\b|credit.card|cc-|cvv|cvc|mật khẩu|mã xác minh|số thẻ/i.test(hints);
  }

  function controlGroup(node) {
    const context = node.closest('tr, [role="row"], [role="listitem"], li, article, [role="dialog"], [role="group"]');
    const group = context?.getAttribute('aria-label') || context?.querySelector('th, h1, h2, h3, [role="heading"]')?.textContent;
    return clean(group, 64);
  }

  function controlState(node, kind) {
    const parts = [];
    if (node === observedFocus) parts.push('focused');
    if (node.role) parts.push(clean(node.role, 24));
    const group = controlGroup(node);
    if (group) parts.push('in=' + group);
    if (node.getAttribute('aria-selected') === 'true') parts.push('selected');
    if (node.getAttribute('aria-checked') === 'true' || node.checked === true) parts.push('checked');
    const expanded = node.getAttribute('aria-expanded');
    if (expanded === 'true' || expanded === 'false') parts.push(`expanded=${expanded}`);
    if (node.hasAttribute('aria-pressed')) parts.push('pressed=' + node.getAttribute('aria-pressed'));
    if (kind === 'select') {
      const choices = [];
      for (const option of node.options) {
        if (!option.matches(':disabled')) choices.push(clean(option.label, 48));
        if (choices.length >= 12) break;
      }
      parts.push('selected=' + clean(node.selectedOptions[0]?.label, 48), 'options=' + choices.join(' | '));
    }
    if (kind === 'upload') {
      const accept = clean(node.getAttribute('accept'), 60);
      if (accept) parts.push(`accept=${accept}`);
      const container = node.closest('[role="dialog"], form, section, [data-testid]');
      const hint = container ? clean(container.getAttribute('aria-label') || container.getAttribute('data-testid'), 60) : '';
      if (hint) parts.push(`in=${hint}`);
    }
    if (kind === 'fill') {
      const val = clean(node.isContentEditable ? node.innerText : node.value, 120);
      if (val) parts.push(`value=${val}`);
    }
    return parts.join(', ');
  }

  function focusedElement() {
    let node = document.activeElement;
    while (node?.shadowRoot?.activeElement) node = node.shadowRoot.activeElement;
    return node;
  }

  // Private to this document. Never send full link destinations or field
  // values to the planner as part of the target identity.
  function identity(node, kind) {
    return JSON.stringify([node.id, node.getAttribute('data-testid'), node.getAttribute('name'),
      node.getAttribute('role'), node.type, node.href, node.target, node.form?.action, node.formAction,
      controlGroup(node), node.closest('tr, [role="row"], [role="listitem"], li, article')?.getAttribute('data-id'),
      node.getAttribute('aria-expanded'), node.getAttribute('aria-pressed'), node.getAttribute('aria-selected'),
      node.getAttribute('aria-checked'), node.checked, node.selectedIndex,
      kind === 'fill' ? (node.isContentEditable ? node.textContent : node.value) : undefined]);
  }

  function observe() {
    revision++;
    elements = [];
    observedURL = location.href;
    observedFocus = focusedElement();
    const roots = pageRoots();
    const pushNode = (node) => {
      if (!(node instanceof HTMLElement)) return;
      const upload = node instanceof HTMLInputElement && node.type === 'file';
      const point = upload ? undefined : hitPoint(node);
      if (!point && !upload) return;
      const description = describe(node);
      if (!description) return;
      elements.push({ node, ...description, point, identity: identity(node, description.kind),
        state: controlState(node, description.kind) });
    };
    const normal = [];
    for (const root of roots) {
      for (const node of root.querySelectorAll(selector)) {
        if (node.closest(overlay) || node === observedFocus) pushNode(node);
        else normal.push(node);
        if (elements.length >= 64) break;
      }
      if (elements.length >= 64) break;
    }
    for (const node of normal) {
      if (elements.length >= 64) break;
      pushNode(node);
    }
    return {
      revision, url: location.href,
      title: clean(document.title, 160), text: visibleText(roots),
      viewport: { width: innerWidth, height: innerHeight },
      controls: elements.map(({ kind, label, state, point }, index) => ({
        id: index + 1, kind, label, ...(state && { state }),
        ...(point && { x: Math.round(point.x), y: Math.round(point.y) }),
      })),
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
    ], { duration: Math.min(160, 70 + Math.hypot(dx, dy) * .12), easing: 'cubic-bezier(.22,.8,.28,1)' });
    const journey = travel;
    journey.finished.then(() => {
      if (journey !== travel) return;
      cursor.classList.remove('moving');
      travel = undefined;
    }, () => { /* A newer target or teardown cancelled this movement. */ });
  }

  function showPointer(x, y, nextStage = stage, hold = false) {
    clearTimeout(thinkTimer);
    clearTimeout(readTimer);
    readTimer = undefined;
    thinkAfterRead = false;
    stage = nextStage;
    cursorX = x;
    cursorY = y;
    if (!visualsAllowed) return;
    if (stage !== 'read' && stage !== 'think') actionUntil = performance.now() + 320;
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
      const arrowPath = document.createElementNS(arrow.namespaceURI, 'path');
      badge = document.createElement('span');
      caption = document.createElement('span');
      symbol = document.createElementNS(arrow.namespaceURI, 'svg');
      arrow.setAttribute('viewBox', '0 0 24 26');
      arrow.setAttribute('class', 'arrow');
      arrowPath.setAttribute('d', 'M2 2L21 13Q22.6 14.5 20.6 14.8L14.2 15.5L17.5 21.5Q18 22.5 17 23L14.7 24.2Q13.7 24.7 13.2 23.7L10 17.6L6 22.4Q4.5 24 4.2 21.8Z');
      arrowPath.setAttribute('fill', '#6c50ee');
      arrowPath.setAttribute('stroke', '#fff');
      arrowPath.setAttribute('stroke-width', '1.8');
      arrowPath.setAttribute('stroke-linejoin', 'round');
      arrow.append(arrowPath);
      symbol.setAttribute('viewBox', '0 0 24 24');
      badge.className = 'badge';
      marker.append(symbol);
      const brand = document.createElement('b');
      brand.textContent = 'Kabin';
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
    }
    cursor.classList.toggle('pressing', stage === 'click' || stage === 'select');
    marker.style.left = Math.max(2 - x, Math.min(-16, innerWidth - x - 34)) + 'px';
    marker.style.top = Math.max(2 - y, Math.min(-16, innerHeight - y - 34)) + 'px';
    const width = badge.offsetWidth;
    const offset = x + 15 + width <= innerWidth - 6 ? 15 : -width - 10;
    badge.style.left = Math.max(6 - x, offset) + 'px';
    badge.style.top = y > innerHeight - 58 ? '-53px' : '24px';
    moveCursor(x, y);
    if (!hold && !glow?.isConnected) pointerTimer = setTimeout(clearPointer, 1300);
  }

  function setStage(nextStage) {
    if (!running || !Object.hasOwn(stages, nextStage)) return;
    // Let the pointer arrive and display the action while the next snapshot
    // is already being processed. New actions always supersede queued visuals.
    if (nextStage === 'read' && visualsAllowed && actionUntil > performance.now()) {
      clearTimeout(readTimer);
      readTimer = setTimeout(() => {
        const next = thinkAfterRead;
        showPointer(cursorX, cursorY, 'read');
        if (next) setStage('think');
      }, actionUntil - performance.now());
      return;
    }
    if (nextStage === 'think' && readTimer !== undefined) {
      thinkAfterRead = true;
      return;
    }
    let nextX = cursorX;
    let nextY = cursorY;
    if (nextStage === 'think' && cursorX === 25 && cursorY === 36) {
      const firstInput = elements.find(entry => entry.kind === 'fill')?.node;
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
    clearTimeout(readTimer);
    readTimer = undefined;
    thinkAfterRead = false;
    actionUntil = 0;
    document.removeEventListener('toggle', raiseCursor, true);
    document.removeEventListener('fullscreenchange', raiseCursor);
    travel?.cancel();
    travel = undefined;
    pointer?.remove();
    pointer = undefined;
  }

  function previewVisuals() {
    if (running) return false;
    beginRun(true);
    // Visual demo only. Do not touch the page's controls.
    const samples = [['read', .34, .44], ['click', .53, .39], ['fill', .47, .54], ['select', .61, .57]];
    const play = () => {
      const sample = samples.shift();
      if (!sample) return endRun();
      const [kind, x, y] = sample;
      showPointer(innerWidth * x, innerHeight * y, kind, true);
      previewTimer = setTimeout(play, 850);
    };
    play();
    return true;
  }

  let visualOwner;
  function beginRun(enabled = true, owner) {
    visualOwner = owner;
    // A real run always supersedes a preview, including its cleanup timer.
    clearTimeout(previewTimer);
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
    shadow.adoptedStyleSheets = [frameStyles];
    const frame = document.createElement('div');
    frame.className = 'frame';
    for (let side = 0; side < 4; side++) {
      const edge = document.createElement('div');
      edge.className = 'edge';
      frame.append(edge);
    }
    shadow.append(frame);
    document.documentElement.append(glow);
    showPointer(cursorX, cursorY);
    glowTimer = setTimeout(endRun, 9 * 60 * 1000);
  }

  function clearVisuals() {
    clearPointer();
    clearTimeout(glowTimer);
    glow?.remove();
    glow = undefined;
  }

  function endRun(owner) {
    if (owner && owner !== visualOwner) return;
    visualOwner = undefined;
    clearTimeout(previewTimer);
    running = false;
    revision++;
    elements = [];
    observedFocus = null;
    cancelSelector?.();
    finishSettling?.();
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

  const samples = [[.5,.5], [.2,.5], [.8,.5], [.5,.2], [.5,.8], [.2,.2], [.8,.2], [.2,.8], [.8,.8]];

  function hitPoint(node) {
    const rect = node.getBoundingClientRect();
    const left = Math.max(0, rect.left), top = Math.max(0, rect.top);
    const width = Math.min(rect.right, innerWidth) - left;
    const height = Math.min(rect.bottom, innerHeight) - top;
    if (width <= 0 || height <= 0) return;
    for (const [fx, fy] of samples) {
      const x = left + width * fx, y = top + height * fy;
      const hit = deepElementFromPoint(x, y);
      if (!deepContains(node, hit)) continue;
      // Avoid clicking the parent of a different nested control.
      const inner = hit.closest(selector);
      if (inner && inner !== node && deepContains(node, inner)) continue;
      return { x, y };
    }
  }

  function targetFor(action, observedRevision) {
    const entry = elements[action.target - 1];
    if (observedRevision !== revision || observedURL !== location.href || !entry) return;
    if (action.kind === 'hover' ? entry.kind === 'upload' : action.kind !== entry.kind) return;
    // A virtualized list can replace an item with another identically named
    // control. Only a new observation can assign an ID to the replacement.
    const { node, kind } = entry;
    if (!node.isConnected || entry.identity !== identity(node, kind)) return;
    const current = describe(node);
    if (current?.kind !== kind || current.label !== entry.label) return;
    if (kind === 'upload') {
      const rect = node.getBoundingClientRect();
      return { ...entry, x: Math.min(innerWidth - 1, Math.max(0, rect.left + rect.width / 2)),
        y: Math.min(innerHeight - 1, Math.max(0, rect.top + rect.height / 2)) };
    }
    const point = hitPoint(node);
    if (point) return { ...entry, ...point };
  }

  function clickDetails(entry) {
    const { node } = entry;
    const path = node instanceof HTMLAnchorElement ? node.pathname : '';
    const submit = node.type === 'submit' && node.form;
    let effect = '';
    if (node instanceof HTMLInputElement && node.type === 'password') effect = 'password';
    else if (node.getAttribute('autocomplete') === 'one-time-code') effect = 'otp';
    else if (path) effect = 'navigation';
    else if (submit && node.form.querySelector('input[type="search"], input[name="search_query"], [role="searchbox"]')) effect = 'search';
    else if (submit) effect = 'submit';
    else if (node.matches('[role="tab"], summary') || node.getAttribute('aria-expanded') === 'false') effect = 'disclosure';
    return { label: entry.label, effect, path };
  }

  function preview(action, observedRevision, visual = true) {
    const entry = targetFor(action, observedRevision);
    if (!entry) return { ok: false, message: 'Phần tử đã đổi hoặc bị che. Đọc lại trang.' };
    if (visual) showPointer(entry.x, entry.y, action.kind, true);
    return { ok: true, ...clickDetails(entry) };
  }

  // Register before dispatch to catch synchronous renders too. Only the next
  // observation waits, never the click itself (it may unload this document).
  let settling;
  let finishSettling;
  function watchRender() {
    finishSettling?.();
    settling = new Promise((resolve) => {
      // Two frames can finish before a deferred update (especially at 120 Hz).
      // Wait for a short quiet interval, bounded even on continuously updating pages.
      let quietTimer;
      const observer = new MutationObserver(() => {
        clearTimeout(quietTimer);
        quietTimer = setTimeout(finish, 60);
      });
      const finish = () => {
        observer.disconnect();
        clearTimeout(limit);
        clearTimeout(quietTimer);
        finishSettling = undefined;
        resolve();
      };
      finishSettling = finish;
      const limit = setTimeout(finish, 180);
      observer.observe(document.documentElement, { childList: true, subtree: true, characterData: true,
        attributes: true, attributeFilter: ['hidden', 'disabled', 'aria-expanded', 'aria-selected', 'aria-pressed', 'class', 'open'] });
    });
  }

  async function observeNext() {
    const current = revision;
    await settling;
    if (current !== revision) return null;
    setStage('read');
    return observe();
  }

  let cancelSelector;
  function waitForSelector(selector) {
    cancelSelector?.();
    return new Promise((resolve) => {
      const observer = new MutationObserver(check);
      const timeout = setTimeout(() => finish(false, 'Không thấy phần tử cần chờ.'), 3000);
      function finish(ok, message) {
        clearTimeout(timeout);
        observer.disconnect();
        cancelSelector = undefined;
        resolve({ ok, message });
      }
      function check() {
        try {
          if (document.querySelector(selector)) finish(true, 'Đã thấy phần tử cần chờ.');
        } catch {
          finish(false, 'Bộ chọn không hợp lệ. Hãy đọc lại trang.');
        }
      }
      cancelSelector = () => finish(false, 'Lượt thao tác đã dừng.');
      observer.observe(document, { childList: true, subtree: true, attributes: true });
      check();
    });
  }

  function scrollPage(pixels) {
    const x = innerWidth / 2, y = innerHeight / 2;
    showPointer(x, y, 'scroll');
    // Editors and chat apps often scroll a pane inside a fixed-size body.
    const hit = deepElementFromPoint(x, y);
    const dialog = hit?.closest(overlay);
    for (let node = hit; node; node = node.parentElement ?? node.getRootNode().host) {
      if (node === document.scrollingElement) break;
      if (node.scrollHeight > node.clientHeight && /^(auto|scroll|overlay)$/.test(getComputedStyle(node).overflowY)) {
        const before = node.scrollTop;
        node.scrollBy({ top: pixels, behavior: 'instant' });
        if (node.scrollTop !== before) return true;
      }
      if (node === dialog) return false;
    }
    const before = scrollY;
    window.scrollBy({ top: pixels, behavior: 'instant' });
    return scrollY !== before;
  }

  async function apply(action, observedRevision, expected) {
    if (observedRevision !== revision || observedURL !== location.href) {
      return { ok: false, message: 'Trang đã thay đổi. Đọc lại trang.' };
    }
    if (action.kind === 'scroll') {
      const moved = scrollPage(action.pixels);
      return { ok: moved, message: moved ? 'Đã cuộn trang.' : 'Vị trí không đổi. Kiểm tra giới hạn cuộn.' };
    }
    if (action.kind === 'keypress') {
      showPointer(cursorX, cursorY, action.kind);
      const target = focusedElement();
      if (!target || target !== observedFocus || (target !== document.body && isSensitiveField(target))) {
        return { ok: false, message: 'Ô đang nhập đã đổi hoặc không thể thao tác. Đọc lại trang.' };
      }
      const key = { enter: 'Enter', escape: 'Escape', tab: 'Tab' }[action.key?.trim().toLowerCase()];
      if (!key) return { ok: false, message: 'Phím không được hỗ trợ.' };
      if (key === 'Enter' && target !== document.body) {
        const index = elements.findIndex(entry => entry.node === target);
        if (index < 0 || !targetFor({ kind: elements[index].kind, target: index + 1 }, observedRevision)) {
          return { ok: false, message: 'Nội dung hoặc vị trí nhập đã đổi. Đọc lại trang trước khi gửi.' };
        }
      }
      let handled = false;
      const form = target.form;
      const submitted = () => { handled = true; };
      form?.addEventListener('submit', submitted, { capture: true, once: true });
      watchRender();
      for (const type of ['keydown', 'keypress', 'keyup']) {
        if (type === 'keypress' && (key !== 'Enter' || handled)) continue;
        const event = new KeyboardEvent(type, { key, code: key, bubbles: true, composed: true, cancelable: true });
        if (!target.dispatchEvent(event)) handled = true;
      }
      form?.removeEventListener('submit', submitted, true);
      if (!handled && key === 'Enter' && target instanceof HTMLInputElement &&
          target.isConnected && target.form === form && form && focusedElement() === target) {
        const submit = form.querySelector('button[type="submit"], input[type="submit"]');
        if (submit && !submit.disabled && visible(submit) && hitPoint(submit)) submit.click();
      }
      return { ok: true, message: `Đã nhấn phím ${key}.` };
    }
    if (action.kind === 'wait_for_selector') {
      showPointer(cursorX, cursorY, action.kind);
      return waitForSelector(action.text);
    }
    const entry = targetFor(action, observedRevision);
    if (!entry) return { ok: false, message: 'Phần tử đã đổi hoặc bị che. Đọc lại trang.' };
    showPointer(entry.x, entry.y, action.kind);
    if (expected) {
      const details = clickDetails(entry);
      if (details.path !== expected.path || details.effect !== expected.effect) {
        return { ok: false, message: 'Kiểu thao tác hoặc liên kết đã đổi. Đọc lại trang.' };
      }
    }
    if (action.kind === 'hover') {
      const init = { clientX: entry.x, clientY: entry.y, composed: true, bubbles: true };
      watchRender();
      entry.node.dispatchEvent(new PointerEvent('pointerover', { ...init, pointerType: 'mouse' }));
      entry.node.dispatchEvent(new MouseEvent('mouseover', init));
      entry.node.dispatchEvent(new MouseEvent('mouseenter', { ...init, bubbles: false }));
      return { ok: true, message: `Đã di chuột qua ${entry.label}.` };
    }
    if (action.kind === 'select' && entry.node instanceof HTMLSelectElement) {
      const want = (action.text ?? '').trim().toLowerCase();
      const options = Array.from(entry.node.options).filter((o) => !o.matches(':disabled') &&
        (o.value.toLowerCase() === want || o.label.trim().toLowerCase() === want));
      if (options.length !== 1) return { ok: false, message: 'Không xác định được một tùy chọn duy nhất.' };
      const [option] = options;
      entry.node.selectedIndex = option.index;
      entry.node.dispatchEvent(new Event('input', { bubbles: true }));
      entry.node.dispatchEvent(new Event('change', { bubbles: true }));
      if (!option.selected) return { ok: false, message: 'Trang chưa giữ tùy chọn. Đọc lại trang.' };
      return { ok: true, message: `Đã chọn ${option.label.trim()}.` };
    }
    if (action.kind === 'upload') {
      document.querySelectorAll('[data-kabin-upload-target]').forEach((el) => el.removeAttribute('data-kabin-upload-target'));
      entry.node.setAttribute('data-kabin-upload-target', '1');
      globalThis.__kabinUploadNode = entry.node;
      return { ok: true, message: `Sẵn sàng gắn tệp vào ${entry.label}.` };
    }
    if (action.kind === 'click' || action.kind === 'download') {
      if (action.kind === 'click') watchRender();
      if (entry.node instanceof HTMLAnchorElement && entry.node.target === '_blank') {
        entry.node.target = '_self';
      }
      entry.node.click();
      return { ok: true, message: `Đã bấm ${entry.label}. Kiểm tra kết quả trên trang.` };
    }
    const node = entry.node;
    node.focus({ preventScroll: true });
    if (focusedElement() !== node || !node.isConnected || !writable(node)) {
      return { ok: false, message: 'Không thể đặt con trỏ vào ô nhập. Đọc lại trang.' };
    }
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
    }
    // Let controlled inputs reconcile their value before reporting success.
    await Promise.resolve();
    const actual = node.isContentEditable ? node.innerText : node.value;
    const normalize = (text) => text?.replace(/\r\n?/g, '\n').replace(/\u00a0/g, ' ');
    if (!node.isConnected || normalize(actual) !== normalize(action.text)) {
      return { ok: false, message: 'Ô nhập chưa giữ đúng nội dung mới. Đọc lại trang trước khi gửi.' };
    }
    return { ok: true, message: `Đã nhập vào ${entry.label}. Chưa gửi.` };
  }

  function read() {
    return { title: clean(document.title, 180), text: visibleText() };
  }

  globalThis.kabinBrowserPage = { dom: {pageRoots, visible, hitPoint, focusedElement}, read, observe, observeNext, preview, apply, clearPointer, beginRun, previewVisuals, showRunVisuals, setStage, endRun };
})();
