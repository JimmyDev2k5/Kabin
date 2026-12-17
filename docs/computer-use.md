# Computer Use trong Kabin · Bản thử nghiệm

Computer Use mặc định tắt. Windows dùng Ollama trên máy cho câu lệnh tự nhiên, macOS dùng cấu hình Codex đã kiểm định. Cả hai hệ điều hành đều hỗ trợ lệnh mẫu cục bộ. Không chạy đồng thời nhiều bản Kabin.

## AI cục bộ trên Windows

1. Mở Ollama. Kiểm tra `ollama list` có `qwen2.5:3b-instruct-q4_K_M`. Trên máy chưa có model, dùng `ollama pull qwen2.5:3b-instruct-q4_K_M`.
2. Vào **Computer Use → Lập kế hoạch** và bật **Ollama · Qwen 2.5 3B**. Kiểm tra các công tắc ứng dụng trong **Điều khiển**.
3. Trong Chat ngoài dự án, bật Computer Use cho lượt này. Bấm **Thử AI** hoặc nhập `Giúp mình tính 24 nhân 7, rồi mở Paint chọn bút chì, rồi mở thư mục Tải xuống`.
4. Kiểm tra thứ tự, tên ứng dụng, phép tính và nội dung. Bấm **Cho phép một lần** để chạy hoặc **Từ chối** nếu cần sửa. Lần nạp model đầu có thể mất hơn một phút. AI có thể bỏ sót hoặc hiểu sai một bước.

Kabin gửi câu lệnh tới Ollama tại `127.0.0.1:11434`. Phần lập kế hoạch này không gửi ảnh màn hình hoặc nội dung tài liệu đang mở. Lệnh mẫu khớp chính xác vẫn đi theo quy trình cục bộ riêng. Có thể tắt Ollama trong cài đặt mà vẫn dùng các lệnh mẫu.

| Ứng dụng | Thao tác AI hỗ trợ |
|---|---|
| Calculator | Mở cửa sổ mới hoặc tính một phép cộng, trừ, nhân, chia với hai số nguyên không âm, mỗi số tối đa 7 chữ số. Dùng chế độ Standard. |
| Microsoft Word | Bật Word trong phần Điều khiển. Chọn **Word · 100 từ** hoặc nhập `Mở Word và viết 100 từ về một buổi sáng ở Sài Gòn`. Có thể yêu cầu 10–1.000 từ hoặc nhập `Gõ vào Word: Xin chào.` để dùng nội dung có sẵn. Duyệt bản nháp trước khi chạy. Kabin chỉ nhập vào tài liệu trắng mới trong Microsoft Word cài trên máy, kiểm tra số từ và để bạn tự lưu. |
| Paint | Mở cửa sổ mới, chọn bút chì hoặc tẩy. Không vẽ hoặc sửa ảnh đang mở. |
| File Explorer | Mở Downloads, Documents hoặc Pictures theo vị trí Windows cấu hình trên ổ cục bộ. |
| Notepad | Mở, soạn và gõ một dòng trên trang trắng hoặc đếm từ trong tài liệu đang mở. |

Mỗi kế hoạch có tối đa 8 bước chạy lần lượt. Các thao tác Chrome vẫn sử dụng luồng Browser Use và các lệnh Chrome đã hỗ trợ. Viền và con trỏ chỉ báo hoạt động. Khi cửa sổ đích ở phía trước, con trỏ ảo trỏ tới các nút Calculator và Paint mà Windows cung cấp vị trí.

## Thiết lập trong Kabin

1. Chọn **Computer Use** ở cuối thanh bên, sau đó bấm **Thiết lập tự động**. Kabin bật tính năng, chọn Codex cho các lượt cần AI nếu có cấu hình tương thích và mở mục quyền còn thiếu trên Mac.
2. Trong **Quyền hệ thống**, cấp từng quyền còn thiếu. Khi quay lại, Kabin tự cập nhật trạng thái. Trên Windows, kiểm tra phiên làm việc đã mở khóa.
3. Trong **Điều khiển**, bật hoặc tắt từng ứng dụng. Kabin lưu lựa chọn khi tắt Computer Use. Thu hồi quyền của ứng dụng sẽ yêu cầu dừng tác vụ Computer Use đang dùng ứng dụng đó. Các xác nhận cho thao tác nhạy cảm vẫn giữ nguyên.
4. Để dùng Chrome, chọn **Google Chrome → Cài đặt** rồi làm theo hướng dẫn trong Kabin. Nếu thấy **Đã kết nối**, bạn có thể bỏ qua bước này.
5. Bấm **Quay lại Kabin**, mở Chat ngoài dự án và kiểm tra nút **Computer Use** đang sáng trước khi gửi lệnh.

