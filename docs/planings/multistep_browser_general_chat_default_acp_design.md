# Kabin Multi-Step Browser Use, General Chat & Default ACP

*   **Author:** Nguyen Nhat Quang
*   **Status:** Proposed
*   **Date:** 2026-12-13

--------------------------------------------------------------------------------

## Overview

Tài liệu này mô tả thiết kế cho ba thay đổi nhằm hợp nhất luồng Browser Use với Chat và đơn giản hóa thao tác hàng ngày trong Kabin:

1.  **Multi-site, multi-step Browser Use (`internal/browseruse/`, `chrome-extension/`)**: Cho phép planner (vòng lặp gọi mô hình suy luận bước tiếp theo trên trình duyệt) thực hiện chuỗi thao tác xuyên nhiều website (ví dụ: tạo và tải ảnh ở trang A → mở trang B → upload chính ảnh vừa tải để tạo video) bằng cách gỡ bỏ lệnh thoát sớm khi tải file trong `desktop.go`, bổ sung cơ chế `upload` có kiểm soát cho tệp vừa tải trong phiên, tăng ngân sách bước/thời gian, và chống lặp vô hạn.
2.  **General Chat không cần thư mục, bỏ project `Chrome` & quản lý lịch sử (`internal/store/`, `internal/orchestrator/`, `frontend/`)**: Loại bỏ project ảo `kabin-chrome`, cho phép tạo và tiếp tục cuộc hội thoại **General Chat** (chế độ `ModeSingle`, không cần chọn thư mục Git `repoDir`), chạy Browser Use trực tiếp trong phiên Chat đang mở, và bổ sung nút xóa từng phiên hoặc xóa toàn bộ lịch sử chat (kèm dọn dữ liệu `kabin-chrome` cũ).
3.  **Cấu hình Default ACP (`app_settings`, `PromptOptionsPanel.tsx`, `desktop.go`)**: Trong Kabin, **ACP (Agent Client Protocol)** là giao thức kết nối với các CLI agent (`codex`, `claude`, `agy`). Thay đổi này lưu lựa chọn `cliId`, `model`, `effort` mặc định trong SQLite để tự động áp dụng khi mở app, tạo cuộc hội thoại mới, và làm ưu tiên #1 (có fallback) cho Browser Use planner.

## The Problem

1.  **Browser Use bị cắt ngang khi hoàn tất tải tệp đầu tiên và không thể upload sang trang kế tiếp**:
    *   Trong `internal/browseruse/desktop.go`, ngay khi `outcome.Download != nil`, vòng lặp `Desktop.work` gọi `ImportBrowserImage` rồi `return nil` ngay lập tức, làm đứt mạch các yêu cầu có vế sau (như chuyển sang Google Flow để tạo video).
    *   `sensitiveControl` (danh sách từ khóa nhạy cảm bị chặn cứng ở `tier2Deny`) trong `desktop_actions.go` chặn mọi nút `upload` / `tai len` trước khi kiểm tra loại hành động, và web DOM JS không thể tự gán đường dẫn tệp máy vào `<input type="file">`.
    *   `waitForDownload` trong `desktop-bridge.js` chỉ đối chiếu với `task.origin` của trang đầu tiên, nên khi chuyển sang trang thứ 2 sẽ không nhận diện được file tải về.
    *   Giới hạn `maxSteps = 24` và `8 phút` không đủ cho chuỗi tác vụ tạo ảnh + chờ render video xuyên nhiều trang.
2.  **Sidebar hiển thị các mục project ảo `Chrome` không cần thiết và ép chọn thư mục mới được Chat**:
    *   Mỗi lượt Browser Use tạo ra một cuộc hội thoại mới `chrome-<taskID>` với trạng thái `archived` dưới project ảo `kabin-chrome` (`internal/store/browser_images.go`), làm đầy sidebar và tách rời khỏi phiên Chat hiện tại.
    *   `orchestrator/conversation.go` và `App.tsx` chặn gửi prompt nếu không có `repoDir`, khiến người dùng không thể chat nhanh mà không chọn thư mục dự án.
    *   Giao diện và backend chưa có chức năng xóa từng phiên chat hoặc xóa toàn bộ lịch sử chat, và 4 bảng cũ (`audit_events`, `file_diffs`, `permission_decisions`, `agent_sessions`) chưa có `ON DELETE CASCADE`.
