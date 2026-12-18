# Chạy Kabin trên macOS

Bản build mặc định dành cho kiến trúc của máy đang biên dịch, với đích macOS 13 trở lên. Đã kiểm tra trên Apple Silicon. Nếu đã có bản build cục bộ, mở `build/release/kabin.app` trong Finder hoặc chạy `open build/release/kabin.app` từ thư mục gốc dự án.

## Build từ mã nguồn

Cài Xcode Command Line Tools, Go 1.26 trở lên, Node.js 22 trở lên và npm. Chạy các lệnh sau từ thư mục gốc dự án.

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
./build-macos.sh
open build/release/kabin.app
```

Script dùng các tệp liên kết Go và TypeScript đã có trong `frontend/wailsjs`. Nếu thay đổi các phương thức Go được xuất ra giao diện, chạy `wails generate module` để tạo lại liên kết. Khi thay đổi phụ thuộc frontend, chạy `npm ci` trong `frontend` trước khi build lại.

Để phát triển với tải lại tự động, chạy `"$(go env GOPATH)/bin/wails" dev`. Bản build cục bộ được ký ad hoc, chưa được Apple công chứng để phát hành.

## Agent và dữ liệu

Mở **Agents → ACP connections** để xem trạng thái từng CLI. Đăng nhập CLI bằng tài khoản của bạn nếu được yêu cầu. Khi khởi động, Kabin có thể tự tải adapter npm theo phiên bản trong `internal/drivers/adapters.json`. Chỉ gửi yêu cầu khi agent báo **Ready**.

Khi mở từ Finder, Kabin bổ sung các đường dẫn Homebrew, thư mục công cụ trong tài khoản người dùng và phiên bản NVM mặc định dạng số vào PATH riêng của tiến trình. Nếu dùng CLI ở đường dẫn khác, có thể chạy trực tiếp `./build/release/kabin.app/Contents/MacOS/kabin` trong Terminal đã nhận diện CLI đó.

Kabin lưu cơ sở dữ liệu, adapter, Git worktree và cấu hình cầu nối tại `~/Library/Application Support/Kabin/`. Các agent sử dụng nhóm tiến trình POSIX riêng. Khi hủy tác vụ hoặc thoát ứng dụng bình thường, Kabin dừng nhóm tương ứng. Tiến trình đã tự tách khỏi nhóm hoặc còn chạy khi ứng dụng bị buộc thoát có thể cần được đóng riêng.

## Tính năng tùy chọn

### Computer Use

Chạy `"$(go env GOPATH)/bin/wails" dev` từ thư mục gốc. Wails chuẩn bị helper ở lần đầu, sau đó chỉ ký lại ứng dụng chính khi biên dịch Go. Bản production trong `build/release` vẫn chạy được sau khi tắt dev. Giữ tệp `kabin.app.sig` bên cạnh `kabin.app` khi di chuyển hoặc phát hành ứng dụng.

Trong **Computer Use → Quyền hệ thống**, cấp **Trợ năng** cho `~/Applications/Kabin Computer Use.app`. Dev, production cùng khóa build và [bài thử chuyển ứng dụng](../cmd/kabin-ui-probe/README.md) dùng chung bản cài này. Chỉ chạy một phiên Kabin tại một thời điểm.

Khi chuyển lần đầu từ bản cũ có helper nằm bên trong Kabin, macOS có thể vẫn nhớ chữ ký cũ. Nếu công tắc đã bật mà quyền vẫn tắt, chọn riêng dòng **Kabin Computer Use** cũ, bấm dấu **−**, rồi kéo đúng ứng dụng từ `~/Applications` vào danh sách và bật lại. Ứng dụng chính không cần Trợ năng. Xem [vòng đời helper và cách cập nhật](computer-use.md#helper-dùng-chung).

### Chrome

Chạy `./chrome-extension/setup-host-macos.sh` để đăng ký Native Messaging cho tài khoản hiện tại. Script chỉ cho phép ID lấy từ khóa của extension trong dự án. Sau đó mở `chrome://extensions`, bật **Developer mode**, chọn **Load unpacked** và trỏ tới thư mục `chrome-extension`. Xem [hướng dẫn dùng Chrome](../chrome-extension/README.md). Với đường dẫn tệp chứa khoảng trắng, nhập đường dẫn tuyệt đối trong dấu ngoặc kép.

### Nhập giọng nói tiếng Việt

Chạy `./Kabin-Speech-To-Text/setup-macos.sh` với Python 3.12. Có thể dùng `PYTHON=python3.11 ./Kabin-Speech-To-Text/setup-macos.sh` nếu dùng Python 3.11. Script cài môi trường Python riêng, tải PhoWhisper-small từ Hugging Face và chuyển mô hình sang CTranslate2 int8 cho CPU. Nếu kho mô hình yêu cầu quyền truy cập, đăng nhập Hugging Face bằng tài khoản có quyền tải mô hình trước khi chạy lại. Không lưu token trong mã nguồn.

Khi cập nhật mã Python, chạy lại script để đồng bộ tệp vào thư mục Application Support. Khi dùng lần đầu, cho phép Kabin truy cập micro nếu macOS hỏi. Ứng dụng chỉ khởi động dịch vụ giọng nói khi bạn chọn micro.

## Kiểm tra

Sau khi build frontend, chạy từ thư mục gốc dự án.

```sh
go test -race ./...
go vet ./...
(cd frontend && npm test)
"$HOME/Library/Application Support/Kabin/Kabin-Speech-To-Text/.venv/bin/python" -m pytest -q Kabin-Speech-To-Text/tests
```

Lệnh cuối cần môi trường Python của tính năng nhập giọng nói. Kiểm thử Python dùng mô hình giả và không thu âm.