## Lệnh nhanh và chuỗi lệnh

Khi bật Computer Use cho lượt hiện tại và ô chat còn trống, bấm **Gõ văn bản**, **Đếm từ**, **Lưu ghi chú** hoặc **Chuỗi lệnh** để điền mẫu. Bạn có thể sửa nội dung trước khi gửi. Trên Windows, thử `Mo Notepad`, `Nhập vào Notepad: Xin chào` hoặc `Mở Notepad rồi gõ: Xin chào`. Trên Mac, thay Notepad bằng TextEdit.

Để làm nhiều việc, đặt `Chuỗi lệnh:` ở dòng đầu và viết 2–8 lệnh, mỗi dòng một lệnh. Dùng Shift + Enter để xuống dòng.

```text
Chuỗi lệnh:
Gõ vào Notepad: Xin chào Việt Nam
Đếm từ tài liệu đang mở trong Notepad
Lưu ghichu.txt từ tài liệu đang mở trong Notepad
```

Kabin kiểm tra cú pháp và quyền ứng dụng trước khi chạy. Các lệnh dùng chung một phiên và chạy lần lượt. Nếu có lỗi, Kabin dừng và giữ lại kết quả đã hoàn thành. Kiểm tra kết quả trước khi chạy lại để tránh lặp thao tác. Lệnh ghi đè và điền ô tìm kiếm vẫn cần xác nhận riêng. Chuỗi không hỗ trợ lệnh cần AI, báo cáo hoặc lệnh thử.

Trên Windows, viền lam tím mảnh đánh dấu màn hình đang hoạt động. Con trỏ ảo ẩn nhãn trong lúc di chuyển và hiện thao tác tại đích. Khi ứng dụng không cung cấp tọa độ, con trỏ nằm cạnh thanh điều khiển. Viền và con trỏ ẩn khi bạn tiếp quản. Chuột hệ thống vẫn do bạn điều khiển.

## Nhập vào ứng dụng thật

