# Computer Use trong Kabin

## Chọn ứng dụng

1. Mở **Computer Use** ở thanh bên và bật **Điều khiển máy tính**. Đây là công tắc chung. Bật tính năng này không tự cấp quyền cho các ứng dụng mới.
2. Trong **Quyền hệ thống** trên macOS, cấp **Trợ năng** cho **Kabin Computer Use**. Trên Windows, dùng phiên làm việc đã mở khóa và ứng dụng chạy cùng mức quyền với Kabin.
3. Tìm ứng dụng trong **Điều khiển** rồi bật công tắc cạnh đường dẫn đúng. Nếu không có trong danh sách, dùng **Thêm ứng dụng** để chọn gói `.app` hoặc tệp `.exe` trên máy. Chỉ cấp quyền cho ứng dụng bạn tin cậy.
4. Kiểm tra **Ứng dụng được phép**. Kabin và AI dùng cùng danh sách ứng dụng đã xác minh. Nếu ứng dụng đã bị di chuyển hoặc gỡ cài đặt, bạn có thể gỡ quyền cũ rồi chọn lại đường dẫn mới.
5. Chọn AI trong **Lập kế hoạch**. Hai hệ điều hành đều hỗ trợ Ollama với model `qwen2.5:3b-instruct-q4_K_M`. macOS có thêm Codex qua ACP khi cấu hình tương thích. Lựa chọn này độc lập với model Chat.

Trên macOS, Kabin tìm các gói ứng dụng ở cấp đầu của `/Applications`, `/System/Applications` và `~/Applications`. Trên Windows, Kabin đọc các mục App Paths và kiểm tra đường dẫn của một số ứng dụng hệ thống. Danh sách có thể thiếu ứng dụng cài theo cách khác. Một số ứng dụng như công cụ dòng lệnh bị chặn.

Ứng dụng được chọn bằng hộp thoại ngoài danh sách tự phát hiện có thể biến mất khỏi danh sách khi bạn thu hồi quyền. Dùng **Thêm ứng dụng** để chọn lại. Bạn có thể cấp quyền cho tối đa 24 ứng dụng bổ sung.

## Giao việc bằng ngôn ngữ tự nhiên

### Kabin Mini trên macOS

Khi bật Computer Use, thanh Kabin Mini xuất hiện ở giữa phía trên màn hình. Bạn có thể kéo logo K để di chuyển thanh. Nhập lệnh rồi nhấn **Enter** để giao việc ngay cho AI đã chọn trong phạm vi ứng dụng đã cấp quyền. Ví dụ, nếu đã cho phép TextEdit, hãy thử “Chuyển sang TextEdit rồi dừng. Không nhập, không lưu.”

- Khi AI suy nghĩ và chuột ở ngoài thanh, chỉ logo K chuyển động. Di chuột hoặc gõ phím có thể tạm dừng tác vụ để bạn tiếp quản. Bấm **Tiếp tục** hoặc **Dừng** trên thanh.
- Khi cần duyệt quyền truy cập website hoặc thao tác nhạy cảm, Kabin mở đúng cuộc trò chuyện để bạn kiểm tra. Mỗi lệnh có một cuộc trò chuyện riêng trong **Chat chung**. Bấm vào kết quả trên thanh để đọc đầy đủ.
- Khi ô nhập trống, bấm **×** để ẩn thanh. Mở lại bằng nút **Computer Use** cạnh ô nhập trong Chat hoặc **Mở Kabin Mini** trong cài đặt Computer Use. Ẩn thanh vẫn giữ nguyên các quyền đã cấp.

### Chat trên Windows

Trong Chat ngoài dự án, chọn **Computer Use** cạnh ô nhập. Mô tả mục tiêu bằng lời tự nhiên, không kèm tệp đính kèm. Bấm lại **Computer Use** để bỏ chọn. Trước khi bắt đầu, Kabin cho bạn duyệt mục tiêu, danh sách ứng dụng và AI nhận dữ liệu.

### Cách AI thực hiện lệnh

Chat thường không tự điều khiển máy chỉ vì một cụm từ trong yêu cầu trùng với tên ứng dụng. AI chọn từng bước dựa trên giao diện hiện tại. Kabin xác minh ứng dụng, cửa sổ và phần tử trước khi bấm hoặc nhập. Mỗi bước được kiểm tra lại, kể cả khi AI quay về cửa sổ trước. Một lượt có tối đa 24 bước.

Kabin dùng Accessibility trên macOS, UI Automation trên Windows và DOM trong Chrome. Dữ liệu gửi cho AI gồm mục tiêu, tên ứng dụng được phép, nguồn trang đã duyệt, vai trò, nhãn, trạng thái điều khiển và những bước vừa kiểm tra. Nhãn có thể chứa thông tin cá nhân. Kabin không chụp màn hình hay gửi nội dung sẵn có của ô nhập trong luồng này.

## Chrome