3.  **Chưa có cấu hình Default ACP thống nhất**:
    *   `useKabinStore.ts` chỉ lấy CLI `Ready` đầu tiên khi khởi tạo, còn `desktop.go:browserAgent` chưa nhận `model`/`effort` mặc định từ cấu hình người dùng.

## Goals

*   **Nối chuỗi đa trang trong Browser Use**: Gỡ bỏ `return nil` sớm khi `outcome.Download != nil`; lưu đường dẫn tệp tải về vào `sessionDownloads` của phiên (và nạp lại từ `browser_image_imports` của cuộc hội thoại nếu tiếp tục ở lượt sau), tiếp tục vòng lặp cho tới khi planner trả `done` hoặc `ask_user`.
*   **Upload có kiểm soát theo nguồn gốc**: Hỗ trợ action `upload` gắn tệp từ `sessionDownloads` vào `<input type="file">` qua `chrome.debugger` (`DOM.setFileInputFiles`), luôn yêu cầu xác nhận Tầng 1 (`tier1Confirm`, hiện tên tệp + origin đích) và giữ chặn cứng Tầng 2 (`tier2Deny`) với mọi tệp tùy ý ngoài `sessionDownloads`.
*   **Ngân sách & chống lặp**: Tăng `maxSteps` lên `50`, timeout tổng lên `15 phút`, và dừng trả `ask_user` nếu planner lặp cùng 4-tuple `(kind, target, text, url)` 3 lần liên tiếp.
*   **General Chat & bỏ `kabin-chrome`**: Cho phép `conversations.project_id` mang giá trị `NULL` và `runs.repo_dir = ""` cho General Chat (chỉ chạy `ModeSingle`, cấp thư mục scratch tách biệt theo phiên `%LOCALAPPDATA%\Kabin\chats\<convID>` làm CWD cho ACP `PermissionBroker`, bỏ qua Git snapshot/worktree, ẩn Diff/Apply trên UI). Chạy Browser Use trực tiếp trong `activeConversationId` đang mở.
*   **Xóa lịch sử & dọn dữ liệu `kabin-chrome` cũ**: Thêm API `DeleteConversation(id)` và `ClearAllChats()`, nút xóa trên từng conversation và nút xóa toàn bộ lịch sử có hộp thoại xác nhận trên sidebar, xóa toàn bộ bản ghi SQLite, `liveACP` (tiến trình ACP đang chạy), worktree/thư mục scratch và ảnh chụp màn hình tạm tương ứng.
*   **Default ACP**: Lưu `{ cliId, model, effort }` vào bảng `app_settings`, tự áp dụng lúc khởi động app, lúc bấm `New conversation`, và làm lựa chọn đầu tiên cho Browser Use planner (chỉ truyền `model`/`effort` khi `selectedAgent == defaultACP.CLIID`, tự fallback nếu CLI mặc định chưa sẵn sàng).

## Non-Goals

*   Không cho phép Browser Use upload tệp bất kỳ từ ổ đĩa người dùng ngoài danh sách `sessionDownloads` của phiên.
*   Không hỗ trợ `ModeFanOut` (nhiều agent song song), Diff/Apply Git, hoặc 3D Office worktree cho General Chat.
*   Không xây dựng trình thiết kế workflow kéo-thả; vẫn điều phối bằng prompt tự nhiên.

## Critical User Journeys (CUJs)

### CUJ 1: Tạo ảnh trên trang A rồi chuyển sang trang B tạo video trong một lệnh

*   **Given**: Người dùng mở app Kabin (đã cấu hình Default ACP), mở General Chat hoặc Project Chat và bật nút `Browser`.
*   **When**: Người dùng gửi *"Mở Gemini tạo ảnh Doraemon rồi sang Google Flow tạo video 10s"*.
*   **Then**: Kabin mở Gemini, tạo và tải ảnh về (`sessionDownloads` ghi nhận file + hiển thị thẻ ảnh trong Chat), tiếp tục điều hướng sang Google Flow, hiện thẻ duyệt Tầng 1 cho thao tác `upload`, dùng `DOM.setFileInputFiles` nạp đúng ảnh vừa tải, nhập prompt tạo video và kết thúc bằng trạng thái `done` hoặc `ask_user`.

### CUJ 2: Tạo General Chat không cần thư mục, dùng Browser Use chung phiên & xóa lịch sử

