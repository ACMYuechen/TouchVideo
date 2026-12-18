.DEFAULT_GOAL := help
.PHONY: help up down logs ps migrate check test fmt generate model

help:
	@printf '%s\n' \
	  'make up        构建并启动 Go、MySQL、Redis，执行 AutoMigrate，等待 API 就绪' \
	  'make down      停止服务，保留开发数据卷' \
	  'make logs      跟踪服务日志' \
	  'make ps        查看服务状态' \
	  'make migrate   单独执行 AutoMigrate（需先启动 MySQL）' \
	  'make check     容器内格式检查、go vet、单元测试及编译' \
	  'make test      隔离环境集成、故障及持久化验证，结束后清理测试数据' \
	  'make fmt       在容器中格式化宿主机 Go 源码' \
	  'make generate  从 .api 初始化新接口分组，保留已有分组和文件' \
	  'make model     从 backend/internal/model/<模块>/*.sql 初始化模型，跳过已有 Go 文件的目录' \
	  '前提：Docker Engine、Compose v2.20+、Make、Bash；首次启动自动创建 .env。'

up down logs ps migrate check test fmt generate model:
	@bash scripts/dev.sh $@
