.PHONY: build run clean test generate-creds help

# 默认目标
all: build

# 构建可执行文件
build:
	@echo "Building gocun..."
	go build -o gocun.exe ./cmd/gocun

# 运行服务器
run: build
	@echo "Starting gocun server..."
	./gocun.exe

# 生成凭证
generate-creds: build
	@echo "Generating credentials..."
	./gocun.exe -generate-creds

# 清理构建文件和数据
clean:
	@echo "Cleaning up..."
	rm -f gocun.exe
	rm -f metadata.db
	rm -rf data/

# 运行测试
test:
	@echo "Running tests..."
	go test -v ./...

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 检查代码
vet:
	@echo "Vetting code..."
	go vet ./...

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	go mod tidy

# 帮助信息
help:
	@echo "Available targets:"
	@echo "  build          - Build the executable"
	@echo "  run            - Build and run the server"
	@echo "  generate-creds - Generate new credentials"
	@echo "  clean          - Remove build artifacts and data"
	@echo "  test           - Run tests"
	@echo "  fmt            - Format code"
	@echo "  vet            - Vet code"
	@echo "  deps           - Download dependencies"
	@echo "  help           - Show this help message"
