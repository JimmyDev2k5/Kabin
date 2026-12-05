import { create } from 'zustand';
import type { AgentStatus, AvailabilityStatus } from './types/kabin';

export type Locale = 'en' | 'vi';
const localeKey = 'kabin.language';

const messages = {
  title: ['Kabin — AI Agent Workspace', 'Kabin — Không gian làm việc của agent AI'],
  workspace: ['Workspace', 'Không gian làm việc'],
  workspaceViews: ['Workspace views', 'Chế độ xem không gian làm việc'],
  workspaceSidebar: ['Workspace sidebar', 'Thanh bên không gian làm việc'],
  agentWorkspace: ['Agent workspace', 'Không gian agent'],
  office: ['3D Office', 'Văn phòng 3D'],
  pipeline: ['Pipeline', 'Tiến trình'],
  audit: ['Audit & Diffs', 'Nhật ký & thay đổi'],
  activity: ['Activity', 'Hoạt động'],
  toggleActivity: ['Toggle activity (Ctrl+L)', 'Bật/tắt hoạt động (Ctrl+L)'],
  loadingOffice: ['Loading 3D Office…', 'Đang tải Văn phòng 3D…'],
  noWebGL: ['3D Office needs WebGL. Choose a workstation below or open Pipeline.', 'Văn phòng 3D cần WebGL. Chọn một bàn làm việc bên dưới hoặc mở Tiến trình.'],
  collapseSidebar: ['Collapse sidebar', 'Thu gọn thanh bên'],
  expandSidebar: ['Expand sidebar', 'Mở rộng thanh bên'],
  toggleSidebar: ['Toggle sidebar (Ctrl+B)', 'Bật/tắt thanh bên (Ctrl+B)'],
  newConversation: ['New conversation', 'Cuộc trò chuyện mới'],
  projects: ['Projects', 'Dự án'],
  addRepository: ['Add repository', 'Thêm kho Git'],
  openRepository: ['Open repository', 'Mở kho Git'],
  conversations: ['Conversations', 'Cuộc trò chuyện'],
  noConversations: ['No conversations yet', 'Chưa có cuộc trò chuyện'],
  applied: ['Applied', 'Đã áp dụng'],
  language: ['Language', 'Ngôn ngữ'],
  manageAgents: ['Manage agents', 'Quản lý agent'],
  readyCount: ['{count} ready', '{count} sẵn sàng'],
  manageAgentsCount: ['Manage agents, {count} ready', 'Quản lý agent, {count} sẵn sàng'],
  closeAgentSettings: ['Close agent settings', 'Đóng phần quản lý agent'],
  scanning: ['Scanning…', 'Đang quét…'],
  scanningAgents: ['Checking agents on this machine…', 'Đang kiểm tra agent trên máy…'],
  rescan: ['Rescan', 'Quét lại'],
  scanFailed: ['Could not check local agents. Rescan to try again.', 'Không kiểm tra được agent trên máy. Hãy quét lại.'],
  noAgents: ['No supported agents detected.', 'Chưa dò được agent được hỗ trợ.'],
  ready: ['Ready', 'Sẵn sàng'],
  signInRequired: ['Sign-in required', 'Cần đăng nhập'],
  signInHelp: ['Sign in with the agent’s CLI, then rescan.', 'Đăng nhập bằng CLI của agent, rồi quét lại.'],
  adapterRequired: ['Adapter required', 'Cần bộ kết nối'],
  notInstalled: ['Not installed', 'Chưa cài đặt'],
  probeFailed: ['Check failed', 'Kiểm tra thất bại'],
  unavailable: ['Unavailable', 'Không khả dụng'],
  readyExplanation: ['Ready means Kabin passed its local checks. A provider may still ask you to sign in.', 'Sẵn sàng nghĩa là agent đã qua kiểm tra trên máy. Nhà cung cấp vẫn có thể yêu cầu đăng nhập.'],
  installAdapter: ['Install adapter', 'Cài bộ kết nối'],
  installing: ['Installing…', 'Đang cài…'],
  agentSetupFailed: ['Agent setup failed.', 'Không thiết lập được agent.'],
  introStart: ['What are we', 'Hôm nay mình'],
  introEmphasis: ['building?', 'làm gì?'],
  introDescription: ['Give your agents a task. Follow their work in the 3D Office.', 'Giao việc cho agent và theo dõi trong Văn phòng 3D.'],
  suggestedPrompts: ['Suggested prompts', 'Gợi ý prompt'],
  exploreTitle: ['Explore the codebase', 'Khám phá mã nguồn'],
  exploreDetail: ['Map structure and entry points', 'Xem cấu trúc và điểm bắt đầu'],
  explorePrompt: ['Walk me through this repository. Identify the main entry points, how the modules fit together, and how to run the project locally.', 'Giới thiệu kho mã nguồn này. Chỉ ra các điểm bắt đầu, cách các mô-đun kết nối và cách chạy dự án trên máy.'],
  bugTitle: ['Investigate a bug', 'Tìm nguyên nhân lỗi'],
  bugDetail: ['Trace an issue and suggest a fix', 'Lần theo lỗi và đề xuất cách sửa'],
  bugPrompt: ['Help me investigate this bug: [describe the issue]. Trace the relevant code, identify the likely root cause, and propose a focused fix.', 'Giúp tôi tìm hiểu lỗi này: [mô tả lỗi]. Lần theo đoạn mã liên quan, xác định nguyên nhân có khả năng nhất và đề xuất cách sửa cụ thể.'],
  testsTitle: ['Write tests', 'Viết kiểm thử'],
  testsDetail: ['Cover important behavior', 'Kiểm tra các hành vi quan trọng'],
  testsPrompt: ['Review the existing test coverage and add focused tests for important behavior that is currently uncovered. Run the relevant test suite.', 'Xem lại độ bao phủ kiểm thử và bổ sung kiểm thử cho những hành vi quan trọng còn thiếu. Chạy bộ kiểm thử liên quan.'],
  pauseAnimation: ['Pause agent animation', 'Tạm dừng chuyển động của agent'],
  resumeAnimation: ['Resume agent animation', 'Tiếp tục chuyển động của agent'],
  promptComposer: ['Prompt composer', 'Khung soạn prompt'],
  prompt: ['Prompt', 'Prompt'],
  opening: ['Opening…', 'Đang mở…'],
  chooseRepository: ['Choose repository', 'Chọn kho Git'],
  desktopRepository: ['Open Kabin on desktop to choose a repository.', 'Mở ứng dụng Kabin trên máy để chọn kho Git.'],
  repositoryRequired: ['Choose a repository before sending.', 'Chọn kho Git trước khi gửi.'],
  desktopPrompt: ['Open Kabin on desktop to send a prompt.', 'Mở ứng dụng Kabin trên máy để gửi prompt.'],
  promptPlaceholder: ['Describe a task, ask a question, or plan a change…', 'Giao việc, đặt câu hỏi hoặc lên kế hoạch thay đổi…'],
  chooseAgent: ['Choose an agent', 'Chọn agent'],
  chooseAgents: ['Choose agents', 'Chọn các agent'],
  agentPicker: ['Agent picker', 'Bộ chọn agent'],
  agentCount: ['{count} agents', '{count} agent'],
  noReadyAgents: ['No agent is ready. Open agent settings to get started.', 'Chưa có agent sẵn sàng. Mở phần quản lý agent để thiết lập.'],
  selectedAgentUnavailable: ['A selected agent needs attention. Check the agent list before sending.', 'Có agent đã chọn cần thiết lập. Kiểm tra danh sách trước khi gửi.'],
  fanoutHint: ['Select up to four ready agents. Each runs in its own worktree.', 'Chọn tối đa bốn agent sẵn sàng. Mỗi agent làm việc trong một worktree riêng.'],
  agentLocked: ['This conversation uses its original agent settings.', 'Cuộc trò chuyện này dùng cấu hình agent ban đầu.'],
  historicalConversation: ['This conversation is closed or from a previous launch. Start a new conversation to send a prompt.', 'Cuộc trò chuyện đã đóng hoặc thuộc lần mở app trước. Tạo cuộc trò chuyện mới để gửi prompt.'],
  savedAgentInvalid: ['This conversation is missing a valid agent configuration. Start a new conversation to send a prompt.', 'Cuộc trò chuyện thiếu cấu hình agent hợp lệ. Tạo cuộc trò chuyện mới để gửi prompt.'],
  advanced: ['Advanced', 'Nâng cao'],
  mode: ['Execution mode', 'Chế độ chạy'],
  single: ['Single agent', 'Một agent'],
  fanout: ['Fan-out', 'Chạy song song'],
  permissions: ['Permission preset', 'Quyền truy cập'],
  askAll: ['Ask for permission', 'Hỏi trước khi thực hiện'],
  askAllDetail: ['Confirm actions that require permission.', 'Xác nhận các thao tác cần cấp quyền.'],
  worktreeEdits: ['Allow worktree edits', 'Cho phép sửa trong worktree'],
  worktreeEditsDetail: ['Approve safe worktree edits automatically. Other permissions still require confirmation.', 'Tự cho phép sửa an toàn trong worktree. Các quyền khác vẫn cần xác nhận.'],
  send: ['Send', 'Gửi'],
  sendPrompt: ['Send prompt', 'Gửi prompt'],
  sendWithEnter: ['Send prompt (Enter)', 'Gửi prompt (Enter)'],
  stopRun: ['Stop run', 'Dừng lượt chạy'],
  applyChanges: ['Apply changes', 'Áp dụng thay đổi'],
  applying: ['Applying…', 'Đang áp dụng…'],
  enterToSend: ['to send', 'để gửi'],
  enterForNewline: ['for a new line', 'để xuống dòng'],
  permissionCount: ['Permission ({count})', 'Yêu cầu quyền ({count})'],
  actionRequested: ['Action requested', 'Có yêu cầu thực hiện'],
  inspect: ['Inspect', 'Xem chi tiết'],
  allowOnce: ['Allow once', 'Cho phép một lần'],
  allowSession: ['Allow for session', 'Cho phép trong phiên'],
  deny: ['Deny', 'Từ chối'],
  agentActivity: ['Agent activity', 'Hoạt động của agent'],
  closeActivity: ['Close activity', 'Đóng bảng hoạt động'],
  workstation: ['Workstation', 'Bàn làm việc'],
  workstations: ['Agent workstations', 'Bàn làm việc của các agent'],
  noActivity: ['No activity yet', 'Chưa có hoạt động'],
  waitingOutput: ['Waiting for output', 'Đang chờ kết quả'],
  seeOutput: ['Send a prompt to see agent output here.', 'Gửi prompt để xem kết quả của agent tại đây.'],
  streamOutput: ['Stream events appear as the agent works.', 'Nhật ký sẽ hiện khi agent làm việc.'],
  runPipeline: ['Run pipeline', 'Tiến trình lượt chạy'],
  pipelineDescription: ['Track worktree setup, agent progress, and change review.', 'Theo dõi quá trình tạo worktree, hoạt động của agent và rà soát thay đổi.'],
  prepareWorktrees: ['Prepare worktrees', 'Chuẩn bị worktree'],
  prepareDescription: ['Snapshot the repository and create a separate worktree for each agent.', 'Chụp trạng thái kho Git và tạo worktree riêng cho từng agent.'],
  agentWork: ['Agent work', 'Công việc của agent'],
  startRun: ['Send a prompt to start a run.', 'Gửi prompt để bắt đầu một lượt chạy.'],
  waitingWorkstations: ['Waiting for workstation details.', 'Đang chờ thông tin bàn làm việc.'],
  reviewChanges: ['Review changes', 'Rà soát thay đổi'],
  overlapsCount: ['Overlapping files ({count})', 'Tệp có thay đổi trùng ({count})'],
  reviewBeforeApply: ['Review each agent’s changes in Audit & Diffs before applying them to the target branch.', 'Xem thay đổi của từng agent trong Nhật ký & thay đổi trước khi áp dụng vào nhánh đích.'],
  diffsCount: ['{count} changes', '{count} thay đổi'],
  showingEvents: ['Showing events for {agent}', 'Đang xem sự kiện của {agent}'],
  auditDescription: ['Inspect agent events and review worktree changes.', 'Xem sự kiện agent và rà soát thay đổi trong worktree.'],
  applyToBranch: ['Apply to target branch', 'Áp dụng vào nhánh đích'],
  overlaps: ['Files edited by multiple agents', 'Tệp được nhiều agent sửa'],
  applySucceeded: ['Applied changes from {agent} to the target branch.', 'Đã áp dụng thay đổi từ {agent} vào nhánh đích.'],
  applyFailed: ['Could not apply changes.', 'Không áp dụng được thay đổi.'],
  noAuditEvents: ['No audit events yet', 'Chưa có sự kiện nhật ký'],
  noTurnEvents: ['This turn has no recorded events.', 'Lượt chạy này chưa ghi nhận sự kiện.'],
  startForAudit: ['Start a run to inspect agent activity here.', 'Bắt đầu một lượt chạy để theo dõi agent tại đây.'],
  idle: ['Idle', 'Đang chờ'],
  thinking: ['Thinking', 'Đang phân tích'],
  coding: ['Coding', 'Đang viết mã'],
  waitingPermission: ['Waiting for permission', 'Đang chờ cấp quyền'],
  done: ['Done', 'Hoàn tất'],
  error: ['Error', 'Lỗi'],
  snapshotting: ['Preparing', 'Đang chuẩn bị'],
  running: ['Running', 'Đang chạy'],
  overlapCheck: ['Checking overlaps', 'Đang kiểm tra thay đổi trùng'],
  readyForApply: ['Ready to apply', 'Sẵn sàng áp dụng'],
  cancelled: ['Cancelled', 'Đã dừng'],
  failed: ['Failed', 'Thất bại'],
} as const;

