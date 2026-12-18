// Run after npm run build. Exercise the bundled React UI with the desktop
// bridge stubbed so the test never controls applications or submits to AI.
import test from 'node:test';
import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import { readFile, mkdtemp, rm } from 'node:fs/promises';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

function exerciseComposer(exerciseChat) {
  // Exercise desktop URL schemes where randomUUID isn't exposed.
  Object.defineProperty(window.crypto, 'randomUUID', { value: undefined });
  const calls = [], chats = [];
  const ready = {
    generation: 1, enabled: true, platform: 'darwin', available: true, accessibility: true,
    preferences: { allowed: {}, applications: {} }, planner: true,
    apps: [
      { key: 'application:/Apps/Sample.app', name: 'Sample', path: '/Apps/Sample.app', allowed: true },
      { key: 'application:/Apps/Desk.app', name: 'Desk', path: '/Apps/Desk.app', allowed: false },
    ],
  };
  localStorage.setItem('kabin.chat.promptPreferences', JSON.stringify({
    agy: { model: 'hydrogen', modelName: 'Gemini 4 Hydrogen' },
  }));
  window.go = { main: { App: {
    ListProjects: async () => [],
    ListConversations: async () => [...chats],
    GetChatHistory: async () => ({ turns: [], hasMore: false }),
    DiscoverCLIs: async () => ['agy', 'codex'].map(id => ({
      id, name: id === 'agy' ? 'Antigravity' : 'Codex', status: 'Ready', acpArgs: [], binary: id, phase: 1,
    })),
    GetComputerUseReadiness: async () => structuredClone(ready),
    SetComputerPreference: async (key, allowed) => {
      ready.apps.find(app => app.key === key).allowed = allowed;
    },
    GetComputerTask: async () => null,
    DispatchBrowserPrompt: async () => null,
    RouteComputerPrompt: async () => 'computer',
    StartComputerTask: async req => {
      calls.push(req);
      if (!chats.length) chats.push({
        id: 'task', title: 'Test', projectId: '', mode: 'single', cliIdsJson: '["codex"]',
        capabilityPreset: 'ask_all', status: 'active', createdAt: 1, updatedAt: 1, canContinue: true,
      });
      return { conversationId: 'task', phase: 'Done', running: false, id: 'turn' + calls.length,
        runId: 'r' + calls.length, revision: 1 };
    },
  } } };
  const find = selector => document.querySelector(selector);
  const delay = ms => new Promise(resolve => setTimeout(resolve, ms));
  const enter = element => element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  addEventListener('load', async () => {
    await delay(600);
    document.body.dataset.step = 'catalog';
    find('.sidebar-computer').click();
    await delay(150);
    if (find('.cu-list').textContent.trim() !== 'Sample' || document.querySelectorAll('.cu-catalog .cu-row').length !== 2 ||
        find('.cu-settings').textContent.includes('TextEdit') || find('.cu-settings').textContent.includes('Google Chrome')) return;
    const search = find('.cu-filter input');
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(search, 'des');
    search.dispatchEvent(new Event('input', { bubbles: true }));
    await delay(100);
    document.body.dataset.step = 'toggle-app';
    if (document.querySelectorAll('.cu-catalog .cu-row').length !== 1) return;
    const desk = () => find('.cu-catalog [aria-label="Desk"]');
    desk().click();
    await delay(150);
    if (!find('.cu-list').textContent.includes('Desk') || desk().getAttribute('aria-checked') !== 'true') return;
    desk().click();
    await delay(150);
    if (find('.cu-list').textContent.includes('Desk')) return;
    find('.cu-back').click();
    await delay(100);
    document.body.dataset.step = 'select';
    find('.composer-browser').click();
    enter(find('.composer-permission button'));
    await delay(150);
    enter([...document.querySelectorAll('.choice-item')].at(-1));
    await delay(150);
    for (let i = 0; i < 3; i++) {
      document.body.dataset.step = 'send' + i;
      const area = find('.composer-frame textarea');
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set.call(area, 'tin nhắn ' + i);
      area.dispatchEvent(new Event('input', { bubbles: true }));
      await delay(100);
      find('.send-action').click();
      await delay(450);
      const req = calls[i];
      if (calls.length !== i + 1 || !/^[a-f0-9]{32}$/.test(req.id) || new Set(calls.map(c => c.id)).size !== calls.length ||
          !req.explicit || req.agent !== 'agy' || req.model !== 'hydrogen' ||
          req.conversationId !== (i ? 'task' : '')) return;
      document.body.dataset.step = 'verify' + i;
      if (!find('.composer-frame [title="Antigravity"]') || !find('.composer-frame [title="Gemini 4 Hydrogen"]') ||
          !find('.composer-browser[aria-pressed=true]') || !find('.composer-permission[data-preset=full_access]')) return;
    }
    // Exercise the same DOM driver as the packaged test with a synthetic turn.
    // Only this browser fixture supplies a simulated user decision.
    const api = window.go.main.App;
    let task = null;
    const prompt = 'Chuyển giữa hai ứng dụng rồi quay lại';
    api.StartComputerTask = async req => {
      if (req.prompt !== prompt || !req.explicit) throw new Error('wrong request');
      task = { runId: 'r4', conversationId: 'task', phase: 'approval', approval: 'token',
        preview: 'Allow? ' + prompt, revision: 1, running: true };
      return task;
    };
    api.GetComputerTask = async () => task;
    api.GetChatHistory = async () => ({ nextBefore: 0, turns: task ? [{
      runId: task.runId, prompt, status: task.running ? 'WaitingWorkers' : 'Done',
      replies: [{ agentId: 'computer', cliId: 'codex', status: task.running ? 'Thinking' : 'Done',
        text: task.running ? '' : 'Đã kiểm tra 4 bước.' }],
    }] : [] });
    let approvals = 0, canceledOnBlur = false;
    api.ResolveComputerApproval = async (id, rev, token, allow) => {
      approvals++;
      if (id !== 'r4' || rev !== 1 || token !== 'token' || !allow) throw new Error('wrong approval');
      task = { ...task, revision: 2, phase: 'Done', running: false, approval: '', preview: '' };
    };
    window.runtime = { async EventsEmit(event, stage) {
      document.body.dataset.step = stage;
      if (event === 'kabin:chat-test' && stage === 'approval') {
        const buttons = document.querySelectorAll('.cu-status button:not(.cu-stop)');
        if (buttons.length !== 2) return;
        // Losing focus during the countdown must cancel the approval.
        buttons[1].click();
        await delay(100);
        if (!buttons[1].disabled) return;
        window.dispatchEvent(new Event('blur'));
        await delay(2100);
        if (approvals !== 0 || buttons[1].disabled) return;
        canceledOnBlur = true;
        buttons[1].click();
      }
    }};
    document.body.dataset.step = 'chat-probe';
    await exerciseChat(prompt);
    if (document.body.dataset.step === 'reply' && task?.phase === 'Done' && canceledOnBlur && approvals === 1) {
      document.body.dataset.step = 'pass';
    }
  });
}

