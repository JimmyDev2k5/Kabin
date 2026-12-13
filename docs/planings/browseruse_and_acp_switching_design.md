# Kabin Autonomous Browser-Use & Mid-Session ACP Switching

*   **Author:** Nguyen Nhat Quang
*   **Status:** Proposed
*   **Date:** 2026-12-13

--------------------------------------------------------------------------------

## Overview

Tài liệu này mô tả thiết kế cho hai thay đổi kiến trúc trong Kabin:

1.  **Điều khiển trình duyệt tự chủ qua Chrome Extension (`internal/browseruse/` + `chrome-extension/`)**: Chuyển đổi luồng tự động hóa trình duyệt hiện tại từ cơ chế định tuyến và bấm nút bằng regex cứng sang vòng lặp quan sát–suy luận–thao tác đa bước trên trình duyệt Chrome thật của người dùng, có phân tầng kiểm soát rủi ro và cung cấp công cụ CLI `kabin-browser` để coding agent tự kiểm tra giao diện web local (`localhost`).
2.  **Đổi model và agent ACP giữa phiên Chat (`internal/orchestrator/`, `PromptComposer.tsx`)**: Trong Kabin, **ACP (Agent Client Protocol)** là giao thức JSON-RPC kết nối với các CLI agent (`codex`, `claude`, `agy`). Thay đổi này cho phép người dùng đổi `model`/`effort` hoặc chuyển hẳn sang một `CLIID`/`AgentProfileID` khác ngay trong cùng một cuộc hội thoại ở chế độ **ModeSingle** (chế độ chạy 1 agent chính cho cuộc hội thoại) mà không mất worktree đang sửa dở hay ngữ cảnh trao đổi trước đó.

--------------------------------------------------------------------------------

## The Problem

Hiện tại, cả hai luồng đều gặp các giới hạn kỹ thuật sau:

1.  **Browser-Use bị giới hạn bởi regex cứng và thiếu thao tác**:
    *   `route.go:RoutePrompt` chỉ kích hoạt khi prompt khớp với một số mẫu regex định sẵn (URL/domain tường minh, `youtube`/`facebook`, hoặc tạo ảnh `gemini`), bỏ sót các yêu cầu tìm kiếm/đọc tài liệu không chứa URL. Ngoài ra, quy tắc `producerTask` (regex chặn định tuyến trình duyệt khi prompt mở đầu bằng tác vụ viết code) loại bỏ nhầm các prompt vừa yêu cầu sửa code vừa yêu cầu mở trình duyệt kiểm tra.
    *   `desktop_actions.go:decideClick` chặn gần như toàn bộ nút gửi/xác nhận (`send`, `submit`, `confirm`, `continue`) và yêu cầu nhãn nút phải xuất hiện nguyên văn trong prompt của người dùng, khiến AI không thể tự suy luận thao tác nhiều bước.
    *   `Desktop.work` (`desktop.go:386`) gán cứng không gửi ảnh chụp màn hình cho planner, `page.js` thiếu các thao tác thiết yếu (`navigate`, `keypress`, `select`, `back`) và chỉ đọc văn bản trong viewport, còn `desktop-bridge.js` hủy tác vụ khi chuyển tab hoặc chuyển origin.
    *   Coding agent đang sửa mã nguồn trong worktree không có công cụ gọi Chrome để tự kiểm tra giao diện `localhost` (DOM, lỗi console/network, ảnh chụp màn hình).
2.  **Không thể đổi model/agent ACP giữa phiên Chat**:
    *   Dù `acp.Client.ConfigurePrompt` đã hỗ trợ đổi `model`/`effort` trên một tiến trình ACP đang sống, giao diện `PromptComposer.tsx` lại khóa bộ chọn agent ngay khi cuộc hội thoại đã bắt đầu (`activeConversationId` khác rỗng).
    *   `orchestrator/conversation.go` bỏ qua `req.CLIIDs` khi cuộc hội thoại đã tồn tại, từ chối đổi `AgentProfileID` (`conversation.go:152-154`), và gắn cứng khóa `worktrees` theo `agentID` (`codex-1`, `agy-1`), khiến không thể đổi sang CLI/agent khác trên cùng worktree.

--------------------------------------------------------------------------------

## Goals

