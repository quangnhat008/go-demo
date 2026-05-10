# go-demo Backend

Hướng dẫn nhanh để clone, cấu hình và chạy dự án backend (Go + Gin).

## Yêu cầu
- Go >= 1.25 (xem `go.mod`).
- Git
- (Tùy chọn) `air` để chạy ở chế độ phát triển (Makefile `dev`).

## Clone

```bash
git clone <repo-url>
cd go-demo
```

## Cài phụ thuộc

```bash
go mod tidy
```

## Cấu hình môi trường
- Sao chép file mẫu và chỉnh thông tin:

```bash
cp .env.example .env
# Mở .env và cấu hình DB, PORT, LOG_FILENAME, PRIVATE_KEY, PUBLIC_KEY, ...
```

- Các biến quan trọng trong `.env`:
  - `PORT` (ví dụ `:3001`)
  - `LOG_FILENAME`, `LOG_MAX_SIZE`
  - `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASS`
  - `PRIVATE_KEY`, `PUBLIC_KEY` (JWT/crypto keys)

## Chạy trong môi trường phát triển

- Sử dụng `air` (cần cài đặt):

```bash
# nếu chưa cài air:
# go install github.com/cosmtrek/air@latest
make dev
```

Hoặc chạy trực tiếp:

```bash
go run ./cmd/server/main.go
```

Server sẽ lắng nghe trên `PORT` được cấu hình (ví dụ `:3001`).

## Build thành binary

```bash
make build
# binary sẽ là bin/main
```

## Test

```bash
make test
# hoặc
go test ./internal/...
```

## Cơ sở dữ liệu & Migration
- Project có các biến cấu hình DB trong `.env`. Mã dùng GORM theo `go.mod`.
- Makefile có target `migrate-up` (ví dụ minh họa), chỉnh lại connection string phù hợp trước khi chạy.

### Tạo Database và bảng (file `scripts/demo.sql`)

File `scripts/demo.sql` chứa lệnh mẫu cho PostgreSQL (tạo role/database và bảng `users`). Ví dụ nội dung và các bước thực hiện:

- Yêu cầu: PostgreSQL đã cài và có quyền `psql` (client).

- Tạo database và user, hoặc chạy trực tiếp file SQL:

```bash
# Tạo database (dùng user postgres):
sudo -u postgres createdb genedu

# Nếu muốn chạy các lệnh trong demo.sql (bao gồm tạo role và bảng):
sudo -u postgres psql -f scripts/demo.sql

# Hoặc, kết nối bằng user postgres và chạy thủ công:
psql -U postgres -h localhost -d genedu -f scripts/demo.sql
```

- Sau khi chạy, chỉnh `.env` để trỏ tới DB mới:

```text
DB_HOST=localhost
DB_PORT=5432
DB_NAME=genedu
DB_USER=genedu   # nếu bạn tạo role genedu trong demo.sql
DB_PASS=Demo123@password
```

- Lưu ý: `scripts/demo.sql` dùng cú pháp PostgreSQL (SERIAL, GRANT trên schema public, v.v.). Nếu dùng MySQL, cần chuyển đổi các lệnh tương ứng.


## Logging
- File log mặc định cấu hình trong `.env` (`LOG_FILENAME`); hệ thống dùng `lumberjack` để xoay vòng log.

## Vấn đề thường gặp
- Nếu không tìm thấy `.env`, ứng dụng sẽ log cảnh báo và dùng giá trị mặc định (xem `internal.LoadConfig()`).
- Thiếu phụ thuộc: chạy `go mod tidy` rồi thử lại.

## Thông tin tham khảo
- Điểm khởi chạy: `cmd/server/main.go`.
- Cấu hình: `internal/config.go`.

---
## Đóng góp

- Mọi đóng góp đều được hoan nghênh. Vui lòng tạo Pull Request hoặc mở issue trên repository để thảo luận ý tưởng và sửa lỗi.

## Liên hệ

- Mọi thắc mắc hoặc yêu cầu hỗ trợ, hãy mở issue trên repository hoặc liên hệ nhóm phát triển.

## Lời cảm ơn

- Cảm ơn bạn đã quan tâm và sử dụng dự án.