# 本地后端开发

适用范围：本地后端开发、检查与环境复现。已有能力和代码入口见 [工程基础](../delivery/modules/foundation.md)，本文说明如何启动和修改项目。

## 首次启动

宿主机需要 Docker Engine、Docker Compose v2.20 或更新版本、Make 和 Bash。Windows 使用 WSL 2，并在 Docker Desktop 的 `Settings > Resources > WSL Integration` 启用当前发行版。代码放在 WSL 文件系统中即可；宿主机无需安装 Go、goctl、MySQL 或 Redis。

从仓库根目录执行：

```bash
make up
make ps
```

首次运行会从 `.env.example` 创建本地 `.env`，之后保留已有配置。默认 API 地址为 `http://127.0.0.1:8080`；MySQL/Redis 只在 Compose 网络中开放。示例凭证仅用于开发。

`make up` 构建包含源码和 Go 工具链的开发镜像，依次启动数据服务、等待健康检查、执行 AutoMigrate、启动 API 并等待就绪。初次构建需要下载基础镜像和 Go 依赖；后续复用 Docker 构建缓存。修改 Go 源码后再次执行 `make up`，重建应用镜像并更新容器。

依赖就绪等待有超时；构建、依赖启动、迁移或 API 就绪失败时，命令返回非零退出码并停止后续步骤。启动流程保留已有配置与数据卷。