Sau khi bật Chrome trong danh sách ứng dụng, chọn **Quản lý tiện ích**. Xem [hướng dẫn cài đặt và cập nhật](../chrome-extension/README.md). Cần cấp quyền riêng cho từng website. Trang đang hoạt động phải dùng HTTPS và cho phép tiện ích đọc DOM. Kabin xác nhận nguồn trang trước khi đọc. Nếu tab hoặc tài liệu thay đổi, Kabin có thể dừng để tránh thao tác nhầm.

Để thử tìm kiếm rồi chuyển kết quả sang TextEdit, mở tab Google với ô tìm kiếm trống và một tài liệu trống trong TextEdit. Trong Kabin Mini trên macOS hoặc Chat trên Windows, yêu cầu “Mở Chrome, tìm ‘site:go.dev Go 1.24 release notes’ trên Google rồi nhập nguyên văn tiêu đề kết quả đầu tiên vào TextEdit. Không lưu.” Khi Chat hiện yêu cầu duyệt, kiểm tra nguồn trang và nội dung trước khi cho phép. Kabin sẽ quay lại ứng dụng và kiểm tra lại đích thao tác. Hãy giữ màn hình mở khóa cho đến khi hoàn tất.

Kabin đọc được các tiêu đề hiển thị trong vùng nhìn thấy. Nếu trang chỉ hiển thị đáp án trong ô nhập, chẳng hạn ô kết quả của bộ đổi đơn vị Google, AI chỉ thấy trạng thái ô đã có dữ liệu.

## Phạm vi và tiếp quản

- Sau khi chọn **Cho phép một lần** trong Chat, bạn có 2 giây để đặt chuột xuống. Bấm **Dừng** để hủy trong thời gian chờ. Khi AI chạy, con trỏ Kabin hiển thị trạng thái gần mục tiêu nếu ứng dụng cung cấp vị trí. Đây là con trỏ hiển thị riêng, chuột hệ thống vẫn do bạn điều khiển. Khi tạm dừng, bạn có thể chọn **Tiếp tục** hoặc **Dừng**.
- Di chuột hoặc nhấn phím để tiếp quản. Dùng **Dừng** để kết thúc. Thu hồi quyền sẽ dừng lượt đang chạy. Nếu kết quả một thao tác chưa rõ, hãy kiểm tra trước khi thử lại.
- AI có thể nhầm mục tiêu. Chỉ sử dụng với dữ liệu phù hợp. Không nhập mật khẩu, mã xác minh hoặc thông tin thanh toán. Một số bước cần phê duyệt thêm, kể cả khi đã chọn Full control.
- Chỉ nhập một dòng tối đa 256 ký tự vào ô trống hỗ trợ kiểm tra lại. Không phải mọi app, trình soạn thảo, iframe hoặc vùng vẽ đều cung cấp đủ thông tin trợ năng.
- Các mẫu lệnh cũ về tệp, đếm từ, thao tác riêng trong Office, chuỗi lệnh, báo cáo QA và bản nháp thử đã được gỡ khỏi Computer Use. Yêu cầu được xử lý qua các điều khiển mà ứng dụng cung cấp. Kabin không còn tự ghi tệp vào thư mục Kabin Notes theo lệnh mẫu. Các tệp đã có vẫn được giữ nguyên.

## Đóng gói và kiểm thử

Chat và [bài thử chuyển ứng dụng](../cmd/kabin-ui-probe/README.md) dùng chung tiến trình **Kabin Computer Use** trong bản cài đặt. Hai chế độ chẩn đoán dùng mục tiêu cố định để kiểm tra kết quả. Chế độ `--computer-use-test` kiểm tra trực tiếp bộ điều khiển. Chế độ `--computer-use-chat-test` mở cửa sổ Kabin, nhập yêu cầu vào Chat, bấm Gửi và chờ bạn duyệt trong Chat. Bài thử cũng kiểm tra phản hồi hiển thị và lịch sử trong cơ sở dữ liệu tạm.

### Helper dùng chung

Chạy `wails dev` trong thư mục gốc. Nếu Wails chưa nằm trong PATH trên Mac, dùng `"$(go env GOPATH)/bin/wails" dev`. Để kiểm tra kết nối mà không gửi lệnh điều khiển, chạy `wails dev -appargs "--computer-use-permissions"`. Lệnh in trạng thái rồi thoát.

| Nền tảng | Vị trí cài helper | Bản phát hành |
| --- | --- | --- |
| macOS | `~/Applications/Kabin Computer Use.app` | `bash build-macos.sh` tạo `build/release/kabin.app` và `kabin.app.sig` |
| Windows x64 | `%LOCALAPPDATA%\Kabin\Computer Use\Kabin Computer Use.exe` | `bash build-windows.sh` tạo `build/bin/kabin.exe` và `kabin.exe.sig` |

