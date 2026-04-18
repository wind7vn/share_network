.PHONY: all clean build-server build-client package

all: clean package

clean:
	rm -rf dist/
	rm -rf bin/

build-server:
	@echo "Building Server..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server-linux-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server-darwin-amd64 cmd/server/main.go
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server-windows-amd64.exe cmd/server/main.go

build-client:
	@echo "Building Client..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/client-linux-amd64 cmd/client/main.go
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o bin/client-darwin-amd64 cmd/client/main.go
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/client-windows-amd64.exe cmd/client/main.go

build-embedded:
	chmod +x scripts/build_embedded.sh
	./scripts/build_embedded.sh

package: build-server build-client build-embedded
	@echo "Đang đóng gói Server..."
	mkdir -p dist/server/keys
	cp bin/server-* dist/server/
	cp deploy/server/.env.example dist/server/.env
	
	@echo "Đang đóng gói Client..."
	mkdir -p dist/client
	cp bin/client-* dist/client/
	cp deploy/client/.env.example dist/client/.env

	@echo "======================================"
	@echo "Đã đóng gói xong vào thư mục /dist/"
	@echo "======================================"
	@echo "=> Thư mục dist/server: Chứa server và cấu hình. (Lần đầu chạy Standard Build sẽ tự sinh 4 file .pem)"
	@echo "=> Thư mục dist/client: Chứa client. (Cần copy client_private.pem và server_public.pem từ server qua, NẾU KHÔNG DÙNG BẢN EMBEDDED)"