export type Message = keyof typeof messages;
type Values = Record<string, string | number>;

export function translate(locale: Locale, key: Message, values?: Values): string {
  return messages[key][locale === 'vi' ? 1 : 0].replace(/\{(\w+)\}/g, (placeholder, name: string) =>
    values?.[name]?.toString() ?? placeholder);
}

function initialLocale(): Locale {
  if (typeof window === 'undefined') return 'en';
  try {
    const value = window.localStorage.getItem(localeKey);
    if (value === 'en' || value === 'vi') return value;
  } catch {
    // WebView storage can be disabled. Use the system language for this launch.
  }
  return window.navigator.language?.toLowerCase().split('-')[0] === 'vi' ? 'vi' : 'en';
}

export const useLanguage = create<{ locale: Locale; setLocale: (locale: Locale) => void }>((set) => ({
  locale: initialLocale(),
  setLocale: (locale) => {
    try {
      window.localStorage.setItem(localeKey, locale);
    } catch {
      // Apply the choice for this launch even if it cannot be saved.
    }
    set({ locale });
  },
}));

export function useText() {
  const locale = useLanguage((state) => state.locale);
  return (key: Message, values?: Values) => translate(locale, key, values);
}

export const availabilityText: Record<AvailabilityStatus, Message> = {
  Ready: 'ready',
  AuthRequired: 'signInRequired',
  MissingAdapter: 'adapterRequired',
  NotInstalled: 'notInstalled',
  ProbeFailed: 'probeFailed',
};

export const agentStatusText: Record<AgentStatus, Message> = {
  Idle: 'idle', Thinking: 'thinking', Coding: 'coding', WaitingPermission: 'waitingPermission', Done: 'done', Error: 'error',
};

export const runStatusText: Partial<Record<string, Message>> = {
  Idle: 'idle', Snapshotting: 'snapshotting', FanOut: 'running', WaitingWorkers: 'running',
  OverlapCheck: 'overlapCheck', ReadyForApply: 'readyForApply', Done: 'done', Cancelled: 'cancelled', Failed: 'failed',
};