查看接口：

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i -H 'X-Request-ID: local-check' http://127.0.0.1:8080/readyz
```

| 接口 | 成功 | 失败 |
| --- | --- | --- |
| `GET /healthz` | HTTP 200，`data.status` 为 `up` | 进程不可访问时连接失败 |
| `GET /readyz` | HTTP 200，MySQL/Redis 均可访问，`data.status` 为 `ready` | 依赖不可用时 HTTP 503，`code` 为 `DEPENDENCY_UNAVAILABLE` |
| 未定义路径 | 不适用 | HTTP 404，`code` 为 `NOT_FOUND` |

响应包含 `code`、`message`、`data`、`request_id`，并返回 `X-Request-ID` 响应头。有效的传入请求标识会保留；缺失或不符合字符/长度约束时重新生成。错误响应不返回数据库连接细节。

## 开发命令

```bash
make help       # 查看命令与宿主机前提
make ps         # 查看容器运行与健康状态
make logs       # 跟踪日志，Ctrl+C 仅退出日志查看
make down       # 停止服务，保留数据卷
make migrate    # 对已就绪的 MySQL 执行 AutoMigrate
make check      # 容器内格式检查、go vet、单元测试和编译
make test       # 隔离环境集成、故障恢复和持久化验证
make fmt        # 使用容器内 gofmt 格式化源码
make generate   # 使用固定版本 goctl 从 .api 重新生成代码
```

具体命令行为以根目录 [Makefile](../../Makefile) 和 [开发脚本](../../scripts/dev.sh) 为准；后端 CI 复用这些入口。

`make check` 和 `make test` 都会先构建当前源码。测试命令创建 `touchvideo-test-*` 独立 Compose 项目、数据库和数据卷，API 使用随机本机端口；结束时只清理该测试项目。开发环境的数据卷不参与测试清理。集成测试通过 `integration` 构建标签启用，并要求测试环境标记；直接运行普通 `go test ./...` 只运行单元测试。

`make fmt` 和 `make generate` 临时挂载当前仓库的 `backend/`，以宿主机用户身份写入源码。API 定义位于 `backend/api/touchvideo.api`；生成器管理的文件带有 `DO NOT EDIT` 标记。业务逻辑、配置和依赖组装修改各自可编辑文件，生成后检查差异并运行 `make check`。

Go 服务入口为 `backend/touchvideo.go`，迁移入口为 `backend/cmd/migrate/main.go`；两者共用配置与连接代码。模型注册表为空时，迁移日志明确显示跳过；集成测试使用专用模型验证建表、增加字段、重复执行和数据保留。

## 开始修改代码

1. 先运行 `make up`，确认 `/readyz` 返回 200，再沿 [工程基础](../delivery/modules/foundation.md#代码从哪里读) 中的请求链路阅读代码。
2. 接口变化先修改 [API 定义](../../backend/api/touchvideo.api)，执行 `make generate` 并检查差异；手写逻辑放在可编辑文件中。后续业务能力按需放入 `backend/internal/modules/<模块名>/`，由 logic 调用。
3. 新增业务模型时，在 [Models](../../backend/internal/migration/migrate.go) 中注册，由独立迁移入口执行 AutoMigrate；改名、删除和数据转换需单独设计，不能视为自动完成。
4. 修改后执行 `make fmt`、`make check`；涉及数据库、Redis 或启动流程时再运行 `make test`。重新执行 `make up` 验证接口行为，并更新实际受影响的文档。

## 后端 CI

[Backend CI](../../.github/workflows/backend-ci.yml) 在 PR、main 分支收到推送或手动触发时运行，依次执行 `make check`、`make test` 并上传检查日志。精确触发条件和配置以工作流为准。

在 GitHub Actions 中查看对应提交的运行结果和 `backend-ci-logs-*` 附件。验收需覆盖正常运行、失败能正确报错及日志可定位；本地命令通过不等于远端验收完成，验收状态记在工程基础中。

## 配置与版本

运行配置模板是 `backend/etc/touchvideo-api.yaml`。Compose 注入 `MYSQL_ADDR`、`MYSQL_DATABASE`、`MYSQL_USER`、`MYSQL_PASSWORD`、`REDIS_ADDR`、`REDIS_PASSWORD`；Go 加载后校验必填项、连接池和超时设置。数据库密码不写入 YAML。

精确版本直接维护在工程文件中；升级依赖或镜像时修改对应文件，涉及使用方式或兼容要求变化时再更新本指南。

| 项目 | 版本维护入口 |
| --- | --- |
| Go 工具链与 goctl | [开发 Dockerfile](../../deploy/backend.Dockerfile)；Go 版本要求另见 [go.mod](../../backend/go.mod) |
| go-zero、GORM、MySQL 驱动与 go-redis | [Go 依赖声明](../../backend/go.mod)与[依赖校验文件](../../backend/go.sum) |
| MySQL、Redis 镜像 | [开发 Compose 配置](../../deploy/compose.dev.yaml) |

Go 依赖校验值保存在 `backend/go.sum`。开发镜像内包含生成器、依赖缓存及编译工具；正式运行镜像与发布流水线在后续阶段安排。

可以通过 `.env` 修改 `API_PORT`、`API_BIND`、数据库名称和账号等本地设置。端口冲突时更改 `API_PORT` 后重新启动。`ENV_FILE=/path/to/dev.env make up` 可指定其他环境文件；`WAIT_TIMEOUT=300 make up` 可调整服务就绪等待时间，镜像构建和下载耗时不包含在这个等待时间内。

默认开发镜像名为 `touchvideo-backend:dev`，与 Compose 项目名独立，便于隔离测试复用刚构建的镜像。需要同时开发不同代码版本时，为各工作目录设置不同的 `BACKEND_IMAGE`。

MySQL 官方镜像的初始化环境变量只在空数据目录上创建库和账号。已有数据卷时修改 `.env` 密码不会同步修改数据库账号，需使用原账号完成数据库侧修改，再更新应用配置；不要通过删除开发数据卷来掩盖配置不一致。

## 环境复现与常见问题

- Docker 不可用：先启动 Docker Desktop，确认当前 WSL 发行版集成；`docker version` 应同时显示客户端和服务端，`docker compose version` 应成功。
- 镜像或依赖下载失败：检查开发机和 Docker 引擎的网络/代理；修复后重新执行命令，失败不会标记为启动成功。
- 数据库连接失败：通过 `make logs` 检查具体依赖，核对 `.env` 与已有数据库账号。Go 在容器内使用 `mysql:3306` 和 `redis:6379`。
- 就绪检查失败：`make ps` 查看容器健康状态，`make logs` 查看诊断；运行期间停止数据服务会使 `/readyz` 返回 503，`/healthz` 仍可返回 200。
- 停止与恢复：`make down` 保留 MySQL/Redis 命名卷；再次 `make up` 使用原数据。Redis 启用 AOF 持久化。
- 复制到其他主机：准备 Docker/Compose、Make、Bash，获取仓库并准备目标开发配置，再执行 `make up`。使用兼容 CPU 架构的镜像，已有数据通过独立备份恢复迁移。

复现验证可以使用新的检出目录和独立项目名，例如 `COMPOSE_PROJECT_NAME=touchvideo-repro API_PORT=18080 make up`。这会创建单独的开发容器和数据卷；常规 `make down` 也需要指定相同项目名。实际服务器部署、离线分发和生产数据迁移在后续阶段验证。

已有能力与后续工作见 [工程基础](../delivery/modules/foundation.md)，选型背景见 [关键决策记录](../decisions.md)。
