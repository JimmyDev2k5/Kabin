import { useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  ArrowUp,
  Check,
  ChevronDown,
  Copy,
  Eye,
  EyeOff,
  LoaderCircle,
  MessageCircle,
  Minus,
  PanelLeftClose,
  Pause,
  Play,
  RefreshCw,
  ScanEye,
  ScanSearch,
  Square,
  X,
} from 'lucide-react';
import logo from '../../assets/kabin-liquid.png';
import {
  GuideSession,
  type GuideFrame,
  type GuidePanel,
  type GuideAPI,
  type GuideSource,
  type GuidePhase,
} from './guideSession';
import './visual-guide.css';

type Props = {
  vi: boolean;
  api: GuideAPI;
  panel: GuidePanel;
  target: { id: string; model: string; name: string };
  initial: string;
  close: () => void;
  back: () => void;
};

function DetailImage({ frame }: { frame: GuideFrame }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const box = frame.step.box;
    if (!box) return;
    const image = new Image();
    image.onload = () => {
      const canvas = ref.current,
        ctx = canvas?.getContext('2d');
      if (!canvas || !ctx) return;
      const [l, t, r, b] = box.map((n, i) => (n * (i % 2 ? image.height : image.width)) / 1000);
      const scale = Math.min(
        canvas.width / Math.max(165, (r - l) * 1.55),
        canvas.height / Math.max(100, (b - t) * 2.6),
      );
      const position = (center: number, length: number, total: number) =>
        total < length ? (total - length) / 2 : Math.max(0, Math.min(total - length, center - length / 2));
      const x = position((l + r) / 2, canvas.width / scale, image.width),
        y = position((t + b) / 2, canvas.height / scale, image.height);
      ctx.setTransform(scale, 0, 0, scale, -x * scale, -y * scale);
      ctx.clearRect(x, y, canvas.width / scale, canvas.height / scale);
      ctx.drawImage(image, 0, 0);
      ctx.strokeStyle = '#ff5149';
      ctx.lineWidth = 6 / scale;
      ctx.beginPath();
      ctx.roundRect(l - 12 / scale, t - 10 / scale, r - l + 24 / scale, b - t + 20 / scale, 18 / scale);
      ctx.stroke();
    };
    image.src = 'data:image/png;base64,' + frame.png;
    return () => {
      image.onload = null;
    };
  }, [frame]);
  return <canvas ref={ref} width={916} height={500} />;
}