*   **Định tuyến & vòng lặp trình duyệt tự chủ**: Cho phép người dùng bật chế độ Browser tường minh trên `PromptComposer.tsx` (hoặc gõ URL trực tiếp) để chạy vòng lặp quan sát–suy luận–thao tác nhiều bước mà không phụ thuộc vào danh sách domain/từ khóa cứng.
*   **An toàn theo tầng rủi ro trên web đã đăng nhập**: Cho AI tự động thực hiện các thao tác đọc/điều hướng/tìm kiếm (Tầng 0), tạm dừng xin duyệt từng bước qua thẻ Approve/Deny trong Chat trước các thao tác gửi form/đăng bài/chuyển origin ngoài (Tầng 1), và luôn trả quyền về người dùng đối với mật khẩu/OTP/thanh toán/CAPTCHA (Tầng 2).
*   **Trả ảnh chụp màn hình và nội dung trích xuất về Chat**: Đính kèm ảnh chụp màn hình và văn bản trích xuất kèm URL nguồn trực tiếp vào lượt trả lời trong Chat.
*   **Tự kiểm tra UI local cho coding agent**: Cung cấp CLI shim `kabin-browser` để coding agent kiểm tra `http://localhost:*` / `http://127.0.0.1:*` (DOM, lỗi console/network, ảnh chụp màn hình) trên một cửa sổ Chrome riêng (`focused: false`) không cướp focus của người dùng.
*   **Đổi model/agent ACP giữa phiên Chat**: Mở khóa bộ chọn giữa các lượt chạy trong `ModeSingle`; hỗ trợ đổi `model`/`effort` trực tiếp trên tiến trình hiện tại qua `ConfigurePrompt` (cho cả `ModeSingle` và **ModeFanOut** — chế độ chạy nhiều worker song song), và đổi chéo `CLIID`/`AgentProfileID` trong `ModeSingle` bằng cách giữ nguyên worktree `"primary"` và mở rộng `chat_resume.go:resumePrompt` (ngân sách `24_000` bytes).

## Non-Goals

*   Tự động vượt CAPTCHA, 2FA/OTP hoặc tự ý nhập thông tin đăng nhập thay người dùng.
*   Đổi chéo CLI khác nhau cho từng worker trong chế độ `ModeFanOut` (giai đoạn này chỉ hỗ trợ đổi chéo CLI cho `ModeSingle`).
*   Nhúng hoặc chạy một trình duyệt Chromium/Playwright tách biệt khỏi Chrome thật và `chrome-extension` của Kabin.
*   Cào dữ liệu hàng loạt hoặc chạy song song nhiều phiên điều khiển trình duyệt cùng lúc (giữ `Desktop` chạy tuần tự từng phiên một).

## Open Questions

*   Không còn câu hỏi kiến trúc mở (đã chốt dùng duy nhất `kabin-browser` CLI shim cho self-verify và duyệt Tầng 1 từng bước một cho v1).

--------------------------------------------------------------------------------

## Critical User Journeys (CUJs)

### CUJ 1: Tìm kiếm, đọc tài liệu và thao tác nhiều bước trên web đã đăng nhập

*   **Given**: Người dùng đã mở Chrome cài `Kabin Browser Use` extension và đang đăng nhập sẵn vào một ứng dụng web (ví dụ Google Docs, GitHub, hoặc trang nội bộ).
*   **When**: Người dùng bật nút Browser (`forceBrowser`) hoặc nhập yêu cầu kèm URL trong Chat Kabin.
*   **Then**: Kabin điều khiển tab Chrome thực hiện vòng lặp quan sát (DOM + ảnh chụp màn hình nén) → suy luận → thao tác (`navigate`, `click`, `fill`, `select`, `keypress`, `scroll`), tự động chạy các bước Tầng 0, tạm dừng hiện thẻ Approve/Deny trong Chat nếu gặp bước Tầng 1, và trả kết quả tổng hợp kèm URL nguồn + ảnh chụp màn hình về Chat.

### CUJ 2: Coding agent tự kiểm tra UI web local trong khi sửa code

*   **Given**: Coding agent đang chạy trong một worktree và đã khởi động dev server tại `http://localhost:<port>`.
*   **When**: Agent gọi lệnh `kabin-browser` qua shell tool để mở URL local, thực hiện các thao tác kiểm thử và đọc trạng thái trang.
*   **Then**: Chrome extension mở trang trên một cửa sổ riêng (`focused: false`) dành cho self-verify (không cướp focus tab người dùng đang làm việc), trả về ảnh chụp màn hình, cấu trúc DOM tóm tắt, cùng các lỗi `console.error` / `fetch` 4xx–5xx để agent tự đối chiếu và sửa code.

### CUJ 3: Đổi model hoặc chuyển sang ACP agent khác giữa phiên Chat

*   **Given**: Người dùng đang ở giữa một phiên Chat `ModeSingle` với agent A (ví dụ `codex`) đã tạo worktree và sửa một số file.
*   **When**: Sau khi lượt hiện tại kết thúc, người dùng đổi `model`/`effort` (cùng CLI) hoặc chọn hẳn agent B (ví dụ `claude` hoặc `agy`) trong `PromptComposer` rồi gửi prompt tiếp theo.
*   **Then**: Nếu cùng CLI, Kabin gọi `ConfigurePrompt` áp dụng ngay model mới trên session hiện tại. Nếu khác CLI, Kabin đóng tiến trình `liveACP` của agent A (tránh khóa file `EBUSY` trên Windows), giữ nguyên thư mục worktree `"primary"` (cùng toàn bộ thay đổi chưa commit), khởi tạo session ACP mới cho agent B kèm lịch sử bàn giao từ `chat_resume.go:resumePrompt` và tiếp tục xử lý.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

