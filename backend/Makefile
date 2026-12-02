SHELL := /bin/bash
-include ../.env

APP      := yunshu-server
BIN_DIR  := bin
GOLANGCI_LINT ?= $(shell go env GOPATH)/bin/golangci-lint
MYSQL_HOST := 127.0.0.1
MYSQL_PORT ?= 3307
MYSQL_USER ?= yunshu
MYSQL_DATABASE ?= yunshu

.PHONY: help run build tidy test vet fmt lint migrate-up migrate-down migrate-version seed seed-admin seed-student swag clean

help:
	@echo "make run              # 本地启动后端"
	@echo "make build            # 编译到 bin/"
	@echo "make test             # 运行单元测试"
	@echo "make vet              # go vet"
	@echo "make lint             # golangci-lint 静态检查"
	@echo "make fmt              # gofmt"
	@echo "make migrate-up       # 执行数据库迁移"
	@echo "make migrate-down     # 回滚全部迁移（危险）"
	@echo "make migrate-version  # 查看迁移版本"
	@echo "make seed             # 导入 scripts/sql/seed.sql 初始化数据"
	@echo "make seed-admin       # 创建/重置超级管理员（ADMIN_PASSWORD 可选）"
	@echo "make seed-student     # 创建/重置开发学员（STUDENT_PASSWORD 可选）"
	@echo "make swag             # 生成 Swagger 文档（需安装 swag）"

run:
	go run ./cmd/server

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN_DIR)/$(APP) ./cmd/server

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w ./cmd ./internal

lint:
	$(GOLANGCI_LINT) run ./...

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-version:
	go run ./cmd/migrate version

seed:
	MYSQL_PWD="$(MYSQL_PASSWORD)" mysql -h$(MYSQL_HOST) -P$(MYSQL_PORT) -u$(MYSQL_USER) $(MYSQL_DATABASE) < ../scripts/sql/seed.sql

# 创建/重置超级管理员：make seed-admin ADMIN_PASSWORD='你的密码'
seed-admin:
	ADMIN_USERNAME="$(ADMIN_USERNAME)" ADMIN_PASSWORD="$(ADMIN_PASSWORD)" go run ./cmd/seedadmin

# 创建/重置开发学员：make seed-student STUDENT_PASSWORD='你的密码'
seed-student:
	STUDENT_PHONE="$(STUDENT_PHONE)" STUDENT_PASSWORD="$(STUDENT_PASSWORD)" STUDENT_NICKNAME="$(STUDENT_NICKNAME)" go run ./cmd/seedstudent

swag:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

clean:
	rm -rf $(BIN_DIR)
