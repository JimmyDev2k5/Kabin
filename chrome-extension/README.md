# Kabin Browser Use

Gửi yêu cầu ngay trong ô chat của Kabin Desktop. Kabin nhận diện lệnh thao tác trên website và yêu cầu tạo ảnh, chọn Codex hoặc Antigravity, rồi kết nối với Chrome đang mở để đọc trang và thực hiện các bước phù hợp. Extension chạy nền. Viền sáng quanh vùng trang và con trỏ **Kabin** hiện trong lúc thao tác.

Mở [bảng mẫu con trỏ](tests/cursor.html) để xem từng hành động trên nền sáng hoặc tối. Nút **Xem viền và con trỏ** chạy thử bốn trạng thái đọc, bấm, nhập và chọn mà không điều khiển trang.

## Nâng cấp lên 0.10.0

Kết thúc lượt đang chạy, thoát Kabin cũ rồi mở bản mới. Nếu đã cài cầu nối theo đường dẫn mặc định, bản đóng gói tự cập nhật cầu nối trước khi nhận kết nối từ Chrome. Tiện ích 0.10.0 sẽ kết nối lại sau vài giây khi Chrome đang mở. Kabin giữ nguyên quyền từng website và không tự cài tiện ích vào hồ sơ mới.

Nếu Chrome còn chạy 0.9.0 và bạn đã thay các tệp tiện ích trong cùng thư mục, mở popup Kabin một lần để nạp lại. Nếu dùng thư mục cũ riêng biệt, lưu công việc và nạp thư mục 0.10.0 theo hướng dẫn dưới đây. Tắt bản 0.9.0 ở các hồ sơ khác. Popup đọc trang và xem thử cần kết nối Desktop. Nút thu hồi quyền vẫn hoạt động độc lập.

Khi đóng gói từ mã nguồn, chạy `./build-macos.sh` hoặc `./build-windows.sh` trong Bash để nhúng cầu nối đúng nền tảng. Bản phát triển không có thẻ `bundledhost` sẽ bỏ qua bước tự cập nhật.

Xem [hướng dẫn Computer Use](../docs/computer-use.md) để điều khiển tab được cấp quyền bằng ngôn ngữ tự nhiên.

## Dùng popup trên tab đang mở

- **Cấp quyền** lưu quyền cho đúng website của tab hiện tại. Khi đã cấp, nút **Thu hồi** gỡ quyền lưu đó.
- **Con trỏ và viền sáng** bật hoặc tắt hiệu ứng khi Kabin thao tác. Trên tab web, bấm **Xem thử** để xem trong 3,5 giây. Bản xem thử chạy cục bộ, không gọi AI.
- **Nút Kabin trên trang** hiện biểu tượng ở góc dưới bên phải để giao việc cho tab. Bấm biểu tượng, nhập yêu cầu rồi chọn **Gửi vào Chat**. Nút chỉ hoạt động trên tab và website đã cấp quyền.
- **Đọc trang** hiện tiêu đề và văn bản trong vùng đang nhìn thấy ngay trong popup. Chế độ này dùng quyền tạm của tab khi bạn mở tiện ích.
- Nhập yêu cầu rồi bấm **Cmd+Enter** trên Mac, **Ctrl+Enter** trên Windows hoặc chọn **Gửi vào Chat** để Kabin Desktop thao tác trên tab đang mở và lưu kết quả trong Chat. Chức năng này cần Kabin Desktop đang mở và website đã được cấp quyền.

Thử yêu cầu **Tìm video hướng dẫn pha cà phê trên YouTube**. Con trỏ hiển thị biểu tượng theo từng bước khi Kabin đọc trang, chọn thao tác, nhập từ khóa và bấm tìm kiếm.

## Cài trực tiếp trong Kabin

