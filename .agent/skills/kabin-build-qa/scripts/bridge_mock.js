// Deterministic Wails Bridge & Runtime Harness for Kabin Build QA.
// Injected via Playwright addInitScript() so the built frontend/dist runs
// in complete isolation without touching source code or %LOCALAPPDATA%\Kabin\kabin.db.
(() => {
  const now = Date.now();
  const listeners = new Map();

  const emitEvent = (name, payload) => {
    const fns = listeners.get(name) || [];
    for (const fn of fns) {
      try { fn(payload); } catch (e) { console.error('[QA Bridge] listener error', name, e); }
    }
  };

  const mockProjects = [
    { id: 'proj-kabin', name: 'Kabin', repoDir: 'E:\\Kabin', createdAt: now - 86400000 },
    { id: 'proj-long', name: 'very-long-repository-name-for-truncation-audit', repoDir: 'E:\\Projects\\very-long-repository-name-for-truncation-audit', createdAt: now - 43200000 },
  ];

  const mockClis = [
    { id: 'claude', name: 'Claude Code', status: 'Ready', version: '2.1.0', supportsImages: true },
    { id: 'codex', name: 'Codex CLI', status: 'Ready', version: '0.9.4', supportsImages: true },
    { id: 'gemini', name: 'Gemini CLI', status: 'NotInstalled', version: '', supportsImages: true },
  ];

  const mockConversations = [
    {
      id: 'conv-1',
      projectId: 'proj-kabin',
      title: 'Audit layout overlap and long Vietnamese strings in desktop UI',
      mode: 'single',
      cliIdsJson: '["claude"]',
      agentProfile: 'architect',
      status: 'done',
      createdAt: now - 3600000,
    },
    {
      id: 'conv-2',
      projectId: 'proj-kabin',
      title: 'Fan-out comparison across multiple agents with a super long conversation title that might clip',
      mode: 'fanout',
      cliIdsJson: '["claude","codex"]',
      agentProfile: '',
      status: 'applied',
      createdAt: now - 1800000,
    },
    {
      id: 'conv-general',
      projectId: '',
      title: 'example.com',
      mode: 'single',
      cliIdsJson: '["browser"]',
      agentProfile: '',
      status: 'done',
      createdAt: now - 900000,
    },
  ];

  const mockHistory = {
    'conv-1': {
      turns: [
        {
          runId: 'run-1',
          prompt: 'Kiểm tra các lỗi hiển thị nhỏ nhất trên giao diện Kabin và đề xuất sửa lỗi.',
          createdAt: now - 3500000,
          status: 'Done',
          replies: [
            {
              cliId: 'claude',
              agentName: 'Claude Code',
              status: 'Done',
              text: '### Kết quả kiểm tra\n\n- Kiểm tra **overflow** ở bảng markdown và code block dài:\n\n```ts\nconst veryLongIdentifierNameForHorizontalScrollAudit = "https://example.com/some/very/long/path/that/should/wrap/or/scroll/cleanly/without/breaking/layout";\n```\n\n| Thành phần | Trạng thái | Ghi chú |\n| --- | --- | --- |\n| Sidebar | OK | Không tràn ngang |\n| PromptComposer | OK | Giữ draft khi lỗi |',
              tools: [
                { id: 't1', name: 'read_file', title: 'Read App.tsx', status: 'done' },
              ],
            },
          ],
        },
      ],
      nextBefore: 0,
    },
  };

  window.__KABIN_QA_INJECT_SEND_ERROR__ = false;
  window.__KABIN_QA_SEND_COUNT__ = 0;

  window.runtime = {
    EventsOn: (name, cb) => {
      if (!listeners.has(name)) listeners.set(name, []);
      listeners.get(name).push(cb);
      return () => {
        const arr = listeners.get(name) || [];
        const idx = arr.indexOf(cb);
        if (idx >= 0) arr.splice(idx, 1);
      };
    },
    EventsOnMultiple: (name, cb) => window.runtime.EventsOn(name, cb),
    EventsOff: (name) => listeners.delete(name),
    EventsEmit: (name, data) => emitEvent(name, data),
    LogInfo: () => {},
    LogError: () => {},
  };

  window.go = {
    main: {
      App: {
        DiscoverCLIs: async () => mockClis,
        ListProjects: async () => mockProjects,
        ListConversations: async (projectId) =>
          projectId ? mockConversations.filter((c) => c.projectId === projectId || !c.projectId) : mockConversations,
        GetChatHistory: async (convId) => mockHistory[convId] || { turns: [], nextBefore: 0 },
        GetChatAttachmentPreviews: async () => [],
        GetChatGeneratedFilePreview: async () => ({}),
        GetLatestBrowserChatUpdate: async () => null,
        GetSTTConfig: async () => ({ enabled: false }),
        GetDefaultACP: async () => ({ cliId: 'claude', model: 'claude-sonnet-4', effort: 'medium' }),
        SetDefaultACP: async () => {},
        GetAgentPromptOptions: async () => ({
          models: [
            { id: 'claude-sonnet-4', name: 'Claude Sonnet 4' },
            { id: 'claude-opus-4', name: 'Claude Opus 4' },
          ],
          efforts: [
            { id: 'low', name: 'Low' },
            { id: 'medium', name: 'Medium' },
            { id: 'high', name: 'High' },
          ],
        }),
        ListAgentProfiles: async () => [
          {
            profile: { id: 'architect', name: 'Architect', role: 'System Design', cliId: 'claude', color: '#2b7a78' },
            assigned: true,
            status: 'Idle',
          },
          {
            profile: { id: 'reviewer', name: 'Reviewer', role: 'QA & Diffs', cliId: 'codex', color: '#d97706' },
            assigned: true,
            status: 'Idle',
          },
        ],
        GetBrowserTask: async () => null,
        SendPrompt: async (req) => {
          window.__KABIN_QA_SEND_COUNT__ += 1;
          if (window.__KABIN_QA_INJECT_SEND_ERROR__) {
            throw new Error('QA Simulated Send Failure: backend unavailable');
          }
          return {
            runId: 'run-qa-' + window.__KABIN_QA_SEND_COUNT__,
            conversationId: req?.conversationId || 'conv-qa-new',
          };
        },
        CancelRun: async () => {},
        DeleteConversation: async () => {},
        RenameConversation: async () => {},
        ClearAllChats: async () => {},
        SelectRepoDirForLanguage: async () => '',
        SelectRepoDir: async () => '',
        PinProject: async (repoDir) => ({ id: 'proj-new', name: 'NewRepo', repoDir, createdAt: Date.now() }),
        InstallAdapter: async () => {},
        UpdateAgent: async () => {},
        ApplyConversation: async () => {},
      },
    },
  };
})();
