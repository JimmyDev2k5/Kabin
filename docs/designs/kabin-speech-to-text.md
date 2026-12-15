# Kabin-Speech-To-Text (PhoWhisper)

* **Author:** Nguyen Nhat Quang
* **Date:** 2026-12-14

## Overview

`Kabin-Speech-To-Text` là một thư mục dịch vụ Python cục bộ đặt trong `e:\Kabin\Kabin-Speech-To-Text`, do ứng dụng Kabin Desktop ([`app.go`](file:///e:/Kabin/app.go)) tự động khởi chạy và quản lý vòng đời. Dịch vụ sử dụng mô hình PhoWhisper từ Hugging Face chạy trên nền `CTranslate2` (`faster-whisper` INT8/FP16) kèm `initial_prompt` để chuyển giọng nói tiếng Việt pha từ khóa tiếng Anh kỹ thuật thành văn bản theo thời gian thực ngay tại ô nhập chat của Kabin Desktop ([`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx)), sau đó tự động gửi cho AI khi kết thúc câu.

## Analysis

Sau khi loại bỏ phần thu âm trên Chrome Extension và loại bỏ giao diện 3D Office để giải phóng GPU, kiến trúc trở nên gọn hơn đáng kể và có thể tối ưu sâu hơn ở 4 điểm:

1. **Giải phóng VRAM từ 3D Office & tối ưu lượng tử hóa (CTranslate2 INT8):**
   * Khi bỏ 3D Office (Three.js/WebGL), card RTX 3050 4 GB VRAM không còn bị chia sẻ tài nguyên đồ họa nặng.
   * Chuyển/chạy PhoWhisper ở định dạng **CTranslate2 (`faster-whisper`, lượng tử hóa `int8_float16` trên CUDA)** giúp giảm gần một nửa dung lượng VRAM so với PyTorch `transformers` và tăng tốc suy luận gấp 3–4 lần: `PhoWhisper-medium` INT8 chỉ tốn ~0.9–1.2 GB VRAM (vừa vặn trong 4 GB), còn `PhoWhisper-small` INT8 tốn ~0.4–0.6 GB VRAM, kèm cơ chế tự lùi về CPU `int8` (i7-12700H) nếu lỗi CUDA.

2. **Tối ưu streaming 2 pha (nhanh khi đang nói, chính xác khi chốt câu):**
   * *Pha đang nói (Draft):* Dùng Silero VAD lọc khoảng lặng (chống sinh chữ rác) và chạy suy luận cửa sổ trượt mỗi ~400–500 ms với `beam_size=1` (greedy) để chữ hiện tức thì trên ô nhập.
   * *Pha chốt câu (Final):* Khi Silero VAD xác nhận hết câu, chạy một lượt duy nhất với `beam_size=3..5` + `initial_prompt` (< 80 token, tự động ghép từ tên project đang mở và từ khóa người dùng cài đặt) trên toàn bộ đoạn audio trong RAM để chuẩn hóa dấu câu và từ khóa tiếng Anh.

3. **Thu âm `AudioWorklet` ngay trong Desktop WebView2 (không phụ thuộc driver mic Python):**
   * Vì không còn cần thu âm từ Chrome Extension, [`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx) chỉ cần dùng `navigator.mediaDevices.getUserMedia` + `AudioWorklet` lấy trực tiếp PCM 16 kHz mono và đẩy qua `ws://127.0.0.1:<port>/stream` (kèm bearer token). Cách này tránh hoàn toàn lỗi thiếu thư viện `pyaudio`/`portaudio` hoặc xung đột thiết bị WASAPI trên Windows.

4. **Tối ưu Auto-Send & quản lý tiến trình con:**
   * Sau khi pha Final trả kết quả, hiển thị vòng đếm ngược ngắn (1.0 giây): bấm `Enter` để gửi ngay, gõ phím bất kỳ hoặc bấm `Esc` để hủy gửi tự động và giữ lại sửa trong `draft`. Nếu `canSend === false` (AI đang xử lý), luôn giữ nguyên text trong `draft`.
   * Tiến trình Python được `app.go` gắn vào Windows Job Object (`winproc`) và tự giải phóng VRAM mô hình nếu không dùng micro sau 5 phút.

## Goals vs. Non-Goals

* **In-Scope Goals:**
  * Tạo thư mục `Kabin-Speech-To-Text` (Python 3.11.9, `faster-whisper` / CTranslate2 PhoWhisper, Silero VAD, WebSocket server nội bộ `127.0.0.1:0`, chỉ giữ audio trong RAM).
  * Tạo gói giám sát Go `internal/stt/` tích hợp vào [`app.go`](file:///e:/Kabin/app.go) để tự khởi chạy, kiểm tra `/health`, báo tiến độ tải/chuyển đổi model lần đầu, và tắt sạch qua `winproc`.
  * Cập nhật [`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx) thêm nút micro, hiển thị chữ streaming, chỉnh sửa `initial_prompt`, và đếm ngược tự động gửi.
  * (Tùy chọn tách riêng hoặc gộp đợt triển khai) Gỡ bỏ hoặc tắt hẳn 3D Office để giải phóng VRAM.
* **Out-of-Scope Non-Goals:**
  * Không thêm thu âm micro vào [`chrome-extension/`](file:///e:/Kabin/chrome-extension) (giữ extension gọn nhẹ cho điều khiển trình duyệt).
  * Không làm Text-to-Speech, không lưu file ghi âm xuống ổ đĩa, không phân tách nhiều người nói.

## Alternatives Weighed

* **Thu âm cả trên Chrome Extension (`popup.html` / `page-prompt.js`) (đã loại bỏ theo quyết định tác giả):** Gây phức tạp về quyền micro trên từng trang web và vòng đời MV3 popup. Gom toàn bộ trải nghiệm nhập giọng nói về khung chat Kabin Desktop.
* **Chạy PhoWhisper bằng PyTorch `transformers` thuần (bị loại):** Nặng VRAM (~2.5 GB cho `medium`), tải chậm và khó đạt độ trễ streaming thấp bằng `faster-whisper` (`CTranslate2` INT8).
* **Gửi thẳng không có 1.0 giây đếm ngược hủy (bị loại):** Dễ gửi nhầm khi người dùng ngắt hơi hoặc mô hình nghe nhầm từ khóa tiếng Anh.

## Key Decisions & Staging for Next Steps

1. Thu âm 16 kHz mono qua `AudioWorklet` tại [`PromptComposer.tsx`](file:///e:/Kabin/frontend/src/components/PromptComposer.tsx), truyền qua WebSocket nội bộ có token tới `Kabin-Speech-To-Text`.
2. Dùng `PhoWhisper-medium` (hoặc `small`) định dạng CTranslate2 `int8_float16` trên RTX 3050 (tự fallback CPU `int8`), kết hợp Silero VAD và streaming 2 pha (`beam_size=1` khi đang nói, `beam_size=3..5` + `initial_prompt` khi chốt câu).
3. Đếm ngược 1.0 giây trước khi auto-send (có thể nhấn `Enter` gửi ngay hoặc `Esc`/gõ phím để giữ lại sửa).
4. Không đụng vào `chrome-extension/` cho Speech-to-Text; xem xét gỡ 3D Office để tối ưu VRAM hệ thống.
