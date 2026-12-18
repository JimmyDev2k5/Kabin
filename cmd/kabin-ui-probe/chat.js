async function exerciseChat(prompt) {
  const find = selector => document.querySelector(selector);
  const report = stage => window.runtime.EventsEmit('kabin:chat-test', stage);
  const wait = async (test, ms = 15000) => {
    const deadline = Date.now() + ms;
    do {
      const result = test();
      if (result) return result;
      await new Promise(resolve => setTimeout(resolve, 100));
    } while (Date.now() < deadline);
    throw new Error('timeout');
  };
  let step = 'tool';
  try {
    const tool = await wait(() => find('.composer-browser[title="Computer Use"]:not(:disabled)'));
    if (tool.getAttribute('aria-pressed') !== 'true') tool.click();
    await wait(() => find('.composer-frame .cu-hint .cu-allowed'));
    report('selected Computer Use');
    step = 'composer';
    const area = await wait(() => find('.composer-frame textarea'));
    if (area.value || find('.composer-frame .composer-attachments')) return report('failed: nonempty draft');
    area.focus();
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set.call(area, prompt);
    area.dispatchEvent(new Event('input', { bubbles: true }));
    step = 'send';
    const send = await wait(() => find('.composer-frame button.send-action[type=submit]:not(:disabled)'));
    if (area.value !== prompt || !find('.composer-browser[aria-pressed=true][title="Computer Use"]')) {
      return report('failed: changed draft or tool');
    }
    send.click();
    report('sent');
    step = 'approval';
    await wait(() => find('.cu-status pre')?.textContent.includes(prompt) &&
      find('.chat-turn .chat-user p')?.textContent === prompt &&
      find('.cu-status .composer-control:not(.cu-stop):not(:disabled)'));
    report('approval');
    step = 'reply';
    await wait(() => find('.chat-turn .chat-answer')?.textContent.includes('Đã kiểm tra 4 bước.') &&
      !find('.cu-status'), 210000);
    if (document.querySelectorAll('.chat-turn').length !== 1) return report('failed: duplicate turn');
    report('reply');
  } catch {
    report('failed: ' + step);
  }
}
