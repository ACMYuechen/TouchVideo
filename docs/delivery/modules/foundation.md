# 工程基础

后端采用 **Go + go-zero + GORM + MySQL + Redis**，按模块化单体组织，当前运行一个 HTTP API 服务。Go 工具链与数据服务通过 Docker Compose 编排；启动步骤见 [本地后端开发](../../engineering/local-development.md)。

## 现在能用什么

| 能力 | 现状 |
| --- | --- |
| HTTP 基础 | 已完成配置校验、日志、请求标识、统一错误响应，以及 `/healthz`、`/readyz` |
| 数据访问 | 已接入 MySQL/Redis 和 GORM AutoMigrate；当前没有业务模型，迁移会明确跳过 |
| 本地开发 | 已支持容器内启动、生成、格式化、检查及隔离集成测试；停止服务保留开发数据 |
| 后端 CI | [工作流](../../../.github/workflows/backend-ci.yml) 已编写，本地验证通过；GitHub 上的通过、失败及日志上传仍待验收 |

Android、React 后台及登录、校园归属、视频等业务功能尚未实现；产品目标与验收条件见 [MVP 需求](../../product/mvp.md)。

## 代码从哪里读

| 入口 | 作用 |
| --- | --- |
| [touchvideo.go](../../../backend/touchvideo.go) | 加载配置、组装依赖、注册路由并启动服务 |
| [touchvideo.api](../../../backend/api/touchvideo.api) | HTTP 接口定义，生成路由和请求响应类型的来源 |
| [handler](../../../backend/internal/handler/) → [logic](../../../backend/internal/logic/) | 接收 HTTP 请求，调用处理逻辑并返回结果 |
| [svc](../../../backend/internal/svc/) / [infra](../../../backend/internal/infra/) | 组装依赖、建立 MySQL/Redis 连接及检查可用性 |
| [migration](../../../backend/internal/migration/migrate.go) | 业务模型注册与 AutoMigrate，独立执行入口为 [cmd/migrate](../../../backend/cmd/migrate/main.go) |
| [middleware](../../../backend/internal/middleware/) / [response](../../../backend/internal/response/) | 请求标识与统一错误响应 |
| [Makefile](../../../Makefile) / [dev.sh](../../../scripts/dev.sh) / [Compose](../../../deploy/compose.dev.yaml) | 开发命令、执行脚本和容器编排 |

先沿 `/readyz` 阅读：`handler/health/readyz_handler.go` → `logic/health/readyz_logic.go` → `svc.ServiceContext.Ready`，即可看到一次请求如何检查 MySQL/Redis 并返回响应。

各端使用同一仓库；后续在 `apps/android/`、`apps/admin/`、`apps/ios/`、`apps/web/` 建立独立工程，目前这些目录尚未创建。

## 后续工作

- 下一步开发邮箱验证码与邮箱密码双通道登录：首次验证码验证成功自动注册，支持密码设置、找回及统一会话；完整行为见 [账号登录规则](../../product/mvp.md#账号登录规则)。
- 实施顺序：接口与用户模型 → 邮件验证码和 SMTP 发送 → 密码设置、登录与重置 → 鉴权、当前用户与退出 → 异常及并发验收。按单人每天约 6 小时有效开发，暂估 7～10 个工作日（含修复缓冲，不含外部发信配置等待与 Android 开发）。
- 邮件发送先接 QQ 邮箱 SMTP，并保留可替换的发送接口。`EMAIL_FROM`、`EMAIL_PASSWORD` 仅作服务端发信配置，真实凭证只放本地环境或部署密钥配置中；模拟发送不能替代真实收信验收。
- 登录后端可用后建立 Kotlin Android 工程并联调；React 运营后台随审核业务建设，补齐各自的检查与构建。校园归属按试点规则继续细化。
- 补齐后端 CI 的远端验收；操作入口见 [后端 CI](../../engineering/local-development.md#后端-ci)。
- 自有测试服务器部署暂缓，按需要启动；iOS 和用户侧 Web 后续补充。

## 已有交付记录

- **2026-12-17**：后端 CI 工作流提交，`c0edd7a`；完成本地验证，远端验收尚未完成。
- **2026-12-16**：本地后端基础验收通过，对应提交 `86decf4`；环境、验证结果和限制见 [验收记录](../records/2026-12-16-foundation.md)。
