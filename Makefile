.PHONY: build run clean test deps help

# 应用名称
APP_NAME=edu-gateway
BIN_DIR=bin
CMD_DIR=cmd/server

# 默认目标
.DEFAULT_GOAL := help

# 构建应用
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)/main.go
	@echo "Build complete: $(BIN_DIR)/$(APP_NAME)"

# 运行应用
run:
	@echo "Running $(APP_NAME)..."
	@go run $(CMD_DIR)/main.go

# 清理构建文件
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@go clean
	@echo "Clean complete"

# 运行测试
test:
	@echo "Running tests..."
	@go test -v ./...

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# 格式化代码
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# 代码检查
lint:
	@echo "Linting code..."
	@golangci-lint run || echo "golangci-lint not installed, skipping..."

# Docker 相关命令
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .

docker-up:
	@echo "Starting Docker Compose services..."
	@docker-compose up -d

docker-down:
	@echo "Stopping Docker Compose services..."
	@docker-compose down

docker-logs:
	@echo "Showing Docker Compose logs..."
	@docker-compose logs -f

docker-ps:
	@echo "Showing running containers..."
	@docker-compose ps

docker-clean:
	@echo "Cleaning Docker resources..."
	@docker-compose down -v
	@docker rmi $(APP_NAME):latest || true

docker-prod:
	@echo "Starting production environment..."
	@docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# 帮助信息
help:
	@echo "Available targets:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run tests"
	@echo "  deps         - Download and tidy dependencies"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code (requires golangci-lint)"
	@echo ""
	@echo "Docker targets:"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-up     - Start Docker Compose services"
	@echo "  docker-down   - Stop Docker Compose services"
	@echo "  docker-logs   - Show Docker Compose logs"
	@echo "  docker-ps     - Show running containers"
	@echo "  docker-clean  - Clean Docker resources"
	@echo "  docker-prod   - Start production environment"
	@echo "  help          - Show this help message"