*   **Given**: Người dùng mở Kabin mà không chọn bất kỳ thư mục dự án nào.
*   **When**: Người dùng bấm `New conversation`, trò chuyện với Default ACP, bật `Browser` chạy tác vụ web ngay trong cùng phiên đó, sau đó bấm nút xóa phiên (hoặc nút xóa toàn bộ lịch sử).
*   **Then**: Phiên tạo mới và gửi prompt thành công mà không báo lỗi thiếu repository, không tạo project `Chrome` trên sidebar, và khi xác nhận xóa thì toàn bộ bản ghi SQLite, tiến trình `liveACP`, thư mục scratch và ảnh chụp màn hình tạm đều bị xóa.

## Technical Plan (Architecture)

```text
+-----------------------------------------------------------------------+
|                       Kabin Frontend (React/TS)                       |
|  - Sidebar: General Chat section (no repo) + Projects + Delete/Clear  |
|  - PromptComposer / PromptOptionsPanel: "Set as default" + Browser    |
+-----------------------------------+-----------------------------------+
                                    | Wails Bridge (app.go)
         +--------------------------+--------------------------+
         v                                                     v
+-------------------------------+             +-----------------------------------+
|  orchestrator.Coordinator     |             |  browseruse.Desktop               |
|  - General Chat (repoDir="")  |             |  - Turn coordination w/Coordinator|
|    -> scratch CWD, ModeSingle |             |  - maxSteps=50, 15m, loop-detect  |
|  - Reuse CloseConversation    |             |  - sessionDownloads + upload      |
+---------------+---------------+             +-----------------+-----------------+
                |                                               | Native Messaging
                v                                               v
+-------------------------------+             +-----------------------------------+
|  store.SQLiteStore            |             |  chrome-extension (MV3)           |
|  - app_settings (Default ACP) |             |  - chrome.debugger                |
|  - project_id NULL + v6 purge |             |    DOM.setFileInputFiles (upload) |
|  - Ordered cascade delete     |             |  - tab.url origin for downloads   |
+-------------------------------+             +-----------------------------------+
```

### 1. Multi-site, Multi-step Browser Use & Controlled Upload (`internal/browseruse/`, `chrome-extension/`)

#### 1.1 Bỏ ngắt sớm khi tải tệp, `sessionDownloads` & Chống lặp (`desktop.go`, `host.go`)
*   Trong `Desktop.work`, khi `outcome.Download != nil`, vẫn lưu tệp vào Chat (`ImportBrowserImage`) và ghi `sessionDownload{DownloadID, Path, Name}` vào `sessionDownloads` của lượt chạy, **không** `return nil` nữa. Cập nhật `feedback = "Đã tải <name> (<path>) và lưu vào Chat. Tiếp tục bước tiếp theo nếu mục tiêu chưa hoàn tất."`. Khi `case "done":` chạy, chỉ báo thiếu ảnh nếu `task.DownloadImage && len(sessionDownloads) == 0`.
*   Nếu người dùng tiếp tục một cuộc hội thoại đã có file tải về từ lượt trước, nạp thêm danh sách file đã nhập của cuộc hội thoại đó từ DB (kiểm tra file còn tồn tại trên đĩa) vào `sessionDownloads`.
*   Tăng `maxSteps` từ `24` lên `50`, timeout tổng `Desktop.Start` lên `15 phút`, giữ timeout mỗi bước `45s`.
*   **Chống lặp vô hạn**: Theo dõi 4-tuple `(kind, target, text, url)`; nếu lặp giống hệt 3 lần liên tiếp trong cùng một lượt, tự dừng và trả về trạng thái `ask_user` nêu rõ bước bị kẹt.

