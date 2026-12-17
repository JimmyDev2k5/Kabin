import { useEffect, useRef, useState, type ReactNode } from 'react';
import { ArrowLeft, Bot, Calculator, FileText, Palette, FolderOpen, Check, ChevronRight, CircleAlert, FilePenLine, Keyboard, LockKeyhole,
  Monitor, MousePointer2, RefreshCw, ShieldCheck, Sparkles } from 'lucide-react';
import { ComputerMark } from './ComputerMark';
import type { main } from '../../wailsjs/go/models';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import './computer-settings.css';

type Desktop = main.ComputerReadiness;
type Page = 'general' | 'permissions' | 'chrome';
interface Props {
  desktop: Desktop | null;
  vi: boolean;
  error: string;
  refresh: () => Promise<Desktop>;
  configure: (key: string, value: boolean) => Promise<Desktop>;
  permission: (kind: string) => Promise<void>;
  setupChrome: () => Promise<string>;
  onClose: () => void;
}

function Row({ icon, name, detail, children }: { icon: ReactNode; name: string; detail: ReactNode; children: ReactNode }) {
  return <div className="cu-row">
    <span className="cu-symbol" aria-hidden="true">{icon}</span>
    <div className="cu-description"><strong>{name}</strong><div>{detail}</div></div>
    <div className="cu-actions">{children}</div>
  </div>;
}

function ChromeIcon() {
  return <span className="cu-chrome" aria-hidden="true" />;
}