Kiến trúc mới chia làm hai khối độc lập nhưng dùng chung tầng vận chuyển Chrome Extension và hạ tầng ACP của Kabin.

### 1. Khối Browser-Use Tự Chủ & Coding-Agent Self-Verify

```text
+-----------------------+       +-------------------------------+
|  Kabin Chat Composer  |       | Coding Agent (ACP Worktree)   |
|  [forceBrowser Toggle]|       | calls `kabin-browser` CLI     |
+-----------+-----------+       +---------------+---------------+
            |                                   | Localhost TCP + Bearer Token
            v                                   v
+---------------------------------------------------------------+
|                 browseruse.Desktop (Go Host)                  |
|  - Serialized Run Slot (1 active interactive OR verify run)   |
|  - RoutePrompt (forceBrowser toggle + URL detection)          |
|  - 3-Tier Risk Policy Engine (desktop_actions.go)             |
|  - ACP Planner Loop (Observe [DOM <=16KB + JPEG <=350KB] ->Act)|
+-------------------------------+-------------------------------+
                                | Native Messaging / bridgePeer
                                v
+---------------------------------------------------------------+
|           chrome-extension (MV3 on User's Chrome)             |
|  - desktop-bridge.js: chrome.storage.session state, keepalive,|
|    childTabIds, allowedOrigins, captureVisibleTab (JPEG),     |
|    dedicated self-verify window (focused: false)              |
|  - page.js: navigate, back, keypress, select, fill, click,    |
|    scroll, bounded text + world:'MAIN' error ring buffer (50) |
+---------------------------------------------------------------+
```

#### 1.1 Định tuyến & Khởi chạy (`route.go`, `PromptComposer.tsx`)

*   **Loại bỏ bộ phân loại mơ hồ & regex cứng**: Bỏ danh sách domain/từ khóa cố định (`youtube`, `facebook`, `gemini`) trong `RoutePrompt`. Sử dụng 2 tín hiệu tường minh: (1) nút bật/tắt `forceBrowser` trên `PromptComposer.tsx` để ép chạy trình duyệt cho mọi yêu cầu tìm kiếm/đọc tài liệu không cần URL, và (2) phát hiện URL `http://`/`https://` hoặc domain tường minh (không bị `producerTask` chặn khi có `forceBrowser`).
*   **Ranh giới `forceBrowser` và cuộc hội thoại code**: Khi `forceBrowser` được bật trong một cuộc hội thoại không có repository, prompt đi thẳng qua `DispatchBrowserPrompt` (`kabin-chrome`). Khi bật trong một cuộc hội thoại đang gắn repository, `DispatchBrowserPrompt` thực thi tác vụ trình duyệt và gắn kết quả (markdown + ảnh chụp) vào chính `activeConversationId` hiện tại thay vì tách sang cuộc hội thoại mới.
*   **Chọn agent linh hoạt**: Bỏ gán cứng `"codex", "agy"` trong `Desktop.browserAgent`; ưu tiên agent/model đang chọn trên Chat, sau đó fallback theo danh sách agent sẵn sàng hỗ trợ ảnh/ACP.

#### 1.2 Vòng lặp Quan sát – Suy luận – Thao tác & Vòng đời Extension (`page.js`, `desktop-bridge.js`, `desktop.go`)

*   **Giữ tuần tự hóa `Desktop` và giới hạn khung 1 MB (`maxFrame`)**: Giữ `Desktop` chạy tuần tự tối đa 1 phiên tại một thời điểm (không mở map đa phiên đồng thời, tránh xung đột kênh `bridgePeer.results`). Ảnh `captureVisibleTab` được nén JPEG (quality `75`, chiều ngang tối đa `1280px`, giới hạn `<= 350 KB`), văn bản DOM giới hạn `<= 16 KB` để tổng gói JSON luôn nằm dưới ngưỡng `maxFrame = 1 MB` của Native Messaging. Khi `client.PromptOptions().Images` là `true`, `Desktop.work` truyền ảnh vào planner.
*   **Mở rộng tập thao tác**: Bổ sung vào `page.js` và `bridge.go` các lệnh: `navigate` (chỉ chấp nhận `http://`/`https://`), `back`, `keypress` (`Enter`, `Escape`, `Tab`), `select`, `hover`, `wait_for_selector`, và `screenshot`.
*   **Sống sót qua MV3 Service Worker Suspension & Cross-Origin**: `desktop-bridge.js` lưu trạng thái phiên đang chạy (`tabId`, `allowedOrigins`, `childTabIds`, `verifyWindowId`) vào `chrome.storage.session` và duy trì port keepalive trong lúc chờ người dùng duyệt Tầng 1. Thay khóa `task.origin` đơn bằng `allowedOrigins` và theo dõi tab con mở qua `target="_blank"` (`childTabIds`).
*   **Lưu kết quả về Chat**: Lưu ảnh chụp màn hình ra thư mục artifact nội bộ và ghi tham chiếu vào bảng `browser_chat_attachments` gắn theo `run_id` để hiển thị trực tiếp trong lượt Chat.

