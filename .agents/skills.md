# AI Skills & Playbook

Dành cho các AI Agents (như Cursor, Gemini, Copilot) tham gia bảo trì và phát triển dự án này:

## Skill 1: Quy trình Build (Đặc Biệt Quan Trọng)
Dự án có 2 cách build hoàn toàn khác nhau. Khi có yêu cầu "Đóng gói / Build", bạn PHẢI nhận diện xem User muốn dùng cách nào:
- **Standard Build (`make`)**: Tự động build ra `./dist/server` và `./dist/client` sử dụng cấu hình file `.env`. Thích hợp cho Development.
- **Embedded Zero-Config Build (`make build-embedded`)**: 
  - Kỹ thuật dùng `ldflags` để tiêm IP, Port và 4 file bảo mật RSA `.pem` trực tiếp vào mã nguồn nhị phân (`.exe` / ELF).
  - Không sinh rác (xóa ngay `tmpkeys`), KHÔNG DÙNG `//go:embed` để tránh leak file `.pem` lên Git.
  - Cú pháp: `SERVER_ADDR="wss://api.domain.com" SERVER_PORT="8080" make build-embedded`.
  - Phải ưu tiên dùng cách này khi User muốn "deploy thực tế" hoặc "ẩn .env".

## Skill 2: Bổ sung gói tin (Protocol Expansion)
Khi User yêu cầu thêm tính năng mới (Ví dụ: Chụp màn hình, Tải file):
1. **Tuyệt đối không phá vỡ crypto**: KHÔNG chỉnh sửa `internal/crypto`.
2. Tạo struct mới trong `internal/protocol/message.go` (Ví dụ: `ScreenshotRequest`, `ScreenshotResponse`).
3. Khai báo hằng số type (Ví dụ: `TypeScreenshotRequest = "screenshot_req"`).
4. Sửa hàm xử lý trong `internal/client/agent.go` để hứng type mới.

## Skill 3: Debugging
- `go-sqlite3` đã bị loại bỏ vì nó yêu cầu CGO (không build chéo Windows từ Mac được). Hệ thống đang dùng `modernc.org/sqlite`. KHÔNG dùng lại `mattn/go-sqlite3`.
- Nếu Client bị out liên tục, khả năng cao là sai cặp khoá RSA. Hãy đảm bảo Server giữ Client-Public, Client giữ Server-Public. Lệnh `build-embedded` đã tự xử lý logic chéo khoá này rất kĩ.
