import { useEffect, useRef, useState, type ReactNode } from 'react';
import { ArrowLeft, Bot, Search, Check, ChevronRight, CircleAlert, LockKeyhole,
  Monitor, MousePointer2, RefreshCw, ShieldCheck, Sparkles } from 'lucide-react';
import { ComputerMark } from './ComputerMark';
import type { main } from '../../../wailsjs/go/models';
import { ClipboardSetText } from '../../../wailsjs/runtime/runtime';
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
  showMini: () => Promise<void>;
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

export function ComputerSettings({ desktop: d, vi, error, refresh, configure, permission, setupChrome, showMini, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const [page, setPage] = useState<Page>('general');
  const [pending, setPending] = useState(false);
  const [problem, setProblem] = useState('');
  const [folder, setFolder] = useState('');
  const [copied, setCopied] = useState(false);
  const tr = (v: string, e: string) => vi ? v : e;
  const [query, setQuery] = useState('');
  const mac = d?.platform === 'darwin';
  const apps = d?.apps ?? [];
  const allowed = apps.filter(app => app.allowed);
  const chrome = apps.find(app => app.browser);
  const search = query.trim().toLocaleLowerCase();
  const visible = apps.filter(app => app.name.toLocaleLowerCase().includes(search));
  useEffect(() => {
    if (page === 'chrome' && !chrome) setPage('general');
  }, [chrome, page]);
  const ready = d?.enabled && d.available && !d.blocked;
  const needsPermission = mac && d.enabled && !d.accessibility && !d.helperError;
  const permissionsTitle = tr('Quyền hệ thống', 'System permissions');
  const control = tr('Điều khiển', 'Control');
  const chromeState = d?.browser ? tr('Đã kết nối', 'Connected') : tr('Chưa kết nối', 'Disconnected');
  const status = !d?.enabled ? tr('Đang tắt', 'Off') : d.blocked ? tr('Đang chờ xác minh', 'Action unresolved') :
    d.helperError ? tr('Chưa kết nối', 'Disconnected') : needsPermission ? tr('Thiếu quyền', 'Permissions needed') : !ready ? tr('Kiểm tra phiên máy tính', 'Check desktop session') :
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
    await permission(kind);
    await refresh();
  };
  const automatic = async () => {
    let current = await refresh();
    if (!current.enabled) current = await configure('enabled', true);
    if (current.planner && !current.preferences.autoCodex) current = await configure('autoCodex', true);
    if (current.platform === 'darwin' && !current.accessibility && !current.helperError) {
      open('permissions');
      await request('accessibility');
    }
  };
  const toggle = (key: string, checked: boolean, label: string, disabled = false) =>
    <button type="button" role="switch" className="cu-toggle" aria-checked={checked} aria-label={label}
      disabled={pending || disabled} onClick={() => void run(() => configure(key, !checked))} />;
  const permissionAction = (kind: string, granted: boolean) => granted ?
    <span className="cu-good"><Check />{tr('Đã cấp', 'Granted')}</span> :
    <button className="cu-button" disabled={pending || !d?.enabled || Boolean(d.helperError)} onClick={() => void run(() => request(kind))}>
      {tr('Cấp quyền', 'Allow access')}</button>;
  const showSetup = d && (!d.enabled || needsPermission || d.planner && !d.preferences.autoCodex);
  const chromeAction = <button className="cu-button" disabled={pending || !d?.enabled || !chrome?.allowed || d.blocked}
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
          ['chrome', <ChromeIcon />, chrome?.name],
        ] as const).filter(([key]) => key !== 'chrome' || chrome).map(([key, icon, title]) =>
          <button key={key} aria-current={page === key ? 'page' : undefined}
            onClick={() => open(key)}>{icon}{title}</button>)}
      </nav>
    </aside>
    <div className="cu-scroll" ref={content}>
      <div className="cu-body">
        <header>
          <div><h1 id="cu-title">{page === 'general' ? 'Computer Use' : page === 'chrome' ? chrome?.name : permissionsTitle}</h1>
            <p>{page === 'general' ? tr('Quản lý cách Kabin thao tác với ứng dụng trên máy bạn.', 'Manage how Kabin uses apps on your computer.') :
              page === 'chrome' ? tr('Kết nối Kabin với tab bạn cho phép.', 'Connect Kabin to a tab you authorize.') :
              tr('Kabin tự kiểm tra lại khi bạn quay về ứng dụng.', 'Kabin rechecks access when you return.')}</p>
          </div>
          <button className="icon-button" title={tr('Kiểm tra lại', 'Refresh status')} aria-label={tr('Kiểm tra lại', 'Refresh status')}
            disabled={pending} onClick={() => void run(refresh)}><RefreshCw /></button>
        </header>
        {(error || problem || d?.helperError) && <div role="alert" className="cu-warning">{problem || error || d?.helperError}</div>}
        {!d && !error && <p role="status">{tr('Đang kiểm tra…', 'Checking…')}</p>}
        {d && page === 'general' && <>
          <div className="cu-master" data-ready={ready}>
            <ComputerMark />
            <div className="cu-description"><strong>{tr('Điều khiển máy tính', 'Desktop control')}</strong>
              <div role="status">{status}</div>
            </div>
            {toggle('enabled', d.enabled, 'Computer Use')}
          </div>
          {d.mini && d.enabled && <div className="cu-assist">
            <ComputerMark />
            <p>{tr('Nhấn Enter trên Kabin Mini để AI bắt đầu ngay với ứng dụng đã cấp quyền. Website và thao tác nhạy cảm vẫn cần xác nhận.',
              'Press Enter in Kabin Mini to start immediately in allowed apps. Websites and sensitive actions still require approval.')}</p>
            <button type="button" className="cu-button primary" disabled={pending}
              onClick={() => void run(showMini)}>{tr('Mở Kabin Mini', 'Open Kabin Mini')}</button>
          </div>}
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
              {allowed.map(app => <span key={app.key} title={app.path}>
                {app.browser ? <ChromeIcon /> : <Monitor />}{app.name}
              </span>)}
              {!allowed.length && <p>{tr('Chưa cấp quyền cho ứng dụng nào.', 'No apps have been allowed yet.')}</p>}
            </div>
          </section>
          <section><h2>{control}</h2>
            <p className="cu-foot">{tr('AI có thể mở và chuyển giữa các ứng dụng bạn bật bên dưới. Nếu không thấy ứng dụng, hãy thêm từ máy.', 'AI can open and switch between apps you enable below. Add an app from your computer if it is missing.')}</p>
            <div className="cu-filter">
              <label><Search aria-hidden="true" /><input type="search" value={query}
                aria-label={tr('Tìm ứng dụng', 'Find apps')} placeholder={tr('Tìm ứng dụng trên máy', 'Search installed apps')}
                onChange={event => setQuery(event.target.value)} /></label>
              <button className="cu-button" disabled={pending} onClick={() => void run(() => configure('addApplication', true))}>{tr('Thêm ứng dụng', 'Add app')}</button>
            </div>
            <div className="cu-catalog">
              {visible.map(app => <Row key={app.key} icon={app.browser ? <ChromeIcon /> : <Monitor />} name={app.name}
                detail={app.browser ? <>
                  <span className={d.browser ? 'cu-good' : ''}>{chromeState}</span>
                  {' · '}<button className="cu-link" onClick={() => open('chrome')}>{tr('Quản lý tiện ích', 'Manage extension')}</button>
                </> : <>
                  {app.missing && <span className="cu-locked">{tr('Không tìm thấy ứng dụng', 'App unavailable')}</span>}
                  <span className="cu-path" title={app.path}>{app.path}</span>
                </>}>
                {app.missing ? <button className="cu-button" disabled={pending} onClick={() => void run(() => configure(app.key, false))}>
                  {tr('Gỡ quyền', 'Revoke')}</button> : toggle(app.key, app.allowed, app.name)}
              </Row>)}
              {!visible.length && <p className="cu-foot">{tr('Không tìm thấy ứng dụng phù hợp.', 'No matching apps found.')}</p>}
            </div>
            <Row icon={<ShieldCheck />} name={permissionsTitle} detail={mac ?
              (!d.enabled || d.helperError ? tr('Chưa kiểm tra Trợ năng.', 'Accessibility not checked.') : needsPermission ? tr('Cấp Trợ năng cho Kabin Computer Use.', 'Allow Accessibility for Kabin Computer Use.') : tr('Đã cấp Trợ năng cho Kabin Computer Use.', 'Accessibility granted to Kabin Computer Use.')) :
              tr('Sử dụng phiên Windows đã mở khóa.', 'Use an unlocked Windows session.')}>
              <button className="cu-button" onClick={() => open('permissions')}>{tr('Quản lý', 'Manage')}<ChevronRight /></button>
            </Row>
          </section>
          <section><h2>{tr('Lập kế hoạch', 'Planning')}</h2>
            <Row icon={<Bot />} name="Ollama · Qwen 2.5 3B"
              detail={tr('Chọn thao tác theo giao diện hiện tại trên máy. Cần qwen2.5:3b-instruct-q4_K_M trong Ollama. Codex được ưu tiên khi đã chọn cấu hình tương thích.', 'Choose actions locally using the current UI. Requires qwen2.5:3b-instruct-q4_K_M in Ollama. A compatible Codex selection takes priority.')}>
              {toggle('localAI', !d.preferences.disableAI, 'Ollama')}
            </Row>
            {mac && <Row icon={<Bot />} name={tr('Tự chọn Codex qua ACP', 'Automatically use Codex via ACP')}
              detail={d.planner ? tr('Dùng gpt-6.2-sol · medium cho lượt Computer Use cần AI. Không đổi model Chat.', 'Use gpt-6.2-sol · medium for AI tasks in Computer Use. Chat settings stay unchanged.') :
                tr('Chưa có cấu hình ACP tương thích. Bạn có thể dùng Ollama để mở và điều khiển ứng dụng đã cấp quyền.', 'No compatible ACP profile. Use Ollama to open and control allowed apps.')}>
              {toggle('autoCodex', d.preferences.autoCodex && d.planner, 'Codex ACP', !d.planner)}
            </Row>}
          </section>
          <p className="cu-foot">{tr('Di chuột hoặc nhấn phím để tiếp quản. Thao tác nhạy cảm vẫn cần xác nhận. Quyền ở đây chỉ áp dụng cho Computer Use.', 'Move the pointer or press a key to take over. Sensitive actions still require confirmation. These controls apply only to Computer Use.')}</p>
        </>}
        {d && page === 'permissions' && <>
          {!d.enabled && <Row icon={<Monitor />} name="Computer Use" detail={tr('Bật để bắt đầu cấp quyền.', 'Enable to start setup.')}>{toggle('enabled', false, 'Computer Use')}</Row>}
          {mac ? <>
            <section><h2>macOS</h2>
              <Row icon={<MousePointer2 />} name="Kabin Computer Use" detail={tr('Trợ năng · Đọc và điều khiển ứng dụng đã cấp quyền.', 'Accessibility · Read and control allowed apps.')}>
                {permissionAction('accessibility', d.accessibility)}
              </Row>
            </section>
            {needsPermission && <p className="cu-foot">{tr('Trong Cài đặt hệ thống → Quyền riêng tư & Bảo mật → Trợ năng, bật Kabin Computer Use. Nếu đã bật mà vẫn thiếu quyền sau khi cập nhật, hãy gỡ mục cũ rồi thêm lại đúng Kabin Computer Use.', 'In System Settings → Privacy & Security → Accessibility, enable Kabin Computer Use. If it is already on after an update, remove the old entry and add the current Kabin Computer Use again.')}</p>}
            <p className="cu-foot">{tr('Bản kiểm thử và Kabin dùng chung quyền này. Khi bạn dùng chuột hay bàn phím, trợ lý tạm dừng dựa trên bộ đếm hoạt động của hệ thống.', 'Tests and Kabin share this permission. The helper uses the system activity counter to pause when you move the pointer or press a key.')}</p>
          </> : <Row icon={<LockKeyhole />} name="Windows" detail={tr('Kabin Computer Use chạy cùng mức quyền với Kabin trong phiên Windows đã mở khóa.', 'Kabin Computer Use runs at the same privilege level as Kabin on an unlocked desktop.')}>
            {d.available ? <span className="cu-good"><Check />{tr('Sẵn sàng', 'Ready')}</span> :
              <span className="cu-locked"><CircleAlert />{tr('Cần mở khóa', 'Unlock Windows')}</span>}
          </Row>}
          <p className="cu-foot">{tr('Computer Use không chụp màn hình. AI nhận mục tiêu, tên ứng dụng, nhãn và trạng thái điều khiển khi bắt đầu lượt.', 'Computer Use takes no screenshots. After approval, the AI receives your goal, app names, control labels and states.')}</p>
        </>}
        {d && chrome && page === 'chrome' && <>
          {!d.enabled && <Row icon={<Monitor />} name="Computer Use" detail={tr('Bật để kết nối.', 'Enable to connect.')}>{toggle('enabled', false, 'Computer Use')}</Row>}
          <Row icon={<ChromeIcon />} name={chrome.name} detail={chromeState}>{toggle(chrome.key, chrome.allowed, chrome.name)}</Row>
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