#### 1.3 Chính sách rủi ro 3 tầng (`desktop_actions.go` + Chat Permission Card)

Thay `decideClick` bằng bảng quyết định xác định ở Go (chống prompt injection từ trang web), kết hợp kiểm tra nhãn và thuộc tính DOM cấu trúc:

| Hành động / Ngữ cảnh | Tín hiệu kiểm tra | Tầng rủi ro |
| :--- | :--- | :--- |
| `observe`, `scroll`, `back`, `screenshot`, `hover`, `wait_for_selector` | Mọi trang đã cấp quyền | **Tầng 0 (Auto-allow)** |
| `navigate` trong `allowedOrigins` hoặc trên `localhost`/`127.0.0.1` | Scheme `http://`/`https://`, không thuộc port nội bộ Kabin | **Tầng 0 (Auto-allow)** |
| `navigate` sang origin ngoài `allowedOrigins` | URL ngoài danh sách cho phép | **Tầng 1 (Confirm trong Chat)** |
| `click` / `keypress("Enter")` / `fill` / `select` trên `localhost` | URL `localhost`/`127.0.0.1`, không phải `sensitiveControl` | **Tầng 0 (Auto-allow)** |
| `click` điều hướng / tìm kiếm / mở menu | `Effect` là `navigation`/`disclosure`/`search` | **Tầng 0 (Auto-allow)** |
| `click` / `keypress("Enter")` nút `send`, `submit`, `publish`, `delete`, `confirm` | Nhãn hoặc `type="submit"` trong `<form>` trên web ngoài | **Tầng 1 (Confirm trong Chat)** |
| Trường/nút mật khẩu, OTP, thanh toán, CAPTCHA | `input[type="password"]`, `autocomplete="one-time-code"`, `sensitiveControl` | **Tầng 2 (Hard-deny / `ShowPermission`)** |

*   Khi gặp Tầng 1, `Desktop` tạm dừng vòng lặp (timeout chờ tối đa `5 phút`), phát trạng thái `confirm_action` về Chat để người dùng bấm **Cho phép 1 lần** (`allow_once`) hoặc **Từ chối** (`deny`) qua `ResolveBrowserPermission(id string, decision string)`.

#### 1.4 Coding-Agent Local UI Self-Verify (`cmd/kabin-browser/main.go`)

*   **Giao diện duy nhất qua CLI Shim**: Dùng duy nhất `kabin-browser` CLI shim (được tiêm vào `PATH` cùng `KABIN_BROWSER_ADDR=127.0.0.1:<port>` và `KABIN_BROWSER_TOKEN=<token>` khi khởi chạy session ACP). Bỏ `mcp_server.go` để không phụ thuộc hỗ trợ `mcpServers` của từng CLI.
*   **Lệnh & Xác thực SSRF**: Hỗ trợ 4 lệnh con `open <url>`, `observe`, `act <json>`, `screenshot` với đầu ra JSON chuẩn. Go host kiểm tra chặt URL chỉ cho phép `http://localhost:<port>` hoặc `http://127.0.0.1:<port>` (từ chối `localhost.evil.com` và chặn các port nội bộ của chính Kabin).
*   **Chống cướp focus & Bắt lỗi Console/Network**: `desktop-bridge.js` kiểm tra `optional_host_permissions` cho `localhost`, mở một cửa sổ Chrome riêng (`focused: false`) để kiểm thử, và tiêm hook `world: 'MAIN'` (khi chạy self-verify) lưu vòng đệm tối đa 50 lỗi (`console.error`, `unhandledrejection`, `fetch`/XHR `>= 400`).

---

### 2. Khối Đổi Model / Agent ACP Giữa Phiên Chat (`orchestrator` + `PromptComposer`)

```text
[User đổi lựa chọn trong PromptComposer giữa các lượt]
                     |
        +------------+------------+
        |                         |
        v (Cùng CLIID)            v (Khác CLIID / AgentProfileID)
[Gọi ConfigurePrompt]     [Đóng liveACP cũ (tránh Windows EBUSY)]
[áp dụng model/effort]            |
        |                         v
        |                 [Giữ worktreeKey "primary" trong ModeSingle]
        |                         |
        |                         v
        |                 [Gọi chat_resume.go:resumePrompt (<=24KB)]
        |                 [Khởi tạo ACP Client & NewSession mới]
        +------------+------------+
                     |
                     v
        [Lưu model, effort, agent_profile_id vào agent_sessions]
```

#### 2.1 Mở khóa UI & Hỗ trợ `ModeFanOut` (`PromptComposer.tsx`, `useKabinStore.ts`)

