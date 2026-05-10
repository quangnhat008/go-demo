# Thêm các lệnh hữu ích khác
tidy:
	go mod tidy

# Chạy app ở chế độ phát triển (Dùng Air)
dev:
	air

# Build dự án ra file thực thi
build:
	go build -o bin/main ./cmd/server/main.go

# Chạy Unit Test cho toàn bộ các package (auth, user...)
test:
	go test -v ./internal/...

# Chạy Migration Database (Giả sử bạn dùng migrate tool)
migrate-up:
	migrate -path db/migration -database "mysql://user:pass@/dbname" up

# Dọn dẹp các file thừa, file tmp
clean:
	rm -rf tmp bin build-errors.log