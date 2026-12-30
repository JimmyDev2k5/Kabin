# Visual Guide trong Screen AI

Bản này dùng khung Screen AI nổi trên macOS 14 trở lên. Người dùng trực tiếp thao tác trên cửa sổ ứng dụng macOS. Chrome và tiện ích trình duyệt không phải điều kiện sử dụng.

## Dùng thử

1. Chọn agent hỗ trợ đọc ảnh trong cài đặt Screen AI và cho phép Kabin ghi màn hình trong Cài đặt hệ thống của macOS.
2. Mở ứng dụng cần hướng dẫn. Nhấn phím tắt Screen AI (mặc định Option + Shift + K) rồi kéo chọn một vùng để mở Screen AI.
3. Nhập mục tiêu rồi bấm **Visual Guide** trong hàng ảnh. Cũng có thể bấm Visual Guide trước rồi nhập mục tiêu. Nút gửi thông thường vẫn dùng luồng hỏi đáp hiện có.
4. Kiểm tra tên cửa sổ và agent. Ẩn nội dung nhạy cảm trước khi bấm **Bắt đầu**. Đưa đúng cửa sổ lên trước nếu Kabin đang chờ.
5. Bấm hoặc gõ trực tiếp trong ứng dụng. Khi cần xem kỹ, bấm **Xem vùng khoanh**. Nhấn **Esc** trong khung Kabin để đóng ảnh. Ảnh cũng tự đóng khi chuyển bước.
6. Chọn **Kiểm tra lại** nếu ứng dụng vừa tải xong hoặc thay đổi mà Kabin chưa nhận ra. Chọn **Tạm dừng** để dừng chụp và gỡ dấu. **Hỏi tiếp** dùng ảnh gần nhất và tạm dừng hướng dẫn đang chạy. **Tiếp tục** kiểm tra lại cửa sổ. **Kết thúc** quay lại Screen AI ban đầu.

## Phạm vi và quyền riêng tư

- Khi bắt đầu, phạm vi chụp là **toàn bộ cửa sổ đã chọn**, kể cả phần bên ngoài vùng chụp ban đầu. Một bộ lọc ScreenCaptureKit giới hạn ảnh vào đúng cửa sổ và loại lớp vẽ cùng bảng Kabin. Ảnh được chuyển tới agent đã chọn. Chính sách lưu dữ liệu của agent hoặc nhà cung cấp vẫn áp dụng.
- Kabin kiểm tra cửa sổ đang ở phía trước và các bộ đếm sự kiện, không đọc nội dung phím gõ. Khi người dùng bấm chuột hoặc nhập ở bước điền dữ liệu, Kabin chờ một khoảng yên trước khi chụp. Nội dung hiển thị sau khi nhập có thể xuất hiện trong ảnh. Tạm dừng trước khi nhập dữ liệu riêng tư.
- Ảnh tự động của Visual Guide chỉ dùng trong phiên. Kabin giữ tối đa 5 bước gần nhất trong bộ nhớ để xem lại. Quy tắc lưu ảnh và lịch sử của câu hỏi Screen AI thông thường không đổi.
- Phiên tự tạm dừng sau 10 phút hoặc khi cần phân tích thêm sau 25 lượt. Thu gọn thành biểu tượng vẫn duy trì phiên. Dùng **Tạm dừng** hoặc **Kết thúc** khi không muốn tiếp tục chụp.
- Cửa sổ mới, hộp thoại tách riêng hoặc tài liệu khác không tự nhận quyền. Nếu cần chuyển cửa sổ, dùng **Chọn cửa sổ** rồi xác nhận lại. Cửa sổ bị ẩn, nội dung được bảo vệ, menu hệ thống và bảng nổi tách riêng có thể không xuất hiện trong ảnh.
- Agent suy luận vị trí và kết quả từ ảnh. Khi vị trí chưa đúng, kiểm tra giao diện trước khi bấm, nhất là với thao tác gửi, xóa hoặc thanh toán. Kabin không bấm, nhập hay cấp quyền thay người dùng.

## Kiểm thử trên macOS

Dùng một tài liệu nháp không có thông tin riêng tư trong một ứng dụng ngoài trình duyệt. Kiểm tra vùng khoanh, thao tác bấm xuyên, thu gọn ảnh, nhập văn bản, đổi ứng dụng, đổi kích thước cửa sổ và tạm dừng. Chuyển sang cửa sổ khác phải ẩn lớp chỉ dẫn. Dừng trong lúc agent đang trả lời phải hủy tác vụ và ngăn kết quả cũ vẽ lại.

Các kiểm thử tự động chạy bằng `go test ./...`, `cd frontend && npm test` và `npm run build` trong thư mục frontend. Các kiểm thử này không yêu cầu gửi ảnh màn hình thật đến agent.