#### 1.2 Upload có kiểm soát qua `chrome.debugger` (`desktop_actions.go`, `manifest.json`, `desktop-bridge.js`, `page.js`)
*   Bổ sung action `{"kind":"upload","target":<id>,"text":"<filename_or_path>"}` trong `host.go:parseAction` và `instructions`.
*   Trong `desktop_actions.go:evaluateAction`: kiểm tra nhánh `act.Kind == "upload"` **trước** bộ lọc `sensitiveControl`. Go tự đối chiếu `choice.Text` (theo `Name` hoặc `filepath.Clean` không phân biệt hoa thường trên Windows) với `sessionDownloads`; nếu không khớp trả `tier2Deny` (chặn cứng), nếu khớp trả `tier1Confirm` (luôn xác nhận với người dùng) và truyền đường dẫn `localPath` chuẩn do Go giữ xuống extension.
*   Phía `chrome-extension`: thêm `"debugger"` vào `manifest.json`. Trong `desktop-bridge.js`: dùng `new URL(tab.url).origin` (đã qua `allowedOrigins`) cho `waitForDownload` thay cho `task.origin`. Khi `operate` nhận `kind === "upload"`, gắn `chrome.debugger` vào handle phần tử `<input type="file">` (kể cả input ẩn `display: none` và xuyên Shadow DOM/iframe) để gọi `DOM.setFileInputFiles`, đảm bảo `chrome.debugger.detach` luôn chạy trong `try ... finally`.

### 2. Bỏ `kabin-chrome`, Hỗ trợ General Chat & Xóa Lịch Sử (`internal/store/`, `internal/orchestrator/`, `app.go`, `frontend/`)

#### 2.1 General Chat không cần `repoDir` & Phối hợp lượt với `Desktop` (`store`, `orchestrator/`, `browser_images.go`)
*   Cho phép `conversations.project_id` nhận `NULL` (`project_id TEXT REFERENCES projects(id)`) với `sql.NullString` trong `ConversationRecord`, `insertConversation`, `readConversation`. Giữ nguyên hợp đồng `ListConversations("")` trả về mọi cuộc hội thoại và lọc `!c.projectId` trên frontend.
*   Trong `orchestrator/conversation.go`: khi `req.RepoDir == ""` (General Chat, chỉ hỗ trợ `ModeSingle`), bỏ qua `CreateSnapshotRef` và `ProvisionWorktree`; tạo thư mục scratch `%LOCALAPPDATA%\Kabin\chats\<convID>` (`os.MkdirAll`) làm CWD cho ACP `PermissionBroker` và `NewSession`, đặt `branch = ""`, `baseRef = ""`.
*   Trong `chat_resume.go:restoreConversation`: khi `run.RepoDir == ""`, bỏ qua kiểm tra `run.BaseRef` và `VerifyConversationWorktree`.
*   **Phối hợp sở hữu phiên**: `ensureBrowserTurn` tạo `runID` duy nhất (`run-<nano>`) thay vì `conversationID + "-1"`, và đánh dấu lượt Browser Use bằng `worktree_path = ""` để `ConversationWorkspace` / `LatestConversationAgents` không nhầm với worktree code. `Coordinator` và `Desktop` kiểm tra khóa chéo theo `conversationID` để không chạy song song 2 lượt trên cùng một phiên.

#### 2.2 Xóa từng phiên & Xóa toàn bộ lịch sử (`store`, `orchestrator`, `app.go`, `Sidebar.tsx`)
*   `Coordinator.DeleteConversation(ctx, convID)` và `ClearAllChats(ctx)` gọi `Desktop.StopForConversation(convID)` và tái sử dụng `Coordinator.CloseConversation` (hủy `turnCancel`, đóng `liveACP`), sau đó gọi `store` xóa DB trong 1 transaction (truy vấn `browser_chat_attachments.path` trước để xóa file ảnh tạm sau khi commit, xóa 4 bảng con không có cascade `audit_events`, `file_diffs`, `permission_decisions`, `agent_sessions` rồi xóa `runs` và `conversations`), và dọn thư mục scratch/worktree.
*   Trong `sqlite.go`: sửa lỗi `return tx.Commit()` sớm ở `if version < 5` để `version < 6` luôn chạy; migration v6 xóa dữ liệu `kabin-chrome` (xóa bảng con trước, rồi `runs`, `conversations`, `projects`) và rebuild bảng `conversations` để bỏ `NOT NULL` trên `project_id`.

### 3. Default ACP (`app_settings`, `useKabinStore.ts`, `PromptOptionsPanel.tsx`, `desktop.go`)