*   Trong `PromptComposer.tsx`, `modelsTrigger` vốn đã mở giữa các lượt; bỏ khóa `locked = Boolean(activeConversationId)` đối với bộ chọn agent ở chế độ `ModeSingle` (chỉ khóa khi `isRunning` là `true`). Trong `ModeFanOut`, giữ khóa danh sách CLI nhưng cho phép đổi `model`/`effort` trên từng agent qua `ConfigurePrompt`.

#### 2.2 Tách `worktreeKey` khỏi `agentID` & Xử lý Windows `EBUSY` (`conversation.go`, `chat_resume.go`)

*   **Tách khóa worktree**: Trong `ModeSingle`, dùng `worktreeKey = "primary"` cho `conv.worktrees`, `ar.worktrees`, và tên nhánh git `kabin/<convID>/primary`, tách biệt khỏi `cliID` và `agent_sessions.id` của từng lượt. Cập nhật `restoreConversation` (`chat_resume.go:34,50`) để đọc cấu hình từ lượt chạy gần nhất (`agent_sessions`) thay vì khẳng định `len(cliIDs) == len(agents)` với nhánh cố định từ lượt đầu. Tương tự, `RetryRunID` khớp theo `run_id` và `worktreeKey`.
*   **Đóng tiến trình cũ tránh `EBUSY`**: Khi đổi sang `CLIID` khác trong `ModeSingle`, bắt buộc đóng tiến trình `liveACP` của CLI trước đó trước khi mở session mới trên cùng thư mục worktree `"primary"`.

#### 2.3 Tái sử dụng `chat_resume.go:resumePrompt` & Lưu cấu hình theo lượt (`store`)

*   **Không tạo `turn_digest.go`**: Mở rộng trực tiếp `internal/orchestrator/chat_resume.go:resumePrompt` (ngân sách `24_000` bytes, tối đa 6 lượt hoàn tất gần nhất, xây dựng xác định không tốn thêm lượt gọi LLM) để bàn giao ngữ cảnh khi đổi `CLIID`/`AgentProfileID` trong `ModeSingle`.
*   **Lưu cấu hình theo lượt**: Bảng `agent_sessions` trong `schema.sql` đã có sẵn `cli_id`; bổ sung các cột `agent_profile_id`, `model`, `effort` vào `agent_sessions` (qua migration idempotent trong `internal/store/sqlite.go`).

## Non-Functional Requirements

*   **Bảo mật & Chống Prompt Injection**: Chính sách 3 tầng chạy hoàn toàn bằng mã Go xác định; nội dung DOM và chữ từ trang web đưa vào prompt planner phải được bọc trong thẻ phân tách dữ liệu (`<untrusted_page_content>`).
*   **Hiệu năng & Giới hạn Payload**: Ảnh chụp màn hình gửi cho planner nén JPEG (quality `75`, rộng tối đa `1280px`, `<= 350 KB`), DOM text `<= 16 KB` để tổng gói JSON luôn nhỏ hơn `maxFrame = 1 MB`. Bàn giao ngữ cảnh dùng `resumePrompt` giới hạn `24_000` bytes để chặn phình prompt ở lượt đầu tiên sau khi đổi agent.
*   **Tương thích ngược**: Các cuộc hội thoại cũ thiếu cột mới trên `agent_sessions` hoặc dùng worktree theo `agentID` cũ vẫn được `restoreConversation` đọc fallback an toàn; `chrome-extension` giữ nguyên cơ chế bắt tay `rendezvous` (file trao đổi token cổng kết nối) và `bridgePeer` (kênh socket Native Messaging).

## Risks & Mitigations

*   **MV3 Service Worker bị Chrome tạm dừng (~30 giây)**: Lưu trạng thái phiên vào `chrome.storage.session` và duy trì port keepalive khi tạm dừng chờ duyệt Tầng 1.
*   **Tràn khung Native Messaging (`maxFrame = 1 MB`)**: Ép giới hạn kích thước ảnh JPEG (`<= 350 KB`) và DOM text (`<= 16 KB`) trước khi gửi qua `bridgePeer`.
*   **Lỗi khóa file `EBUSY` trên Windows khi đổi CLI**: Bắt buộc hủy tiến trình `liveACP` cũ trước khi khởi chạy CLI mới trên worktree `"primary"`.
*   **Prompt Injection & Rò rỉ dữ liệu qua `navigate`/`localhost`**: Bắt buộc kiểm tra scheme `http://`/`https://`, đẩy `navigate` ngoài `allowedOrigins` lên Tầng 1, và chặn các port nội bộ của Kabin trong `kabin-browser`.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Tiếp tục mở rộng regex ở `route.go` và allowlist ở `decideClick`