Kabin cài helper khi kết nối lần đầu. Giữ tệp chữ ký `.sig` cạnh ứng dụng chính. Chỉ cấp Trợ năng cho helper trên Mac. Kiểm tra bằng `build/release/kabin.app/Contents/MacOS/kabin --computer-use-permissions`. Trên Windows, chạy `.\build\bin\kabin.exe --computer-use-permissions` trong phiên desktop đã mở khóa. Khi thoát hoặc biên dịch lại Kabin, phiên điều khiển kết thúc. Các thao tác đang dở không được tự động phát lại.

Wails chạy `cmd/kabin-helper-build` trước và sau khi biên dịch. Khóa Ed25519 riêng của máy build nằm ở `~/Library/Application Support/Kabin/build/host.ed25519` hoặc `%APPDATA%\Kabin\build\host.ed25519`. Giữ khóa này riêng tư, không đưa vào Git hay gói phát hành. Chỉ chạy mã tin cậy trên tài khoản build vì tiến trình đọc được khóa có thể ký bản Kabin mới. Các bản dùng chung phải cùng khóa build và cùng gói helper. Khi phát hành từ CI, giữ ổn định khóa và gói helper giữa các lần phát hành. Không chia sẻ khóa phát hành cho máy dev.

Khi sửa React, Go backend hoặc bộ lập kế hoạch, giữ nguyên `build/.computer-use/`. Để cập nhật chính mã native, giao thức hoặc helper, thoát Kabin, di chuyển thư mục cache `build/.computer-use/darwin` hoặc `build/.computer-use/windows` sang nơi dự phòng và chạy lại build. Kiểm tra bản mới trước khi di chuyển bản helper đã cài ra khỏi vị trí trên để cho phép cài mới. Kabin từ chối ghi đè khi phát hiện bản khác. Chữ ký ad hoc có thể khiến macOS yêu cầu cấp lại Trợ năng khi thay chính helper. Để phát hành trên Mac, dùng cùng danh tính Developer ID Application qua `KABIN_MAC_SIGN_IDENTITY` từ lần build đầu.

### Kiểm thử

Từ thư mục gốc, kiểm tra backend bằng `go test -race ./...` và `go vet ./...`. Trong `frontend`, chạy `npm test` và `npm run build`. Sau khi build, đặt biến môi trường `KABIN_TEST_CHROME` thành đường dẫn tới Chrome và chạy lệnh sau từ thư mục gốc.

```sh
node --test frontend/tests/composer.mjs chrome-extension/tests/computer-*.test.mjs
```

Bài giao diện dùng Chrome với phản hồi desktop mô phỏng để kiểm tra tìm kiếm app, bật tắt quyền và gửi tin liên tiếp. Bài DOM chạy trên trang cục bộ. Để xác minh thao tác liên ứng dụng thật, cần chạy bài thử chẩn đoán trên hệ điều hành tương ứng.

Trên macOS 26.7.1 (Apple Silicon), Kabin kiểm tra đường dẫn và mã SHA-256 của Codex CLI đi kèm ChatGPT. Các bản đã kiểm thử là `0.178.0-alpha.5`, `0.179.0-alpha.5.1` và `0.180.0-alpha.5.1`. Nếu ChatGPT cập nhật CLI, quyền Trợ năng có thể vẫn còn nhưng tùy chọn Codex qua ACP sẽ không khả dụng khi mã SHA-256 thay đổi.

Để kiểm tra quyền, chạy `build/release/kabin.app/Contents/MacOS/kabin --computer-use-permissions`. Nếu thấy `accessibility=false`, chạy lại với `--computer-use-request-access` để mở cài đặt cho đúng helper. Bật **Kabin Computer Use** trong Trợ năng rồi kiểm tra lại. Khi thấy `accessibility=true ready=true`, chạy `bash cmd/kabin-ui-probe/roundtrip.sh chat` và duyệt yêu cầu thử trong Chat.

Trước khi thêm một bản CLI mới, xác minh chữ ký và chạy các bài kiểm tra cách ly, cấu hình nhà cung cấp và giao thức với CLI đó. Lệnh sau dùng Codex đã đăng nhập và gửi dữ liệu thử.

```sh
PATH="/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS:$PATH" KABIN_TEST_CODEX_PLANNER=1 go test -count=1 -v -run '^Test(IsolatedCodex|CodexConfinementTrial|PlannerSystemBoundary)$' ./internal/acp ./internal/winproc
```

Sau khi cập nhật danh sách bản đã kiểm thử, kiểm tra riêng cách AI chọn bước bằng lệnh sau.

```sh
KABIN_TEST_CODEX_PLANNER=1 go test -count=1 -v -run '^Test(LiveModelSynthetic|MultipleApplications|CodexCopySearchHeading|CodexSimulatedMacRoundTrip)$' ./internal/computeruse
```

Các bài này gửi yêu cầu thử và nhãn điều khiển mô phỏng tới Codex. Bài TextEdit → Calculator → TextEdit dùng đường dẫn ứng dụng trên máy và quyền lưu trong cơ sở dữ liệu tạm. Bài này không mở cửa sổ thật hay thay đổi quyền bạn đã cấp trong Kabin.
