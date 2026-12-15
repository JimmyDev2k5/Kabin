// Deep DOM Micro-Bug Auditor for Kabin Build QA.
// Runs inside page.evaluate() to detect subtle pixel-level, contrast, clipping,
// overlap, offscreen, i18n leak, and asset issues.
window.__KABIN_QA_AUDIT__ = (options = {}) => {
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const findings = [];

  const cssPath = (el) => {
    if (!el || el.nodeType !== 1) return '';
    if (el.id) return '#' + el.id;
    const parts = [];
    let cur = el;
    while (cur && cur.nodeType === 1 && parts.length < 4) {
      let sel = cur.tagName.toLowerCase();
      const cls = typeof cur.className === 'string'
        ? cur.className.trim().split(/\s+/).filter(Boolean).slice(0, 2).join('.')
        : '';
      if (cls) sel += '.' + cls;
      parts.unshift(sel);
      cur = cur.parentElement;
    }
    return parts.join(' > ');
  };

  const isVisible = (el) => {
    if (!el || el.nodeType !== 1) return false;
    const style = getComputedStyle(el);
    if (style.display === 'none' || style.visibility === 'hidden' || parseFloat(style.opacity) === 0) return false;
    const rect = el.getBoundingClientRect();
    return rect.width > 0.5 && rect.height > 0.5;
  };

  const isClippedByAncestor = (el) => {
    let cur = el.parentElement;
    while (cur && cur !== document.body) {
      const st = getComputedStyle(cur);
      if (st.display === 'none' || st.visibility === 'hidden' || parseFloat(st.opacity) === 0) return true;
      if (cur.hasAttribute('hidden')) return true;
      cur = cur.parentElement;
    }
    return false;
  };

  const pushFinding = (severity, category, message, el, extra = {}) => {
    const rect = el ? el.getBoundingClientRect() : null;
    findings.push({
      severity,
      category,
      message,
      selector: el ? cssPath(el) : 'document',
      text: el ? (el.innerText || el.getAttribute('aria-label') || '').trim().slice(0, 80) : '',
      rect: rect ? {
        x: Math.round(rect.left),
        y: Math.round(rect.top),
        w: Math.round(rect.width),
        h: Math.round(rect.height),
      } : null,
      ...extra,
    });
  };

  // 1. Horizontal page overflow (even 1px)
  const docOverflow = document.documentElement.scrollWidth - vw;
  if (docOverflow > 1) {
    pushFinding('high', 'horizontal-overflow',
      `Document horizontal overflow by ${docOverflow}px (scrollWidth=${document.documentElement.scrollWidth}, innerWidth=${vw})`,
      document.documentElement);
  }

  // 2. Broken images & empty canvases
  for (const img of document.querySelectorAll('img')) {
    if (isVisible(img) && (!img.complete || img.naturalWidth === 0)) {
      pushFinding('high', 'broken-image', `Broken image: ${img.getAttribute('src') || 'no src'}`, img);
    }
  }
  for (const canvas of document.querySelectorAll('canvas')) {
    if (isVisible(canvas) && (canvas.width === 0 || canvas.height === 0)) {
      pushFinding('high', 'empty-canvas', `Canvas has 0 dimension (${canvas.width}x${canvas.height})`, canvas);
    }
  }

  // 3. Interactive controls: offscreen, tiny hit target, silent clipping, overlap
  const interactiveSelector = 'button, a[href], input, textarea, select, summary, [role="button"], [role="tab"]';
  const interactiveEls = Array.from(document.querySelectorAll(interactiveSelector))
    .filter((el) => isVisible(el) && !isClippedByAncestor(el));

  const rects = [];
  for (const el of interactiveEls) {
    const r = el.getBoundingClientRect();
    const st = getComputedStyle(el);

    // Offscreen / clipped at viewport edge
    if (r.right > vw + 2 || r.bottom > vh + 2 || r.left < -2 || r.top < -2) {
      pushFinding('medium', 'offscreen-control',
        `Interactive control extends outside viewport (${Math.round(r.left)},${Math.round(r.top)}..${Math.round(r.right)},${Math.round(r.bottom)} vs ${vw}x${vh})`,
        el);
    }

    // Tiny hit target (< 20px)
    if ((r.width < 20 || r.height < 20) && el.tagName !== 'INPUT') {
      pushFinding('low', 'tiny-hit-target',
        `Small interactive target (${Math.round(r.width)}x${Math.round(r.height)}px < 20px)`,
        el);
    }

    // Silent text clipping inside buttons/tabs
    if ((el.tagName === 'BUTTON' || el.getAttribute('role') === 'tab') &&
        (st.overflowX === 'hidden' || st.overflow === 'hidden') &&
        st.textOverflow !== 'ellipsis' &&
        el.scrollWidth > el.clientWidth + 3) {
      pushFinding('medium', 'clipped-label',
        `Button/tab text clipped silently (scrollWidth=${el.scrollWidth} > clientWidth=${el.clientWidth})`,
        el);
    }

    rects.push({ el, r, z: st.zIndex });
  }

  // Pairwise overlap among visible interactive controls
  for (let i = 0; i < rects.length; i++) {
    for (let j = i + 1; j < rects.length; j++) {
      const a = rects[i];
      const b = rects[j];
      if (a.el.contains(b.el) || b.el.contains(a.el)) continue;
      // Skip if either is inside a floating popover/modal/menu and the other is behind it
      if (a.el.closest('.menu-surface, [role="dialog"], .choice-popover') !==
          b.el.closest('.menu-surface, [role="dialog"], .choice-popover')) continue;

      const ox = Math.max(0, Math.min(a.r.right, b.r.right) - Math.max(a.r.left, b.r.left));
      const oy = Math.max(0, Math.min(a.r.bottom, b.r.bottom) - Math.max(a.r.top, b.r.top));
      if (ox > 3 && oy > 3 && (ox * oy) > 16) {
        pushFinding('high', 'control-overlap',
          `Interactive controls overlap by ${Math.round(ox)}x${Math.round(oy)}px`,
          a.el, { otherSelector: cssPath(b.el) });
      }
    }
  }

  // 4. i18n & template leak scan
  const leakPatterns = [
    { name: 'unresolved-placeholder', re: /\{[a-zA-Z0-9_]+\}/ },
    { name: 'undefined-or-nan', re: /\b(undefined|NaN|\[object Object\])\b/ },
  ];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    const val = (node.nodeValue || '').trim();
    if (!val) continue;
    const parent = node.parentElement;
    if (!parent || !isVisible(parent) || isClippedByAncestor(parent)) continue;
    if (parent.closest('pre, code')) continue; // Ignore code blocks in chat

    for (const pat of leakPatterns) {
      if (pat.re.test(val)) {
        pushFinding('high', 'i18n-or-state-leak',
          `Suspicious text leak (${pat.name}): "${val.slice(0, 60)}"`,
          parent);
      }
    }
  }

  // 5. Contrast micro-check on visible buttons, headings, and labels
  const parseRgb = (str) => {
    const m = str.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([\d.]+))?\)/);
    if (!m) return null;
    return { r: +m[1], g: +m[2], b: +m[3], a: m[4] !== undefined ? +m[4] : 1 };
  };
  const relLum = ({ r, g, b }) => {
    const f = (c) => {
      const s = c / 255;
      return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
    };
    return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
  };
  const contrastRatio = (c1, c2) => {
    const l1 = relLum(c1);
    const l2 = relLum(c2);
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
  };
  const effectiveBg = (el) => {
    let cur = el;
    while (cur && cur.nodeType === 1) {
      const bg = parseRgb(getComputedStyle(cur).backgroundColor);
      if (bg && bg.a > 0.2) return bg;
      cur = cur.parentElement;
    }
    return { r: 255, g: 255, b: 255, a: 1 };
  };

  if (options.checkContrast !== false) {
    const textEls = document.querySelectorAll('button, h1, h2, h3, .run-status, .sidebar-item, .sidebar-empty');
    for (const el of textEls) {
      if (!isVisible(el) || isClippedByAncestor(el)) continue;
      if (!(el.innerText || '').trim()) continue;
      const st = getComputedStyle(el);
      const fg = parseRgb(st.color);
      const bg = effectiveBg(el);
      if (!fg || !bg) continue;
      const ratio = contrastRatio(fg, bg);
      const fontSize = parseFloat(st.fontSize) || 14;
      const minRatio = fontSize >= 18 ? 3.0 : 4.2;
      if (ratio < minRatio) {
        pushFinding('low', 'low-contrast',
          `Low contrast ratio ${ratio.toFixed(2)}:1 (< ${minRatio}:1) fg=${st.color} bg=rgb(${bg.r},${bg.g},${bg.b})`,
          el);
      }
    }
  }

  return {
    viewport: { width: vw, height: vh },
    findingCount: findings.length,
    findings,
  };
};