Mở **Computer Use** ở thanh bên, bật Computer Use và Google Chrome, sau đó chọn **Google Chrome → Cài đặt**. Kabin tự đăng ký cầu nối và chuẩn bị thư mục tiện ích. Vào `chrome://extensions`, bật **Developer mode**, bấm **Load unpacked** và chọn thư mục mà Kabin hiển thị. Khi thấy **Đã kết nối**, mở popup của tiện ích để cấp quyền cho website bạn muốn sử dụng.

Các bước chạy script bên dưới dành cho trường hợp cài thủ công từ mã nguồn.

## Cài trên macOS

1. Từ thư mục gốc dự án, chạy `./chrome-extension/setup-host-macos.sh` với Go và Node.js. Script đăng ký cầu nối trong `~/Library/Application Support/Google/Chrome/NativeMessagingHosts` cho người dùng hiện tại.
2. Mở `chrome://extensions`, bật **Developer mode**, chọn **Load unpacked** và chọn thư mục `chrome-extension` của dự án. ID là `bhmikabbpaageeioobfhhkolcchmlnnh`.
3. [Mở Kabin Desktop](../docs/macos.md), kiểm tra trạng thái agent rồi cấp quyền cho từng website khi cần. Sau khi cập nhật mã cầu nối, chạy lại script và bấm **Reload** trên thẻ extension.

## Cài trên Windows

1. Kiểm tra Codex hoặc Antigravity CLI đã đăng nhập và có trạng thái sẵn sàng trong **Quản lý agent** của Kabin. Chạy lệnh bên dưới từ thư mục `E:\Kabin` để build và đăng ký cầu nối cho người dùng Windows hiện tại. Lệnh cần Go đã cài và ghi file vào `%LOCALAPPDATA%\Kabin\browser-host`.

   ```powershell
   .\chrome-extension\setup-host.ps1
   ```

2. Mở `chrome://extensions/`, bật **Developer mode** rồi chọn **Load unpacked**. Chọn thư mục `E:\Kabin\chrome-extension`. Nếu bạn đã nạp bộ khung trước đây, kiểm tra thẻ đang dùng có ID `bhmikabbpaageeioobfhhkolcchmlnnh` sau khi bấm **Reload**. Nếu cần, chọn **Load unpacked** lại.
3. Mở Kabin Desktop, nhập yêu cầu vào ô chat và nhấn Enter. Với website bất kỳ, ghi địa chỉ ngay trong yêu cầu. Với yêu cầu tạo ảnh trực tiếp, Kabin mặc định mở Gemini.
4. Lệnh chỉ mở trang, như **Mở YouTube**, mở website trực tiếp. Lần đầu yêu cầu đọc hoặc thao tác trên một website, Chrome tự mở trang cấp quyền của extension. Bấm **Cho phép truy cập** rồi xác nhận trong Chrome. Nếu Chrome đang ở phía sau, trong Chat chọn **Mở trang cấp quyền** để đưa tab này lên trước. Kabin tiếp tục lượt đang chờ sau khi được cấp quyền. Bạn có thể thu hồi quyền website trong trang chi tiết của tiện ích trong Chrome.