1. Bật **Computer Use** trong Chat ngoài dự án. Bật lại cho từng yêu cầu có thao tác nhập.
2. Trên Mac, vào **Cài đặt hệ thống → Quyền riêng tư & Bảo mật**. Bật [Trợ năng](https://support.apple.com/guide/mac-help/allow-accessibility-apps-to-access-your-mac-mh43185/mac) để Kabin đọc và thao tác với giao diện. Bật [Giám sát đầu vào](https://support.apple.com/guide/mac-help/control-access-to-input-monitoring-on-mac-mchl4cedafb6/mac) để phát hiện khi bạn tiếp quản. Trong **Computer Use → Quyền hệ thống** có nút mở từng mục còn thiếu. Nếu thiếu Kabin trong danh sách, dùng **+** và chọn đúng `kabin.app` đang dùng. Thoát hẳn bằng ⌘Q rồi mở lại. Bản ký cục bộ có thể cần cấp lại sau khi build. Không cần bật ghi màn hình, toàn quyền ổ đĩa hoặc cấp quyền cho Terminal.
3. Trên Windows, chạy Kabin và Notepad ở cùng mức quyền trong phiên desktop đang mở khóa. Dùng trang mới trống trong Notepad. Nếu không nhận ra vùng soạn thảo hoặc tiêu đề trang mới, Kabin tạm dừng. Không chạy bằng quyền quản trị để vượt qua lỗi.
4. Thử `Gõ vào TextEdit: Xin chào Việt Nam 🎉` trên Mac hoặc `Gõ vào Notepad: Xin chào Việt Nam 🎉` trên Windows. Lệnh này chạy cục bộ. Chỉ nhập một dòng, tối đa 256 ký tự in được. Không dùng mật khẩu hoặc mã xác thực. Yêu cầu có thể xuất hiện trong lịch sử Chat.
5. Nếu thanh nổi yêu cầu mở trang trắng, tạo tài liệu mới bằng ⌘N hoặc Ctrl+N, đặt con trỏ vào đó và bấm **Tiếp tục** trên thanh nổi. Nếu TextEdit mở hộp thoại chọn tệp, chọn **Tài liệu mới**. Sau khi đã bắt đầu nhập, Kabin chỉ tiếp tục trên cùng vùng nhập với nội dung và vị trí con trỏ khớp lần kiểm tra gần nhất. Sau khi dừng, kiểm tra phần đã nhập trước khi giao lại việc.

Kabin dùng từng đoạn tối đa bốn ký tự, đối chiếu nội dung trước và sau mỗi lần nhập. Kabin không dùng clipboard, nhấn Enter hoặc tự lưu tài liệu. Hệ điều hành và ứng dụng có thể tự khôi phục bản nháp. Nếu bị ngắt khi chưa xác minh được thao tác vừa phát, Kabin khóa điều khiển tự động để tránh nhập trùng.

**TextEdit** dùng Accessibility. Kabin thử dùng trang trắng chưa có tệp. Với cửa sổ tài liệu thông thường, nếu chưa chọn được trang trắng, Kabin có thể bấm **File → New** hoặc **Tệp → Mới** qua menu đã xác minh. Khi xác định được đúng vùng nhập tại điểm đích, Kabin di chuyển con trỏ chuột đến đó. Vị trí chèn và văn bản được đặt trực tiếp trên phần tử AX. Kabin không bấm vào tọa độ tùy ý.

**Notepad** dùng thông điệp đồng bộ [EM_REPLACESEL](https://learn.microsoft.com/en-us/windows/win32/controls/em-replacesel) đến vùng Edit hoặc RichEditD2DPT đã kiểm tra tiến trình, cửa sổ, tiêu điểm và vùng chọn. Chỉ nhận một số tiêu đề trang trắng tiếng Anh và tiếng Việt. Bản Windows chưa điều khiển con trỏ chuột hệ thống.

## Lập kế hoạch qua ACP trên Mac

Đăng nhập Codex và bật **Tự chọn Codex qua ACP** trong **Computer Use**. Kabin dùng `gpt-6.2-sol` ở mức `medium` cho các lượt Computer Use cần AI và giữ nguyên lựa chọn model trong Chat thường. Nếu tắt tùy chọn này, bạn có thể tự chọn đúng cấu hình Codex trong Chat. Lệnh cục bộ vẫn chạy trên máy. Yêu cầu AI dùng hạn mức tài khoản Codex hiện có.

| Ví dụ | Phạm vi thao tác |
|---|---|
| `Soạn lời chào nhóm QA rồi gõ vào TextEdit` | Agent soạn một dòng. Kabin mở TextEdit, chọn trang trắng, nhập và kiểm tra. |
| `Tóm tắt vùng chọn https://example.org/ rồi gõ vào TextEdit` | Agent nhận phần được chọn trong tab Chrome đã cấp quyền. Kabin nhập bản tóm tắt vào TextEdit. |
| `Tóm tắt vùng chọn TextEdit` | Đọc phần văn bản đang được chọn trong cửa sổ TextEdit có tiêu điểm. Trả tóm tắt về Chat. |
| `Tóm tắt tài liệu đang mở trong TextEdit` | Cho phép đọc toàn bộ nội dung vùng soạn thảo đang nhận tiêu điểm. Giới hạn 4096 đơn vị UTF-16. Không tự chuyển từ vùng chọn sang cả tài liệu. |
| `Tóm tắt vùng chọn https://example.org/ rồi lưu tin.txt và mở TextEdit` | Đọc vùng chọn trên tab được cấp quyền, soạn văn bản, kiểm tra tệp mới và mở trong TextEdit. |
| `Gõ bản nháp chào nhóm QA, lưu chao.txt và mở TextEdit` | Gõ từng ký tự trong vùng nhập riêng của Kabin, kiểm tra rồi lưu và mở tệp. Bản nháp giới hạn 256 ký tự in được trên một dòng. |
| `Soạn từ khóa cho du lịch Hà Nội và điền ô tìm kiếm https://example.org/` | Thay địa chỉ bằng trang HTTPS đang mở có một ô tìm kiếm phù hợp. Xem nội dung và xác nhận trước khi nhập. |

**Dữ liệu gửi đi.** Agent nhận yêu cầu, các bước đã kiểm tra và văn bản được chỉ định khi cần soạn nội dung. Không gửi ảnh màn hình, lịch sử Chat hay cây giao diện đầy đủ. Không dùng với dữ liệu bí mật. Bộ lọc thông tin nhạy cảm không thể nhận biết mọi trường hợp. Nội dung đã gửi đến nhà cung cấp không thể thu hồi bằng nút Dừng.

**Phạm vi bộ cách ly.** Bản thử ghim macOS 26.7.1 ARM64, Codex CLI `0.178.0-alpha.5` trong ứng dụng ChatGPT và SHA-256 `3b5d27fa797887349bf144e55dfcd1529edb0aee72f073d0f0ec1afacc7a8b56`. Mỗi quyết định đi qua bộ chuyển đổi ACP riêng của Kabin và một phiên Codex app-server tạm thời. Nếu thay phiên bản, thay cấu hình hoặc mất quyền, Kabin dừng trước khi cấp thêm dữ liệu. Luồng Coding vẫn dùng bộ chuyển đổi cũ.

Tiến trình Codex dùng hồ sơ giới hạn của macOS, được đọc tệp đăng nhập và cấu hình của chính Codex, mở mã cài đặt hiện có ở chế độ đọc ghi và ghi trong thư mục tạm. Mạng HTTPS cổng 443 vẫn khả dụng cho CLI. Đây không phải danh sách giới hạn theo tên miền. Kabin kiểm tra chế độ chỉ đọc, phiên tạm, nhà cung cấp, model, mức suy luận, công cụ, plugin, MCP và thư mục trước khi gửi yêu cầu. Từ chối sự kiện công cụ, yêu cầu quyền và thông báo lạ. Chỉ Kabin được thực thi bước mà bộ kiểm tra cục bộ chấp nhận.

**Windows.** Đã có đường khởi chạy [AppContainer](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation) với một tiến trình và ba kênh nhập xuất. Chưa kiểm chứng trên Windows thật và chưa có phiên đăng nhập trong vùng cách ly. Bản Windows khóa ACP với dữ liệu thật. Bài `ACP demo` của bản Trial cũ chỉ dùng dữ liệu mẫu với Antigravity. Bản Preview không chạy bài đó.

## Dùng thử

1. Mở Chat ngoài dự án. Trong menu công cụ cạnh ô nhập, bật **Computer Use**. Nút Computer Use sáng cho biết lượt tiếp theo sẽ vào chế độ này. Bấm lại nút ở ô nhập để chọn lại chế độ cho từng lượt. Tắt trong menu công cụ để ngừng cả nhận diện tự động.
2. Trên macOS, cấp quyền Trợ năng và Giám sát đầu vào cho đúng bản Kabin trong Cài đặt hệ thống, rồi mở lại. Trên Windows 11 x64, dùng phiên desktop thường và Notepad chạy cùng quyền.
3. Chọn văn bản thường trong trình soạn thảo hoặc trang Chrome được cấp quyền nếu cần. Gửi một lệnh trong bảng. Nếu cần chọn lại, chuyển cửa sổ, chọn văn bản rồi bấm **Tiếp tục** trên thanh nổi.
4. Khi đang chạy, Kabin thu nhỏ cửa sổ Chat. Di chuyển chuột hoặc dùng bàn phím sẽ yêu cầu tạm dừng. Một thao tác đã phát đi có thể kết thúc sau đó. Bấm **Dừng** để kết thúc lượt. Xem lại kết quả trong Chat trước khi giao lại việc.

| Lệnh mẫu | Kết quả dự kiến |
|---|---|
| `Gõ thử: Xin chào Việt Nam` | Bấm và gõ vào cửa sổ riêng của Kabin, tối đa 256 ký tự in được trên một dòng. Cửa sổ tự đóng sau khi kiểm tra. |
| `Mở TextEdit` | Mở trình soạn thảo macOS. Trên Windows nhập `Mở Notepad`. |
| `Lưu ghichu.txt: Chào cả nhóm` | Tạo tệp mới trong thư mục `Kabin Notes` ở thư mục chính của người dùng, đọc lại để kiểm tra rồi mở trong trình soạn thảo. Chọn chế độ Computer Use cho lượt này. |
| `Ghi đè ghichu.txt: Bản đã sửa` | Hiện đường dẫn cùng nội dung mới trong Chat. Chỉ ghi sau khi xác nhận một lần và kiểm tra lại tệp. Chỉ thử trên dữ liệu mẫu. |
| `Đếm từ tài liệu đang mở trong TextEdit` | Đếm từ cục bộ cho văn bản đang mở. Dùng Notepad trên Windows. Chọn Computer Use cho lượt này. |
| `Điền ô tìm kiếm https://example.org/ với Việt Nam` | Thay địa chỉ bằng URL chính xác, không kèm truy vấn hoặc đoạn neo. Kabin xác minh một ô HTML `input[type=search]` trống, đang hiện và có thể tương tác. Sau khi xác nhận, Kabin bấm và điền qua DOM, không nhấn Enter. Trang có thể tự gửi nội dung ngay khi nhập. |
| `Đếm từ vùng chọn TextEdit` | Đếm từ và ký tự của phần văn bản đã chọn. Dùng tên Notepad trên Windows. |
| `Lưu tin.txt từ vùng chọn https://example.org/` | Lưu phần được chọn trên tab hiện tại rồi mở tệp trong trình soạn thảo. Thay URL bằng địa chỉ chính xác, không có chuỗi truy vấn hay đoạn neo. |

## Chrome

Khi chọn **Cài đặt** trong **Computer Use → Google Chrome**, Kabin đăng ký cầu nối cho người dùng hiện tại và chuẩn bị thư mục tiện ích. Trong `chrome://extensions`, bật **Developer mode**, bấm **Load unpacked** và chọn đúng thư mục Kabin vừa mở. Nút **Sao chép đường dẫn** giúp tìm thư mục đó. Đợi trạng thái đổi thành **Đã kết nối** rồi cấp quyền cho từng website trong popup. Công tắc Chrome trên trang này chỉ áp dụng cho Computer Use. Chế độ Browser Use độc lập vẫn có cài đặt riêng.

Dùng cùng một bản desktop, Native Host v2 và extension **0.10.0**. Xem [cách cập nhật](../chrome-extension/README.md). Chrome phải mở sẵn. Chọn đúng tab, cấp quyền cho trang qua popup và lưu công việc trước khi nạp lại tiện ích. Cầu nối mới từ chối yêu cầu trực tiếp từ bảng điều khiển cũ. Phiên bản cũ có thể tự thao tác cục bộ, nên tắt nó ở các hồ sơ khác khi chuyển bản.

Nếu mất kết nối trong một thao tác chưa được xác nhận, Kabin có thể khóa cả Browser Use để tránh chạy trùng. Không xóa tệp khóa, cơ sở dữ liệu hoặc khóa phục hồi để bỏ qua kiểm tra. Việc cài lại ứng dụng hay xóa hội thoại không chứng minh thao tác đã dừng. Khi khóa hệ điều hành không khả dụng, một lượt bị gián đoạn có thể không tự phục hồi sau khi khởi động lại.

## Mẫu báo cáo QA trên máy cục bộ

Dùng trang thử nghiệm trong phần kiểm tra kỹ thuật. Thay cổng 43210 bằng cổng của lần chạy hiện tại và cấp quyền cho đúng trang. Bật Computer Use cho lượt này.

* `Báo cáo QA http://127.0.0.1:43210/ lưu qa.txt` đọc ba mục mẫu trong DOM, tạo tệp mới, kiểm tra lại nội dung và điền nháp trên đúng tài liệu Chrome. Chat hiển thị nhóm, địa chỉ và nội dung trước khi gửi thử. Trang chỉ báo một lần gửi đến máy cục bộ bằng mã thử. Nội dung tin nhắn không được chuyển đến dịch vụ bên ngoài.
* `Tra mã QA http://127.0.0.1:43210/ lưu ma.txt` kiểm tra vùng chọn `KB-01 KB-02 KB-03` trong TextEdit hoặc Notepad. Chuyển sang trang thử khi thanh nổi yêu cầu, bấm **Tiếp tục** để kiểm tra ba mục và lưu tệp mới.
* Cả hai lệnh chỉ hỗ trợ dữ liệu mẫu cố định. Nếu đã có tệp, dùng tên khác. Tải lại trang trước mỗi lượt mới. Khi kết quả gửi chưa rõ, kiểm tra bộ đếm máy chủ trước khi giao lại việc.

## Phạm vi đã thử

* Đã thử Codex trong môi trường giới hạn trên macOS arm64 với văn bản mẫu và vùng nhập AppKit ẩn, gồm đọc lại từng đoạn qua AX. Bài thử tiến trình độc lập bị chặn khi mở tệp mẫu ngoài phạm vi, ghi ra ngoài, tạo tiến trình con và kết nối tới máy chủ thử cục bộ. Bài thử Codex trả về BLOCKED khi được yêu cầu tạo tệp. Không thấy chuỗi đánh dấu trong các tệp đã quét tại thư mục tạm của phiên đó. Chưa kiểm tra toàn bộ đường ghi của hệ điều hành hoặc sự cố mất điện. Đã thử sự kiện nhấn và nhả với tiếng Việt, emoji, kiểm tra sai nội dung và thu hồi trước khi gửi. Chrome headless chạy DOM thật với kênh nhắn tin extension giả lập. Bài thử Go dùng thiết bị giả để kiểm tra tiếp quản, khôi phục và mất phản hồi. Chưa chạy toàn bộ luồng trong ứng dụng đã cấp quyền với extension đã đăng ký.
* Gói macOS dùng chữ ký cục bộ. Windows x64 được biên dịch chéo từ Mac và chưa chạy trên Windows. macOS chuyển CGEvent trong tiến trình tới vùng nhận riêng. Windows dùng thông điệp Win32 đồng bộ nhắm vào cửa sổ riêng. Hai bản không phát thao tác chuột và phím toàn hệ thống.
* macOS dùng Accessibility để đọc vùng chọn. Trên Windows, lớp native dùng [UI Automation để lấy phần tử đang nhận tiêu điểm](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationclient/nf-uiautomationclient-iuiautomation-getfocusedelement) và [đọc vùng chọn](https://learn.microsoft.com/en-us/windows/win32/api/uiautomationclient/nf-uiautomationclient-iuiautomationtextpattern-getselection). Bộ theo dõi dùng hook và [GetLastInputInfo](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getlastinputinfo).
* Computer Use không chụp ảnh, không gửi ảnh cho agent và không yêu cầu API key. Browser Use độc lập có quy tắc ảnh riêng. Yêu cầu, kết quả và tệp văn bản do người dùng yêu cầu có thể được lưu trên máy.
* Điều khiển tổng quát bằng chuột và bàn phím, thay văn bản trong tài liệu đã có nội dung, gửi tin nhắn, thanh toán, xóa tệp và tạo chuỗi hành động tự do bằng AI chưa được hỗ trợ. Không dùng bản thử với thông tin bí mật hoặc dữ liệu quan trọng.

## Kết quả theo chặng

| Chặng | Đã kiểm tra | Còn thiếu |
|---|---|---|
| P0 | Bộ cách ly macOS, ACP, dữ liệu giả, điều kiện từ chối | Kiểm định riêng trên Windows, tín hiệu thu hồi từ thiết bị thật |
| P1 | Kiểm thử quyền điều khiển độc quyền, dấu vết dang dở, chống phát lại | Khôi phục sau khởi động lại, khóa hệ điều hành và thử nghiệm ngủ trên cả hai máy |
| P2 | Nhận sự kiện AppKit ẩn, đặt vùng chọn và chèn văn bản qua AX trong cùng tiến trình, kiểm tra tiếp quản giữa các đoạn nhập | Thử ứng dụng ngoài với quyền thật, nhiều màn hình, cuộn và kéo thả |
| P3 | Chrome chạy DOM thực trong hồ sơ tạm, mô phỏng kết nối, kiểm tra ô đích, xác nhận và chống gửi trùng | Native Host và extension đã đăng ký trong phiên người dùng |
| P4 | Codex thật với vùng chọn giả, tệp tạm, vùng nhập ẩn và lệnh nhập vào trình soạn thảo mô phỏng | Windows, các cấu hình khác và chứng minh không lưu ảnh |
| P5 | Bản dựng Mac và biên dịch chéo Windows, kiểm thử tự động | Nghiệm thu trực tiếp đủ hai hệ và phát hành chính thức |

## Kiểm tra kỹ thuật

Dùng `--computer-use-permissions` để in trạng thái quyền của tiến trình mà không khởi chạy Chat. Trên Mac, chạy ứng dụng qua Launch Services để kiểm tra đúng bản đã cấp quyền. Bài `TestScopedCodexAXEditor` đã chạy với Codex thật, vùng chọn Chrome giả lập và ô soạn thảo AppKit ẩn. Bài `TestAppKitEditor` dùng cửa sổ ẩn của chính tiến trình thử và gọi AX trực tiếp. Trên Windows, `go test ./internal/computeruse/native -run TestWindowsEditorMessages` dùng một ô Edit ẩn. Các bài này không kiểm tra phiên TextEdit hoặc Notepad bên ngoài tiến trình.

Dùng `KABIN_TEST_CODEX_PLANNER=1 go test -tags kabin_probe ./internal/acp ./internal/computeruse -run 'Test(IsolatedCodex|CodexConfinementTrial|ScopedCodex)' -count=1 -v` trên Mac đã đăng nhập để chạy các bài thử giới hạn công cụ, đọc vùng chọn giả, tạo tệp mẫu và thử đầu vào AppKit ẩn. Trên Windows, `go test ./internal/winproc -run '^TestPlannerWindowsBoundary$' -count=1 -v` kiểm tra AppContainer trong thư mục dùng một lần. Kết quả này không tự bật tính năng cho dữ liệu thật.

Từ thư mục gốc, chạy `go test -race ./...`, `go vet ./...` và `node --test chrome-extension/tests/computer-*.test.mjs`. Đặt `KABIN_TEST_CHROME` thành đường dẫn đến tệp thực thi Chrome để chạy bài DOM trong hồ sơ tạm. Trong `frontend`, chạy `npm test` và `npm run build`. Bản có tag `kabin_probe` và đối số `--computer-use-probe` chỉ dùng để kiểm tra thanh nổi cùng tín hiệu tiếp quản. Bản phát hành bỏ qua đối số này.

Chạy `KABIN_ACP_SYNTHETIC=1 go test -tags kabin_acp_trial ./internal/computeruse -run '^TestSyntheticTrial' -count=1 -v` để thử lệnh Chat trên thiết bị giả. Trên macOS, chạy `KABIN_ACP_SYNTHETIC=1 go test -tags kabin_probe ./internal/computeruse -run '^TestACPAppKitDraft$' -count=1 -v` để nối ACP với vùng nhập AppKit ẩn. Cả hai dùng tài khoản Antigravity hiện có. Tag `kabin_acp_trial` được đóng gói riêng và chỉ bật lệnh mẫu. Bản Preview dùng bản dựng mặc định.

Đặt biến môi trường `KABIN_COMPUTER_FIXTURE=1` riêng cho tiến trình thử rồi chạy `go test ./internal/browseruse -run '^TestComputerUseReceiver$' -count=1 -timeout=30m -v`. Mở địa chỉ loopback in ra trong terminal. Giữ tiến trình này hoạt động khi khởi động lại Kabin. Trang chỉ gửi dữ liệu giả đến máy cục bộ. Các lệnh POST `/counts`, `/hold`, `/release`, `/reset` và `/stop` dùng Bearer token in trong terminal. Kiểm tra riêng số lần gửi và số lần chấp nhận để phát hiện gửi lại. Không đưa token vào Chat.
