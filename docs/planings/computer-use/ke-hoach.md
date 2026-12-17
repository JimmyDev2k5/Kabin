# Kế hoạch tích hợp Computer Use vào Kabin

**JimmyDev2k5 · 17/12/2026 · Bản đề xuất để duyệt**
Đối chiếu với nhánh `feat/macos-support` tại `1840224`. [Phạm vi đã thống nhất](scope.md) · [Phản biện EGM](concepts_brief.md) · [Kiểm thử và điều kiện phát hành](kiem-thu.md)

## 1. Quyết định quan trọng nhất

**Một yêu cầu trong Chat tạo một lượt làm việc. Tại mỗi thời điểm, chỉ một bên được thao tác, hoặc ứng dụng desktop, hoặc Chrome. Người dùng luôn có quyền tiếp quản.** Nếu Kabin chưa biết cú bấm trước đã có tác dụng chưa, Kabin kiểm tra kết quả trước khi làm tiếp. Không tự bấm lại.

Điểm khó nhất là lúc người dùng di chuột trong khi Chrome sắp bấm Gửi. Đổi biểu tượng trên thanh nổi sang “Tạm dừng” không ngăn được một lệnh đã đến extension. Vì vậy, thử nghiệm đầu tiên phải chứng minh được việc ngắt lệnh ở cả hai đầu, trước khi mở rộng danh sách ứng dụng.

### Phạm vi đã chốt