*   **Pros**: Thay đổi nhỏ, giữ nguyên cấu trúc hiện tại của `internal/browseruse`, không cần thêm UI toggle hay luồng xác nhận Tầng 1 trong Chat.
*   **Cons**: Không thể bao phủ các yêu cầu tìm kiếm/đọc tài liệu bằng ngôn ngữ tự nhiên không chứa URL; bất kỳ nút bấm mới nào trên web app đều phải thêm vào regex hoặc ép người dùng gõ nguyên văn nhãn nút trong prompt.
*   **Reason for Rejection**: Rejected by author: Không giải quyết được gốc rễ vấn đề AI thiếu khả năng tự suy luận và điều khiển trình duyệt nhiều bước.

### Alternative B: Chuyển hẳn sang Playwright / Chromium nhúng riêng trong Go

*   **Pros**: Dễ chụp màn hình và bắt lỗi console/network mà không phụ thuộc vào vòng đời service worker MV3 của Chrome Extension.
*   **Cons**: Không dùng được hồ sơ Chrome thật của người dùng (mất toàn bộ phiên đăng nhập sẵn, cookie nội bộ, và extension cá nhân); tăng dung lượng cài đặt và mức tiêu thụ tài nguyên khi chạy thêm một trình duyệt riêng.
*   **Reason for Rejection**: Rejected by author: Bắt buộc phải chạy qua trình duyệt Chrome thật của người dùng thông qua `chrome-extension` của Kabin.

### Alternative C: Đưa mọi prompt Chat qua LLM phân loại định tuyến trước khi chạy

*   **Pros**: Không cần nút bật/tắt Browser trên `PromptComposer.tsx`, nhận diện ý định duyệt web linh hoạt trên mọi câu lệnh.
*   **Cons**: Thêm một lượt gọi LLM (tăng độ trễ 1–3 giây và tốn token) cho mọi prompt viết code thuần túy vốn không liên quan đến trình duyệt.
*   **Reason for Rejection**: Rejected by author: Chọn nút bật/tắt tường minh (`forceBrowser`) kết hợp phát hiện URL đơn giản để không thêm độ trễ gọi LLM cho tác vụ code.

### Alternative D: Xây dựng song song cả MCP Server lẫn CLI shim cho coding agent

*   **Pros**: Tận dụng được `mcpServers` nếu CLI hỗ trợ chuẩn MCP.
*   **Cons**: Tăng gấp đôi chi phí bảo trì và rủi ro tương thích vì `internal/acp/client.go` hiện gán cứng `MCPServers: []any{}` và chưa kiểm chứng hỗ trợ đồng nhất trên `codex`, `claude`, `agy`.
*   **Reason for Rejection**: Rejected by author: Chọn duy nhất `kabin-browser` CLI shim hoạt động đồng nhất qua shell tool của mọi CLI.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Kế hoạch triển khai được chia thành **4 pha** tuần tự, mỗi pha đều có thể build và kiểm thử độc lập trước khi sang pha tiếp theo.

### Phase 1: SQLite Schema & Migration (`internal/store/`)

1.  **`internal/store/schema.sql` (Modify)**
    *   **Type / Scope**: SQLite Schema
    *   **Proposed Changes**: Thêm cột `agent_profile_id TEXT NOT NULL DEFAULT ''`, `model TEXT NOT NULL DEFAULT ''`, `effort TEXT NOT NULL DEFAULT ''` vào bảng `agent_sessions` (tái sử dụng cột `cli_id` đã có). Thêm bảng `browser_chat_attachments (id INTEGER PRIMARY KEY AUTOINCREMENT, run_id TEXT NOT NULL, path TEXT NOT NULL, source_url TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL)`.
2.  **`internal/store/sqlite.go` (Modify)**
    *   **Type / Scope**: Go DB Migration
    *   **Proposed Changes**: Bổ sung migration idempotent kiểm tra `PRAGMA table_info(agent_sessions)` và chạy `ALTER TABLE agent_sessions ADD COLUMN ...` cho các DB cũ.
3.  **`internal/store/chat.go`, `internal/store/browser_images.go`, `internal/store/chat_test.go` (Modify)**
    *   **Type / Scope**: Go Persistence Layer & Unit Tests
    *   **Proposed Changes**: Cập nhật `CreateAgentSession` / truy vấn lịch sử để lưu và đọc `agent_profile_id`, `model`, `effort` theo từng lượt; thêm hàm lưu/đọc `browser_chat_attachments` theo `run_id`. Viết test kiểm tra DB cũ migrate không lỗi và lưu cấu hình khác nhau qua các lượt.

*Phase 1 Gate*: `go test ./internal/store/...` pass 100%.

### Phase 2: Mid-Session ACP Switching (`internal/orchestrator/`)

4.  **`internal/orchestrator/conversation.go` (Modify)**
    *   **Type / Scope**: Go Orchestrator
    *   **Proposed Changes**:
        *   Gỡ bỏ kiểm tra từ chối đổi `AgentProfileID` ở `SendPrompt` (`conversation.go:152-154`) cho `ModeSingle`.
        *   Trong `ModeSingle`, tách `worktreeKey = "primary"` khỏi `agentID`/`cliID` cho `conv.worktrees`, `ar.worktrees`, nhánh git `kabin/<convID>/primary`, và `RetryRunID`.
        *   Khi `CLIID` hoặc `AgentProfileID` thay đổi so với `liveACP` hiện tại ở `ModeSingle`: đóng tiến trình `liveACP` cũ trước (tránh lỗi `EBUSY` trên Windows), rồi mở `NewSession` mới trên worktree `"primary"`. Giữ `ConfigurePrompt` cho đổi `model`/`effort` cùng CLI ở cả `ModeSingle` và `ModeFanOut`.