const chrome = process.env.KABIN_TEST_CHROME;
test('composer keeps settings when the task executor differs from the selected agent',
  { skip: !chrome, timeout: 20000 }, async t => {
    const profile = await mkdtemp(join(tmpdir(), 'kabin-composer-'));
    const html = await readFile(new URL('../dist/index.html', import.meta.url), 'utf8');
    const driver = await readFile(new URL('../../internal/computeruse/probe/chat.js', import.meta.url), 'utf8');
    const server = createServer(async (req, res) => {
      if (req.url === '/') {
        res.setHeader('Content-Type', 'text/html; charset=utf-8');
        res.end(html.replace('</head>', '<script>(' + exerciseComposer.toString() + ')(' + driver + ')</script></head>'));
        return;
      }
      if (!/^\/assets\/[a-zA-Z0-9._-]+$/.test(req.url)) return res.writeHead(404).end();
      try {
        const buf = await readFile(new URL('../dist' + req.url, import.meta.url));
        res.setHeader('Content-Type', req.url.endsWith('.js') ? 'text/javascript'
          : req.url.endsWith('.css') ? 'text/css' : 'application/octet-stream');
        res.end(buf);
      } catch { res.writeHead(404).end(); }
    });
    server.listen(0, '127.0.0.1');
    await once(server, 'listening');
    const child = spawn(chrome, ['--headless', '--disable-background-networking', '--no-first-run', '--disable-sync',
      '--user-data-dir=' + profile, '--virtual-time-budget=12000', '--dump-dom', 'http://127.0.0.1:' + server.address().port + '/']);
    t.after(async () => {
      if (child.exitCode === null) child.kill();
      server.close();
      await rm(profile, { force: true, recursive: true, maxRetries: 3 });
    });
    child.stderr.resume();
    let output = '';
    child.stdout.on('data', buf => { output += buf; });
    const [code] = await once(child, 'close');
    assert.equal(code, 0);
    assert.equal(output.match(/<body[^>]*data-step="([^"]+)"/)?.[1], 'pass');
  });
