# Makefile for exam project

# 输出目录
OUTPUT_DIR = output

# 可执行文件名
BINARY_NAME = basic

# 构建目标
build:
	@echo "Building project..."
	@if not exist "$(OUTPUT_DIR)" mkdir "$(OUTPUT_DIR)"
	@go build -o $(OUTPUT_DIR)/$(BINARY_NAME) cmd/basic/main.go
	@echo "Build completed: $(OUTPUT_DIR)/$(BINARY_NAME)"

# 运行目标
run:
	@echo "Running project..."
	@go run cmd/basic/main.go

# 清理目标
clean:
	@echo "Cleaning project..."
	@if exist "$(OUTPUT_DIR)" rmdir /s /q "$(OUTPUT_DIR)"
	@echo "Clean completed"

# 测试目标（如果有测试文件）
test:
	@echo "Running tests..."
	@go test ./...
	@echo "Tests completed"

# 生成 protobuf 代码目标
proto:
	@echo "Generating protobuf code..."
	@cd api/rpc && protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative *.proto
	@echo "Protobuf code generated successfully"

# 帮助目标
help:
	@echo "Available targets:"
	@echo "  make build    - Build the project"
	@echo "  make run      - Run the project"
	@echo "  make clean    - Clean the project"
	@echo "  make test     - Run tests"
	@echo "  make proto    - Generate protobuf code"
	@echo "  make help     - Show this help"
