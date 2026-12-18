import type { main } from '../../../wailsjs/go/models';
import { Icon } from '../../components/Icon';
import { ComputerMark } from './ComputerMark';

interface Props {
  desktop: main.ComputerReadiness;
  vi?: boolean;
  plannerSelected?: boolean;
  onSettings?: () => void;
}

export function ComputerHint({ desktop, vi, plannerSelected, onSettings }: Props) {
  const localAI = !desktop.preferences.disableAI;
  const allowedApps = desktop.apps?.filter(app => app.allowed) ?? [];
  return (
    <div className="cu-hint">
      <div className="cu-heading">
        <ComputerMark /><strong>Computer Use</strong>
        <button type="button" className="cu-settings-link" onClick={onSettings}>
          <Icon name="settings" />{vi ? 'Cài đặt' : 'Settings'}</button>
      </div>
      {desktop.blocked ? (vi ? 'Đang chờ xác minh thao tác trước.' : 'Previous action unresolved.') :
       desktop.helperError ? desktop.helperError :
       !desktop.available && desktop.platform === 'windows' ? (vi ? 'Mở khóa Windows và quay lại phiên desktop thường.' : 'Unlock Windows and return to the interactive desktop.') :
       !desktop.available ? (vi ? 'Cần cấp Trợ năng cho Kabin Computer Use.' : 'Allow Accessibility for Kabin Computer Use.') :
       !allowedApps.length ? (vi ? 'Chọn ứng dụng được phép trong Cài đặt.' : 'Choose allowed apps in Settings.') :
       localAI || plannerSelected ? (vi ?
         'Mô tả việc bạn muốn làm. AI có thể tự mở và chuyển giữa các ứng dụng đã cấp quyền, rồi kiểm tra sau mỗi bước.' :
         'Describe your goal. AI can open and switch between allowed apps and check each step.') :
       (vi ? 'Bật AI trong Cài đặt để dùng ngôn ngữ tự nhiên.' : 'Enable AI in Settings to use natural language.')}
      {allowedApps.length > 0 && <div className="cu-allowed">
        {vi ? 'Được phép' : 'Allowed'} · {allowedApps.map(app => app.name).join(', ')}
      </div>}
      <small>{plannerSelected ? (vi ? 'Sau khi bạn duyệt, Codex nhận yêu cầu và nhãn điều khiển.' :
        'After approval, Codex receives your request and control labels.') :
        localAI ? (vi ? 'AI chạy trên máy qua Ollama.' : 'Local AI via Ollama.') :
        (vi ? 'Chưa chọn AI.' : 'No AI selected.')}
        {vi ? ' Di chuột hoặc nhấn phím để tiếp quản. Không chụp màn hình.' :
          ' Move the pointer or press a key to take over. No screenshots.'}</small>
    </div>
  );
}
