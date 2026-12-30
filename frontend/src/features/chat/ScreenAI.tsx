import { VisualGuide } from './VisualGuide';
import type { GuideAPI } from './guideSession';
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import {
  ArrowUp,
  Keyboard,
  Bot,
  HardDrive,
  ChevronDown,
  Monitor,
  Minus,
  ImagePlus,
  ArrowUpRight,
  Check,
  Copy,
  MessageCircle,
  ScanLine,
  ScanEye,
  ListChecks,
  Clock3,
  PenLine,
  Languages,
  ChartColumn,
  CodeXml,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react';
import type {
  AgentPromptOptions,
  ChatPage,
  PromptPreference,
  SendPromptReq,
  SendPromptResult,
} from '../../types/kabin';
import { useKabinStore } from '../../stores/useKabinStore';
import logo from '../../assets/kabin-liquid.png';
import { ChatMarkdown } from './ChatMarkdown';
import { suggestions } from './screenRequests';
import './screen-ai.css';
import './screen-settings.css';

function ScreenThinking({ label }: { label: string }) {
  return (
    <span className="sa-thinking" role="status">
      <span className="sa-orb" aria-hidden="true">
        <Sparkles size={15} strokeWidth={2.2} />
      </span>
      {label}
      <span className="sa-dots" aria-hidden="true">
        <i />
        <i />
        <i />
      </span>
    </span>
  );
}

function suggestionIcon(text: string) {
  if (/checklist|công việc|danh sách|list/i.test(text)) return ListChecks;
  if (/giờ|hạn|khi nào|deadline/i.test(text)) return Clock3;
  if (/dịch|translate/i.test(text)) return Languages;
  if (/soạn|email|viết|trả lời|draft|reply|dời lịch/i.test(text)) return PenLine;
  if (/biểu đồ|chart|tăng|tổng/i.test(text)) return ChartColumn;
  if (/code|lỗi|debug|fix/i.test(text)) return CodeXml;
  return Sparkles;
}
export interface Bridge extends GuideAPI {
  OpenScreenPanel?(payload: string): Promise<boolean>;
  ShowScreenWorkspace?(): Promise<void>;
  SaveChatHTML?(source: string): Promise<void>;
  ChooseScreenImage(): Promise<string>;
  OpenScreenPermission?(): Promise<void>;
  CaptureRegion(): Promise<string>;
  RegisterScreenShortcut(key: string, limit: number): Promise<boolean>;
  GetAgentPromptOptions(id: string, model: string): Promise<AgentPromptOptions>;
  ScreenCaptureAllowed(): Promise<boolean>;
  ScreenStorage(): Promise<number>;
  ScreenImages(): Promise<{ id: string; title: string; bytes: number }[]>;
  RemoveScreenImage(id: string): Promise<void>;
  ScreenSuggestions(key: string, id: string, model: string, data: string, locale: string): Promise<string[]>;
  CancelScreenSuggestions(key: string): Promise<void>;
  SendPrompt(req: SendPromptReq & { screenAI: true; screenLimit: number }): Promise<SendPromptResult>;
  GetChatHistory(id: string, before: number): Promise<ChatPage>;
}
type Desktop = {
  go?: { main?: { App?: Bridge } };
  runtime?: {
    BrowserOpenURL?(url: string): void;
    EventsOn?(event: string, cb: (png?: string, issue?: string) => void): () => void;
  };
};
type Config = { shortcut: string; agent: string; model: string; limit: number; auto: boolean };
const defaults: Config = { shortcut: 'Alt+Shift+K', agent: '', model: '', limit: 1000, auto: true };
const prefKey = 'kabin.screen.settings';
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));
const modifiers = ['Alt', 'Shift', 'Control', 'Meta'] as const;
const displayKey = (s: string) => s.replace('Control', 'Ctrl').replace('Meta', '⌘').split('+').join(' + ');
function loadConfig(): Config {
  try {
    return { ...defaults, ...JSON.parse(localStorage.getItem(prefKey) || '{}') };
  } catch {
    return defaults;
  }
}
function register(api: Bridge, key: string, limit: number) {
  const parts = key.split('+');
  const flags = modifiers.reduce((n, m, i) => (parts.includes(m) ? n | (1 << i) : n), 0);
  return api.RegisterScreenShortcut(String.fromCharCode(65 + flags) + parts[parts.length - 1], limit);
}
type Target = { id: string; name: string; model: string };
export interface FloatingSelection {
  png: string;
  destination: Target;
  usage: number;
  config: Config;
  vi: boolean;
}
interface Props {
  floating?: FloatingSelection;
  sendPanel?: (op: string, extra?: Record<string, unknown>) => Promise<unknown>;
  vi: boolean;
  preferences: Record<string, PromptPreference>;
  refresh: () => Promise<void>;
  reloadChat?: () => void;
}

export function ScreenAI(props: Props) {
  const api = (window as unknown as Desktop).go?.main?.App;
  if (!api?.ScreenSuggestions) return null;
  return <ScreenPanel {...props} api={api} />;
}