#### 3.1 Nguồn sự thật duy nhất (`app_settings` + `DefaultACPConfig`)
*   Thêm bảng `app_settings (key TEXT PRIMARY KEY, value_json TEXT NOT NULL)` và struct `DefaultACPConfig { CLIID, Model, Effort }` (`GetDefaultACP` trả `(nil, nil)` nếu chưa cài).
*   Frontend đồng bộ `GetDefaultACP()` khi khởi động và khi `startNewConversation(null)` (sửa `setProjects` ở `useKabinStore.ts` để không tự đẩy người dùng khỏi General Chat khi `selectedProjectId === null` lúc đang ở General Chat). Đặt nút **"Set as default"** trong `PromptOptionsPanel.tsx`.
*   `Desktop.Start` nhận `DefaultACPConfig` làm ưu tiên #1 cho `browserAgent`; chỉ gọi `client.ConfigurePrompt` áp dụng `Model`/`Effort` khi `selectedAgent == defaultACP.CLIID`.

## Non-Functional Requirements

*   **An toàn dữ liệu**: Action `upload` luôn ở `tier1Confirm` và chỉ chấp nhận đường dẫn do Go giải mã trực tiếp từ `sessionDownloads` của phiên hiện tại; từ chối mọi đường dẫn khác (`tier2Deny`).
*   **Toàn vẹn tham chiếu**: Mọi thao tác xóa lịch sử đều thực thi trong SQLite transaction (bảng con không có cascade trước, bảng cha sau) và đóng `liveACP` / `Desktop` trước khi xóa thư mục trên Windows.

## Risks & Mitigations

*   **Thanh cảnh báo `"Kabin Browser Use started debugging this browser"` khi dùng `chrome.debugger`**: Bọc `attach`/`detach` trong `try ... finally` để gỡ ngay sau `DOM.setFileInputFiles`.
*   **Tác vụ đa trang lặp vô hạn**: Dừng bằng `ask_user` khi lặp 4-tuple `(kind, target, text, url)` 3 lần liên tiếp, kết hợp timeout `45s` mỗi bước planner.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Tạo một project ảo mới tên `"General"` thay cho `kabin-chrome`

*   **Pros**: Không cần sửa khóa ngoại `conversations.project_id` hoặc thêm UI riêng cho General Chat trên sidebar.
*   **Cons**: Lặp lại vấn đề của `kabin-chrome` — làm rối danh sách Projects và buộc mọi kiểm tra `repoDir` phải tiếp tục viết ngoại lệ.
*   **Reason for Rejection**: Chọn `project_id` nullable (`NULL` cho General Chat) để tách bạch hoàn toàn khỏi danh sách Projects.

### Alternative B: Chỉ lưu Default ACP trong `localStorage` của trình duyệt

*   **Pros**: Không cần thêm bảng `app_settings` trong SQLite hay Wails bindings `GetDefaultACP`/`SetDefaultACP`.
*   **Cons**: Backend (`browseruse.Desktop`) không đọc được `localStorage` của WebView2.
*   **Reason for Rejection**: Chọn lưu trong SQLite (`app_settings`) làm nguồn sự thật duy nhất cho cả backend và frontend.

### Alternative C: Đánh dấu xóa mềm (`status = 'deleted'`) thay vì xóa thật trong SQLite

*   **Pros**: Không cần xử lý xóa tuần tự các bảng con tham chiếu `runs(id)`.
*   **Cons**: Không giải phóng dung lượng `audit_events`/`chat_generated_files` và không dọn được thư mục worktree hay ảnh chụp màn hình tạm trên đĩa.
*   **Reason for Rejection**: Yêu cầu xóa sạch dữ liệu session cũ và dọn tệp trên đĩa.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: SQLite Schema, Migration, Delete/Clear APIs & General Chat Backend (`internal/store/`, `internal/orchestrator/`)

1. **`internal/store/schema.sql` & `internal/store/sqlite.go` (Modify)**
   * **Proposed Changes**:
     * Sửa `conversations.project_id TEXT REFERENCES projects(id)` (nullable) và dùng `sql.NullString` trong `ConversationRecord`, `insertConversation`, `readConversation`.
     * Thêm bảng `app_settings (key TEXT PRIMARY KEY, value_json TEXT NOT NULL)`.
     * Sửa `return tx.Commit()` sớm ở `if version < 5` trong `sqlite.go:286`. Trong `if version < 6`, thực hiện theo thứ tự: (a) xóa dữ liệu `kabin-chrome` (4 bảng con không cascade → `runs` → `conversations` → `projects`), (b) rebuild `conversations` (`CREATE TABLE conversations_new ...`, copy dữ liệu gồm `agent_profile_json`, `DROP TABLE conversations`, `ALTER TABLE ... RENAME`).
     * Giữ nguyên hợp đồng `ListConversations("")` trả về tất cả conversations; thêm `GetDefaultACP` / `SetDefaultACP` với `DefaultACPConfig{ CLIID, Model, Effort }` (trả `(nil, nil)` nếu chưa có).
