# 工程基础

后端采用 **Go + go-zero + GORM + MySQL + Redis**，按模块化单体组织，当前运行一个 HTTP API 服务。Go 工具链与数据服务通过 Docker Compose 编排；启动步骤见 [本地后端开发](../../engineering/local-development.md)。

## 现在能用什么

| 能力 | 现状 |
| --- | --- |
| HTTP 基础 | 已完成配置校验、日志、请求标识、统一错误响应，以及 `/healthz`、`/readyz` |
| 邮箱登录 | 验证码首次登录自动注册，支持密码登录、设置与找回、当前用户及退出。见 [联调说明](../../engineering/local-development.md#邮箱登录联调) |
| Android 调试版 | [Kotlin + Compose 工程](../../../apps/android/) 已接入邮箱登录、密码管理和[账号选校](../records/2026-12-22-campus-selection.md)。见 [运行步骤](../../engineering/local-development.md#android-本地联调) |
| [视频上传](../records/2026-12-22-video-upload.md) | Android 选片、预览、上传和本人记录，服务端校验原件并保存为待处理作品。见 [联调步骤](../../engineering/local-development.md#视频上传联调) |
| [视频处理与作者预览](../records/2026-12-23-video-processing.md) | 后台生成成片和封面。作者可在「我的上传」刷新状态、预览成片或重试失败任务 |
| [审核与同校发布](../records/2026-12-24-video-moderation.md) | 作者主动提审，React 后台通过、拒绝或下架。作者可查看结果，已发布作品支持同校账号经接口播放。见[联调步骤](../../engineering/local-development.md#视频审核联调) |
| 数据访问 | GORM 管理用户、上传任务、作品和审核记录，Redis 保存验证码、频控和会话，视频原件和处理结果存放在独立数据卷 |
| 本地开发 | 已支持容器内启动、生成、格式化、检查及隔离集成测试；停止服务保留开发数据 |
| 后端 CI | [工作流](../../../.github/workflows/backend-ci.yml) 已编写，本地验证通过；GitHub 上的通过、失败及日志上传仍待验收 |

Android 同校内容流尚未实现。产品目标与验收条件见 [MVP 需求](../../product/mvp.md)。

## 代码从哪里读

| 入口 | 作用 |
| --- | --- |
| [touchvideo.go](../../../backend/touchvideo.go) | 加载配置、组装依赖、注册路由并启动服务 |
| [touchvideo.api](../../../backend/api/touchvideo.api) | HTTP 接口定义，分组初始化后手动同步路由和请求响应类型 |
| [handler](../../../backend/internal/handler/) → [logic](../../../backend/internal/logic/) | handler 解析请求，logic 执行业务流程并组装响应 |
| [logic/account](../../../backend/internal/logic/account/) | 各接口的业务流程写在对应的 `*_logic.go`，登录成功后的会话签发和密码更新共用 [CommonLogic](../../../backend/internal/logic/account/common_logic.go) |
| [model/account](../../../backend/internal/model/account/) | 用户表定义和数据库操作，账号错误与验证码用途见 [vars.go](../../../backend/internal/model/account/vars.go) |
| [logic/video](../../../backend/internal/logic/video/) / [model/video](../../../backend/internal/model/video/) | 文件接收、媒体校验、作品入库、[后台处理](../../../backend/internal/logic/video/processing.go)、[审核](../../../backend/internal/logic/video/review_logic.go)与播放权限 |
| [svc](../../../backend/internal/svc/) / [infra](../../../backend/internal/infra/) | 组装依赖、管理 MySQL/Redis 连接，提供 [SMTP 发信](../../../backend/internal/infra/mail.go) |
| [migration](../../../backend/internal/migration/migrate.go) | 注册各模块的模型，API 按配置在启动时逐表迁移。[模型开发流程](../../engineering/local-development.md#新增或修改模型) |
| [middleware](../../../backend/internal/middleware/) / [response](../../../backend/internal/response/) | 请求标识、会话鉴权与统一错误响应 |
| [Makefile](../../../Makefile) / [dev.sh](../../../scripts/dev.sh) / [Compose](../../../deploy/compose.dev.yaml) | 开发命令、执行脚本和容器编排 |
| [Android](../../../apps/android/app/src/main/java/com/touchvideo/app/) | 从 `MainActivity` 进入，`ui/` 包含页面，`account/` 管理状态和接口调用，`session/` 保存加密会话，`video/` 管理上传、草稿和作者预览 |
| [运营后台](../../../apps/admin/src/) | `main.tsx` 负责登录，`Moderation.tsx` 负责审核列表与作品详情 |

先沿 `/readyz` 阅读：`handler/health/readyz_handler.go` → `logic/health/readyz_logic.go` → `svc.ServiceContext.Ready`，即可看到一次请求如何检查 MySQL/Redis 并返回响应。

## 后续工作

- 补齐 [Android 邮箱登录剩余验收场景](../records/2026-12-22-android-email-login.md#2026-12-22-验证记录)，完成审核流程的 Android 真机验收。
- 补齐后端 CI 的远端验收；操作入口见 [后端 CI](../../engineering/local-development.md#后端-ci)。
- 自有测试服务器部署暂缓，按需要启动；iOS 和用户侧 Web 后续补充。

## 已有交付记录

- [邮箱登录开发说明与验收结果](../records/2026-12-17-email-login.md)
- **2026-12-17**：后端 CI 工作流提交，`c0edd7a`；完成本地验证，远端验收尚未完成。
- **2026-12-16**：本地后端基础验收通过，对应提交 `86decf4`；环境、验证结果和限制见 [验收记录](../records/2026-12-16-foundation.md)。
