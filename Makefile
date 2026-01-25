# 项目名称
APP_NAME = fenghuolun

# Docker 相关命令
DOCKER_COMPOSE = docker-compose

.PHONY: all build up down restart logs clean help

# 默认目标
all: build up

# 构建 Docker 镜像
build:
	@echo "正在构建 Docker 镜像..."
	$(DOCKER_COMPOSE) build

# 启动容器
up:
	@echo "正在启动容器..."
	$(DOCKER_COMPOSE) up -d

# 停止并移除容器
down:
	@echo "正在停止并移除容器..."
	$(DOCKER_COMPOSE) down

# 重启容器
restart:
	@echo "正在重启容器..."
	$(DOCKER_COMPOSE) restart

# 查看容器日志
logs:
	$(DOCKER_COMPOSE) logs -f

# 清理未使用的镜像和容器
clean:
	@echo "正在清理未使用的资源..."
	$(DOCKER_COMPOSE) down --rmi all --volumes --remove-orphans

# 显示帮助信息
help:
	@echo "可用命令:"
	@echo "  make build   - 构建 Docker 镜像"
	@echo "  make up      - 后台启动 Docker 容器"
	@echo "  make down    - 停止并移除 Docker 容器"
	@echo "  make restart - 重启 Docker 容器"
	@echo "  make logs    - 查看实时日志"
	@echo "  make clean   - 清理所有镜像、容器和数据卷"
	@echo "  make help    - 显示此帮助信息"