- Dùng trên macOS và Windows trong phiên desktop mà người dùng đang nhìn thấy. Nhận lệnh trong Chat, mở và điều khiển nhiều ứng dụng, chuyển qua lại với Browser Use rồi trả kết quả vào đúng cuộc trò chuyện.
- Agent hiện có qua ACP đảm nhận việc lập kế hoạch. Không thêm API key, model, dịch vụ nhận diện ảnh hay máy chủ bên ngoài.
- Ưu tiên dữ liệu Accessibility và DOM. Chỉ gửi ảnh khi thiếu thông tin, không lưu ảnh quan sát trên máy.
- **Phương án C đã chốt.** Kabin tự làm việc thông thường. Gửi tin nhắn, xóa tệp và ghi đè dữ liệu cần xác nhận một lần cho từng hành động. Người dùng tự thanh toán, chuyển tiền, nhập OTP và cấp quyền hệ thống. Xem [quy tắc chi tiết](#6-ranh-giới-tự-chủ).
- Di chuột hoặc nhấn phím sẽ tạm dừng. Chỉ người dùng mới có thể cho chạy tiếp.
- Thanh nổi kiểu Dynamic Island hiển thị tiến độ, Tạm dừng, Tiếp tục và Dừng. Con trỏ và viền sáng dùng cùng ngôn ngữ hình ảnh với Browser Use.

### Đề xuất cho bản đầu, còn chờ duyệt

Bắt đầu với **một màn hình hoạt động tại một thời điểm**, một agent lập kế hoạch và một phiên điều khiển. Kiểm tra cả máy nhiều màn hình. Nếu không xác định được màn hình đích sau khi đổi tỉ lệ hoặc di chuyển cửa sổ, tạm dừng. Ưu tiên ứng dụng thông thường chạy với quyền của người dùng. Chưa cam kết mọi phiên bản Office, canvas đồ họa, ứng dụng chạy quyền quản trị, desktop từ xa, chạy nền trong máy ảo, ghi hình hay học thao tác mẫu. Không sửa luồng Coding, 3D Office hoặc STT cho bản đầu.

## 2. Công việc dùng để nghiệm thu

**Yêu cầu mẫu** — “Vào trang báo cáo, lấy ba mục còn tồn đọng, lưu thành tệp tiếng Việt trên máy rồi quay lại trang đó soạn tin nhắn cho nhóm QA. Hỏi mình trước khi gửi.”

| Mốc | Kabin làm gì | Bằng chứng để chuyển bước |
|---|---|---|
| 1. Đọc trên Chrome | Mở đúng trang đã được cấp quyền. Đọc ba dòng qua DOM, chỉ lấy mã và tiêu đề cần thiết. | Đủ ba mã riêng biệt. Nếu trang báo lỗi thì không tự điền dữ liệu. |
| 2. Chuyển sang desktop | Chrome ngừng nhận lệnh thay đổi trang. Mở TextEdit trên Mac ở chế độ văn bản thuần hoặc Notepad trên Windows. Tạo tài liệu mới. | Đúng tiến trình, cửa sổ và vùng soạn thảo trống. |
| 3. Lưu | Gõ nội dung có dấu, mở hộp thoại Lưu, chọn thư mục thử nghiệm và tên mới. | Đọc lại tệp hoặc mở lại để kiểm tra đủ ba mã, dấu tiếng Việt và tên tệp. Nếu trùng tên, giữ bản gốc. |
| 4. Trở lại Chrome | Khôi phục đúng tab và trang, đọc lại người nhận, soạn bản nháp chỉ với dữ liệu đã yêu cầu. | Xác minh nhóm QA và nội dung nháp. Nếu người dùng đã gửi trong lúc tạm dừng, không gửi lần nữa. |
| 5. Duyệt và trả kết quả | Hiện đích, nội dung và nút cho phép một lần. Chỉ thử gửi trên trang mẫu. | Có mã xác nhận từ trang, hoặc báo rõ “Đã lưu tệp, chưa gửi” hay “Chưa xác minh được việc gửi”. |

Chạy luồng trên với dữ liệu giả, không cần Office hay tài khoản thật. Bài thử thứ hai đi chiều ngược lại, đọc ba mã do người dùng chọn trong tệp, tìm từng mã trên trang thử nghiệm rồi ghi kết quả vào tệp mới. Hai bài này kiểm tra việc chuyển quyền theo cả hai chiều. Mở rộng tải CSV, Excel và PowerPoint sau khi có kiểm thử riêng cho định dạng và phiên bản ứng dụng.

## 3. Trải nghiệm từ Chat đến thanh nổi

1. **Giao việc.** Dùng chính ô Chat và micro hiện có. Bổ sung lựa chọn Computer Use cạnh Browser Use để người dùng chỉ định rõ. Ở chế độ tự nhận diện, chỉ chọn desktop khi câu lệnh yêu cầu thao tác thực sự và tính năng đã được bật. “Chỉ mình cách mở Excel” vẫn là Chat. “Mở Excel và nhập số liệu từ trang này” đi qua Computer Use. Khi mơ hồ giữ trong Chat để làm rõ. Nội dung website hoặc tệp không thể tự bật chế độ này.
2. **Lần đầu.** Nêu tên agent, loại dữ liệu có thể được gửi, cách dừng và quyền còn thiếu. Kiểm tra quyền đọc UI và khả năng phát hiện tiếp quản trước. Chỉ xin quyền chụp khi cần ảnh. Không yêu cầu lại quyền đã có và không tự bấm hộp thoại bảo mật. Nếu thiếu quyền, Chat chỉ rõ thao tác người dùng cần làm và có nút kiểm tra lại.
3. **Bắt đầu.** Dựng thanh nổi và xác nhận nút Dừng hoạt động trước khi ẩn cửa sổ chính. Chờ thao tác nhả phím hoặc chuột dùng để khởi chạy kết thúc, không bỏ qua chuyển động tiếp theo. Nếu thanh nổi lỗi, giữ Chat hiện và không phát lệnh.
4. **Đang chạy.** Thanh gọn hiển thị ứng dụng, bước và điều khiển. Ví dụ “TextEdit · Đang lưu 3 mục · Tạm dừng · Dừng”. Mở rộng để xem các mốc đã kiểm chứng. Chỉ hiện số bước khi biết tổng số, không tạo phần trăm giả. Viền sáng bám cửa sổ đích. Khi thao tác bằng Accessibility, con trỏ minh họa vị trí phần tử, không kéo chuột thật chỉ để diễn hoạt.
5. **Người dùng tiếp quản.** Dừng hiệu ứng, hiển thị “Bạn đang điều khiển · Tiếp tục · Dừng”. Không quan sát nội dung mới, chụp ảnh hay giành lại tiêu điểm khi đang tạm dừng. Chỉ giữ thông tin cần để nhận điều khiển của người dùng. Sau Tiếp tục, kiểm tra lại cửa sổ, nội dung và các bước đã xong.
6. **Cần người dùng quyết định.** Thanh nổi hiển thị một trong hai trạng thái riêng. Khi **Chờ xác nhận**, thẻ của Kabin hiển thị nội dung và đích, ví dụ “Gửi 3 mục cho nhóm QA trên trang báo cáo?” kèm các nút Cho phép một lần, Từ chối và Dừng. Khi **Bạn tự thao tác**, ví dụ lúc chuyển tiền, thẻ chỉ hướng dẫn người dùng xử lý trực tiếp trong ứng dụng và có hai nút Tiếp tục, Dừng. Không có nút cho phép AI làm thay.
7. **Kết thúc.** Tắt hiệu ứng, trả cửa sổ về đúng cuộc trò chuyện và vị trí cũ. Nếu người dùng đã chuyển sang việc khác, hiện thông báo kèm nút Mở Chat thay vì giành tiêu điểm. Chat ghi việc đã làm, đường dẫn kết quả được phép, phần chưa xong và lý do. Không đính kèm ảnh quan sát. Nếu Chat đã chuyển hội thoại, không chèn kết quả vào hội thoại mới.

**Tương tác thanh nổi.** Thanh điều khiển nhận click, lớp viền và con trỏ cho click xuyên qua. Đặt trên màn hình đang làm việc, tránh tai thỏ, thanh menu, taskbar và mục tiêu sắp bấm. Cả Chat lẫn thanh nổi đọc cùng một trạng thái. Chỉ hiện Tạm dừng hoặc Tiếp tục ở thời điểm thích hợp, Dừng luôn hiện. Khi con trỏ đi đến thanh trong lúc đang chạy, việc tự tạm dừng không được đổi nút Tạm dừng thành Tiếp tục ngay dưới tay người dùng. Cố định vị trí Dừng, yêu cầu thao tác mới có chủ ý để tiếp tục. Hỗ trợ bàn phím, nhãn đọc màn hình, tiếng Việt/Anh, giảm chuyển động và tắt hiệu ứng như tùy chọn Chrome.

## 4. Nơi tích hợp vào Kabin

Các đường dẫn dưới đây trỏ tới mã hiện tại. Tất cả thay đổi trong cột cuối đều là đề xuất.

| Điểm tích hợp | Hiện trạng | Thay đổi dự kiến |
|---|---|---|
| [App.tsx](../../../frontend/src/App.tsx#L489) và [PromptComposer](../../../frontend/src/components/PromptComposer.tsx#L223) | Thử chuyển yêu cầu sang Browser Use trước Chat. Một số preset Coding bật tự duyệt Browser Use. | Phân loại một lần phía Go trước khi Chrome nhận lệnh hỗn hợp. Liên kết trạng thái bằng mã lượt và hội thoại. Không kế thừa quyền tự duyệt của Coding. |
| [app.go](../../../app.go#L54) và [lịch sử Chat](../../../app.go#L341) | Khởi động và đóng Browser Use riêng. Lịch sử kiểm tra chủ sở hữu của lượt còn chạy. | Thêm dịch vụ Computer Use độc lập với Git và worktree. Khởi động theo nhu cầu, kiểm tra quyền sở hữu lượt, ngắt cả hai phía trước khi đóng kho dữ liệu. |
| [main.go](../../../main.go#L16) | Một cửa sổ chính tối thiểu 720 × 540. | Thử thanh nổi native riêng cùng tiến trình, giữ cửa sổ chính cho Chat. Đánh giá khả năng phục hồi khi WebView treo. |
| [ACP client](../../../internal/acp/client.go#L242) và [phiên tạm](../../../internal/acp/temporary_session.go#L12) | Đọc khả năng nhận ảnh lúc kết nối. Phiên tạm có thư mục làm việc và tiến trình riêng. | Dùng lại cách kết nối, kiểm tra giới hạn công cụ và ghi dữ liệu của từng CLI. Không coi thư mục tạm là cơ chế cô lập hay bằng chứng ảnh không ghi đĩa. |
| [Browser Use](../../../internal/browseruse/desktop.go#L200) và [bridge](../../../internal/browseruse/bridge.go#L113) | Khởi chạy độc lập tạo lượt Chat, chọn agent, giới hạn 15 phút. | Tách các thao tác tab để dùng lại trong lượt cha. Không gọi lại Start cho từng lần chuyển desktop sang Chrome. |
| [Chrome bridge](../../../chrome-extension/desktop-bridge.js#L281) và [page.js](../../../chrome-extension/page.js#L774) | Có đọc trang, xem trước, thực thi và dọn dẹp. | Bổ sung kiểm tra phiên bản, vô hiệu hóa lệnh cũ, xác nhận đã ngừng, kiểm tra lại sát lúc gây tác động. Chỉ một lớp hiệu ứng được vẽ. |
| [Lưu Chat](../../../internal/store/browser_images.go#L18) và [schema](../../../internal/store/schema.sql) | Ghi lượt, phiên agent, cập nhật Chat và ảnh của trình duyệt. | Một lượt cha ghi kết quả đúng một lần. Dùng trạng thái kho hiện có khi đủ, tách chi tiết tiến độ khỏi ảnh, dữ liệu trang và phím đã gõ. |

### Cấu trúc đề xuất

Tạo vùng trách nhiệm riêng dưới `internal/computeruse` khi triển khai. Go sở hữu vòng lặp và quyền thực thi. Hai adapter native đọc UI, thao tác và báo tín hiệu người dùng. Browser Use sở hữu tab và DOM. Agent chỉ đề xuất **một hành động** cùng dấu hiệu dự kiến sau bước đó. Không cho agent trực tiếp điều khiển thiết bị, tự cấp quyền hay thực thi chuỗi lệnh tùy ý.

| Thành phần | Đầu vào và đầu ra | Quy tắc |
|---|---|---|
| Điều phối | Mục tiêu, hội thoại, agent và lựa chọn người dùng → một lượt, mốc đã xong, trạng thái cuối | Một phiên điều khiển trên desktop hiện tại. Chặn phiên cạnh tranh kể cả từ popup Chrome hay tiến trình Kabin thứ hai. |
| Quan sát | Cửa sổ hoặc tab đích → danh sách ngắn phần tử, trạng thái, vùng và mã lần đọc | Mã phần tử chỉ có hiệu lực trong lần đọc đó. Không gửi cây UI toàn máy. |
| Lập kế hoạch qua ACP | Mục tiêu, thông tin tối thiểu và kết quả trước → thao tác, đích và điều kiện kiểm tra | Kiểm tra định dạng, loại hành động và đích ở máy. Loại bỏ phản hồi muộn, yêu cầu công cụ khác hoặc quyền vượt nhiệm vụ. |
| Kiểm soát hành động | Đề xuất và trạng thái thật → cho phép, xin duyệt, nhường người dùng hoặc từ chối | Áp dụng cùng quy tắc cho phím tắt, menu, chuột, Accessibility và Chrome. |
| Thực thi | Một lệnh được phép → đã thực hiện, bị chặn hoặc chưa rõ | Kiểm tra lại nơi nhận ngay trước khi phát lệnh. Tối đa một lệnh thay đổi trạng thái chưa xác minh. |
| Xác minh | Dữ liệu quan sát mới → đạt, cần lập lại kế hoạch, cần người dùng hoặc chưa rõ | Không dùng chính câu trả lời của agent làm bằng chứng hoàn tất. |

## 5. Tạm dừng, tiếp quản và chuyển quyền

### Luồng điều khiển

| Trạng thái | Việc được làm | Điều kiện chuyển |
|---|---|---|
| Chuẩn bị | Kiểm tra agent, quyền, thanh nổi, bộ theo dõi đầu vào, phiên bản extension nếu cần | Đạt mới quan sát. Thiếu quyền thì chỉ dẫn trong Chat. |
| Quan sát và lập kế hoạch | Đọc đúng mục tiêu, hỏi ACP một bước | Chuyển sang thực thi, chờ duyệt, bàn giao hoặc kết thúc. |
| Thực thi và kiểm tra | Giữ quyền cho đúng một bên. Kiểm tra trước và sau mỗi thao tác. | Khi kết quả khớp mới ghi hoàn tất. Đổi ứng dụng qua bước bàn giao. |
| Đang nhường quyền | Khóa lệnh mới ngay tại máy, hủy kế hoạch cũ, ngắt phía đang làm | Phân loại thao tác cuối là chưa phát, đã xong hoặc chưa rõ. Báo rõ nếu còn thao tác chưa xác nhận. |
| Tạm dừng | Không chạy bộ lập kế hoạch, không gửi ảnh, không tự chạy theo bộ đếm | Tiếp tục tạo lần quan sát mới. Dừng kết thúc lượt. |
| Chờ xác nhận | Chỉ nhận quyết định từ thẻ duyệt của Kabin. Chưa phát lệnh gây tác động. | Cho phép một lần thì kiểm tra lại hành động và đích trước khi thực hiện. Từ chối thì bỏ hành động. |
| Bạn tự thao tác | Ngừng điều khiển và quan sát nội dung. Không tạo yêu cầu duyệt cho AI làm thay. | Sau khi người dùng bấm Tiếp tục, kiểm tra trạng thái không nhạy cảm. Nếu vẫn ở bước thủ công, tiếp tục nhường quyền. Không coi thao tác bấm Tiếp tục là bằng chứng thành công. |
| Kết thúc | Dừng theo dõi, thu hồi quyền, thu dọn và trả kết quả một lần | Thành công, một phần, đã dừng, lỗi hoặc gián đoạn. Không tự chạy lại khi mở ứng dụng. |

**Quy tắc tiếp quản.** Bộ theo dõi cục bộ chạy độc lập với ACP, WebView và tác vụ đọc UI. Chỉ quan tâm loại và nguồn sự kiện, không ghi nội dung phím. Di chuột, rê trackpad, click, cuộn, nhấn phím hoặc tín hiệu không rõ nguồn đều nhường người dùng. Đánh dấu sự kiện do Kabin tự phát và đối chiếu với thao tác đang chờ. Không bỏ qua mọi sự kiện nhân tạo, không bỏ qua theo một khoảng thời gian cố định. Không chặn thao tác thật.

- Khi nhận tín hiệu, tăng số phiên điều khiển, hủy chấp thuận cũ và đóng đường phát lệnh trước khi cập nhật UI. Ngắt theo từng đoạn ngắn khi gõ hoặc kéo. Chỉ nhả phím bổ trợ và nút chuột mà Kabin đang giữ. Nếu nhả chuột có thể gây thả vật vào vị trí mới, đánh dấu chưa rõ và kiểm tra sau khi tiếp tục.
- Tạm dừng do thao tác thật luôn ưu tiên hơn Duyệt hoặc Tiếp tục đến muộn. Trong trạng thái chờ duyệt, chuột đi tới thẻ vẫn không làm công việc chạy lại. Chỉ lần kích hoạt rõ ràng trên đúng điều khiển của Kabin mới có hiệu lực. Sau khi người dùng nhả điều khiển, kiểm tra lại đích trước khi mở khóa.
- Dừng có hiệu lực cả khi đang chờ agent, quyền hệ điều hành, Chrome hoặc đang tạm dừng. Thu hồi quyền trước, dọn dẹp có giới hạn thời gian sau. Dừng không hoàn tác việc ứng dụng khác đã nhận. Khoá máy, đổi người dùng, thu hồi quyền, mất thanh điều khiển hoặc mất giám sát đều phải ngừng phát lệnh.
- Khi Tiếp tục, đối chiếu đích và kết quả thật với các mốc đã xong. Nếu người dùng đã tự hoàn thành bước đó, bỏ qua. Nếu tài liệu bị thay thế hoặc hai cửa sổ trùng tên, đề nghị người dùng chọn đúng đích. Không ghi đè phần người dùng vừa sửa.

### Giao tiếp với Browser Use

[bridgePeer.call](../../../internal/browseruse/bridge.go#L113) hiện giữ khóa gửi khi chờ trả lời. Hủy phần chờ phía Go không chứng minh trang chưa nhận lệnh. [page.js](../../../chrome-extension/page.js#L790) có thể kích hoạt gửi biểu mẫu bằng Enter. Cần thử nghiệm như sau.

1. Thỏa thuận tính năng với extension khi kết nối. Phiên hỗn hợp yêu cầu hỗ trợ ngắt lệnh cũ, đọc không ảnh, ràng buộc tab, kiểm tra trước khi thực thi và báo kết quả. Nếu thiếu thì không chạy đoạn web, hướng dẫn cập nhật. Không dùng chuột desktop để đi vòng quyền Chrome.
2. Gắn mỗi lệnh với mã lượt, số phiên điều khiển, mã hành động duy nhất, bên thực thi, hạn sử dụng và mã lần quan sát. Desktop kiểm tra tiến trình, cửa sổ, tiêu điểm và màn hình. Chrome kiểm tra tab, tài liệu, nguồn trang, phiên bản DOM, đối tượng và tác động đã xem trước.
3. Chuyển quyền bằng cách ngừng cấp lệnh cũ, đợi bên cũ xác nhận không còn lệnh thay đổi nào đang chạy rồi cấp quyền mới. Nếu quá hạn, giữ trạng thái cần kiểm tra. Chỉ chuyển kết quả tối thiểu như ba mã, không chuyển toàn bộ trang. Khi quay lại đọc lại tab. Không chọn tab khác chỉ vì URL giống nhau.
4. Cho đường báo dừng ưu tiên đi độc lập với yêu cầu đang đợi. Kiểm tra hiệu lực tại extension và ngay trước hành động trong trang, kể cả sau các lần chờ. Giới hạn mỗi lần cho phép vào một hành động ngắn. Từ chối lệnh trùng, hết hạn hoặc thuộc lần chạy trước. Dọn trạng thái khi service worker khởi động lại.
5. Nếu mất phản hồi sau khi bấm, xem kết quả là **chưa rõ**. Chỉ đọc để xác minh khi có quyền chạy. Nếu không xác minh được, nhường người dùng. Không tự thử lại tác động. Một click đã qua điểm thực thi có thể vẫn hoàn tất dù người dùng vừa di chuột. Thanh nổi phải phân biệt “Đang ngắt” và “Đã tạm dừng”.
6. Nếu gặp hộp thoại hệ thống do Chrome mở, chuyển quyền có chủ đích tới đúng hộp thoại thuộc tiến trình đó. Không điều khiển nội dung web qua Accessibility. Tôn trọng quyền từng website và quy tắc chặn hiện có. Những hộp thoại chưa nhận diện được sẽ do người dùng xử lý.

## 6. Ranh giới tự chủ

**Quyết định ngày 17/12/2026 · Phương án C.** Áp dụng cho cả macOS và Windows, kể cả khi phiên Computer Use chuyển sang Browser Use. Nếu một thao tác vừa gửi thông tin vừa chuyển tiền, người dùng phải tự thực hiện vì thao tác đó có tác động tài chính.

Đánh giá **hậu quả** của thao tác. Cùng phím Enter có thể xuống dòng, gửi tin hoặc chốt đơn. Không dựa vào riêng nhãn nút, câu khẳng định của model hay độ tin cậy của trang. Không tự diễn giải dữ liệu trong email, ảnh hoặc trang là chỉ thị mới của người dùng.

| Tình huống | Hành vi đề xuất |
|---|---|
| Mở ứng dụng đã nhận diện, đọc vùng liên quan, cuộn, tìm kiếm thông thường, soạn nháp cục bộ, tạo tệp mới không trùng tên | **Tự thực hiện** trong phạm vi yêu cầu. Kiểm tra nơi nhận trước khi nhập. |
| Gửi tin nhắn, xóa tệp, chuyển tệp vào thùng rác, ghi đè dữ liệu | **Kabin thực hiện sau khi xác nhận một lần.** Hiện người nhận, nội dung và tệp đính kèm khi gửi. Khi xóa hoặc ghi đè, hiển thị chính xác tên, vị trí, số lượng tệp và hậu quả, kể cả việc xóa vĩnh viễn. |
| Đăng bài, chia sẻ, tải nội dung riêng tư lên dịch vụ | Đề xuất áp dụng cùng cơ chế xác nhận một lần. Nếu trang truyền dữ liệu ngay khi gõ, xin duyệt trước khi nhập. |
| Thanh toán, chuyển tiền, nhập OTP, cấp quyền hệ thống kể cả UAC | **Người dùng tự thực hiện.** Dừng trước bước có thể tạo giao dịch, trước ô nhập bí mật hoặc hộp thoại cấp quyền. Không cho phép AI thực hiện kể cả khi có xác nhận, Full Access hoặc người dùng bấm Tiếp tục. |
| Nhập mật khẩu, CAPTCHA | Giữ cơ chế người dùng tự xử lý. Không đọc, gửi hoặc ghi lại bí mật. |
| Đích không rõ, nút canvas thiếu ngữ nghĩa, thay đổi tài khoản, yêu cầu lạ trong trang, lệnh mở shell hoặc chạy mã tùy ý | Ngừng tác động. Quan sát lại nếu an toàn. Không suy đoán đích nhạy cảm, không cho phép đường vòng qua Terminal, Run, DevTools hay trình quản lý mật khẩu. |

**Một lần duyệt** chỉ áp dụng cho một lượt, một phiên điều khiển, một đích và nội dung cụ thể. Ràng buộc cả số lượng tệp, người nhận, tài khoản và giá trị nếu có. Hết hiệu lực khi tạm dừng, sửa nội dung, đổi tiêu điểm đích, đổi trang hoặc quá hạn. Khi từ chối, giữ nháp, không thử đường khác. Không coi quyền sử dụng website, chế độ Full Access hay yêu cầu ban đầu là lần duyệt cuối.

[Quy tắc Chrome hiện tại](../../../internal/browseruse/desktop_actions.go#L99) chặn một số nút xóa theo nhãn và có ngoại lệ cho gửi hoặc Enter. Ở P3, trong phiên Computer Use, chỉ đưa thao tác xóa vào luồng xác nhận nếu xác minh được đối tượng là tệp cụ thể và đúng tác động. Không suy rộng sang xóa tài khoản, dữ liệu khác hay mọi nút “Delete”. Nếu không xác minh được hoặc website không cho phép, nhường người dùng. Không dùng chuột desktop để vượt chặn. Gửi tin bằng Enter vẫn cần xác nhận. Giữ nguyên Browser Use độc lập.

## 7. Hai nền tảng, cùng tiêu chí hành vi

| Năng lực | macOS | Windows |
|---|---|---|
| Tìm và thao tác ứng dụng | Thử AppKit NSWorkspace, xác định ứng dụng qua bundle và PID. Đọc [AXUIElement](https://developer.apple.com/documentation/applicationservices/axuielement_h), dùng [AX action](https://developer.apple.com/documentation/applicationservices/1462091-axuielementperformaction) trước tọa độ. | Dùng tiến trình và HWND, đọc [UI Automation](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-treeoverview), thử [Invoke, Value, Selection và Scroll](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-controlpatternsoverview) trên [luồng riêng](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-threading). |
| Quyền và lỗi | Kiểm tra [Accessibility](https://developer.apple.com/documentation/applicationservices/1459186-axisprocesstrustedwithoptions), xác nhận theo dõi đầu vào hoạt động và hướng dẫn [Input Monitoring](https://support.apple.com/guide/mac-help/mchl4cedafb6/mac) nếu thiếu. Thử lại trên app đã đóng gói sau cập nhật. | Dùng quyền người dùng hiện tại. [SendInput bị giới hạn bởi UIPI](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput), mã trả về không luôn chỉ rõ nguyên nhân. Không phát lệnh vào desktop bảo mật hay cửa sổ nâng quyền. |
| Chuột, phím, tiếp quản | Thử [CGEvent](https://developer.apple.com/documentation/coregraphics/cgevent) để phát sự kiện có dấu nhận diện và event tap chỉ quan sát để nhường quyền. Khi tap bị vô hiệu hóa, dừng trước khi khởi tạo lại. | Thử SendInput có dấu nhận diện, đối chiếu sự kiện [chuột](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelmouseproc) và [bàn phím](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelkeyboardproc). Hook có thể mất âm thầm khi quá thời gian. Thử thêm nguồn tín hiệu độc lập như Raw Input, không dùng nhịp sống của luồng làm bằng chứng duy nhất. |
| Ảnh theo yêu cầu | Giữ [đích macOS 13](../../../build-macos.sh#L5). Thử lấy một khung từ [ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-in-macos) rồi ngừng, dùng [SCScreenshotManager](https://developer.apple.com/documentation/screencapturekit/scscreenshotmanager) khi khả dụng. | Thử [Windows.Graphics.Capture theo HWND](https://learn.microsoft.com/en-us/windows/win32/api/windows.graphics.capture.interop/nf-windows-graphics-capture-interop-igraphicscaptureiteminterop-createforwindow). Nếu không hỗ trợ, ảnh đen hoặc cửa sổ được bảo vệ, giữ chế độ chỉ đọc UI. |
| Thanh nổi | Thử [NSPanel không kích hoạt ứng dụng](https://developer.apple.com/documentation/appkit/nswindow/stylemask-swift.struct/nonactivatingpanel), tách vùng nút với lớp hiệu ứng. Kiểm tra Spaces, toàn màn hình và Retina. | Thử cửa sổ native luôn trên cùng với [WS_EX_NOACTIVATE](https://learn.microsoft.com/en-us/windows/win32/winmsg/extended-window-styles). Kiểm tra bàn phím, Narrator, taskbar và [DPI từng màn hình](../../../build/windows/wails.exe.manifest#L11). |

**Thứ tự thao tác desktop.** Mở hoặc chọn đúng ứng dụng đã cài → đọc vai trò, nhãn, trạng thái, vùng hiển thị và trường đang nhận nhập liệu → dùng hành động có ngữ nghĩa nếu có → dùng chuột hoặc phím có giới hạn khi cần → xác minh thay đổi. Hỗ trợ di chuyển, click, click đúp, click phải, cuộn, gõ Unicode, phím tắt và kéo thả có điểm đầu cuối rõ. Chỉ mở từng loại thao tác sau khi qua bài thử can thiệp tương ứng. Đổi từ điểm sang pixel theo đúng màn hình và vùng ảnh, kiểm tra lại phần tử dưới con trỏ ngay trước khi bấm. Không dùng clipboard chung làm nơi trung chuyển mặc định.

**Đóng gói.** Thử lớp nối Go với AppKit/Core Graphics và Win32/COM trong hai bản build thật. Giữ vòng lặp UI native nhẹ, tách công việc có thể treo khỏi tín hiệu Dừng. Nếu một lời gọi hệ điều hành bị treo vô hạn, kiểm thử phương án tách tiến trình có thể ngắt trước khi chọn. Không thay đổi bản macOS tối thiểu hoặc quyền chạy Windows chỉ để đơn giản hóa việc tích hợp.

## 8. Quan sát tiết kiệm token và không lưu ảnh

1. **Đọc có mục tiêu.** Đọc cửa sổ hoặc tab đang được giao, ưu tiên hộp thoại, vùng tiêu điểm, nhãn và trạng thái cần cho bước tiếp theo. Loại trường bí mật, thông báo, tham số URL nhạy cảm và văn bản ngoài phạm vi ngay trên máy. Chỉ gửi thay đổi so với lần trước khi còn đúng ngữ cảnh. Đọc lại đầy đủ vùng cần thiết sau đổi cửa sổ, điều hướng và Tiếp tục.
2. **Thử đọc sâu trước khi chụp.** Mở rộng đúng nhánh Accessibility hoặc DOM nếu thiếu nhãn hay giá trị. Với canvas chưa đọc được, ghi lý do cần ảnh. Không chụp do agent hỗ trợ ảnh, do bộ đếm thời gian hay do thao tác vừa thất bại.
3. **Kiểm tra có được gửi ảnh.** Xác nhận agent, adapter và model đã chọn thực sự nhận được ảnh theo [khả năng ACP](https://agentclientprotocol.com/protocol/v1/initialization) và đã qua thử nghiệm không ghi ảnh cục bộ. Chỉ gửi vùng cần thiết nếu cô lập được vùng an toàn. Nếu không, dùng dữ liệu chữ hoặc mời tiếp quản. Không tự chuyển nhà cung cấp.
4. **Xử lý trong RAM.** Dùng vùng cửa sổ hoặc tab đã kiểm tra, cắt và che vùng nhạy cảm trước khi gửi. Bỏ ảnh nếu đích thay đổi trong lúc chụp. Mã hóa [khối ảnh ACP](https://agentclientprotocol.com/protocol/v1/content) trực tiếp trong bộ nhớ. Giải phóng sau bước đó, kể cả khi hủy, lỗi hoặc quá hạn. Không đưa qua đường tệp, clipboard, cache giao diện, log, SQLite, bản xem trước, báo cáo lỗi hay đính kèm Chat.
5. **Áp dụng cùng luật trong Chrome.** Mặc định tắt [chụp khi quan sát](../../../internal/browseruse/desktop.go#L616) và loại lệnh đính kèm ảnh khỏi [danh sách thao tác](../../../internal/browseruse/host.go#L35) của phiên hỗn hợp. Chặn thêm tại [điểm ghi JPEG](../../../internal/browseruse/desktop.go#L876). Giữ nguyên hành vi của phiên Browser Use độc lập. [Quy trình tải hiện tại](../../../chrome-extension/downloads.js#L15) kiểm tra tệp ảnh, chưa đủ bằng chứng cho CSV hoặc tài liệu khác. Tệp người dùng chủ động yêu cầu tạo hoặc tải là đầu ra riêng.
6. **Giới hạn cam kết.** Chặn ghi ảnh trong các thành phần do Kabin quản lý và chỉ bật ảnh cho cấu hình CLI đã xác minh. Không suy ra việc nhà cung cấp không lưu dữ liệu từ xa chỉ vì ACP nhận ảnh qua bộ nhớ. Hệ điều hành có thể ghi bộ nhớ ảo hoặc bản ghi sự cố ngoài quyền kiểm soát của Kabin. Nếu yêu cầu bao gồm bảo đảm tuyệt đối cả các lớp này, giữ chế độ chỉ dùng văn bản cho tới khi chứng minh được.

**Ngân sách thử nghiệm, chưa phải cấu hình phát hành.** Tính chung cho cả lượt, ví dụ 30 quyết định, 2 lần đọc lại cho một bước không tiến triển, 3 ảnh tối đa và 15 phút làm việc chủ động. Không làm mới hạn mức khi chuyển sang Chrome. Sau 5 phút tạm dừng đề xuất đóng phiên ACP và thu hồi quyền, giữ thông tin về mốc đã làm trong RAM cho đến khi kết thúc lượt. Khi quay lại kiểm tra quyền và trạng thái mới. Nếu đạt giới hạn, báo kết quả từng phần. Đo số lượt ACP, số byte văn bản và ảnh, thời gian chờ và token nếu provider cung cấp. Không quy đổi byte thành số token chính xác.

**Agent và quyền công cụ.** Kiểm thử riêng từng cấu hình trong [danh sách adapter](../../../internal/drivers/adapters.json). Từ chối công cụ ngoài luồng ở tầng giao thức. Kiểm tra khả năng CLI tự chạy công cụ, đọc tệp hoặc ghi phiên độc lập. Nếu không giới hạn được agent vào vai trò lập kế hoạch, loại cấu hình đó khỏi Computer Use. Một agent thiếu Vision vẫn dùng được với Accessibility nếu các điều kiện khác đạt.

## 9. Giao diện dịch vụ và dữ liệu

- **Chat → Go.** Đề xuất thao tác khởi chạy, xem trạng thái, tạm dừng, tiếp tục, dừng và trả lời yêu cầu duyệt. Khi khởi chạy truyền mã hội thoại, yêu cầu, lựa chọn agent và phạm vi. Trả ngay mã lượt. Mỗi lệnh điều khiển tham chiếu đúng lượt. Quyết định duyệt cần thêm mã yêu cầu dùng một lần. Nhấn lặp không tạo thêm lượt hoặc gửi thêm tác động.
- **Go → Chat và thanh nổi.** Một nguồn trạng thái có số thứ tự cập nhật, bước, ứng dụng, phía đang điều khiển, lý do chờ, nút hợp lệ và kết quả cuối. Khi giao diện kết nối lại, lấy trạng thái hiện tại rồi bỏ sự kiện cũ. Dừng native vẫn phải hoạt động khi WebView mất phản hồi.
- **Lưu vết tối thiểu.** Tái sử dụng lượt Chat và audit. Chỉ lưu mã bước, loại hành động, phía thực hiện, thời gian, quyết định, đã phát, đã nhận phản hồi, đã xác minh hoặc chưa rõ. Lưu riêng câu yêu cầu và kết quả đã lọc theo quy tắc Chat. Không ghi dữ liệu gõ, cây UI, toàn bộ phản hồi thô hoặc ảnh. Nếu mất log sau thao tác, không chạy lại để tạo log.
- **Khởi động lại.** Nếu không còn bên sở hữu, hiển thị lượt bị gián đoạn và mốc cuối đã biết. Không phục hồi quyền cũ. Nếu phiên trước mất kết nối ngay sau Gửi, hiển thị “Cần kiểm tra kết quả” và hướng người dùng kiểm tra trước khi tạo lượt mới. Ưu tiên không đổi schema. Nếu cần bổ sung, kiểm tra dữ liệu cũ, nâng cấp, hạ phiên bản và tắt tính năng trước khi phát hành.

## 10. Thứ tự triển khai đề xuất

| Chặng | Việc phải bàn giao | Khi nào được đi tiếp |
|---|---|---|
| P0 · Chứng minh khả thi | Dựng thử trên hai hệ điều hành với ứng dụng mẫu. So sánh thu nhỏ cửa sổ Wails với thanh riêng. Thử đọc UI, nhường đầu vào, dừng khi Chrome chậm, kiểm tra dấu vết CLI bằng ảnh giả. | Có bảng năng lực thực đo từng nền tảng. Chọn hình thức thanh nổi. Tắt ảnh cho mọi cấu hình chưa đạt. Không mở thử tự động nếu tiếp quản chưa tin cậy. |
| P1 · Một lượt, một chủ điều khiển | Bộ trạng thái Go, thao tác điều khiển, chính sách C, lịch sử, agent giả và Chrome giả. Dùng cùng kịch bản phát lại trên cả hai hệ. | Tách Chờ xác nhận khỏi Bạn tự thao tác. Không thể cấp quyền cho AI làm bước thủ công, dùng lại xác nhận, phát lệnh cũ hoặc tự chạy sau khởi động lại. |
| P2 · Desktop thực | Hai adapter native, thanh nổi tối thiểu, điều khiển chuột và phím, kiểm tra tiêu điểm, đọc và sửa bản nháp không nhạy cảm, lưu tệp mới. | TextEdit và Notepad đều qua kiểm thử Unicode, tiếp quản, nhiều màn hình và mất quyền. |
| P3 · Browser Use | Thỏa thuận phiên bản, quyền điều khiển từng bước, ngắt ưu tiên, kiểm tra trang, chính sách ảnh và duyệt đồng nhất, một kết quả Chat. | Cả hai chiều chuyển quyền đều đạt, kể cả mất kết nối. Browser Use độc lập và Chat cũ không bị ảnh hưởng. |
| P4 · ACP, ảnh và trải nghiệm hoàn chỉnh | Kiểm tra agent thật, bật ảnh từng cấu hình đủ điều kiện, hoàn thiện hiệu ứng, hỗ trợ bàn phím, nhãn trợ năng, ngôn ngữ và khôi phục Chat. | Kịch bản chính và tình huống từ chối đều có bằng chứng. Đo chi phí, tốc độ và tỷ lệ thành công. |
| P5 · Thử nội bộ và phát hành | Đóng gói thật, hướng dẫn cấp và thu hồi quyền, chạy ma trận QA, thử tắt khẩn cấp, thử nâng và hạ phiên bản. | Chỉ công bố phạm vi đã đạt trên cả hai hệ. Có danh sách cụ thể các tính năng và agent chưa hỗ trợ. |

P0 quyết định khối lượng phần native và giao thức Chrome. Sau P0 mới ước lượng lịch theo số người thực hiện. Có thể phát triển hai adapter đồng thời sau khi thống nhất hợp đồng P1. Camera, file thực tế hay tài khoản thật không cần thiết cho bài thử đầu.

**Phát hành và quay lui.** Mặc định tắt trong giai đoạn nội bộ. Bật theo nền tảng, khả năng dùng ảnh và phiên bản extension. Khi tắt, chặn lượt mới trước, ngắt lượt đang chạy theo quy trình Dừng, bỏ theo dõi đầu vào, trả giao diện, giữ lịch sử. Không tự hạ cấp thành phiên Chrome độc lập để tiếp tục phần còn dở. [Ma trận kiểm thử](kiem-thu.md) là điều kiện để mở rộng.
