# Kabin-Speech-To-Text (PhoWhisper)

*   **Author:** Nguyen Nhat Quang
*   **Status:** Proposed
*   **Date:** 2026-12-14

--------------------------------------------------------------------------------

## Overview

`Kabin-Speech-To-Text` là dịch vụ nhận diện giọng nói tiếng Việt cục bộ đặt tại `e:\Kabin\Kabin-Speech-To-Text`, chạy trên Python 3.11.9 với mô hình PhoWhisper của VinAI (`vinai/PhoWhisper-small` trên Hugging Face) đã được chuyển đổi sẵn sang định dạng `CTranslate2` (`faster-whisper`) trong lúc cài đặt. Ứng dụng Kabin Desktop ([`app.go`](file:///e:/Kabin/app.go)) khởi chạy theo nhu cầu và tắt tiến trình Python này theo vòng đời ứng dụng. Người dùng bấm nút micro ngay tại khung nhập chat ([`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx)), thấy chữ hiện trực tiếp khi đang nói, và hệ thống đếm ngược 1.0 giây để tự động gửi câu lệnh cho AI (có thể hủy bằng `Esc` hoặc gõ phím để sửa trước khi gửi).

## The Problem

Hiện tại người dùng Kabin chỉ có thể gõ phím để ra lệnh cho các agent (`Codex`, `Antigravity`, `Claude`, `Gemini`) hoặc điều khiển trình duyệt. Với các câu lệnh dài bằng tiếng Việt có xen từ khóa tiếng Anh kỹ thuật (như *"mở gemini rồi tạo doraemon và vào google flow tạo video 10s"*), việc gõ tay làm chậm luồng thao tác. Các dịch vụ nhận diện giọng nói đám mây hoặc mặc định của hệ điều hành không hỗ trợ truyền `initial_prompt` theo ngữ cảnh dự án đang mở và yêu cầu gửi âm thanh ra ngoài máy.

Đưa PhoWhisper về chạy cục bộ trên máy cá nhân (i7-12700H, GPU CUDA 4 GB VRAM) đặt ra ba bài toán kỹ thuật:
1. **Giới hạn 4 GB VRAM:** Mô hình Whisper/PhoWhisper cỡ lớn hoặc chạy bằng PyTorch thuần có thể gây thiếu VRAM khi dùng chung GPU với WebView2 và Chrome.
2. **Độ trễ streaming & ảo giác khi im lặng:** Kiến trúc Whisper xử lý theo đoạn tối đa 30 giây, nếu đưa khoảng lặng vào sẽ sinh chữ rác và nếu chạy suy luận đồng bộ trên luồng mạng sẽ làm nghẽn WebSocket.
3. **Rủi ro gửi nhầm khi tự động gửi:** Gửi thẳng ngay tại thời điểm ngắt hơi dễ làm AI thực thi nhầm lệnh nếu từ khóa tiếng Anh bị nhận diện sai.

## Goals

*   **Chạy cục bộ gọn nhẹ trong ngưỡng 4 GB VRAM:** Dịch vụ `Kabin-Speech-To-Text` chạy `PhoWhisper-small` định dạng `CTranslate2` (`int8_float16` trên CUDA, tự lùi về CPU `int8` nếu lỗi CUDA), tự giải phóng mô hình khỏi bộ nhớ sau `KABIN_STT_IDLE_UNLOAD_SEC` (mặc định 300 giây) không dùng micro.
*   **Hiển thị chữ theo thời gian thực & định hướng từ khóa Việt–Anh:** Kết hợp `Silero VAD` (Voice Activity Detection) và suy luận 2 pha trên `ThreadPoolExecutor(max_workers=1)` (pha nháp `beam_size=1` theo cơ chế single-flight thích ứng khi đang nói trên GPU, tắt nháp khi chạy CPU fallback; pha chốt câu `beam_size=4` kèm `initial_prompt` ≤ 200 ký tự lấy từ tên project đang mở).
*   **Tự động quản lý tiến trình & không lưu âm thanh ra đĩa:** [`app.go`](file:///e:/Kabin/app.go) khởi chạy tiến trình Python theo nhu cầu gắn với Windows Job Object ([`internal/winproc/job_windows.go`](file:///e:/Kabin/internal/winproc/job_windows.go)), lắng nghe `127.0.0.1:0` có token xác thực và kiểm tra `Origin`, giữ audio trong RAM và giải phóng ngay sau mỗi đoạn thoại.
*   **Trải nghiệm nói-và-gửi an toàn tại khung chat Desktop:** Nút micro trên [`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx) hỗ trợ vừa nói vừa hiện chữ vào `draft`, đếm ngược 1.0 giây trước khi gửi (nhấn `Enter` gửi ngay, nhấn `Esc`/gõ phím để hủy và sửa tay, bỏ qua đếm ngược nếu agent đang chạy).

## Non-Goals

*   **Không thu âm trên Chrome Extension:** Không thêm nút micro hay quyền thu âm vào [`chrome-extension/`](file:///e:/Kabin/chrome-extension).
*   **Không làm Text-to-Speech (TTS):** Chỉ chuyển giọng nói thành văn bản đầu vào cho AI.
*   **Không lưu trữ lịch sử ghi âm hay phân tách người nói:** Không ghi file âm thanh xuống ổ đĩa và không hỗ trợ speaker diarization.
*   **Không thay đổi hay gỡ bỏ giao diện 3D Office:** 3D Office (cảnh WebGL trong Kabin) được giữ tách biệt hoàn toàn khỏi phạm vi tài liệu này.
*   **Không làm giao diện cài đặt model/từ khóa tùy chỉnh ở v1:** Dùng mặc định `PhoWhisper-small` (đổi được qua biến môi trường `KABIN_STT_MODEL`) và tự lấy tên project đang mở làm `initial_prompt`.

## Critical User Journeys (CUJs)

### CUJ 1: Ra lệnh bằng giọng nói tiếng Việt pha từ khóa tiếng Anh và tự động gửi
*   **Given**: Người dùng đang mở Kabin Desktop trên một project (ví dụ `Kabin`), không có lượt chạy nào đang hoạt động (`!isRunning`), và môi trường `Kabin-Speech-To-Text` đã chạy `setup.ps1`.
*   **When**: Người dùng bấm nút Micro trên khung chat, nói *"mở gemini rồi tạo doraemon và vào google flow tạo video 10s"*, rồi dừng nói.
*   **Then**: Các sự kiện `partial` cập nhật chữ liên tục vào ô nhập khi đang nói; khi ngừng nói, pha chốt câu chạy với `initial_prompt` định hướng các từ khóa (`Kabin`, `Gemini`, `Google Flow`, `Wails`), phát sự kiện `final`, hiển thị vòng đếm ngược 1.0 giây và tự động gửi prompt cho AI; buffer âm thanh trong RAM được giải phóng.

### CUJ 2: Hủy gửi tự động hoặc giữ văn bản khi agent đang bận
*   **Given**: Người dùng đang ghi âm câu lệnh trên khung chat, hoặc agent bắt đầu chạy lượt trước (`isRunning === true`).
*   **When**: Người dùng ngừng nói và nhấn `Esc` (hoặc gõ phím bất kỳ) trong thời gian đếm ngược 1.0 giây; hoặc câu nói kết thúc đúng lúc `isRunning === true`.
*   **Then**: Hệ thống hủy đếm ngược tự động gửi, giữ nguyên toàn bộ văn bản vừa dịch trong ô `draft` để người dùng sửa tay và tự bấm gửi khi sẵn sàng.

### CUJ 3: Chưa chạy `setup.ps1` hoặc tự động lùi về CPU khi thiếu CUDA
*   **Given**: Máy chưa cài `.venv` trong `Kabin-Speech-To-Text`, hoặc khởi tạo CUDA thất bại.
*   **When**: Người dùng bấm nút Micro lần đầu.
*   **Then**: Nếu thiếu `.venv`, `GetSTTConfig()` trả về `ready: false` kèm thông báo hướng dẫn chạy `Kabin-Speech-To-Text\setup.ps1` mà không chặn giao diện chat; nếu `.venv` sẵn sàng nhưng lỗi CUDA, dịch vụ tự động chuyển sang CPU `int8` (tắt suy luận `partial`) và trả về `"device": "cpu"` trong payload JSON của `GET /health`.

## Technical Plan (Architecture)

Kiến trúc gồm 3 lớp tách biệt: **Frontend thu âm & hiển thị (`PromptComposer.tsx` + `features/stt/`)**, **Giám sát tiến trình Go (`internal/stt/` + `app.go`)**, và **Dịch vụ suy luận Python (`Kabin-Speech-To-Text/`)**.

```text
+-------------------------------------------------------------------+
| Kabin Desktop (Wails WebView2)                                    |
|  PromptComposer.tsx + features/stt/sttClient.ts                   |
|   ├─ AudioWorklet (Blob URL, 16 kHz mono Int16 PCM)               |
|   ├─ Draft/Countdown UI (1.0s cancelable auto-send)               |
|   └─ WebSocket Client (ws://127.0.0.1:<port>/stream?token=...)    |
+------------------+-----------------------------+------------------+
                   | Wails IPC                   | Binary PCM + JSON
                   | (GetSTTConfig())            | (?token= + Origin)
                   v                             v
+----------------------------------+   +----------------------------+
| Go Backend (app.go)              |   | Kabin-Speech-To-Text       |
|  internal/stt/Service            |   | (Python 3.11.9 Subprocess) |
|   ├─ Lazy Spawn + Job Object     |<->|  ├─ websockets + HTTP      |
|   ├─ Read {port} from stdout     |   |  ├─ Silero VAD (RAM-only)  |
|   └─ GET /health & Close()       |   |  └─ ThreadPool(1) + CT2    |
+----------------------------------+   +----------------------------+
```

### 1. Dịch vụ Python (`Kabin-Speech-To-Text/`)
*   **Chuẩn bị mô hình khi cài đặt (`setup.ps1`):** Tải `vinai/PhoWhisper-small` từ Hugging Face và chuyển đổi một lần sang `CTranslate2` (`int8_float16`) vào `%LOCALAPPDATA%\Kabin\stt-models\PhoWhisper-small-ct2`. Nhờ vậy tiến trình chạy thực tế không cần nạp `transformers` hay `huggingface-hub`.
*   **Máy chủ nhẹ & bảo mật cục bộ:** Sử dụng `websockets` (kèm hook `process_request` phục vụ `GET /health`) lắng nghe trên `127.0.0.1:0` (tránh xung đột cổng), in JSON `{"port": <n>, "status": "listening"}` ra `stdout`.
    *   `GET /health` kiểm tra header `Authorization: Bearer <token>`, trả về `{"status": "ok", "device": "cuda"|"cpu", "compute_type": "int8_float16"|"int8", "model": "PhoWhisper-small", "loaded": bool}`.
    *   `WS /stream?token=<token>` kiểm tra tham số `token` bằng so sánh hằng thời gian, kiểm tra header `Origin` hợp lệ của Wails WebView2 (chống CSWSH), và giới hạn tối đa **1 phiên thu âm hoạt động cùng lúc**.
*   **Suy luận 2 pha không nghẽn event loop & chống tràn 30 giây:**
    *   Toàn bộ suy luận `Silero VAD` và `faster-whisper` chạy trong `ThreadPoolExecutor(max_workers=1)` để không chặn `asyncio` event loop.
    *   Pha nháp sử dụng cơ chế **single-flight**: chỉ chạy lượt `partial` (`beam_size=1`) tiếp theo khi lượt trước đã xong (bỏ qua các khung tích lũy cũ), và tự tắt pha nháp khi chạy trên CPU fallback để không gây trễ chốt câu.
    *   Nếu người dùng nói liên tục chạm ngưỡng 30 giây mà chưa ngừng, dịch vụ tự động chốt đoạn hiện tại (`{"type": "segment", "sessionId": "...", "text": "..."}`), xóa buffer RAM của đoạn đó và giữ nguyên phiên thu âm để nghe tiếp.
*   **Giao thức WebSocket `/stream`:**
    *   Client → Server: `{"type": "start", "sessionId": "<uuid>", "initial_prompt": "..."}`, các khung nhị phân PCM16 16 kHz mono, và `{"type": "stop", "sessionId": "<uuid>"}`.
    *   Server → Client: `{"type": "state", "sessionId": "...", "state": "listening"|"finalizing"|"idle"}`, `{"type": "partial", "sessionId": "...", "text": "..."}`, `{"type": "segment", "sessionId": "...", "text": "..."}`, `{"type": "final", "sessionId": "...", "text": "..."}`, `{"type": "error", "sessionId": "...", "code": "...", "message": "..."}`.

### 2. Lớp giám sát Go (`internal/stt/` & `app.go`)
*   **Khởi chạy theo nhu cầu:** `startup(ctx)` trong [`app.go`](file:///e:/Kabin/app.go) chỉ khởi tạo struct `stt.Service` (chưa bật Python). Khi frontend gọi `GetSTTConfig()`, `a.stt.EnsureRunning(a.ctx)` kiểm tra `.venv\Scripts\python.exe`; nếu chưa có `.venv` thì trả ngay `Ready: false` kèm thông báo chạy `setup.ps1`. Nếu có `.venv`, sinh `KABIN_STT_TOKEN` ngẫu nhiên, khởi chạy `stt_server.py`, mở handle tiến trình gắn vào `winproc.NewProcessGroup()`, đọc port từ `stdout` và xác minh `GET /health`.
*   **Không vòng lặp restart ngầm:** Nếu tiến trình Python thoát bất ngờ, `Service` ghi nhận trạng thái dừng và chỉ khởi chạy lại ở lần gọi `GetSTTConfig()` tiếp theo. Khi `shutdown()`, [`app.go`](file:///e:/Kabin/app.go) gọi `a.stt.Close()` để đóng Job Object và kết thúc tiến trình con.

### 3. Giao diện Chat Desktop (`frontend/src/components/PromptComposer.tsx`)
*   **Thu âm `AudioWorklet` qua Blob URL:** `pcmWorklet.ts` tạo module `AudioWorklet` bằng `Blob` (`type: 'application/javascript'`) để hoạt động ổn định qua asset server của Wails, downsample về 16 kHz mono Int16 PCM và đẩy qua `sttClient.ts`.
*   **Quản lý `draft`, `sessionId` & vòng đời unmount:**
    *   Mỗi phiên ghi âm gắn một `sessionId` (UUID); `sttClient.ts` bỏ qua mọi sự kiện có `sessionId` cũ. Khi `PromptComposer` unmount (do `App.tsx` đổi `key={scope}` lúc chuyển project/hội thoại), hook cleanup lập tức dừng `MediaStream`, đóng WebSocket và hủy timer đếm ngược.
    *   Lưu `baseDraft` lúc bắt đầu nói; sự kiện `partial` cập nhật phần nối tiếp tạm thời, sự kiện `segment` ghép cố định vào `baseDraft`, sự kiện `final` chốt toàn bộ đoạn và chuyển sang `countdown` (1.0 giây) chỉ khi `!isRunning && !pending && !readingFiles && !historyLoading && !updatingAgent`.
    *   Trong `countdown`: listener `keydown` trên `window` bắt `Enter` (gửi ngay) và `Esc` (hủy gửi tự động, giữ văn bản trong `draft`); gõ phím vào `<textarea>` cũng tự hủy `countdown`.

## Alternatives Considered

### Alternative A: Thu âm trực tiếp trên Chrome Extension (`popup.html` / `page-prompt.js`)
*   **Pros**: Có thể ra lệnh bằng giọng nói ngay trên tab trình duyệt.
*   **Cons**: `popup.html` tự đóng khi mất focus (ngắt micro), service worker Manifest V3 (MV3) không có `getUserMedia`, còn `page-prompt.js` trên các trang `https://*/*` kích hoạt hộp thoại xin quyền micro theo từng website và tăng chi phí bảo trì.
*   **Reason for Rejection**: Giới hạn thu âm về khung chat Kabin Desktop để giữ extension gọn nhẹ và tránh lỗi quyền micro trên trình duyệt.

### Alternative B: Chạy PhoWhisper bằng PyTorch `transformers` thuần & chuyển đổi mô hình lúc chạy (runtime)
*   **Pros**: Không cần bước chuyển đổi trước trong `setup.ps1`.
*   **Cons**: Buộc phải kéo thêm `transformers`, `huggingface-hub`, `fastapi`, `uvicorn` vào runtime, cần cơ chế tải nguyên tử (atomic staging) và phát tiến độ `download_progress`, đồng thời chiếm nhiều VRAM hơn `CTranslate2` (`int8_float16`).
*   **Reason for Rejection**: Chuyển việc tải và chuyển đổi sang `CTranslate2` một lần duy nhất trong `setup.ps1` để runtime tinh gọn và khởi động nhanh.

### Alternative C: Thu âm phía Python (`sounddevice` / `pyaudio`) thay vì WebView2 `AudioWorklet`
*   **Pros**: Không cần `AudioWorklet` ở frontend.
*   **Cons**: Dễ lỗi biên dịch/driver PortAudio trên Windows và xung đột chọn thiết bị micro mặc định.
*   **Reason for Rejection**: Dùng `AudioWorklet` trong WebView2 tận dụng chuẩn cấp quyền và bộ chọn micro của Windows/Chromium.

### Alternative D: Chỉ điền vào `draft` (không tự động gửi) hoặc gửi thẳng không có đếm ngược
*   **Pros**: Không cần trạng thái `countdown` hoặc giảm 1.0 giây chờ.
*   **Cons**: Điền vào `draft` bắt người dùng bấm tay không đúng yêu cầu rảnh tay, còn gửi thẳng không đếm ngược dễ gửi nhầm câu nói dở.
*   **Reason for Rejection**: Chọn đếm ngược 1.0 giây có thể hủy bằng `Esc`/gõ phím (hoặc gửi ngay bằng `Enter`).

## Non-Functional Requirements

*   **Security & Privacy:** Audio chỉ nằm trong RAM, không ghi file ra đĩa; máy chủ Python chỉ lắng nghe `127.0.0.1:0`, kiểm tra bearer token trên `/health`, kiểm tra `?token=` và `Origin` trên `/stream`, giới hạn tối đa 1 phiên WebSocket.
*   **Performance & Latency:** Suy luận nháp single-flight trên GPU (`int8_float16`), chốt câu sau khi ngừng nói mục tiêu < 1.0 giây trên GPU CUDA, chiếm dụng VRAM < 1.5 GB và tự giải phóng sau `KABIN_STT_IDLE_UNLOAD_SEC` (300 giây).
*   **Environment & Rollback:** Nếu chưa chạy `setup.ps1`, các tính năng chat gõ tay của Kabin hoạt động độc lập hoàn toàn với dịch vụ STT.

## Risks & Mitigations

*   **Nghẽn luồng mạng WebSocket khi suy luận chạy chậm trên CPU fallback:** *Giảm thiểu:* Đẩy toàn bộ VAD và Whisper vào `ThreadPoolExecutor(max_workers=1)`, dùng cơ chế single-flight (không xếp hàng chồng chéo) và tự tắt suy luận `partial` khi chạy trên CPU.
*   **Quyền micro và tải `AudioWorklet` trong Wails v2 WebView2:** *Giảm thiểu:* Nạp `AudioWorklet` qua `Blob` URL (`application/javascript`) để tránh lỗi MIME/asset server, và xử lý lỗi `NotAllowedError` hiển thị thông báo hướng dẫn cấp quyền micro Windows.
*   **Tấn công Cross-Site WebSocket Hijacking (CSWSH) qua `?token=`:** *Giảm thiểu:* Kiểm tra chặt header `Origin` khi nâng cấp WebSocket (chỉ chấp nhận origin nội bộ của Wails WebView2) và giới hạn chỉ 1 phiên `/stream` đồng thời.
*   **Mất đầu câu khi nói liên tục quá 30 giây:** *Giảm thiểu:* Khi buffer chạm 30 giây, tự động chốt đoạn (`segment`), đẩy chữ vào `baseDraft`, xóa buffer RAM và tiếp tục ghi âm liền mạch.
*   **Rò rỉ tiến trình Python hoặc đụng độ `draft` khi đổi hội thoại:** *Giảm thiểu:* Gắn tiến trình Python vào `winproc.ProcessGroup` (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), gắn `sessionId` cho mỗi phiên WebSocket, và dọn dẹp micro/WebSocket ngay trong cleanup `useEffect` của `PromptComposer.tsx`.

## Detailed Implementation Plan

### Phase 1: Dịch vụ Python `Kabin-Speech-To-Text` (Độc lập & kiểm thử bằng `pytest`)

#### 1. `Kabin-Speech-To-Text/requirements.txt` (Create)
*   **Type / Scope**: Python Runtime & Test Dependencies
*   **Proposed Changes**: Ghim phiên bản tương thích: `faster-whisper>=1.0.3,<2.0`, `ctranslate2>=4.4.0,<5.0`, `websockets>=12.0,<14.0`, `silero-vad>=5.1,<6.0`, `numpy>=1.26,<3.0`, `pytest>=8.0,<9.0`. (Các gói chuyển đổi `transformers`, `huggingface-hub`, `torch` chỉ cài tạm trong `setup.ps1` hoặc nhóm build nếu cần chuyển đổi lần đầu).

#### 2. `Kabin-Speech-To-Text/setup.ps1` (Create)
*   **Type / Scope**: Windows Setup & Model Provisioning Script
*   **Proposed Changes**: Kiểm tra `python --version` (yêu cầu 3.11.x), tạo `.venv`, kiểm tra `nvidia-smi` để chọn cài `ctranslate2` hỗ trợ CUDA 12, cài `requirements.txt`, sau đó tải và chuyển đổi `vinai/PhoWhisper-small` (hỗ trợ tham số `-Model medium`) sang `%LOCALAPPDATA%\Kabin\stt-models\PhoWhisper-<size>-ct2` với `ct2-transformers-converter --quantization int8_float16` vào thư mục tạm rồi đổi tên nguyên tử (atomic rename).

#### 3. `Kabin-Speech-To-Text/config.py` (Create)
*   **Type / Scope**: Python Configuration
*   **Proposed Changes**: Dataclass `STTConfig` đọc `KABIN_STT_TOKEN`, `KABIN_STT_MODEL` (mặc định `small`, ánh xạ tới thư mục `PhoWhisper-small-ct2`), `KABIN_STT_CACHE_DIR` (`%LOCALAPPDATA%\Kabin\stt-models`), `KABIN_STT_ALLOWED_ORIGINS` (mặc định origin của Wails `wails://wails.localhost,http://wails.localhost,http://localhost`), `KABIN_STT_IDLE_UNLOAD_SEC` (`300`), `KABIN_STT_MAX_UTTERANCE_SEC` (`30`).

#### 4. `Kabin-Speech-To-Text/model_loader.py` (Create)
*   **Type / Scope**: Python CTranslate2 Model Loader
*   **Proposed Changes**: Lớp `ModelManager` nạp thư mục CT2 có sẵn (`faster_whisper.WhisperModel`), thử `device="cuda", compute_type="int8_float16"`, bắt ngoại lệ CUDA/DLL để lùi về `device="cpu", compute_type="int8"`. Ghi nhận `last_used_at` và giải phóng model sau `KABIN_STT_IDLE_UNLOAD_SEC` giây nhàn rỗi.

#### 5. `Kabin-Speech-To-Text/vad.py` (Create)
*   **Type / Scope**: Python Voice Activity Detection
*   **Proposed Changes**: Lớp `VADDetector` xử lý khung PCM 16 kHz trong RAM, trả trạng thái `speech_start`, `in_speech`, `speech_end` (~700 ms im lặng).

#### 6. `Kabin-Speech-To-Text/stt_server.py` (Create)
*   **Type / Scope**: Python WebSocket & Health Server
*   **Proposed Changes**: Dùng `websockets.serve(..., host="127.0.0.1", port=0, process_request=...)` xử lý `GET /health` (Bearer token) và `WS /stream?token=...` (kiểm tra `token` + `Origin`, khóa tối đa 1 phiên đồng thời). Chạy VAD/Whisper trên `ThreadPoolExecutor(max_workers=1)` với cờ `partial_in_flight` (single-flight), tự tắt `partial` nếu `device == "cpu"`, tự chốt đoạn `segment` ở 30 giây, cắt `initial_prompt` tối đa 200 ký tự, và giải phóng buffer RAM ngay sau mỗi đoạn.

#### 7. `Kabin-Speech-To-Text/tests/test_stt_server.py` (Create)
*   **Type / Scope**: Python Unit & Integration Tests
*   **Proposed Changes**: Kiểm thử cụ thể: (a) từ chối `/health` và `/stream` sai token hoặc sai `Origin`; (b) khóa phiên thứ 2 khi đang có 1 phiên `/stream` hoạt động; (c) giả lập model trả `partial`/`final` và kiểm tra ngưỡng 30s phát `segment` rồi reset buffer; (d) xác minh không tạo tệp tạm trên đĩa.

*   **Checkpoint Phase 1**: Chạy `Kabin-Speech-To-Text\.venv\Scripts\pytest Kabin-Speech-To-Text\tests`.

---

### Phase 2: Lớp giám sát Go `internal/stt/` & `app.go` (Kiểm thử bằng `go test`)

#### 8. `internal/stt/service.go` & `internal/stt/service_other.go` (Create)
*   **Type / Scope**: Go Subprocess Supervisor (`//go:build windows` cho Job Object + stub non-Windows)
*   **Proposed Changes**:
    *   Struct `Config`: `{ WSURL string \`json:"wsUrl"\`, Token string \`json:"token"\`, Model string \`json:"model"\`, Ready bool \`json:"ready"\`, Error string \`json:"error,omitempty"\` }`.
    *   `NewService(rootDir string) *Service`, `EnsureRunning(ctx context.Context) Config`, `Close()`.
    *   Tìm `Kabin-Speech-To-Text\.venv\Scripts\python.exe`; nếu thiếu trả `Config{Ready: false, Error: "...setup.ps1..."}`. Khi chạy, tạo `winproc.NewProcessGroup()`, mở process handle bằng `windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))` và gọi `pg.Assign(handle)`, đọc JSON port từ `stdout`, kiểm tra `GET /health` trước khi trả `Config{Ready: true, ...}`.

#### 9. `internal/stt/service_test.go` (Create)
*   **Type / Scope**: Go Unit Tests
*   **Proposed Changes**: Test: (a) thiếu `.venv` trả `Ready: false` với hướng dẫn `setup.ps1`; (b) mock subprocess in `{"port": ...}` và phục vụ `/health` 200 OK xác nhận `EnsureRunning` tái sử dụng tiến trình đang chạy; (c) `Close()` kết thúc tiến trình con không để sót process.

#### 10. `app.go` (Modify)
*   **Type / Scope**: Wails Backend Bindings
*   **Proposed Changes**: Thêm trường `stt *stt.Service` vào `App`; khởi tạo `stt.NewService(filepath.Join(exeDirOrCwd, "Kabin-Speech-To-Text"))` trong `startup(ctx)`; gọi `a.stt.Close()` trong `shutdown(ctx)`; thêm phương thức `func (a *App) GetSTTConfig() stt.Config` gọi `a.stt.EnsureRunning(a.ctx)`.

*   **Checkpoint Phase 2**: Chạy `go vet ./...` và `go test -count=1 ./internal/stt/... .`.

---

### Phase 3: Giao diện Frontend `PromptComposer.tsx` & Bridge (Kiểm thử bằng `tsc && vite build`)

#### 11. `frontend/src/types/kabin.ts`, `frontend/src/App.tsx`, `frontend/wailsjs/go/main/App.d.ts`, `App.js`, `models.ts` (Modify)
*   **Type / Scope**: TypeScript Types & Wails Bridge
*   **Proposed Changes**: Thêm `export interface STTConfig { wsUrl: string; token: string; model: string; ready: boolean; error?: string; }` trong `kabin.ts`; thêm `GetSTTConfig?: () => Promise<STTConfig>;` vào `WailsAppBridge` trong `App.tsx`; truyền `projectName={proj?.name ?? ''}` xuống `<PromptComposer>`; đồng bộ bindings Wails trong `App.d.ts`, `App.js`, `models.ts`.

#### 12. `frontend/src/components/Icon.tsx` (Modify)
*   **Type / Scope**: Icon Registry
*   **Proposed Changes**: Import `Mic`, `MicOff` từ `lucide-react` và thêm `mic: Mic`, `micOff: MicOff` vào bản đồ `icons` (`IconName`).

#### 13. `frontend/src/features/stt/pcmWorklet.ts` & `frontend/src/features/stt/sttClient.ts` (Create)
*   **Type / Scope**: AudioWorklet & WebSocket Client
*   **Proposed Changes**: `pcmWorklet.ts` xuất hàm tạo `Blob` URL (`application/javascript`) cho `AudioWorkletProcessor` downsample về 16 kHz mono Int16 PCM; `sttClient.ts` quản lý `navigator.mediaDevices.getUserMedia`, WebSocket `wsUrl?token=...`, lọc theo `sessionId`, và giải phóng `MediaStream` + `AudioContext` khi dừng hoặc unmount.

#### 14. `frontend/src/components/PromptComposer.tsx`, `frontend/src/i18n.ts`, `frontend/src/index.css` (Modify)
*   **Type / Scope**: React UI, i18n & CSS
*   **Proposed Changes**:
    *   Thêm nút `<Icon name="mic" />` trên thanh công cụ của `PromptComposer.tsx`, nhận prop `projectName?: string`.
    *   Quản lý trạng thái `idle | warming | listening | finalizing | countdown`: lưu `baseDraft`, nối `segment`/`partial`/`final` (tự tạo `initial_prompt` từ `projectName` + từ khóa nền, cắt ≤ 200 ký tự).
    *   Khi `final` đến: nếu `!isRunning && !pending && !readingFiles && !historyLoading && !updatingAgent`, vào `countdown` 1.0 giây (listener `window` bắt `Enter` gửi ngay, `Esc` hủy; gõ phím vào textarea cũng hủy); ngược lại giữ chữ trong `draft`.
    *   Cleanup `useEffect` khi unmount (`key={scope}`) lập tức dừng `sttClient` và xóa timer.
    *   Thêm key `sttMic`, `sttStop`, `sttListening`, `sttWarming`, `sttSetupMissing`, `sttMicDenied`, `sttAutoSendCancel` vào `i18n.ts` và CSS đếm ngược tôn trọng `prefers-reduced-motion` trong `index.css`.

#### 15. `.gitignore` (Modify)
*   **Type / Scope**: Repository Hygiene
*   **Proposed Changes**: Thêm `Kabin-Speech-To-Text/.venv/` và `Kabin-Speech-To-Text/**/__pycache__/`.

*   **Checkpoint Phase 3**: Chạy `npm.cmd --prefix frontend run build` (`tsc && vite build`).

### Verification Plan

*   **Compilation/Build**: `go build ./...` và `npm.cmd --prefix frontend run build`.
*   **Unit Tests**: `Kabin-Speech-To-Text\.venv\Scripts\pytest Kabin-Speech-To-Text\tests` và `go test -count=1 ./internal/stt/... .`.
*   **Static Analysis & Linting**: `go vet ./...` và `npx.cmd --prefix frontend tsc --noEmit`.
*   **E2E/Manual Verification**: Chạy `setup.ps1`, mở Kabin (`wails dev`), kiểm tra `/health` trả về `device: "cuda"` trên máy có GPU NVIDIA (hoặc `device: "cpu"` khi kiểm thử fallback), nói câu lệnh Việt–Anh, xác minh sự kiện `partial` hiển thị trực tiếp và `final` kích hoạt đếm ngược 1.0 giây tự gửi, hủy bằng `Esc`, và kiểm tra giải phóng VRAM sau `KABIN_STT_IDLE_UNLOAD_SEC`.

--------------------------------------------------------------------------------

*Drafted with EGM*