5.  **`internal/orchestrator/chat_resume.go` & `internal/orchestrator/coordinator_test.go` (Modify)**
    *   **Type / Scope**: Go Resume & Handoff + Unit Tests
    *   **Proposed Changes**: Cập nhật `restoreConversation` đọc `cli_id`/`branch_name` theo cấu hình lượt mới nhất thay vì khẳng định `len(cliIDs) == len(agents)` cố định. Mở rộng `resumePrompt` (`24_000` bytes) để tạo prompt bàn giao ngữ cảnh khi đổi `CLIID`/`AgentProfileID` trong `ModeSingle`. Viết test trong `coordinator_test.go` cho: đổi CLI giữ worktree `"primary"`, `restoreConversation` sau restart, và `ModeFanOut` giữ nguyên khóa CLI.

*Phase 2 Gate*: `go test ./internal/orchestrator/...` pass 100%.

### Phase 3: Autonomous Browser-Use, 3-Tier Policy & Chrome Extension (`internal/browseruse/`, `chrome-extension/`)

6.  **`internal/browseruse/route.go` & `internal/browseruse/route_test.go` (Modify)**
    *   **Type / Scope**: Go Browser Router & Tests
    *   **Proposed Changes**: Cập nhật chữ ký `RoutePrompt(prompt string, forceBrowser bool) (DesktopRequest, bool)`; bỏ danh sách domain cứng (`youtube`, `facebook`, `gemini`); khi `forceBrowser == true`, bỏ qua chặn `producerTask` và định tuyến sang luồng duyệt web. Bổ sung test cho prompt tìm kiếm không có URL và prompt vừa sửa code vừa mở UI.
7.  **`internal/browseruse/desktop_actions.go` & `internal/browseruse/desktop_actions_test.go` (Modify / Create)**
    *   **Type / Scope**: Go 3-Tier Risk Policy Engine & Tests
    *   **Proposed Changes**: Thay `decideClick` bằng `evaluateAction(req, origin, action, target) ActionTier` (`Tier0Auto`, `Tier1Confirm`, `Tier2Deny`) theo đúng bảng quyết định tại Technical Plan §1.3 (gồm kiểm tra scheme `http://`/`https://`, `input[type="password"]`, `autocomplete="one-time-code"`). Viết unit test bao phủ đủ Tầng 0, Tầng 1, Tầng 2.
8.  **`internal/browseruse/desktop.go`, `internal/browseruse/bridge.go`, `internal/browseruse/host.go`, `internal/browseruse/images.go`, `internal/browseruse/host_test.go` (Modify)**
    *   **Type / Scope**: Go Browser-Use Host & Planner Loop
    *   **Proposed Changes**:
        *   Giữ `Desktop` chạy tuần tự tối đa 1 phiên tại một thời điểm (`activeRun`).
        *   Cập nhật `DesktopState` thêm các trường xác nhận Tầng 1 (`ConfirmAction`, `ConfirmTarget`, `ConfirmURL`).
        *   Bổ sung `ResolveBrowserPermission(id string, decision string)` (`"allow_once"` | `"deny"`) với timeout chờ `5 phút`.
        *   Cập nhật `desktop.go:386` dùng `client.PromptOptions().Images`, bọc dữ liệu web trong `<untrusted_page_content>`, lưu ảnh chụp màn hình vào `browser_chat_attachments`, và bỏ gán cứng `"codex", "agy"`.
9.  **`chrome-extension/desktop-bridge.js`, `chrome-extension/page.js`, `chrome-extension/manifest.json`, `chrome-extension/tests/fixture.html` (Modify)**
    *   **Type / Scope**: Chrome Extension (MV3) & Test Fixture
    *   **Proposed Changes**:
        *   `manifest.json`: Đảm bảo quyền `storage`, `scripting`, `activeTab`, `tabs` và `optional_host_permissions` cho `http://localhost/*`, `http://127.0.0.1/*`.
        *   `desktop-bridge.js`: Lưu trạng thái phiên vào `chrome.storage.session`, giữ port keepalive khi tạm dừng Tầng 1, thay `task.origin` bằng `allowedOrigins` + `childTabIds`, nén ảnh `captureVisibleTab` JPEG (quality `75`, rộng tối đa `1280px`, `<= 350 KB`), và mở cửa sổ riêng (`focused: false`) cho chế độ self-verify.
        *   `page.js`: Bổ sung `navigate`, `back`, `keypress`, `select`, `hover`, `wait_for_selector`, `screenshot`, giới hạn DOM text `<= 16 KB`, và hook `world: 'MAIN'` (50 lỗi gần nhất) cho chế độ self-verify.
        *   `tests/fixture.html`: Thêm phần tử `select`, form submit, ô `password` và nút phát sinh lỗi console để kiểm thử.