2. **`internal/store/chat.go` & `internal/store/browser_images.go` (Modify)**
   * **Proposed Changes**:
     * Thêm `DeleteConversation(ctx, convID) ([]string, error)` và `ClearAllChats(ctx) ([]string, error)` (lấy `browser_chat_attachments.path` trước khi xóa, xóa 4 bảng con không cascade theo `run_id IN (SELECT id FROM runs WHERE conversation_id = ?)`, rồi xóa `runs` và `conversations`, trả về danh sách path ảnh tạm để caller unlink sau commit).
     * Cập nhật `StartBrowserChat` / `ensureBrowserTurn(ctx, tx, convID, taskID, host, prompt, cliID, running)` tạo `runID := fmt.Sprintf("run-%d", time.Now().UnixNano())` (tránh trùng khóa khi chạy nhiều lượt trong cùng phiên) và gắn vào `convID` (nếu rỗng thì tạo General Chat mới `project_id = NULL`, `status = 'active'`).
     * Thêm `ListConversationDownloads(ctx, convID)` để nạp lại `sessionDownloads` từ `browser_image_imports` / `chat_generated_files`.
3. **`internal/orchestrator/conversation.go` & `internal/orchestrator/chat_resume.go` (Modify)**
   * **Proposed Changes**:
     * Trong `SendPrompt`: cho phép `RepoDir == ""` khi `Mode == ModeSingle` (General Chat), tạo thư mục scratch `%LOCALAPPDATA%\Kabin\chats\<convID>` (`os.UserCacheDir()` / `os.Getenv("LOCALAPPDATA")`, `os.MkdirAll`), bỏ qua `CreateSnapshotRef`/`ProvisionWorktree`, đặt `baseRef = ""`, `branch = ""`.
     * Trong `restoreConversation`: khi `run.RepoDir == ""`, bỏ qua kiểm tra `run.BaseRef` và `VerifyConversationWorktree`.
     * Bảo vệ `CloseConversation` và `ApplyConversation` khi `conv.repoDir == ""`.
     * Thêm `DeleteConversation(ctx, convID)` và `ClearAllChats(ctx)` trên `Coordinator`: tái sử dụng `CloseConversation`, gọi `StopBrowserForConversation`, xóa DB qua `store`, rồi xóa ảnh tạm và thư mục scratch.
4. **`internal/store/chat_test.go` & `internal/orchestrator/coordinator_test.go` (Modify)**
   * **Proposed Changes**: Test migration v6 (xóa `kabin-chrome` không lỗi FK), `ConversationRecord` `NULL` `project_id`, `GetDefaultACP`/`SetDefaultACP`, General Chat `SendPrompt` + `restoreConversation`, và `DeleteConversation`/`ClearAllChats` (kèm xóa file ảnh tạm).

### Phase 2: Default ACP, General Chat UI & Delete/Clear Controls (`app.go`, `frontend/`)

5. **`app.go` (Modify)**
   * **Proposed Changes**: Thêm `GetDefaultACP() (*store.DefaultACPConfig, error)`, `SetDefaultACP(cfg store.DefaultACPConfig) error`, `DeleteConversation(id string) error`, `ClearAllChats() error`. Nối `Coordinator` với `Desktop` để hủy chéo khi xóa hoặc đang chạy lượt.
6. **`frontend/src/types/kabin.ts`, `frontend/src/stores/useKabinStore.ts`, `frontend/src/App.tsx`, `frontend/src/components/Sidebar.tsx`, `frontend/src/components/PromptComposer.tsx`, `frontend/src/components/PromptOptionsPanel.tsx`, `frontend/src/i18n.ts`, `frontend/wailsjs/go/...` (Modify / Regenerate)**
   * **Proposed Changes**:
     * `Sidebar.tsx`: Lọc `!c.projectId` cho mục **General Chat** phía trên danh sách Projects; thêm nút xóa từng conversation và nút **Clear all chats** (kèm `window.confirm`).
     * `useKabinStore.ts` & `App.tsx`: Không xóa `conversations` khi `!hasProjects`; sửa `setProjects` để không tự ghi đè khi người dùng đang chọn General Chat; cho phép gửi prompt khi `repoDir == ""`; nạp `GetDefaultACP()` lúc khởi động và khi `startNewConversation(null)`.
     * `PromptOptionsPanel.tsx`: Thêm nút **"Set as default"** gọi `SetDefaultACP`.
     * `frontend/src/stores/useKabinStore.test.ts`: Thêm test cho General Chat selection và `DefaultACP`.