export function ScreenPanel({
  vi,
  preferences,
  refresh,
  reloadChat,
  api,
  floating,
  sendPanel,
}: Props & { api: Bridge }) {
  const t = (vn: string, en: string) => (vi ? vn : en);
  const runtime = (window as unknown as Desktop).runtime;
  const agents = useKabinStore((s) => s.clis).filter((c) => c.status === 'Ready');
  const [config, setConfig] = useState(() => floating?.config ?? loadConfig());
  const [detached, setDetached] = useState(false);
  const pendingPanel = useRef<FloatingSelection>();
  const [edit, setEdit] = useState(config);
  const [models, setModels] = useState<AgentPromptOptions>();
  const [pendingImage, setPendingImage] = useState('');
  const [removing, setRemoving] = useState(false);
  const [removeError, setRemoveError] = useState('');
  const [images, setImages] = useState<Awaited<ReturnType<Bridge['ScreenImages']>>>([]);
  const [recording, setRecording] = useState(false);
  const [custom, setCustom] = useState(false);

  const [view, setView] = useState<
    'resolving' | 'issue' | 'off' | 'settings' | 'prepare' | 'capture' | 'ask'
  >('off');
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');
  const [captureAllowed, setCaptureAllowed] = useState<boolean>();
  const [keyError, setKeyError] = useState(false);
  const [captures, setCaptures] = useState<string[]>([]);
  const [selected, setSelected] = useState(0);
  const [capturing, setCapturing] = useState(false);
  const [captureError, setCaptureError] = useState('');
  const savedCount = useRef(0);
  const data = captures[selected];
  const [target, setTarget] = useState<Target>();
  const [guide, setGuide] = useState(false);
  const [draft, setDraft] = useState('');
  const [choices, setChoices] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);
  const [folded, setFolded] = useState(false);
  const [copied, setCopied] = useState(false);
  const [minimized, setMinimized] = useState(false);
  const [busy, setBusy] = useState(false);
  const [messages, setMessages] = useState<{ q: string; a: string }[]>([]);
  const input = useRef<HTMLInputElement>(null);
  const dialog = useRef<HTMLDialogElement>(null);
  const feed = useRef<HTMLDivElement>(null);
  const generation = useRef(0);
  const cancel = useRef<() => void>(() => {});
  const sending = useRef(false);
  const conversation = useRef('');
  const launch = useRef<(png?: string, issue?: string) => void>(() => {});
  const full = t(
    'Bộ nhớ Screen AI đã đầy hoặc không đủ chỗ. Tăng giới hạn hoặc xóa ảnh đã lưu.',
    'Insufficient Screen AI space. Raise the limit or remove saved images.',
  );
  const conflict = t(
    'Không đăng ký được phím tắt. Chọn tổ hợp khác.',
    'Shortcut unavailable. Choose another combination.',
  );
  const used = images.reduce((n, image) => n + image.bytes, 0);

  useEffect(() => {
    if (floating) {
      const expand = () => setFolded(false);
      window.addEventListener('screen-expand', expand);
      setTarget(floating.destination);
      beginQuestions(floating.png, floating.destination, floating.usage, generation.current);
      return () => window.removeEventListener('screen-expand', expand);
    }
    const handler = () => launch.current();
    window.addEventListener('screen-start', handler);
    const off = runtime?.EventsOn?.('kabin:screen', (png, issue) => launch.current(png, issue));
    return () => {
      window.removeEventListener('screen-start', handler);
      off?.();
      generation.current++;
      cancel.current();
    };
  }, []);
  useEffect(() => {
    if (floating) return;
    // Keep the hotkey reserved, but ignore it while editing settings or asking.
    void register(api, config.shortcut, view === 'off' && !detached ? config.limit * 1e6 : 0)
      .then((ok) => setKeyError(!ok))
      .catch(() => setKeyError(true));
  }, [config, view === 'off', detached]);
  useEffect(() => {
    const panel = dialog.current;
    if (!panel) return;
    if (view === 'off' || view === 'resolving') panel.close();
    else if (view === 'ask') {
      // A modal prepare/permission dialog must leave the top layer before show().
      if (panel.open) panel.close();
      panel.show();
    } else if (!panel.open) panel.showModal();
  }, [view]);
  useEffect(() => {
    if (view === 'ask' && !folded) input.current?.focus({ preventScroll: true });
  }, [view, folded]);
  useEffect(() => {
    if (feed.current) feed.current.scrollTop = feed.current.scrollHeight;
  }, [messages, busy, minimized, folded]);
  useEffect(() => {
    if (view !== 'settings') return;
    let active = true;
    const check = () => {
      void api
        .ScreenCaptureAllowed()
        .then((allowed) => {
          if (active) setCaptureAllowed(allowed);
        })
        .catch(() => {
          if (active) setCaptureAllowed(undefined);
        });
    };
    check();
    window.addEventListener('focus', check);
    return () => {
      active = false;
      window.removeEventListener('focus', check);
    };
  }, [api, view]);
  useEffect(() => {
    if (view !== 'settings' || !edit.agent) return;
    let valid = true;
    setModels(undefined);
    api
      .GetAgentPromptOptions(edit.agent, '')
      .then((opts) => {
        if (valid) setModels(opts);
      })
      .catch(() => {
        if (valid) setError(t('Không đọc được model.', 'Unable to load models.'));
      });
    return () => {
      valid = false;
    };
  }, [view, edit.agent]);
  useEffect(() => {
    if (floating || !api.OpenScreenPanel) return;
    const host = window as Window & {
      kabinScreenRequest?: (req: { op: string; args: unknown[] }) => Promise<unknown>;
    };
    host.kabinScreenRequest = async ({ op, args }) => {
      if (!pendingPanel.current) throw new Error('No active Screen AI panel');
      if (op === 'refresh') {
        await refresh();
        return true;
      }
      switch (op) {
        case 'openLink': {
          const href = args[0];
          if (typeof href !== 'string' || !/^https?:\/\//i.test(href)) return false;
          runtime?.BrowserOpenURL?.(new URL(href).href);
          return true;
        }
        case 'CaptureRegion':
        case 'ScreenStorage':
        case 'ScreenSuggestions':
        case 'CancelScreenSuggestions':
        case 'VisualGuideQuestion':
        case 'VisualGuideStep':
        case 'CancelVisualGuide':
        case 'SendPrompt':
        case 'GetChatHistory':
        case 'SaveChatHTML': {
          const fn = api[op] as (...values: unknown[]) => Promise<unknown>;
          try {
            return { value: (await fn(...args)) ?? null };
          } catch (err) {
            return { error: String(err) };
          }
        }
        default:
          throw new Error('Unsupported panel action');
      }
    };
    const ended = () => {
      void api.CancelVisualGuide?.('').catch(() => {});
      pendingPanel.current = undefined;
      setDetached(false);
    };
    const failed = () => {
      const item = pendingPanel.current;
      if (!item) return;
      void api.ShowScreenWorkspace?.();
      pendingPanel.current = undefined;
      beginQuestions(item.png, item.destination, item.usage, generation.current, true);
    };
    window.addEventListener('screen-panel-closed', ended);
    window.addEventListener('screen-panel-failed', failed);
    return () => {
      delete host.kabinScreenRequest;
      window.removeEventListener('screen-panel-closed', ended);
      window.removeEventListener('screen-panel-failed', failed);
    };
  }, [api, refresh, floating]);
  const showAnswer = !minimized && (messages.length > 0 || busy || !!error);
  useEffect(() => {
    if (!sendPanel || guide || view !== 'ask') return;
    const layout = dialog.current?.querySelector<HTMLElement>('.sa-layout');
    if (!layout) return;
    const report = () =>
      void sendPanel('size', {
        height: layout.offsetHeight + 1,
        split: showAnswer,
        compact: folded,
      });
    const observer = new ResizeObserver(report);
    observer.observe(layout);
    report();
    return () => observer.disconnect();
  }, [sendPanel, view, folded, showAnswer, guide]);
  function close() {
    setGuide(false);
    setFolded(false);
    setCopied(false);
    setMinimized(false);
    generation.current++;
    cancel.current();
    if (sendPanel) void sendPanel('close');
    conversation.current = '';
    sending.current = false;
    setView('off');
    setTarget(undefined);
    setMessages([]);
    setChoices([]);
    setDraft('');
    setCaptures([]);
    savedCount.current = 0;
    setSelected(0);
    setCapturing(false);
    setCaptureError('');
    setError('');
    setLoading(false);
    setBusy(false);
  }
  async function removeImage(id: string) {
    if (removing || id !== pendingImage) return;
    setRemoving(true);
    setRemoveError('');
    try {
      await api.RemoveScreenImage(id);
      setImages((list) => list.filter((image) => image.id !== id));
      setPendingImage('');
      setError((message) => (message === full ? '' : message));
      if (useKabinStore.getState().activeConversationId === id) reloadChat?.();
    } catch (err) {
      setRemoveError(
        String(err).includes('screen image in use')
          ? t(
              'AI đang dùng ảnh. Hãy thử lại khi AI trả lời xong.',
              'Wait until the agent finishes using this image.',
            )
          : t('Không xóa được ảnh. Vui lòng thử lại.', 'Unable to delete image. Please try again.'),
      );
    } finally {
      setRemoving(false);
    }
  }
  function settings(message = '') {
    if (message) void api.ShowScreenWorkspace?.();
    close();
    setPendingImage('');
    setRemoveError('');
    setRecording(false);
    setCustom(![512, 1000, 2000, 5000].includes(config.limit));
    setEdit(config);
    setView('settings');
    setError(message);
    api
      .ScreenImages()
      .then((list) => setImages(list || []))
      .catch(() => setError(t('Không đọc được bộ nhớ.', 'Storage unavailable.')));
  }
  async function save() {
    if (!Number.isSafeInteger(edit.limit) || edit.limit < 1 || edit.limit > 1000000) return;
    if (!(await register(api, edit.shortcut, 0))) {
      setError(conflict);
      return;
    }
    localStorage.setItem(prefKey, JSON.stringify(edit));
    setKeyError(false);
    setConfig(edit);
    close();
  }
  async function useImage() {
    if (!target) return;
    const token = ++generation.current;
    try {
      const data = await api.ChooseScreenImage();
      if (!data || token !== generation.current) return;
      const usage = await api.ScreenStorage();
      if (token !== generation.current) return;
      setError('');
      beginQuestions(data, target, usage, token);
    } catch {
      if (token === generation.current)
        setError(t('Chọn ảnh PNG hợp lệ, tối đa 10 MiB.', 'Choose a valid PNG up to 10 MiB.'));
    }
  }
  async function start(selection?: string, issue?: string) {
    if (pendingPanel.current) {
      void api.OpenScreenPanel?.('');
      return;
    }
    if (
      view !== 'off' ||
      dialog.current?.open ||
      (!selection && !issue && document.querySelector('dialog[open]'))
    )
      return;
    const token = ++generation.current;
    setView(selection ? 'resolving' : 'prepare');
    setNotice(t('Đang kiểm tra agent hỗ trợ ảnh…', 'Checking image support…'));
    try {
      if (issue === 'storage') {
        settings(t('Không đọc được bộ nhớ.', 'Storage unavailable.'));
        return;
      }
      const usage = await api.ScreenStorage();
      if (token !== generation.current) return;
      if (issue === 'full' || usage >= config.limit * 1e6) {
        settings(full);
        return;
      }
      const ids = config.agent ? [config.agent] : useKabinStore.getState().composerCliIds;
      let destination: Target | undefined;
      for (const id of ids) {
        const model = config.agent ? config.model : preferences[id]?.model || '';
        const options = await api.GetAgentPromptOptions(id, model).catch(() => undefined);
        if (token !== generation.current) return;
        if (options?.images) {
          destination = {
            id,
            model: model || options.model?.current || '',
            name: agents.find((c) => c.id === id)?.name || id,
          };
          break;
        }
      }
      if (!destination) {
        settings(t('Chọn agent đã đăng nhập và hỗ trợ ảnh.', 'Choose a signed-in agent with image support.'));
        return;
      }
      if (!selection) setTarget(destination);
      if (issue) throw new Error(issue);
      if (!selection) {
        setNotice(t('Khoanh vùng cần hỏi. Esc để hủy.', 'Select a region. Esc cancels.'));
        setView('capture');
      }
      const png = selection || (await api.CaptureRegion());
      if (token !== generation.current) return;
      if (!png) {
        close();
        return;
      }
      beginQuestions(png, destination, usage, token);
    } catch (err) {
      if (token !== generation.current) return;
      if (selection) void api.ShowScreenWorkspace?.();
      const reason = String(err);
      setView('issue');
      setNotice(
        reason.includes('screen recording permission')
          ? 'permission'
          : reason.includes('attachmentLimit')
            ? 'limit'
            : 'failure',
      );
    }
  }
  function beginQuestions(png: string, destination: Target, usage: number, token: number, fallback = false) {
    if (usage + png.length > config.limit * 1e6) {
      settings(full);
      return;
    }
    if (!floating && !fallback && api.OpenScreenPanel && /Mac/.test(navigator.platform)) {
      const item = { png, destination, usage, config, vi };
      pendingPanel.current = item;
      setDetached(true);
      setView('off');
      void api
        .OpenScreenPanel(JSON.stringify(item))
        .catch(() => false)
        .then((opened) => {
          if (opened || item !== pendingPanel.current) return;
          pendingPanel.current = undefined;
          setDetached(false);
          void api.ShowScreenWorkspace?.();
          beginQuestions(png, destination, usage, token, true);
        });
      return;
    }
    setTarget(destination);
    setCaptures([png]);
    setSelected(0);
    savedCount.current = 0;
    setView('ask');
    recommend(png, destination, token);
  }
  function recommend(png: string, destination: Target, token: number) {
    cancel.current();
    setChoices([]);
    if (!config.auto) return;
    setLoading(true);
    const id = Date.now() + '-' + token;
    cancel.current = suggestions(
      api.ScreenSuggestions(id, destination.id, destination.model, png, vi ? 'vi' : 'en'),
      () => {
        void api.CancelScreenSuggestions(id).catch(() => {});
      },
      (list) => {
        if (generation.current === token) {
          setChoices(list);
          setLoading(false);
        }
      },
    );
  }
  launch.current = (png, issue) => void start(png, issue);

  async function captureMore() {
    if (!target || busy || sending.current || capturing || captures.length >= 5) return;
    const token = generation.current;
    setCapturing(true);
    setCaptureError('');
    try {
      const used = await api.ScreenStorage();
      if (token !== generation.current) return;
      const pending = captures.slice(savedCount.current).reduce((sum, img) => sum + img.length, 0);
      const available = config.limit * 1e6 - used - pending;
      if (available <= 0) {
        setCaptureError(full);
        return;
      }
      const png = await api.CaptureRegion();
      if (!png || token !== generation.current) return;
      if (png.length > available) {
        setCaptureError(full);
        return;
      }
      const next = [...captures, png];
      if (
        next.reduce((n, img) => n + Math.floor((img.replace(/=+$/, '').length * 3) / 4), 0) >
        10 * 1024 * 1024
      ) {
        setCaptureError(
          t('Tổng ảnh vượt 10 MiB. Hãy khoanh vùng nhỏ hơn.', 'Images exceed 10 MiB. Select a smaller area.'),
        );
        return;
      }
      setCaptures(next);
      setSelected(next.length - 1);
      recommend(png, target, ++generation.current);
    } catch (e) {
      if (token === generation.current)
        setCaptureError(
          String(e).includes('attachmentLimit')
            ? t('Ảnh vượt 10 MiB.', 'Image exceeds 10 MiB.')
            : t(
                'Chưa chụp được ảnh. Kiểm tra quyền ghi màn hình.',
                'Capture failed. Check screen recording permission.',
              ),
        );
    } finally {
      setCapturing(false);
      input.current?.focus();
    }
  }
  async function ask(question: string, fromChip = false) {
    const q = question.trim();
    if (!target || !data || !q || capturing || sending.current) return;
    sending.current = true;
    const token = generation.current;
    cancel.current();
    setLoading(false);
    setMinimized(false);
    setCopied(false);
    setBusy(true);
    setError('');
    input.current?.focus();
    try {
      const result = await api.SendPrompt({
        screenAI: true,
        screenLimit: config.limit * 1e6,
        conversationId: conversation.current || undefined,
        projectId: '',
        repoDir: '',
        mode: 'single',
        cliIds: [target.id],
        capabilityPreset: 'ask_all',
        prompt: q,
        selections: { [target.id]: { model: target.model } },
        locale: vi ? 'vi' : 'en',
        attachments: captures
          .slice(savedCount.current)
          .map((data, i) => ({
            name: 'Screen-' + (savedCount.current + i + 1) + '.png',
            mimeType: 'image/png',
            data,
            size: Math.floor((data.length * 3) / 4),
          })),
      });
      void refresh().catch(() => {});
      if (token !== generation.current) return;
      conversation.current = result.conversationId;
      savedCount.current = captures.length;
      if (!fromChip) setDraft((old) => (old === question ? '' : old));
      setMessages((old) => [...old, { q, a: '' }]);
      while (token === generation.current) {
        const page = await api.GetChatHistory(result.conversationId, 0);
        if (token !== generation.current) return;
        const turn = page.turns?.find((x) => x.runId === result.runId);
        if (!turn) throw new Error('unavailable');
        const reply = turn.replies?.[0];
        if (turn.status !== 'WaitingWorkers') {
          if (!reply?.text) throw new Error('no response');
          setMessages((old) => [...old.slice(0, -1), { q, a: reply.text }]);
          break;
        }
        await wait(450);
      }
    } catch (e) {
      if (token !== generation.current) return;
      setError(
        String(e).includes('screen storage full')
          ? full
          : t(
              'Không nhận được câu trả lời. Kiểm tra agent và lịch sử Chat.',
              'No answer received. Check the agent and Chat history.',
            ),
      );
      if (!fromChip) setDraft((old) => old || question);
    } finally {
      if (token === generation.current) {
        sending.current = false;
        setBusy(false);
      }
    }
  }
  function beginGuide() {
    if (!floating || !sendPanel || busy || capturing) return;
    cancel.current();
    setLoading(false);
    setGuide(true);
  }
  function leaveGuide() {
    setGuide(false);
    setFolded(false);
    setTimeout(() => input.current?.focus(), 100);
  }
  const lastAnswer = messages[messages.length - 1]?.a;
  async function copyAnswer() {
    if (!lastAnswer) return;
    try {
      const copy = (window as unknown as { runtime?: { ClipboardSetText?: (s: string) => Promise<boolean> } })
        .runtime?.ClipboardSetText;
      if (!copy || !(await copy(lastAnswer))) await navigator.clipboard.writeText(lastAnswer);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      setError(t('Không thể sao chép.', 'Copy failed.'));
    }
  }
  const panelAction = folded
    ? t('Mở Screen AI', 'Expand Screen AI')
    : t('Thu gọn Screen AI', 'Minimize Screen AI');
  return (
    <>
      {!floating && (
        <button
          className="activity-toggle"
          type="button"
          onClick={() =>
            detached ? void api.OpenScreenPanel?.('') : view === 'ask' ? setFolded(!folded) : settings()
          }
          title={
            detached
              ? t('Mở Screen AI', 'Expand Screen AI')
              : view === 'ask'
                ? panelAction
                : keyError
                  ? conflict
                  : t('Cài đặt Screen AI', 'Screen AI settings')
          }
          aria-label={
            detached
              ? t('Mở Screen AI', 'Expand Screen AI')
              : view === 'ask'
                ? panelAction
                : 'Screen AI Settings'
          }
        >
          <ScanLine size={18} />
          {keyError && '!'}
        </button>
      )}
      {createPortal(
        <dialog
          ref={dialog}
          className={view === 'ask' ? 'sa-dialog sa-stage' : 'sa-dialog sa-preferences'}
          data-view={view}
          data-folded={folded}
          data-guide={guide}
          onKeyDown={(event) => {
            if (!guide && view === 'ask' && event.key === 'Escape' && !event.nativeEvent.isComposing) {
              event.stopPropagation();
              setFolded(true);
            }
          }}
          aria-label="Screen AI"
          onCancel={(e) => {
            e.preventDefault();
            close();
          }}
        >
          {view !== 'ask' && (
            <>
              <header className="sp-head">
                <img src={logo} alt="" />
                <h2>{view === 'settings' ? t('Cài đặt Screen AI', 'Screen AI settings') : 'Screen AI'}</h2>
                <button aria-label={t('Đóng', 'Close')} onClick={close}>
                  <X size={18} />
                </button>
              </header>
              {view === 'issue' && (
                <div className="sp-issue">
                  <span className="sp-symbol">
                    <Monitor size={24} />
                  </span>
                  <h3>
                    {notice === 'permission'
                      ? t('Cho phép Kabin chụp màn hình', 'Allow screen capture')
                      : notice === 'limit'
                        ? t('Vùng ảnh quá lớn', 'Selection too large')
                        : t('Chưa chụp được ảnh', 'Couldn’t capture the screen')}
                  </h3>
                  <p>
                    {notice === 'permission'
                      ? t(
                          'Bật kabin trong mục Ghi màn hình & âm thanh hệ thống của macOS, sau đó mở lại ứng dụng.',
                          'Enable kabin in Screen & System Audio Recording in macOS, then reopen the app.',
                        )
                      : notice === 'limit'
                        ? t('Chọn vùng nhỏ hơn 10 MiB.', 'Select a smaller area under 10 MiB.')
                        : t('Hãy thử lại hoặc chọn một ảnh PNG.', 'Try again or choose a PNG image.')}
                  </p>
                  {notice === 'permission' && api.OpenScreenPermission && (
                    <button
                      className="sp-save"
                      onClick={() =>
                        void api.OpenScreenPermission!().catch(() =>
                          setError(
                            t(
                              'Mở Cài đặt hệ thống → Quyền riêng tư & Bảo mật.',
                              'Open System Settings → Privacy & Security.',
                            ),
                          ),
                        )
                      }
                    >
                      {t('Mở cài đặt macOS', 'Open System Settings')}
                      <ArrowUpRight size={16} />
                    </button>
                  )}
                  {target && (
                    <>
                      <button className="sp-import" onClick={() => void useImage()}>
                        <ImagePlus size={17} />
                        {t('Dùng ảnh PNG có sẵn', 'Use a PNG instead')}
                      </button>
                      <small>
                        {config.auto
                          ? t('Ảnh bạn chọn sẽ được gửi tới ', 'Selected image will be sent to ') +
                            target.name +
                            '.'
                          : t('Chỉ gửi ảnh khi bạn đặt câu hỏi.', 'Only sent when you ask a question.')}
                      </small>
                    </>
                  )}
                </div>
              )}
              {(view === 'prepare' || view === 'capture') && (
                <div className="sp-prepare" role="status">
                  <span className="sp-symbol">
                    <ScanLine size={23} />
                  </span>
                  <div>
                    {target && (
                      <strong>
                        {target.name} · {target.model}
                      </strong>
                    )}
                    <p>{notice}</p>
                  </div>
                </div>
              )}
              {view === 'settings' && (
                <>
                  <div className="sp-controls">
                    <div className="sp-row">
                      <Keyboard />
                      <div>
                        <b>{t('Phím tắt', 'Keyboard shortcut')}</b>
                        <small>
                          {keyError
                            ? conflict
                            : t('Đã đăng ký phím tắt toàn hệ thống', 'Global shortcut registered')}
                        </small>
                      </div>
                      <button
                        className="sp-keys"
                        aria-label={t('Đổi phím tắt', 'Change shortcut')}
                        onClick={() => setRecording(true)}
                        onBlur={() => setRecording(false)}
                        onKeyDown={(e) => {
                          if (e.key === 'Tab') return;
                          if (e.key === 'Escape') {
                            if (recording) {
                              e.preventDefault();
                              setRecording(false);
                            }
                            return;
                          }
                          if (!recording) return;
                          e.preventDefault();
                          e.stopPropagation();
                          if (!/^Key[A-Z]$/.test(e.code) || !(e.metaKey || e.ctrlKey || e.altKey)) return;
                          setEdit({
                            ...edit,
                            shortcut: [
                              ...modifiers.filter((m) => e.getModifierState(m)),
                              e.code.slice(-1),
                            ].join('+'),
                          });
                          setRecording(false);
                        }}
                      >
                        {recording
                          ? t('Nhấn tổ hợp phím…', 'Press keys…')
                          : displayKey(edit.shortcut)
                              .split(' + ')
                              .map((k) => (
                                <kbd key={k}>
                                  {/Mac/.test(navigator.platform) && k === 'Alt'
                                    ? '⌥ Option'
                                    : k === 'Shift'
                                      ? '⇧ Shift'
                                      : k}
                                </kbd>
                              ))}
                      </button>
                    </div>
                    {captureAllowed !== undefined && /Mac/.test(navigator.platform) && (
                      <div className="sp-row">
                        <Monitor />
                        <div>
                          <b>{t('Quyền chụp màn hình', 'Screen recording')}</b>
                          <small>
                            {captureAllowed
                              ? t('Đã cấp quyền', 'Allowed')
                              : t('Bật cho Kabin rồi mở lại ứng dụng', 'Allow Kabin, then reopen the app')}
                          </small>
                        </div>
                        {!captureAllowed && (
                          <button
                            className="sp-keys"
                            onClick={() =>
                              void api
                                .OpenScreenPermission?.()
                                .catch(() =>
                                  setError(
                                    t(
                                      'Mở Cài đặt hệ thống → Quyền riêng tư & Bảo mật.',
                                      'Open System Settings → Privacy & Security.',
                                    ),
                                  ),
                                )
                            }
                          >
                            {t('Cài đặt macOS', 'System Settings')} <ArrowUpRight size={15} />
                          </button>
                        )}
                      </div>
                    )}
                    <div className="sp-row">
                      <Bot />
                      <div>
                        <b>Agent</b>
                        <small>{t('Đọc ảnh và trả lời câu hỏi', 'Reads images and answers questions')}</small>
                      </div>
                      <div className="sp-select">
                        <select
                          aria-label="Agent"
                          value={edit.agent}
                          onChange={(e) => setEdit({ ...edit, agent: e.target.value, model: '' })}
                        >
                          <option value="">{t('Theo Chat', 'Follow Chat')}</option>
                          {agents.map((a) => (
                            <option key={a.id} value={a.id}>
                              {a.name}
                            </option>
                          ))}
                        </select>
                        <ChevronDown />
                      </div>
                    </div>
                    {edit.agent && (
                      <div className="sp-row">
                        <Bot />
                        <div>
                          <b>Model</b>
                        </div>
                        <div className="sp-select">
                          <select
                            aria-label="Model"
                            value={edit.model}
                            onChange={(e) => setEdit({ ...edit, model: e.target.value })}
                          >
                            <option value="">{t('Mặc định', 'Agent default')}</option>
                            {models?.model?.choices.map((m) => (
                              <option key={m.value} value={m.value}>
                                {m.name}
                              </option>
                            ))}
                          </select>
                          <ChevronDown />
                        </div>
                      </div>
                    )}
                    <div className="sp-row">
                      <Sparkles />
                      <div>
                        <b>{t('Gợi ý tự động', 'Auto-suggestions')}</b>
                        <small>
                          {t(
                            'Gửi vùng ảnh cho agent ngay khi thả chuột.',
                            'Send the selection to your agent on release.',
                          )}
                        </small>
                      </div>
                      <button
                        className="sp-switch"
                        role="switch"
                        aria-label={t('Gợi ý tự động', 'Auto-suggestions')}
                        aria-checked={edit.auto}
                        onClick={() => setEdit({ ...edit, auto: !edit.auto })}
                      >
                        <span />
                      </button>
                    </div>
                    <div className="sp-storage">
                      <div className="sp-row">
                        <HardDrive />
                        <div>
                          <b>{t('Bộ nhớ ảnh', 'Image storage')}</b>
                          <small>
                            {used ? (used / 1e6).toFixed(2) : '0'} MB {t('đã dùng', 'used')} ·{' '}
                            {t('Không tự xóa', 'No auto-delete')}
                          </small>
                        </div>
                        <div className="sp-select">
                          <select
                            aria-label={t('Giới hạn bộ nhớ', 'Storage limit')}
                            value={custom ? 'custom' : edit.limit}
                            onChange={(e) => {
                              const value = e.target.value;
                              setCustom(value === 'custom');
                              if (value !== 'custom') setEdit({ ...edit, limit: Number(value) });
                            }}
                          >
                            {[512, 1000, 2000, 5000].map((n) => (
                              <option key={n} value={n}>
                                {n < 1000 ? n + ' MB' : n / 1000 + ' GB'}
                              </option>
                            ))}
                            <option value="custom">{t('Tùy chỉnh', 'Custom')}</option>
                          </select>
                          <ChevronDown />
                        </div>
                      </div>
                      {custom && (
                        <label className="sp-limit">
                          {t('Giới hạn (MB)', 'Limit (MB)')}
                          <input
                            type="number"
                            min={1}
                            max={1000000}
                            value={edit.limit || ''}
                            onChange={(e) => setEdit({ ...edit, limit: Number(e.target.value) })}
                          />
                        </label>
                      )}
                      <div className="sp-track">
                        <div
                          style={{ width: Math.min(100, (used / Math.max(1, edit.limit * 1e6)) * 100) + '%' }}
                        />
                      </div>
                      {images.length > 0 && (
                        <details
                          open={used >= config.limit * 1e6}
                          onToggle={(e) => {
                            if (!e.currentTarget.open) setPendingImage('');
                          }}
                        >
                          <summary>
                            {t('Quản lý ảnh', 'Manage images')} ({images.length})
                          </summary>
                          <div className="sp-files">
                            {images.map((im) => (
                              <div key={im.id}>
                                <div className="sp-file">
                                  <span title={im.title}>{im.title}</span>
                                  <small>{(im.bytes / 1e6).toFixed(2)} MB</small>
                                  <button
                                    type="button"
                                    disabled={removing}
                                    aria-expanded={pendingImage === im.id}
                                    aria-label={t('Xóa ảnh', 'Delete image') + ' · ' + im.title}
                                    onClick={() => {
                                      setRemoveError('');
                                      setPendingImage(pendingImage === im.id ? '' : im.id);
                                    }}
                                  >
                                    <Trash2 size={16} />
                                  </button>
                                </div>
                                {pendingImage === im.id && (
                                  <div
                                    className="sp-confirm"
                                    ref={(node) => node?.scrollIntoView({ block: 'nearest' })}
                                  >
                                    <p>
                                      {t(
                                        'Xóa vĩnh viễn ảnh này? Nội dung chat vẫn được giữ lại.',
                                        'Permanently delete this image? The chat will be kept.',
                                      )}
                                    </p>
                                    {removeError && <p role="alert">{removeError}</p>}
                                    <div>
                                      <button
                                        type="button"
                                        disabled={removing}
                                        onClick={() => setPendingImage('')}
                                      >
                                        {t('Hủy', 'Cancel')}
                                      </button>
                                      <button
                                        type="button"
                                        disabled={removing}
                                        onClick={() => void removeImage(im.id)}
                                      >
                                        {removing
                                          ? t('Đang xóa…', 'Deleting…')
                                          : t('Xóa ảnh', 'Delete image')}
                                      </button>
                                    </div>
                                  </div>
                                )}
                              </div>
                            ))}
                          </div>
                        </details>
                      )}
                    </div>
                  </div>
                  {keyError && <p role="alert">{conflict}</p>}
                  <footer className="sp-actions">
                    <button onClick={close}>{t('Hủy', 'Cancel')}</button>
                    <button
                      className="sp-save"
                      disabled={!Number.isSafeInteger(edit.limit) || edit.limit < 1 || edit.limit > 1000000}
                      onClick={() => void save().catch(() => setError(conflict))}
                    >
                      {t('Lưu thay đổi', 'Save changes')}
                    </button>
                  </footer>
                </>
              )}
            </>
          )}
          {view === 'ask' && guide && sendPanel && target && (
            <VisualGuide
              api={api}
              panel={sendPanel}
              vi={vi}
              target={target}
              initial={draft.trim() || messages[messages.length - 1]?.q || ''}
              close={close}
              back={leaveGuide}
            />
          )}
          {view === 'ask' && !guide && (
            <div className="sa-layout" data-split={showAnswer && !folded}>
              <div className="sa-close">
                {' '}
                {target && !folded && (
                  <span className="sa-drag">
                    {target.name}
                    {target.model ? ' · ' + target.model : ''}
                  </span>
                )}
                <button
                  className="sa-fold"
                  onClick={() => setFolded(!folded)}
                  aria-label={
                    folded
                      ? t('Mở Screen AI', 'Expand Screen AI')
                      : t('Thu gọn Screen AI', 'Minimize Screen AI')
                  }
                >
                  {folded && <img className="sa-brand" src={logo} alt="Kabin" draggable={false} />}
                  {folded && (loading || busy) && (
                    <span className="sa-dots">
                      <i />
                      <i />
                      <i />
                    </span>
                  )}
                  {!folded && <Minus size={16} />}
                </button>
                <button hidden={folded} aria-label={t('Đóng Screen AI', 'Close Screen AI')} onClick={close}>
                  <X size={17} />
                </button>
              </div>
              <div className="sa-left" hidden={folded}>
                <div className="sa-region">
                  <img
                    className="sa-crop"
                    alt={t('Vùng đã chọn', 'Selected region')}
                    src={'data:image/png;base64,' + data}
                  />
                  <i />
                  <i />
                  <i />
                  <i />
                </div>
                <div className="sa-bar">
                  <div className="sa-gallery">
                    {floating && sendPanel && (
                      <button type="button" className="vg-launch" disabled={busy || capturing} onClick={beginGuide}>
                        <ScanEye size={16} /> Visual Guide
                      </button>
                    )}
                    {captures.length > 1 &&
                      captures.map((img, i) => (
                        <button
                          key={i}
                          type="button"
                          aria-pressed={i === selected}
                          aria-label={t('Xem ảnh ', 'View capture ') + (i + 1)}
                          onClick={() => setSelected(i)}
                        >
                          <img src={'data:image/png;base64,' + img} alt="" />
                          <span>{i + 1}</span>
                        </button>
                      ))}
                    <button
                      className="sa-add"
                      type="button"
                      disabled={busy || capturing || captures.length >= 5}
                      onClick={() => void captureMore()}
                      title={t('Tối đa 5 ảnh, tổng 10 MiB', 'Up to 5 images, 10 MiB total')}
                    >
                      <ImagePlus size={16} />
                      {captures.length >= 5
                        ? t('Đã đủ 5 ảnh', '5 images added')
                        : t('Chụp thêm', 'Add capture')}
                    </button>
                  </div>
                  {captureError && <p role="alert">{captureError}</p>}
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      void ask(draft);
                    }}
                  >
                    <img width="23" height="23" src={logo} alt="" draggable={false} />
                    <input
                      ref={input}
                      aria-label="Ask Kabin"
                      value={draft}
                      placeholder={
                        messages.length
                          ? t('Hỏi tiếp về vùng đã chọn…', 'Ask a follow-up…')
                          : t('Bạn muốn làm gì với vùng này?', 'Ask about the selection…')
                      }
                      onChange={(e) => setDraft(e.target.value)}
                    />
                    {minimized && (messages.length > 0 || busy || !!error) && (
                      <button
                        type="button"
                        aria-label={t('Xem câu trả lời', 'Show answer')}
                        onClick={() => setMinimized(false)}
                      >
                        <MessageCircle size={17} />
                      </button>
                    )}
                    <button type="submit" disabled={!draft.trim() || busy} aria-label={t('Gửi', 'Send')}>
                      <ArrowUp size={18} />
                    </button>
                  </form>
                  {loading && (
                    <div className="sa-wait">
                      <ScreenThinking label={t('Đang tìm gợi ý', 'Finding suggestions')} />
                    </div>
                  )}
                  {!!choices.length && (
                    <div className="sa-choices">
                      {choices.map((q) => {
                        const Glyph = suggestionIcon(q);
                        return (
                          <button
                            key={q}
                            title={q}
                            disabled={busy}
                            aria-pressed={messages[messages.length - 1]?.q === q}
                            onMouseDown={(e) => e.preventDefault()}
                            onClick={() => void ask(q, true)}
                          >
                            <Glyph size={15} />
                            <span>{q}</span>
                          </button>
                        );
                      })}
                    </div>
                  )}
                </div>
              </div>
              {showAnswer && (
                <aside className="sa-answer" hidden={folded}>
                  <div className="sa-header">
                    <img src={logo} alt="" />
                    <b>Kabin</b>
                    <small>Screen AI</small>
                    <button
                      type="button"
                      aria-label={t('Ẩn câu trả lời', 'Hide answer')}
                      onClick={() => setMinimized(true)}
                    >
                      <X size={17} />
                    </button>
                  </div>
                  <div className="sa-body" ref={feed} aria-live="polite">
                    {messages.map((m, i) => (
                      <div key={i} className="sa-turn">
                        <div className="sa-question">{m.q}</div>
                        {m.a && (
                          <div className="sa-text">
                            <ChatMarkdown text={m.a} compactLinks />
                          </div>
                        )}
                      </div>
                    ))}
                    {busy && <ScreenThinking label={t('Kabin đang suy nghĩ', 'Kabin is thinking')} />}
                    {error && <p role="alert">{error}</p>}
                  </div>
                  <div className="sa-actions">
                    <button type="button" disabled={!lastAnswer || busy} onClick={() => void copyAnswer()}>
                      {copied ? <Check size={17} /> : <Copy size={17} />}
                      {copied ? t('Đã chép', 'Copied') : t('Sao chép', 'Copy')}
                    </button>
                    <button type="button" onClick={() => input.current?.focus()}>
                      <MessageCircle size={17} />
                      {t('Hỏi tiếp', 'Ask again')}
                    </button>
                  </div>
                </aside>
              )}
            </div>
          )}
          {view !== 'ask' && error && <p role="alert">{error}</p>}
        </dialog>,
        document.body,
      )}
    </>
  );
}