*Phase 3 Gate*: `go test ./internal/browseruse/...` pass 100%.

### Phase 4: Local UI Self-Verify CLI, Wails Bridge & Frontend UI (`cmd/`, `app.go`, `frontend/`)

10. **`cmd/kabin-browser/main.go` & `internal/browseruse/verify_server.go` (Create)**
    *   **Type / Scope**: Go CLI Shim & Localhost TCP Server
    *   **Proposed Changes**: Mở localhost TCP listener (`127.0.0.1:<port>`) xác thực bằng bearer token (`KABIN_BROWSER_ADDR`, `KABIN_BROWSER_TOKEN`) trong `verify_server.go`, kiểm tra chặt URL `localhost`/`127.0.0.1` (từ chối `localhost.evil.com` và port nội bộ của Kabin). Tạo `cmd/kabin-browser/main.go` với các lệnh `open`, `observe`, `act`, `screenshot` xuất JSON ra stdout. Tiêm đường dẫn binary và biến môi trường vào phiên ACP của coding agent trong `conversation.go`.
11. **`app.go` (Modify)**
    *   **Type / Scope**: Wails Desktop Bridge
    *   **Proposed Changes**: Cập nhật `DispatchBrowserPrompt(prompt string, preferredAgents []string, forceBrowser bool, conversationID string)` và thêm `ResolveBrowserPermission(id string, decision string) error`.
12. **`frontend/src/types/kabin.ts`, `frontend/src/stores/useKabinStore.ts`, `frontend/src/components/PromptComposer.tsx`, `frontend/src/App.tsx`, `frontend/src/i18n.ts`, `frontend/wailsjs/go/...` (Modify / Regenerate)**
    *   **Type / Scope**: React / TypeScript Desktop UI & Wails Bindings
    *   **Proposed Changes**:
        *   Cập nhật `BrowserTask` (`kabin.ts`) thêm `confirmAction`, `confirmTarget`, `confirmUrl`; cập nhật `WailsAppBridge` (`App.tsx`) cho `DispatchBrowserPrompt` và `ResolveBrowserPermission`.
        *   Cập nhật `useKabinStore.ts` (`composerAgentIssue`, `selectConversation`, `toggleComposerCli`) để cho phép đổi agent ở `ModeSingle` giữa các lượt khi `!isRunning`, giữ khóa CLI ở `ModeFanOut` (vẫn mở `model`/`effort`).
        *   Thêm nút bật/tắt `forceBrowser` và thẻ xác nhận Tầng 1 (**Cho phép 1 lần** / **Từ chối**) trong `PromptComposer.tsx`; cập nhật chuỗi song ngữ trong `i18n.ts`.

*Phase 4 Gate*: `go build ./...`, `npm.cmd test`, và `npm.cmd run build` pass 100%.

### Verification Plan

*   **Compilation/Build**:
    *   Backend Go: `go build ./...` tại `e:\Kabin`.
    *   Frontend Wails/Vite: `npm.cmd run build` tại `e:\Kabin\frontend`.
*   **Unit Tests**:
    *   `go test ./internal/store/... ./internal/orchestrator/... ./internal/browseruse/... ./cmd/kabin-browser/...` kiểm tra: migration `agent_sessions`, `restoreConversation` sau khi đổi CLI, khóa worktree `"primary"`, định tuyến `forceBrowser`, bảng quyết định 3 tầng (Tầng 2 chặn `password`/`otp`, Tầng 1 timeout/deny), từ chối `http://localhost.evil.com` trong `kabin-browser`, và giới hạn payload dưới `maxFrame = 1 MB`.
    *   `npm.cmd test` tại `e:\Kabin\frontend` kiểm tra: mở khóa agent picker ở `ModeSingle`, khóa CLI nhưng mở `model`/`effort` ở `ModeFanOut`, nút `forceBrowser`, và thẻ xác nhận Tầng 1.
*   **E2E / Integration Verification**:
    *   Mở Wails app + Chrome cài extension kiểm tra 3 Critical User Journey (CUJ 1–3): (1) tìm kiếm/thao tác nhiều bước trên web đã đăng nhập có hiện thẻ duyệt Tầng 1 và trả ảnh về Chat, (2) coding agent gọi `kabin-browser` kiểm tra `http://localhost:*` trên cửa sổ `focused: false` không cướp focus và bắt được lỗi console, (3) đổi từ CLI A sang CLI B giữa phiên `ModeSingle` giữ nguyên file đang sửa trong worktree `"primary"` và truyền lịch sử bàn giao qua `resumePrompt` sang session mới.

--------------------------------------------------------------------------------

*Drafted with EGM*