[Hướng dẫn nạp extension cục bộ](https://developer.chrome.com/docs/extensions/get-started/tutorial/hello-world) · [Kết nối ứng dụng Windows qua Native Messaging](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging)

## Kiểm thử trên trang mẫu

Mở `chrome-extension/tests/actions.html` trong Chrome để kiểm tra trực tiếp cách Kabin nhận diện và thao tác với các phần tử. Các bài thử dùng dữ liệu cục bộ và không gọi AI. Trang `tests/cursor.html` cho phép xem từng hiệu ứng con trỏ.

Sau khi cập nhật extension, bấm **Reload** cho Kabin Browser Use trong `chrome://extensions/` và tải lại tab thử nghiệm. Khi Chrome không cấp quyền chụp tab, agent vẫn nhận văn bản, tọa độ và trạng thái của các điều khiển mà Kabin đọc được trên trang.

Từ thư mục gốc dự án, chạy máy chủ thử nghiệm bằng Python 3. Trên Windows có thể dùng lệnh `python` thay cho `python3`.

```sh
python3 -m http.server 8765 --bind 127.0.0.1 --directory chrome-extension
```

Mở [bộ kiểm thử thao tác](http://127.0.0.1:8765/tests/actions.html) và kiểm tra số ca đạt ở đầu trang. Nếu vừa sửa `page.js`, tải lại không dùng bộ nhớ đệm bằng Cmd+Shift+R trên macOS hoặc Ctrl+Shift+R trên Windows.

Mở [trang mẫu](http://127.0.0.1:8765/tests/fixture.html) rồi mở popup **Kabin Browser Use**. Kiểm tra trạng thái **Đã kết nối**, bấm **Đọc trang** và đối chiếu tiêu đề `Kabin Extension Fixture`. Thử **Cấp quyền** để giao việc từ popup hoặc nút prompt trên trang. Để kiểm tra chiều từ ứng dụng sang Chrome, thu hồi quyền rồi gửi yêu cầu sau trong Chat Kabin.

> Mở http://127.0.0.1:8765/tests/fixture.html, nhập Chào Kabin vào ô Nội dung thử, bấm Hiển thị nội dung, rồi tải ảnh kiểm thử PNG.

| Ca kiểm thử | Kết quả mong đợi |
|---|---|
| Kết nối | App đưa Chrome lên trước. Với website mới, tab cấp quyền của extension hiện nút **Cho phép truy cập** trước khi chuyển sang website. |
| Đọc trang | Gửi yêu cầu đọc tiêu đề của trang mẫu. Chat trả lại tiêu đề Kabin đọc được. |
| Theo dõi con trỏ | Viền sáng và con trỏ **Kabin** hiện từ lúc agent bắt đầu làm việc trên website. Con trỏ di chuyển tới nơi agent điền, bấm hoặc cuộn. |
| Điều phối | Kabin điền ô và bấm **Hiển thị nội dung** theo prompt. Trang hiện `Đã nhận Chào Kabin`. |
| Dừng | Dùng nút dừng ở ô chat trong lúc Kabin đang chạy. Con trỏ và viền sáng biến mất. |
| Đổi tab hoặc đóng tab | Trong lúc chạy, đổi sang tab khác trong cửa sổ chính hoặc đóng tab đã chọn. Kabin dừng lượt. |
| Tải ảnh vào Chat | Chrome tải file gốc. Lượt tương ứng có thẻ `fixture-image.png`. Bấm thẻ để xem ảnh. |

Sau khi thử xong, thu hồi quyền của 127.0.0.1 trong popup và dừng máy chủ bằng Ctrl+C. Chrome cấp quyền theo giao thức và tên máy chủ, áp dụng cho mọi cổng trên cùng máy chủ đó.

Sau khi sửa mã JavaScript hoặc manifest, bấm **Reload** trên thẻ extension ở `chrome://extensions/`. Sau khi sửa Go, chạy lại `setup-host-macos.sh` trên macOS hoặc `setup-host.ps1` trên Windows và khởi động lại Kabin Desktop khi không có lượt đang chạy. Nếu không kết nối được, kiểm tra ID extension và đảm bảo bạn chạy script dưới cùng tài khoản đang mở Chrome.

## Thử Gemini

Gửi “Tạo ảnh quán cà phê ở Đà Lạt”. Kabin tự mở tab Gemini, gửi yêu cầu một lần và tìm nút tải ảnh gốc khi có kết quả. Đăng nhập trực tiếp nếu Gemini yêu cầu. Khi Chrome xác nhận ảnh tải từ tab đó, thẻ ảnh xuất hiện dưới đúng lượt.

Bản xem trước được lưu trong Kabin, nên bạn vẫn mở được thẻ khi mở lại Chat. Chrome giữ file gốc trong Downloads. Những giao diện cần đăng nhập hoặc xác minh sẽ cần bạn tiếp quản. [Cách tải ảnh trong Gemini](https://support.google.com/gemini/answer/14286560?co=GENIE.Platform%3DDesktop&hl=en)
