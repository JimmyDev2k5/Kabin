// Keep page references private to the extension's isolated world.
(() => {
  if (globalThis.kabinSelection) return;
  let timer, owner, target;
  const clean = text => (text ?? '').normalize('NFC').trim().replace(/\s+/gu, ' ');
  const sensitive = /password|passcode|login|secret|token|otp|\bpin\b|api[ _-]?key|credit.card|cc-|cvv|cvc|one.time.code|verification.code|mật khẩu|mã (xác minh|xác nhận|bảo mật)|số thẻ|(?:\d[ -]?){13,19}/iu;
  const blocked = '[inert],[hidden],[aria-hidden=true],[aria-disabled=true],[aria-readonly=true],fieldset[disabled]';
  const fields = 'input,textarea,[contenteditable]:not([contenteditable=false])';
  const controls = fields + ',button,[role=button],a[href],[role=link],[role=tab],[role=switch],[role=radio],[role=checkbox],[role=menuitem],[role=option],h1,h2,h3,[role=heading],output,[role=status]';

  // Read labels, never the contents of an editor or a nested control.
  function caption(node) {
    if (!node || node.closest(fields) || node.closest('[hidden],[aria-hidden=true]')) return '';
    if (!node.querySelector('textarea,[contenteditable],select')) return clean(node.innerText);
    const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT);
    const parts = [];
    for (let text = walker.nextNode(); text; text = walker.nextNode()) {
      if (!text.parentElement.closest(fields + ',select,script,style,[hidden],[aria-hidden=true]')) parts.push(text.data);
    }
    return clean(parts.join(' '));
  }
  function describe(node, dom) {
    if (!(node instanceof HTMLElement) || node.matches(':disabled') || !dom.visible(node)) return;
    for (let host = node; host; host = host.getRootNode().host) {
      if (host.closest(blocked)) return;
    }
    const toggle=node.matches('input[type=checkbox],input[type=radio]');
    // Search pages commonly render the submit button as an input. Its
    // displayed caption is a label, unlike the value of a text field.
    const submit = node instanceof HTMLInputElement && node.type === 'submit';
    const editable = node.matches(fields) && !toggle && !submit;
    const rich = node.isContentEditable && node.matches('[contenteditable][role=textbox]');
    if (editable && node.closest('a[href],button,[role=button],[role=link]')) return;
    if (editable && !rich && !(node instanceof HTMLTextAreaElement) &&
        !(node instanceof HTMLInputElement && ['text','search'].includes(node.type))) return;
    if (node.parentElement?.closest('[contenteditable]') || node.readOnly ||
        !['','off','on'].includes(node.getAttribute('autocomplete') ?? '')) return;
    const rect = node.getBoundingClientRect();
    if (rect.width < (toggle ? 8 : 20) || rect.height < 10 || !dom.hitPoint(node)) return;
    const refs = node.getAttribute('aria-labelledby');
    const names = [
      refs?.split(/\s+/).map(id => caption(node.getRootNode().getElementById(id))).join(' '),
      node.getAttribute('aria-label'), Array.from(node.labels ?? [], caption).join(' '),
      node.getAttribute('placeholder'), node.title, submit ? node.value : editable ? '' : caption(node),
    ].map(clean);
    const label = names.find(Boolean) ?? '';
    if (label.length > 96 || /[\p{Cc}\p{Cf}]/u.test(label) ||
        sensitive.test([...names, node.id, node.getAttribute('name')].join(' '))) return;
    let role;
    if (editable) {
      const search = node.type === 'search' || node.matches('[role=searchbox]') ||
        node.closest('search,[role=search]') || /^(search|tìm kiếm)(?:$|[ .…])/iu.test(label);
      role = search ? 'searchbox' : 'textbox';
    } else {
      role = node.matches('output,[role=status]') ? 'status' : node.matches('h1,h2,h3,[role=heading]') ? 'heading' : node.matches('a,[role=link]') ? 'link' : 'button';
    }
    if (!label && role !== 'searchbox') return;
    const identity = JSON.stringify([role, names, node.id, node.type, node.name, node.role, refs,
      node.contentEditable, node.autocomplete, node.maxLength, node.getAttribute('form'), node.form?.action, node.form?.method]);
    return {node, role, label, identity, rich};
  }

  function scan(m, list) {
    if (location.protocol !== 'https:' || location.href !== m.url || document.hidden || !document.hasFocus()) return;
    const dom = globalThis.kabinBrowserPage.dom;
    const roots = dom.pageRoots();
    const results = [];
    let scanned = 0;
    if (roots.some(root => root.querySelector('input[type=password],[autocomplete~=one-time-code i],[aria-modal=true],dialog[open]'))) return;
    for (const root of roots) {
      for (const node of root.querySelectorAll(list ? controls : fields)) {
        if (++scanned > 1024) return list ? results : undefined; // Never infer uniqueness from a partial scan.
        const item = describe(node, dom);
        if (item && (list || item.role==="textbox" || item.role==="searchbox")) results.push(item);
        if (list && results.length === 40) return results;
      }
    }
    return results;
  }

  // Revision-scoped capabilities. Keep the element and its complete identity
  // private. Only labels, roles and coarse states go to the planner.
  let observation;
  function uiControl(item) {
    const {node,label,rich}=item;
    let role=item.role, action='', state='';
    if (role==='textbox' || role==='searchbox') {
      const empty=rich ? node.textContent==='' && (!node.hasChildNodes() ||
        (node.childNodes.length===1 && node.firstChild.nodeName==='BR')) : node.value==='';
      state=empty ? 'empty' : 'filled';
      if (empty) action='fill';
    } else if (role!=='heading' && role!=='status') {
      if (node.matches('input[type=checkbox],input[type=radio]')) role=node.type;
      else if (node.matches('[role=tab],[role=checkbox],[role=switch],[role=radio],[role=option],[role=menuitem]')) role=node.role;
      if (node.matches('input[type=checkbox],input[type=radio]')) state=node.checked?'on':'off';
      else if (node.hasAttribute('aria-checked')) state=node.getAttribute('aria-checked')==='true'?'on':'off';
      else if (node.hasAttribute('aria-selected')) state=node.getAttribute('aria-selected')==='true'?'selected':'off';
      else if (node.hasAttribute('aria-expanded')) state=node.getAttribute('aria-expanded')==='true'?'expanded':'collapsed';
      else if (node.hasAttribute('aria-pressed')) state=node.getAttribute('aria-pressed')==='true'?'on':'off';
      const link=node.closest('a[href]');
      if (!node.closest('[download],label:has(input[type=file])') &&
          (!link || link.origin===location.origin && (!link.target || link.target==='_self'))) action='click';
    }
    const confirm=Boolean(node.type==='submit' && (node.form || node instanceof HTMLInputElement) || node.matches('[formaction]'));
    return {role,label:label || 'Search',action,state,confirm};
  }
  const uiIdentity = item => JSON.stringify([item.identity,uiControl(item),item.node.href,
    item.node.target,item.node.formAction,item.node.closest('a')?.href,item.node.getAttribute('data-id')]);
  function uiStep(m,reply) {
    const previous=observation;
    observation=undefined;
    if (!m.revision || m.url!==location.href) return;
    if (m.verb==='observe' && !m.text) {
      const items=scan(m,true);
      if (!items) return;
      observation={binding:m.binding,revision:m.revision,url:m.url,items:items.map(item=>({
        node:item.node,parent:item.node.parentNode,form:item.node.form,identity:uiIdentity(item)
      }))};
      reply({ok:true,controls:items.map(uiControl)});
      return;
    }
    if (previous?.revision!==m.revision || previous.binding!==m.binding || previous.url!==m.url ||
        !Number.isInteger(m.index) || !previous.items[m.index]) return;
    const entry=previous.items[m.index];
    const current=()=>{
      const item=scan(m,true)?.[m.index];
      if (!item || item.node!==entry.node || item.node.parentNode!==entry.parent ||
          item.node.form!==entry.form || uiIdentity(item)!==entry.identity) return;
      return item;
    };
    const item=current();
    if (!item || uiControl(item).action!==m.verb) return;
    const node=item.node;
    if (m.verb==='click' && !m.text) {
      node.click();
      reply({ok:true});
      return;
    }
    if (m.verb!=='fill' || typeof m.text!=='string' || !m.text.trim() ||
        [...m.text].length>256 || /[\p{Cc}\p{Cf}]/u.test(m.text) ||
        (node.maxLength>=0 && node.maxLength<m.text.length)) return;
    node.focus({preventScroll:true});
    const dom=globalThis.kabinBrowserPage.dom;
    if (!current() || dom.focusedElement()!==node) return;
    const verified=()=> {
      const fresh=describe(node,dom);
      return fresh?.identity===item.identity && node.parentNode===entry.parent && node.form===entry.form &&
        location.href===m.url && document.hasFocus() && dom.focusedElement()===node &&
        (item.rich ? node.textContent : node.value)===m.text;
    };
    setText(node,item.rich,m.text);
    if (!verified()) return;
    node.dispatchEvent(new InputEvent('input',{bubbles:true,composed:true,inputType:'insertText',data:m.text}));
    reply({ok:verified()});
  }

  function setText(field,rich,text) {
    if (rich) field.textContent=text;
    else {
      const proto = field instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      Object.getOwnPropertyDescriptor(proto,'value').set.call(field,text);
    }
  }

  function domStep(m, reply) {
    const dom = globalThis.kabinBrowserPage.dom;
    if (m.verb === 'list' && !m.text && !m.label) {
      const items = scan(m, true);
      if (items) reply({ok:true, controls:items.map(({role,label}) => ({role,label}))});
      return;
    }
    const resolve = label => {
      const matches = scan(m, false)?.filter(item => label
        ? item.label.toLowerCase() === label.toLowerCase() : item.role === 'searchbox');
      if (matches?.length === 1) return matches[0];
    };
    const value = item => item.rich ? item.node.textContent : item.node.value;
    const empty = item => value(item) === '' && (!item.rich || !item.node.hasChildNodes() ||
      (item.node.childNodes.length === 1 && item.node.firstChild.nodeName === 'BR'));
    if (m.verb === 'inspect' && !m.text) {
      target = undefined;
      const label = clean(m.label);
      if (m.label && !label) return;
      const item = resolve(label);
      if (!item || !empty(item)) return;
      target = {...item, requested:label, parent:item.node.parentNode, form:item.node.form, binding:m.binding, phase:'inspect'};
      reply({ok:true});
      return;
    }
    if (!target || target.binding !== m.binding || m.label) return;
    const saved = target;
    target = undefined;
    const field = saved.node;
    const same = () => {
      const current = resolve(saved.requested);
      return current?.node === field && current.identity === saved.identity && field.parentNode === saved.parent && field.form === saved.form;
    };
    const focused = () => same() && dom.focusedElement() === field;
    if (!same() || !empty(saved)) return;
    if (m.verb === 'focus' && saved.phase === 'inspect' && !m.text) {
      field.focus({preventScroll:true});
      if (!focused() || !empty(saved)) return;
      field.click();
      if (!focused() || !empty(saved)) return;
      target = {...saved, phase:'focus'};
      reply({ok:true});
      return;
    }
    if (m.verb !== 'fill' || saved.phase !== 'focus' || dom.focusedElement() !== field ||
        typeof m.text !== 'string' || !m.text.trim() || [...m.text].length > 256 ||
        /[\p{Cc}\p{Cf}]/u.test(m.text) || (field.maxLength >= 0 && field.maxLength < m.text.length)) return;
    setText(field,saved.rich,m.text);
    if (!focused() || value(saved) !== m.text) return;
    field.dispatchEvent(new InputEvent('input',{bubbles:true,composed:true,inputType:'insertText',data:m.text}));
    reply({ok:focused() && value(saved) === m.text});
  }
  const clear = () => {
    if (!timer) return;
    clearTimeout(timer);
    timer = undefined;
    globalThis.kabinBrowserPage?.endRun(owner);
  };
  globalThis.kabinSelection = (m, sender, reply) => {
    if (sender.id !== chrome.runtime.id || !m.binding || m.binding !== globalThis.kabinBinding) return;
    if (m.type === 'kabin_ui') return uiStep(m,reply);
    if (m.type === 'kabin_dom') return domStep(m,reply);
    if (m.type === 'kabin_clear') { observation=undefined; target=undefined; clear(); reply(true); return; }
    if (m.type === 'kabin_outline' && location.href === m.url && document.hasFocus()) {
      clear();
      if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
        owner = m.binding;
        globalThis.kabinBrowserPage.beginRun(true, owner);
        globalThis.kabinBrowserPage.setStage('read');
        timer = setTimeout(clear, 900);
      }
      reply(true);
      return;
    }
    if (m.type !== 'kabin_selection' || location.href !== m.url ||
        document.hidden || !document.hasFocus()) return;
    const selection = window.getSelection();
    if (!selection || selection.rangeCount !== 1 || selection.isCollapsed) return;
    const range = selection.getRangeAt(0);
    const node = range.commonAncestorContainer;
    const parent = node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement;
    const forbidden = 'form,input,textarea,[contenteditable],[role=textbox],[aria-hidden=true],script,style';
    if (!parent || parent.closest(forbidden) || parent.querySelector(forbidden)) return;
    const text = selection.toString().trim();
    if (text.length > 0 && text.length <= 4096) reply({text});
  };
  chrome.runtime.onMessage.addListener(globalThis.kabinSelection);
})();
