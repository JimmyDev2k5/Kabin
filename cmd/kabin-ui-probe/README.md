# Kiểm tra chuyển ứng dụng

Bài thử chạy từ bản Kabin đã đóng gói, dùng đúng tiến trình **Kabin Computer Use** của Chat. Chỉ chạy một phiên Kabin. Lưu công việc của bạn và đóng các tài liệu cũ trong trình soạn thảo trước khi thử.

Mã kiểm thử và trình điều khiển ô Chat nằm trong [internal/computeruse/probe](../../internal/computeruse/probe/). Thư mục này chứa hướng dẫn và lệnh khởi chạy.

## macOS

1. Chạy `bash build-macos.sh` nếu chưa có bản đóng gói. Mở `build/release/kabin.app`, vào **Computer Use → Quyền hệ thống** và cấp **Trợ năng** cho **Kabin Computer Use**. Thoát Kabin.
2. Kiểm tra bằng `build/release/kabin.app/Contents/MacOS/kabin --computer-use-permissions`. Cần thấy `accessibility=true ready=true`. Nếu công tắc đã bật mà kết quả vẫn sai sau khi build, gỡ mục Kabin Computer Use cũ trong Trợ năng và thêm lại `~/Applications/Kabin Computer Use.app`.
3. Chạy `bash cmd/kabin-ui-probe/roundtrip.sh run`. Bài thử dùng Codex khi có cấu hình tương thích, nếu không sẽ dùng Ollama.
4. Bấm **Chạy thử** một lần. Trong 3 giây đếm ngược, đặt chuột xuống hoặc bấm **Hủy** để thoát. Khi thanh điều khiển xuất hiện, giữ nguyên chuột và bàn phím đến khi có kết quả. Nếu có thao tác tiếp quản, bài thử dừng và không tự chạy lại.

Dùng `wails dev -appargs "--computer-use-permissions"` để đối chiếu quyền bản dev với bản production. Hai lệnh dùng cùng [helper độc lập](../../docs/computer-use.md#helper-dùng-chung).

## Kiểm tra từ ô Chat

Trên macOS, dùng `bash cmd/kabin-ui-probe/roundtrip.sh chat` sau khi kiểm tra quyền ở bước 2. Trên Windows, dùng `.\build\bin\kabin.exe --computer-use-chat-test`. Đóng phiên Kabin đang dùng và lưu công việc trước khi thử. Để trống ô nhập trong Chat chung.

Bài thử mở cửa sổ Kabin với cơ sở dữ liệu tạm và chỉ cấp quyền trong phiên cho trình soạn thảo cùng Calculator. Trình kiểm thử chọn **Computer Use**, nhập một câu tiếng Việt trong ô Chat và bấm **Gửi**. Đọc yêu cầu hiển thị trong Chat và chọn **Cho phép một lần** nếu đồng ý. Để yên chuột và bàn phím khi AI chạy.

Kết quả chỉ đạt khi AI tự chọn đủ các bước, nội dung đọc lại khớp cả hai lần, Chat hiển thị câu trả lời và lịch sử tạm lưu đúng một lượt. Cửa sổ kiểm thử tự đóng. Tài liệu thử vẫn mở để bạn kiểm tra và có thể đóng mà không lưu.

## Windows x64

Sau khi chạy `bash build-windows.sh`, giữ `kabin.exe.sig` cạnh `kabin.exe`. Dùng phiên Windows đã mở khóa, cùng mức quyền, có Ollama và model `qwen2.5:3b-instruct-q4_K_M`. Trong PowerShell, chạy `.\build\bin\kabin.exe --computer-use-test`.

## Kết quả

Đọc yêu cầu trong hộp thoại và xác nhận nếu đồng ý. Để chuột và bàn phím yên. AI phải mở TextEdit hoặc Notepad, nhập dòng thử vào vùng trống, chuyển sang Calculator rồi quay lại đúng cửa sổ. Bài thử kiểm tra các bước do AI chọn, nội dung đọc lại và trạng thái kết thúc. Bài thử dừng nếu bước không khớp, bạn tiếp quản hoặc hết thời gian. Sau khi kiểm tra kết quả, đóng tài liệu thử mà không lưu.
