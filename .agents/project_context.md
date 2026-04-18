# Project Context: Secure Remote Agent Network

## 1. Mục Tiêu Dự Án
Xây dựng một hệ thống Client-Server điều khiển từ xa (Remote Command Execution) và Trung chuyển mạng (HTTP Proxy) bằng Golang. Hệ thống sử dụng WebSocket làm kênh giao tiếp thời gian thực 2 chiều, đảm bảo tính bảo mật tuyệt đối qua cơ chế mã hoá kết hợp (Hybrid Encryption).

## 2. Các Thành Phần Cốt Lõi
- **Server (C&C Server)**: Đóng vai trò máy chủ điều khiển, quản lý hàng loạt các tác nhân (Client) đang kết nối. Cung cấp API RESTful (`/api/execute`, `/api/proxy`) để Admin có thể ra lệnh cho bất kỳ Client nào.
- **Client (Agent)**: Chạy ngầm trên máy nạn nhân / máy tính trạm. Nhận lệnh từ Server, thực thi trực tiếp tại máy cục bộ (qua `bash/cmd` hoặc thực hiện Web Request) rồi trả kết quả mã hoá về cho Server.

## 3. Quản Lý Trạng Thái
- Hệ thống sử dụng Database siêu nhẹ `modernc.org/sqlite` (Pure Go, không phụ thuộc CGO).
- Mọi Client đều đặn gửi `Ping` mỗi 20s. Server chạy một Job ngầm mỗi 15 phút để quét và đánh dấu `offline` cho những Agent đã mất kết nối.
- Client tự động "Exponential Backoff" kết nối lại liên tục nếu Server bị sập hoặc mất mạng.