export function ComputerSettings({ desktop: d, vi, error, refresh, configure, permission, setupChrome, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const [page, setPage] = useState<Page>('general');
  const [pending, setPending] = useState(false);
  const [problem, setProblem] = useState('');
  const [folder, setFolder] = useState('');
  const [copied, setCopied] = useState(false);
  const [requested, setRequested] = useState(false);
  const tr = (v: string, e: string) => vi ? v : e;
  const mac = d?.editor === 'TextEdit';
  const ready = d?.enabled && d.available && !d.blocked;
  const needsPermission = mac && (!d.accessibility || !d.monitoring);
  const permissionsTitle = tr('Quyền hệ thống', 'System permissions');
  const control = tr('Điều khiển', 'Control');
  const chromeState = d?.browser ? tr('Đã kết nối', 'Connected') : tr('Chưa kết nối', 'Disconnected');
  const status = !d?.enabled ? tr('Đang tắt', 'Off') : d.blocked ? tr('Đang chờ xác minh', 'Action unresolved') :
    needsPermission ? tr('Thiếu quyền', 'Permissions needed') : !ready ? tr('Kiểm tra phiên máy tính', 'Check desktop session') :
    tr('Đã bật', 'Enabled');
  useEffect(() => {
    const el = dialog.current!;
    el.showModal();
    return () => el.close();
  }, []);

  const open = (value: Page) => {
    setProblem('');
    setPage(value);
    content.current?.scrollTo(0, 0);
  };
  const run = async (fn: () => Promise<unknown>) => {
    if (pending) return;
    setPending(true);
    setProblem('');
    try { await fn(); }
    catch (e) { setProblem(String(e)); }
    finally { setPending(false); }
  };
  const request = async (kind: string) => {
    setRequested(true);
    await permission(kind);
    await refresh();
  };
  const automatic = async () => {
    let current = await refresh();
    if (!current.enabled) current = await configure('enabled', true);
    if (current.planner && !current.preferences.autoCodex) current = await configure('autoCodex', true);
    if (current.editor === 'TextEdit' && (!current.accessibility || !current.monitoring)) {
      open('permissions');
      await request(current.accessibility ? 'monitoring' : 'accessibility');
    }
  };
  const toggle = (key: string, checked: boolean, label: string, disabled = false) =>
    <button type="button" role="switch" className="cu-toggle" aria-checked={checked} aria-label={label}
      disabled={pending || disabled} onClick={() => void run(() => configure(key, !checked))} />;
  const permissionAction = (kind: string, granted: boolean) => granted ?
    <span className="cu-good"><Check />{tr('Đã cấp', 'Granted')}</span> :
    <button className="cu-button" disabled={pending || !d?.enabled} onClick={() => void run(() => request(kind))}>
      {tr('Cấp quyền', 'Allow access')}</button>;
  const showSetup = d && (!d.enabled || needsPermission || d.planner && !d.preferences.autoCodex);
  const chromeAction = <button className="cu-button" disabled={pending || !d?.enabled || !d.preferences.chrome || d.blocked}
    onClick={() => void run(async () => {
      open('chrome');
      setCopied(false);
      setFolder(await setupChrome());
      await refresh();
    })}>{folder ? tr('Mở lại', 'Reopen') : tr('Cài đặt', 'Install')}</button>;

  return <dialog ref={dialog} className="cu-settings" aria-labelledby="cu-title"
    onCancel={e => { e.preventDefault(); onClose(); }} onKeyDown={e => e.stopPropagation()}>
    <aside>
      <button className="cu-back" onClick={onClose}><ArrowLeft />{tr('Quay lại Kabin', 'Back to Kabin')}</button>
      <h2>{tr('Cài đặt', 'Settings')}</h2>
      <nav>
        {([
          ['general', <ComputerMark />, 'Computer Use'],
          ['permissions', <ShieldCheck />, permissionsTitle],
          ['chrome', <ChromeIcon />, 'Google Chrome'],
        ] as const).map(([key, icon, title]) =>
          <button key={key} aria-current={page === key ? 'page' : undefined}
            onClick={() => open(key)}>{icon}{title}</button>)}
      </nav>
    </aside>
    <div className="cu-scroll" ref={content}>
      <div className="cu-body">
        <header>
          <div><h1 id="cu-title">{page === 'general' ? 'Computer Use' : page === 'chrome' ? 'Google Chrome' : permissionsTitle}</h1>
            <p>{page === 'general' ? tr('Quản lý cách Kabin thao tác với ứng dụng trên máy bạn.', 'Manage how Kabin uses apps on your computer.') :
              page === 'chrome' ? tr('Kết nối Kabin với tab bạn cho phép.', 'Connect Kabin to a tab you authorize.') :
              tr('Kabin tự kiểm tra lại khi bạn quay về ứng dụng.', 'Kabin rechecks access when you return.')}</p>
          </div>
          <button className="icon-button" title={tr('Kiểm tra lại', 'Refresh status')} aria-label={tr('Kiểm tra lại', 'Refresh status')}
            disabled={pending} onClick={() => void run(refresh)}><RefreshCw /></button>
        </header>
        {(error || problem) && <div role="alert" className="cu-warning">{problem || error}</div>}
        {!d && !error && <p role="status">{tr('Đang kiểm tra…', 'Checking…')}</p>}
        {d && page === 'general' && <>
          <div className="cu-master" data-ready={ready}>
            <ComputerMark />
            <div className="cu-description"><strong>{tr('Điều khiển máy tính', 'Desktop control')}</strong>
              <div role="status">{status}</div>
            </div>
            {toggle('enabled', d.enabled, 'Computer Use')}
          </div>
          {showSetup && <div className="cu-assist">
            <Sparkles />
            <p>{d.planner && !d.preferences.autoCodex ?
              tr('Bật Computer Use, dùng Codex cho yêu cầu AI và mở phần cấp quyền còn thiếu.', 'Enable Computer Use, use Codex for AI requests and open missing permissions.') :
              tr('Bật Computer Use và kiểm tra các quyền cần thiết.', 'Enable Computer Use and check required permissions.')}</p>
            <button className="cu-button primary" disabled={pending} onClick={() => void run(automatic)}>
              {tr('Thiết lập tự động', 'Set up automatically')}</button>
          </div>}
          <section><h2>{d.enabled ? tr('Ứng dụng được phép', 'Allowed apps') :
            tr('Ứng dụng đã chọn khi bật Computer Use', 'Selected apps when Computer Use is on')}</h2>
            <div className="cu-list">
              {d.preferences.editor && <span><FilePenLine />{d.editor}</span>}
              {d.preferences.chrome && <span><ChromeIcon />Google Chrome</span>}
              {!mac && !d.preferences.disableCalculator && <span><Calculator />Calculator</span>}
              {!mac && !d.preferences.disableWord && <span><FileText />Microsoft Word</span>}
              {!mac && !d.preferences.disablePaint && <span><Palette />Paint</span>}
              {!mac && !d.preferences.disableExplorer && <span><FolderOpen />File Explorer</span>}
              {!d.preferences.editor && !d.preferences.chrome && (mac || d.preferences.disableCalculator && d.preferences.disableWord && d.preferences.disablePaint && d.preferences.disableExplorer) && <p>{tr('Chưa có ứng dụng nào', 'None yet')}</p>}
            </div>
          </section>
          <section><h2>{control}</h2>
            <Row icon={<ChromeIcon />} name="Google Chrome" detail={<>
              <span className={d.browser ? 'cu-good' : ''}>{chromeState}</span>
              {' · '}<button className="cu-link" onClick={() => open('chrome')}>{tr('Quản lý tiện ích', 'Manage extension')}</button></>}>
              {!d.browser && d.enabled && d.preferences.chrome && chromeAction}
              {toggle('chrome', d.preferences.chrome, 'Google Chrome')}
            </Row>
            <Row icon={<FilePenLine />} name={d.editor} detail={tr('Đọc văn bản bạn chỉ định và nhập vào trang trắng.', 'Read requested text and type in a blank document.')}>
              {toggle('editor', d.preferences.editor, d.editor)}
            </Row>
            {!mac && <>
              <Row icon={<Calculator />} name="Calculator" detail={tr('Mở và tính cộng, trừ, nhân, chia.', 'Open and perform basic arithmetic.')}>
                {toggle('calculator', !d.preferences.disableCalculator, 'Calculator')}
              </Row>
              <Row icon={<Palette />} name="Paint" detail={tr('Mở và chọn bút chì hoặc tẩy.', 'Open and select pencil or eraser.')}>
                {toggle('word', !d.preferences.disableWord, 'Microsoft Word')}
                {toggle('paint', !d.preferences.disablePaint, 'Paint')}
              </Row>
              <Row icon={<FolderOpen />} name="File Explorer" detail={tr('Mở thư mục Tải xuống, Tài liệu hoặc Hình ảnh.', 'Open Downloads, Documents or Pictures.')}>
                {toggle('explorer', !d.preferences.disableExplorer, 'File Explorer')}
              </Row>
            </>}
            <Row icon={<ShieldCheck />} name={permissionsTitle} detail={mac ?
              (needsPermission ? tr('Cần cấp thêm quyền trên Mac.', 'Additional Mac permissions required.') : tr('Đã cấp cả hai quyền.', 'Both permissions granted.')) :
              tr('Sử dụng phiên Windows đã mở khóa.', 'Use an unlocked Windows session.')}>
              <button className="cu-button" onClick={() => open('permissions')}>{tr('Quản lý', 'Manage')}<ChevronRight /></button>
            </Row>
          </section>
          <section><h2>{tr('Lập kế hoạch', 'Planning')}</h2>
            {!mac ? <Row icon={<Bot />} name="Ollama · Qwen 2.5 3B"
              detail={tr('Hiểu yêu cầu tự nhiên trên máy. Xem và duyệt kế hoạch trước khi chạy. Cần Ollama với qwen2.5:3b-instruct-q4_K_M.', 'Plan locally and review before running. Requires Ollama with qwen2.5:3b-instruct-q4_K_M.')}>
              {toggle('localAI', !d.preferences.disableAI, 'Ollama')}
            </Row> : <Row icon={<Bot />} name={tr('Tự chọn Codex qua ACP', 'Automatically use Codex via ACP')}
              detail={d.planner ? tr('Dùng gpt-6.2-sol · medium cho lượt Computer Use cần AI. Không đổi model Chat.', 'Use gpt-6.2-sol · medium for AI tasks in Computer Use. Chat settings stay unchanged.') :
                tr('Chưa có cấu hình ACP tương thích. Bạn vẫn có thể dùng lệnh cục bộ.', 'No compatible ACP profile. Local commands remain available.')}>
              {toggle('autoCodex', d.preferences.autoCodex && d.planner, 'Codex ACP', !d.planner)}
            </Row>}
          </section>
          <p className="cu-foot">{tr('Di chuột hoặc nhấn phím để tiếp quản. Thao tác nhạy cảm vẫn cần xác nhận. Quyền ở đây chỉ áp dụng cho Computer Use.', 'Move the pointer or press a key to take over. Sensitive actions still require confirmation. These controls apply only to Computer Use.')}</p>
        </>}
        {d && page === 'permissions' && <>
          {!d.enabled && <Row icon={<Monitor />} name="Computer Use" detail={tr('Bật để bắt đầu cấp quyền.', 'Enable to start setup.')}>{toggle('enabled', false, 'Computer Use')}</Row>}
          {mac ? <>
            <section><h2>macOS</h2>
              <Row icon={<MousePointer2 />} name={tr('Trợ năng', 'Accessibility')} detail={tr('Đọc và điều khiển các phần tử giao diện.', 'Read and control interface elements.')}>
                {permissionAction('accessibility', d.accessibility)}
              </Row>
              <Row icon={<Keyboard />} name={tr('Giám sát đầu vào', 'Input Monitoring')} detail={tr('Tạm dừng khi bạn dùng chuột hoặc bàn phím.', 'Pause when you use the mouse or keyboard.')}>
                {permissionAction('monitoring', d.monitoring)}
              </Row>
            </section>
            {needsPermission && <p className="cu-foot">{tr('Bật Kabin trong Cài đặt hệ thống → Quyền riêng tư & Bảo mật. Nếu macOS yêu cầu, thoát hẳn rồi mở lại Kabin.', 'Enable Kabin in System Settings → Privacy & Security. Quit and reopen Kabin if macOS asks.')}</p>}
            {requested && needsPermission && <p className="cu-foot">{tr('Quay lại đây để cấp quyền còn lại. Bạn không cần cấp quyền cho Terminal.', 'Return here to grant the remaining permission. Terminal does not need access.')}</p>}
          </> : <Row icon={<LockKeyhole />} name="Windows" detail={tr('Chạy Notepad và Kabin cùng mức quyền trong phiên đã mở khóa.', 'Run Notepad and Kabin at the same privilege level on an unlocked desktop.')}>
            {d.available ? <span className="cu-good"><Check />{tr('Sẵn sàng', 'Ready')}</span> :
              <span className="cu-locked"><CircleAlert />{tr('Cần mở khóa', 'Unlock Windows')}</span>}
          </Row>}
          <p className="cu-foot">{tr('Computer Use không chụp màn hình. Khi dùng AI, Codex nhận yêu cầu và văn bản bạn chỉ định.', 'Computer Use takes no screenshots. For AI tasks, Codex receives your request and specified text.')}</p>
        </>}
        {d && page === 'chrome' && <>
          {!d.enabled && <Row icon={<Monitor />} name="Computer Use" detail={tr('Bật để kết nối.', 'Enable to connect.')}>{toggle('enabled', false, 'Computer Use')}</Row>}
          <Row icon={<ChromeIcon />} name="Google Chrome" detail={chromeState}>{toggle('chrome', d.preferences.chrome, 'Google Chrome')}</Row>
          <Row icon={<MousePointer2 />} name="Kabin Browser Use" detail={tr('Sau khi cài, Kabin tự cập nhật cầu nối và kết nối lại khi Chrome đang mở.', 'Once installed, Kabin updates the bridge automatically and reconnects when Chrome is open.')}>
            {d.browser ? <span className="cu-good"><Check />{chromeState}</span> : chromeAction}
          </Row>
          {!d.browser && <ol>
            <li>{tr('Bấm Cài đặt rồi mở chrome://extensions trong Chrome.', 'Click Install, then open chrome://extensions in Chrome.')}</li>
            <li>{tr('Bật Chế độ dành cho nhà phát triển → Tải tiện ích đã giải nén và chọn thư mục Kabin vừa mở.', 'Enable Developer mode → Load unpacked and select the folder Kabin revealed.')}</li>
            <li>{tr('Nếu còn dùng 0.9.0, hãy nạp thư mục mới. Nếu đã có 0.10.0, đợi vài giây rồi kiểm tra lại.', 'For 0.9.0, load the new folder. For 0.10.0, allow a few seconds to reconnect.')}</li>
          </ol>}
          {folder && <div className="cu-folder"><code>{folder}</code><button className="cu-button" disabled={pending} onClick={() => void run(async () => {
            if (!await ClipboardSetText(folder)) throw new Error(tr('Không sao chép được.', 'Copy failed.'));
            setCopied(true);
          })}>{copied ? tr('Đã sao chép', 'Copied') : tr('Sao chép đường dẫn', 'Copy path')}</button></div>}
          <p className="cu-foot">{tr('Cấp quyền riêng cho từng trang trong tiện ích. Công tắc này không thay đổi chế độ Browser Use độc lập.', 'Grant site access in the extension. This switch does not change standalone Browser Use.')}</p>
        </>}
      </div>
    </div>
  </dialog>;
}
