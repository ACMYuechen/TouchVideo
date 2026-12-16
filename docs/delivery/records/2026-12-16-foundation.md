# E0-A 本地后端验收记录

日期：2026-12-16。范围：[工程基础建设计划](../modules/foundation.md) 的本地部分。执行环境为 Ubuntu / WSL 2，Linux amd64，Docker Desktop 4.55.0、Docker Engine 29.1.3、Compose v2.40.3。

代码为基线 `fffcba6` 之后的本次工作区改动，验收时尚未提交；工具链与镜像版本见 [本地后端开发](../../engineering/local-development.md)。Go 检查、构建、生成与集成验证命令均通过开发容器执行。

## 执行结果

| 验证项 | 执行方式与结果 |
| --- | --- |
| Docker Desktop / WSL | 启动 Docker Desktop 后，当前 Ubuntu 可访问客户端、引擎与 Compose；基础镜像及 Go 依赖下载成功 |
| 静态与单元检查 | `make check` 通过：gofmt 格式检查、`go vet`、单元测试、编译 |
| 真实依赖集成 | `make test` 通过；使用独立 `touchvideo-test-*` 项目、MySQL/Redis 实例与数据卷 |
| GORM AutoMigrate | 测试模型建表、增加字段、重复执行后既有记录保留；取消的迁移返回错误 |
| 配置与连接失败 | 缺少 `MYSQL_PASSWORD` 的迁移命令非零退出；错误 MySQL/Redis 凭证连接失败且错误不包含密码值 |
| HTTP 契约 | `/healthz`、`/readyz` 返回 200；未定义路径返回 404；请求 ID 在响应头与响应体一致 |
| 依赖停机与恢复 | 分别停止 Redis 和 MySQL，`/readyz` 返回 503、`/healthz` 返回 200；恢复依赖后 `/readyz` 返回 200 |
| 优雅退出 | 停止 API 容器后进程退出码为 0 |
| 数据持久化 | 测试库与 Redis 写入记录，删除并重建容器和网络、保留卷后，记录仍存在 |
| 测试隔离与清理 | 测试结束后独立容器、网络和数据卷清理成功，开发卷不参与清理 |
| 代码生成与格式化 | `.api` 经 goctl 格式归一化后，再运行 `make generate` 和 `make fmt`，后端文件内容哈希保持一致，手写逻辑未被覆盖 |
| 独立目录复现 | 将待提交源码复制到不含 `.env` 的新目录，使用独立项目名、镜像名及随机本机端口执行 `make up`；配置自动创建，API/数据服务均健康，`/readyz` 返回成功；复现用资源已清理 |
| 日常开发环境 | 仓库根目录重复执行 `make up` 成功，已有 `.env` 内容哈希保持一致；三个服务健康，宿主机访问 `127.0.0.1:8080` 的健康与就绪接口均成功 |

`make test` 的完整步骤可在 [开发脚本](../../../scripts/dev.sh) 复查，相关断言分别位于配置、请求标识、响应、连接、迁移与 HTTP 测试文件中。

## 结果边界

本次完成 INIT-01、INIT-02（本地）、INIT-03、INIT-04、INIT-07（本地）、INIT-10（本地），即 E0-A。完整 T-05/E0 仍需客户端、后台、基础 CI 和测试服务器部署。

独立目录复现使用同一 WSL/Docker 开发机，复用了已下载的基础镜像和构建缓存；未验证其他物理服务器、其他 CPU 架构或离线迁移。当前开发数据库没有业务模型，AutoMigrate 明确记录跳过，建表能力由隔离测试模型验证。

GitHub Actions、测试/生产部署、业务登录、Android、iOS 和 React 工程均不属于本次已完成项。数据库已有数据的跨机迁移需要独立备份恢复流程。

## 追溯信息补充（2026-12-16）

因文档整理将精确版本的维护位置收回工程配置，在此补充当次验收的版本快照，避免原正文引用的开发指南随升级变化。验收对应代码已归档为本地提交 `86decf4`；原文“验收时尚未提交”保留当时事实，本补充不表示重新执行验收。

| 项目 | 当次版本 |
| --- | --- |
| Go 开发镜像 | `golang:1.26.12-trixie` |
| go-zero / goctl | `v1.11.0` |
| GORM / GORM MySQL 驱动 | `v1.31.2` / `v1.6.0` |
| go-redis | `v9.24.1` |
| MySQL | `mysql:8.4.13.1` |
| Redis | `redis:8.2.13-alpine` |

版本来源为该提交下的 `deploy/backend.Dockerfile`、`backend/go.mod` 与 `deploy/compose.dev.yaml`；验收脚本亦以该提交下的 `scripts/dev.sh` 为准，可通过 `git show 86decf4:<仓库内路径>` 复查。