### Phase 3: Multi-Step Browser Use & Controlled Upload (`internal/browseruse/`, `chrome-extension/`)

7. **`internal/browseruse/desktop.go`, `internal/browseruse/host.go`, `internal/browseruse/desktop_actions.go`, `app.go` (Modify)**
   * **Proposed Changes**:
     * `Desktop.Start` nhận `conversationID` và `defaultACP *store.DefaultACPConfig` (cập nhật cả `handlePopup` và `app.go:DispatchBrowserPrompt`); ưu tiên `defaultACP` trong `browserAgent`, chỉ gọi `ConfigurePrompt` khi `agent == defaultACP.CLIID`.
     * Gỡ bỏ `return nil` khi `outcome.Download != nil` trong `Desktop.work`; lưu `sessionDownload{DownloadID, Path, Name}` vào `sessionDownloads` (nạp thêm từ `ListConversationDownloads` của phiên). Trong `case "done":`, kiểm tra `if task.DownloadImage && len(sessionDownloads) == 0`.
     * Tăng `maxSteps = 50`, timeout `15 phút`, thêm bộ đếm lặp `(kind, target, text, url)` 3 lần → trả `ask_user`.
     * Hỗ trợ `upload` (`{"kind":"upload","target":<id>,"text":"<filename_or_path>"}`) trong `host.go` và `desktop_actions.go` (kiểm tra `act.Kind == "upload"` trước `sensitiveControl`; đối chiếu `sessionDownloads` bằng `Name` hoặc `filepath.Clean` không phân biệt hoa thường trên Windows; trả `tier1Confirm` nếu khớp, `tier2Deny` nếu không khớp).
8. **`chrome-extension/manifest.json`, `chrome-extension/desktop-bridge.js`, `chrome-extension/page.js` (Modify)**
   * **Proposed Changes**:
     * `manifest.json`: Thêm `"debugger"` vào `permissions`.
     * `page.js`: Thêm `'upload'` vào `stages`; cho phép `describe(node)` nhận diện `<input type="file">` (kể cả khi `display: none` / `0x0`).
     * `desktop-bridge.js`: Dùng `new URL(tab.url).origin` cho `waitForDownload`; xử lý `action.kind === 'upload'` qua `chrome.debugger` `DOM.setFileInputFiles` với `try ... finally` `chrome.debugger.detach`.
9. **`internal/browseruse/desktop_actions_test.go` & `internal/browseruse/host_test.go` (Modify)**
   * **Proposed Changes**: Test `parseAction` cho `upload`, `evaluateAction` cho `upload` trong/ngoài `sessionDownloads`, `Desktop.work` tiếp tục sau download, phát hiện lặp 3 lần, và `DefaultACP` fallback.

### Verification Plan

*   **Compilation/Build**: `go build ./...` tại `e:\Kabin` và `npm.cmd run build` tại `e:\Kabin\frontend` (kèm `wails generate module` nếu chạy qua Wails).
*   **Unit Tests**:
    *   `go test ./internal/store/... ./internal/orchestrator/... ./internal/browseruse/...`
    *   `npm.cmd test` tại `e:\Kabin\frontend`
    *   `node --check chrome-extension/desktop-bridge.js` & `node --check chrome-extension/page.js`
*   **E2E / Integration Verification**:
    *   Chạy `.\chrome-extension\setup-host.ps1`, reload extension, mở `wails dev`: kiểm tra sidebar không còn project `Chrome` / `kabin-chrome`, tạo General Chat không cần thư mục, xác minh luồng tải ảnh ở trang A → lưu `sessionDownloads` → upload ở trang B qua thẻ Tầng 1, test đặt Default ACP và xóa từng/toàn bộ lịch sử chat.

--------------------------------------------------------------------------------

*Drafted with EGM*