export function VisualGuide({ api, panel, vi, target, initial, close, back }: Props) {
  const t = (a: string, b: string) => (vi ? a : b);
  const [goal, setGoal] = useState(initial);
  const [sources, setSources] = useState<GuideSource[]>([]);
  const [source, setSource] = useState<GuideSource>();
  const [phase, setPhase] = useState<GuidePhase | 'setup'>('setup');
  const [error, setError] = useState('');
  const [zoom, setZoom] = useState(false);
  const [mini, setMini] = useState(false);
  const [frames, setFrames] = useState<GuideFrame[]>([]);
  const [review, setReview] = useState<GuideFrame>();
  const [menu, setMenu] = useState(false);
  const [marks, setMarks] = useState(true);
  const [asking, setAsking] = useState(false);
  const [question, setQuestion] = useState('');
  const [answer, setAnswer] = useState('');
  const [replying, setReplying] = useState(false);
  const questionId = useRef('');
  const [copied, setCopied] = useState(false);
  const session = useRef<GuideSession>();
  const container = useRef<HTMLDivElement>(null);
  const latest = frames[frames.length - 1];
  const frame = review || latest;
  const loading = phase === 'analyzing' || phase === 'settling';
  const active = phase === 'active';
  const stopped = phase === 'paused' || phase === 'error';
  const ended = phase === 'blocked' || phase === 'done';
  const setup = phase === 'setup';
  const status =
    phase === 'waiting'
      ? t('Chuyển sang cửa sổ đã chọn', 'Bring the selected window to the front')
      : phase === 'settling'
        ? t('Đang chờ giao diện ổn định…', 'Waiting for changes…')
        : phase === 'analyzing'
          ? t('Đang kiểm tra ảnh mới…', 'Checking the window…')
          : phase === 'paused'
            ? t('Đã tạm dừng', 'Paused')
            : phase === 'done'
              ? t('Hoàn tất', 'Completed')
              : phase === 'error'
                ? t('Đã dừng', 'Stopped')
                : phase === 'blocked'
                  ? t('Cần kiểm tra', 'Needs attention')
                  : t('Đang theo dõi', 'Watching');
  async function load() {
    setError('');
    try {
      const list = (await panel('guide.sources')) as GuideSource[];
      setSources(list);
      setSource(list[0]);
      if (!list.length) setError(t('Hãy mở cửa sổ ứng dụng rồi làm mới.', 'Open an app window and refresh.'));
    } catch {
      setError(
        t(
          'Cần macOS 14 trở lên và quyền ghi màn hình.',
          'Requires macOS 14 or newer and Screen Recording access.',
        ),
      );
    }
  }
  useEffect(() => {
    void load();
    return () => {
      session.current?.stop();
      if (questionId.current) void api.CancelVisualGuide(questionId.current).catch(() => {});
    };
  }, []);
  useEffect(() => {
    const node = container.current;
    if (!node) return;
    const resize = () =>
      void panel('size', { height: node.offsetHeight + 1, guide: true, compact: mini, split: zoom && !mini });
    const observer = new ResizeObserver(resize);
    observer.observe(node);
    resize();
    return () => observer.disconnect();
  }, [mini, zoom, panel]);
  useEffect(() => {
    const handle = (e: KeyboardEvent) => {
      if (e.key !== 'Escape' || e.isComposing) return;
      e.stopPropagation();
      e.preventDefault();
      if (zoom) setZoom(false);
      else if (menu) setMenu(false);
      else if (setup) back();
      else if (!ended && !stopped) session.current?.pause();
    };
    const expand = () => setMini(false);
    window.addEventListener('keydown', handle, true);
    window.addEventListener('screen-expand', expand);
    return () => {
      window.removeEventListener('keydown', handle, true);
      window.removeEventListener('screen-expand', expand);
    };
  }, [zoom, menu, setup, ended, stopped, back]);
  function start() {
    if (!source || !goal.trim()) return;
    session.current?.stop();
    setError('');
    setReview(undefined);
    setFrames([]);
    setMarks(true);
    session.current = new GuideSession({
      api,
      panel,
      source,
      cli: target.id,
      model: target.model,
      goal: goal.trim(),
      locale: vi ? 'vi' : 'en',
      onPhase(p, issue) {
        setPhase(p);
        if (p !== 'active') {
          setZoom(false);
          setMenu(false);
          setReview(undefined);
        }
        if (p === 'error')
          setError(
            issue === 'agent'
              ? t(
                  'Agent chưa xác định được bước. Kiểm tra model hỗ trợ ảnh rồi thử lại.',
                  'Could not determine a step. Check the image model and retry.',
                )
              : issue === 'capture'
                ? t(
                    'Không chụp được cửa sổ. Kiểm tra quyền ghi màn hình.',
                    'Capture failed. Check Screen Recording access.',
                  )
                : t('Cửa sổ không còn khả dụng. Hãy chọn lại.', 'Window unavailable. Select it again.'),
          );
      },
      onFrame(f) {
        setFrames((old) => [...old.filter((v) => v.number !== f.number).slice(-4), f]);
        setReview(undefined);
        setZoom(false);
        setMenu(false);
      },
    });
    void session.current.start();
  }
  function resetQuestion() {
    if (questionId.current) void api.CancelVisualGuide(questionId.current).catch(() => {});
    questionId.current = '';
    setAsking(false);
    setReplying(false);
    setQuestion('');
    setAnswer('');
  }
  async function askQuestion() {
    if (!latest || !question.trim() || replying) return;
    const id = 'follow-' + Date.now();
    questionId.current = id;
    setReplying(true);
    setAnswer('');
    try {
      const text = await api.VisualGuideQuestion(
        id,
        target.id,
        target.model,
        latest.png,
        question.trim(),
        vi ? 'vi' : 'en',
      );
      if (questionId.current === id) setAnswer(text);
    } catch {
      if (questionId.current === id)
        setAnswer(t('Không nhận được câu trả lời. Hãy thử lại.', 'No answer. Please retry.'));
    } finally {
      if (questionId.current === id) {
        setReplying(false);
        questionId.current = '';
      }
    }
  }
  function choose() {
    resetQuestion();
    session.current?.stop();
    session.current = undefined;
    setPhase('setup');
    setFrames([]);
    setReview(undefined);
    setMenu(false);
    setZoom(false);
    void load();
  }
  function dismiss() {
    resetQuestion();
    session.current?.stop();
    close();
  }
  function finish() {
    session.current?.stop();
    back();
  }
  function shrink() {
    setZoom(false);
    setMini(true);
  }
  async function copy() {
    if (!frame) return;
    const text = answer || frame.step.title + '\n' + frame.step.detail;
    if (await panel('copy', { text })) {
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    }
  }
  return (
    <div ref={container} className="vg-layout" data-mini={mini} data-expanded={zoom && !mini}>
      {mini ? (
        <button className="vg-icon" aria-label="Screen AI" onClick={() => setMini(false)}>
          <img src={logo} alt="Kabin" />
        </button>
      ) : (
        <>
          {zoom && frame?.step.box && (
            <section className="vg-preview">
              <DetailImage frame={frame} />
              <button title={t('Đóng ảnh', 'Close preview')} onClick={() => setZoom(false)}>
                <X size={16} />
              </button>
              <span>
                {t('Vùng khoanh', 'Target')} · {t('Bước', 'Step')} {frame.number}
              </span>
            </section>
          )}
          <aside className="sa-answer vg-card">
            <header className="sa-header">
              <img src={logo} alt="" />
              <b>Kabin</b>
              <small>Screen AI</small>
              <button title={t('Thu gọn', 'Minimize')} onClick={shrink}>
                <Minus size={16} />
              </button>
              <button title={t('Đóng', 'Close')} onClick={dismiss}>
                <X size={16} />
              </button>
            </header>
            {setup ? (
              <div className="vg-setup">
                <strong>
                  <ScanEye size={17} /> Visual Guide
                </strong>
                <label>
                  {t('Bạn muốn làm gì?', 'What would you like to do?')}
                  <textarea
                    rows={2}
                    value={goal}
                    maxLength={1200}
                    onChange={(e) => setGoal(e.target.value)}
                    placeholder={t('Ví dụ, hướng dẫn tạo dự án mới', 'For example, help me create a project')}
                  />
                </label>
                <label>{t('Cửa sổ ứng dụng', 'App window')}</label>
                <div className="vg-row">
                  <select
                    aria-label={t('Cửa sổ ứng dụng', 'App window')}
                    value={source?.id ?? ''}
                    onChange={(e) => setSource(sources.find((s) => String(s.id) === e.target.value))}
                  >
                    {sources.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name}
                      </option>
                    ))}
                  </select>
                  <button title={t('Làm mới', 'Refresh')} onClick={load}>
                    <RefreshCw size={15} />
                  </button>
                </div>
                <p>
                  {t(
                    'Khi bắt đầu, Kabin gửi ảnh toàn bộ cửa sổ đã chọn cho ',
                    'Starting sends the entire selected window to ',
                  )}
                  <b>
                    {target.name} {target.model}
                  </b>
                  {t(
                    ' và tự cập nhật sau thao tác. Hãy ẩn thông tin nhạy cảm. Bạn tự thao tác và có thể dừng bất cứ lúc nào.',
                    ' and refreshes after actions. Hide sensitive information first. You control the app and can stop anytime.',
                  )}
                </p>
                {error && <p role="alert">{error}</p>}
                <div className="sa-actions">
                  <button onClick={finish}>
                    <ArrowLeft size={15} />
                    {t('Quay lại', 'Back')}
                  </button>
                  <button className="vg-primary" disabled={!goal.trim() || !source} onClick={start}>
                    <Play size={15} />
                    {t('Bắt đầu', 'Start')}
                  </button>
                </div>
              </div>
            ) : (
              <>
                <div className="sa-question" title={goal}>
                  {goal}
                </div>
                <div className="vg-row">
                  <strong>
                    <ScanEye size={16} /> Visual Guide
                  </strong>
                  {frame && !loading && !asking && (
                    <button className="vg-count" onClick={() => setMenu(!menu)} aria-expanded={menu}>
                      {t('Bước', 'Step')} {frame.number}
                      <ChevronDown size={15} />
                    </button>
                  )}
                  {active && !review && (
                    <button
                      title={t('Ẩn hoặc hiện khoanh vùng', 'Toggle highlight')}
                      onClick={() => {
                        session.current?.setVisible(!marks);
                        setMarks(!marks);
                      }}
                    >
                      {marks ? <Eye size={16} /> : <EyeOff size={16} />}
                    </button>
                  )}
                </div>
                {menu && (
                  <div className="vg-history">
                    {frames.map((f) => (
                      <button
                        key={f.number}
                        onClick={() => {
                          if (f !== latest && active) session.current?.pause();
                          setReview(f === latest ? undefined : f);
                          setMenu(false);
                          setZoom(false);
                        }}
                      >
                        {f.number}. {f.step.title}
                      </button>
                    ))}
                  </div>
                )}
                <div className="vg-body" aria-live="polite">
                  <small title={source?.name}>{source?.name}</small>
                  {phase === 'waiting' ? (
                    <h3>{t('Mở cửa sổ đã chọn để tiếp tục', 'Bring the selected window to the front')}</h3>
                  ) : error ? (
                    <p role="alert">{error}</p>
                  ) : loading ? (
                    <h3>
                      <LoaderCircle className="vg-spinner" size={17} /> {status}
                    </h3>
                  ) : frame ? (
                    <>
                      <h3>{frame.step.title}</h3>
                      <p>{frame.step.detail}</p>
                    </>
                  ) : null}
                </div>
                {frame?.step.box && (active || review) && (
                  <button aria-expanded={zoom} className="vg-zoom" onClick={() => setZoom(!zoom)}>
                    {zoom ? <PanelLeftClose size={16} /> : <ScanSearch size={16} />}
                    {zoom ? t('Thu gọn ảnh', 'Hide preview') : t('Xem vùng khoanh', 'View target')}
                  </button>
                )}
                {review && (
                  <button
                    className="vg-zoom"
                    onClick={() => {
                      session.current?.setVisible(marks);
                      setReview(undefined);
                      setZoom(false);
                    }}
                  >
                    {t('Về bước hiện tại', 'Return to current step')}
                  </button>
                )}
                {asking && (
                  <section className="vg-follow">
                    <small>{t('Hỏi về ảnh gần nhất của hướng dẫn', 'Ask about the last guide image')}</small>
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        void askQuestion();
                      }}
                    >
                      <input
                        autoFocus
                        aria-label={t('Câu hỏi', 'Question')}
                        value={question}
                        maxLength={1200}
                        onChange={(e) => setQuestion(e.target.value)}
                        placeholder={t('Hỏi tiếp…', 'Ask again…')}
                      />
                      <button
                        type="submit"
                        aria-label={t('Gửi', 'Send')}
                        disabled={replying || !question.trim()}
                      >
                        <ArrowUp size={16} />
                      </button>
                    </form>
                    <p aria-live="polite">{replying ? t('Đang trả lời…', 'Answering…') : answer}</p>
                  </section>
                )}
                <div className="vg-row vg-status">
                  <span data-active={active}>{review ? t('Xem lại', 'Review') : status}</span>
                  {!ended && (
                    <button
                      onClick={() => {
                        if (stopped) {
                          resetQuestion();
                          setReview(undefined);
                          setError('');
                          void session.current?.start();
                        } else session.current?.pause();
                      }}
                    >
                      {stopped ? <Play size={13} /> : <Pause size={13} />}
                      {stopped ? t('Tiếp tục', 'Resume') : t('Tạm dừng', 'Pause')}
                    </button>
                  )}
                  <button onClick={finish}>
                    <Square size={12} />
                    {t('Kết thúc', 'End')}
                  </button>
                </div>
                <div className="sa-actions">
                  {frame && (
                    <button onClick={copy} title={t('Sao chép', 'Copy')}>
                      {copied ? <Check size={15} /> : <Copy size={15} />}
                    </button>
                  )}
                  {active && !review && (
                    <button onClick={() => session.current?.refresh()}>
                      <RefreshCw size={14} />
                      {t('Kiểm tra lại', 'Recheck')}
                    </button>
                  )}
                  {(phase === 'waiting' || ended || stopped) && (
                    <button onClick={choose}>{t('Chọn cửa sổ', 'Select window')}</button>
                  )}
                  {latest && !loading && !review && phase !== 'waiting' && (
                    <button
                      onClick={() => {
                        if (asking) {
                          resetQuestion();
                          return;
                        }
                        if (!stopped && !ended) session.current?.pause();
                        setMenu(false);
                        setZoom(false);
                        setAsking(true);
                      }}
                    >
                      <MessageCircle size={15} />
                      {asking ? t('Đóng', 'Close') : t('Hỏi tiếp', 'Ask again')}
                    </button>
                  )}
                </div>
              </>
            )}
          </aside>
        </>
      )}
    </div>
  );
}
