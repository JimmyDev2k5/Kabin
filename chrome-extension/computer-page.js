// Keep page references private to the extension's isolated world.
(() => {
  if (globalThis.kabinSelection) return;
  let timer, owner, qa, search;
  function searchStep(m,reply) {
    const getField = () => {
      if (location.protocol !== 'https:' || location.href !== m.url || !document.hasFocus() ||
          document.hidden || document.querySelector('input[type=password],input[autocomplete=one-time-code],[aria-modal=true],dialog[open]')) return;
      const inputs = document.querySelectorAll('input[type=search]');
      if (inputs.length !== 1) return;
      const node = inputs[0];
      if (node.disabled || node.readOnly || node.closest('[inert],[hidden],[aria-hidden=true],fieldset[disabled]') ||
          !['','off','on'].includes(node.autocomplete) || /password|login|secret|token|otp|credit.card/i.test(node.name+' '+node.id)) return;
      const box = node.getBoundingClientRect();
      if (!node.checkVisibility({opacityProperty:true,visibilityProperty:true}) ||
          box.width < 20 || box.height < 10 || document.elementFromPoint(box.x+box.width/2,box.y+box.height/2)!==node) return;
      return node;
    };
    const field=getField();
    if (!field || field.value !== '') return;
    const identity = () => JSON.stringify([field.id,field.name,field.placeholder,field.getAttribute('aria-label'),
      field.form?.action,field.form?.method,field.maxLength,field.getAttribute('form')]);
    if (m.verb==='inspect' && !m.text) {
      search={field,identity:identity(),binding:m.binding,phase:'inspect'};
      reply({ok:true});
      return;
    }
    if (!search || search.binding!==m.binding || field!==search.field || identity()!==search.identity) return;
    if (m.verb==='focus' && search.phase==='inspect' && !m.text) {
      search.phase='spent';
      field.focus({preventScroll:true});
      if (getField()!==field || document.activeElement!==field || field.value || identity()!==search.identity) return;
      field.click();
      if (getField()!==field || document.activeElement!==field || field.value || identity()!==search.identity) return;
      search.phase='focus';
      reply({ok:true});
      return;
    }
    if (m.verb!=='fill' || search.phase!=='focus' || document.activeElement!==field ||
        typeof m.text!=='string' || !m.text.trim() || [...m.text].length>256 ||
        /[\p{Cc}\p{Cf}]/u.test(m.text) || (field.maxLength>=0 && field.maxLength<m.text.length)) return;
    const original = search.identity;
    search=undefined;
    const setter=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;
    setter.call(field,m.text);
    if (getField()!==field || field.value!==m.text || identity()!==original) return;
    field.dispatchEvent(new InputEvent('input',{bubbles:true,composed:true,inputType:'insertText',data:m.text}));
    reply({ok:getField()===field && field.value===m.text && identity()===original});
  }
  const sample = 'KB-01 · Lỗi dấu tiếng Việt\nKB-02 · Mất tiêu điểm\nKB-03 · Tên tệp trùng';
  function qaStep(m, reply) {
    if (!/^http:\/\/127\.0\.0\.1:\d{4,5}\/$/.test(location.href) || location.href !== m.url ||
        document.hidden || !document.hasFocus()) return;
    const body = document.body;
    const id = body.dataset.qaFixture;
    const field = document.getElementById('draft');
    const team = document.getElementById('qa-team');
    const list = document.getElementById('qa-items');
    const send = document.getElementById('send');
    const outcome = document.querySelector('output');
    if (!id || body.dataset.qaAttempt || outcome?.textContent !== '' ||
        !(field instanceof HTMLTextAreaElement) || field.disabled || field.readOnly ||
        team?.innerText !== 'Nhóm QA · Dữ liệu thử nghiệm' || list?.innerText !== sample ||
        !(send instanceof HTMLButtonElement) || send.disabled || send.innerText !== 'Gửi thử') return;
    if (m.verb === 'read' && !field.value) {
      qa = {id,field,team,list,send,outcome,binding:m.binding};
      reply({text:list.innerText});
      return;
    }
    if (qa?.binding !== m.binding || qa.id !== id || qa.field !== field || qa.team !== team ||
        qa.list !== list || qa.send !== send || qa.outcome !== outcome) return;
    if (m.verb === 'draft' && !field.value && !qa.drafted) {
      field.value = list.innerText;
      qa.drafted = true;
      reply({text:field.value});
      return;
    }
    if (m.verb !== 'send' || !qa.drafted || field.value !== sample) return;
    qa = undefined;
    // The fixture disables the button synchronously and records the first attempt.
    send.click();
    if (body.dataset.qaAttempt !== id || !send.disabled) return;
    const deadline = performance.now() + 6000;
    const check = () => {
      if (outcome.textContent === 'accepted' && body.dataset.qaAttempt === id) reply({text:'accepted'});
      else if (performance.now() >= deadline) reply(null);
      else setTimeout(check, 50);
    };
    check();
    return true;
  }
  const clear = () => {
    if (!timer) return;
    clearTimeout(timer);
    timer = undefined;
    globalThis.kabinBrowserPage?.endRun(owner);
  };
  globalThis.kabinSelection = (m, sender, reply) => {
    if (sender.id !== chrome.runtime.id || !m.binding || m.binding !== globalThis.kabinBinding) return;
    if (m.type === 'kabin_search') return searchStep(m,reply);
    if (m.type === 'kabin_qa') return qaStep(m,reply);
    if (m.type === 'kabin_clear') { search=undefined; qa=undefined; clear(); reply(true); return; }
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
