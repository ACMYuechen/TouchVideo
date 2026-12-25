# 本地后端开发

适用范围：本地后端开发、检查与环境复现。已有能力和代码入口见 [工程基础](../delivery/modules/foundation.md)，本文说明如何启动和修改项目。

## 首次启动

宿主机需要 Docker Engine、Docker Compose v2.20 或更新版本、Make 和 Bash。Windows 使用 WSL 2，并在 Docker Desktop 的 `Settings > Resources > WSL Integration` 启用当前发行版。代码放在 WSL 文件系统中即可；宿主机无需安装 Go、goctl、MySQL 或 Redis。

从仓库根目录执行：

```bash
make up
make ps
```

首次运行会从 `.env.example` 创建本地 `.env`。`make up` 在缺少 `AUTH_SECRET` 时自动追加一个随机密钥，保留已有配置。默认 API 地址为 `http://127.0.0.1:8080`。MySQL/Redis 只在 Compose 网络中开放。示例凭证仅用于开发。

`make up` 构建开发镜像，等待 MySQL 和 Redis 健康后启动 API。API 在监听端口前按顺序迁移已注册的模型，任一迁移失败就停止启动。初次构建需要下载基础镜像、Go 依赖和 FFmpeg，后续复用 Docker 构建缓存。修改 Go 源码后再次执行 `make up` 更新容器。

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

## 邮箱登录联调

默认关闭外发邮件，发码会返回 HTTP 503 和 `EMAIL_SEND_FAILED`。`make test` 使用假邮箱和隔离数据服务，可以直接跑通登录流程。

真实收信时，在本地 `.env` 设置 `EMAIL_MODE=smtp`、`EMAIL_FROM` 和 `EMAIL_PASSWORD`，再执行 `make up`。默认连接 QQ 邮箱的 `smtp.qq.com:465`，密码字段填邮箱开启 SMTP 后生成的授权码。密钥和授权码只保存在本机，替换 `AUTH_SECRET` 会使已发验证码和已有会话失效。

1. 向 `POST /api/v1/auth/email-codes` 发送 JSON `{"email":"你的邮箱","purpose":"login"}`。收到邮件后，用同一邮箱和 6 位字符串 `code` 请求 `POST /api/v1/auth/login/code`。首次成功时自动注册。
2. 用返回的 `data.token` 设置请求头 `Authorization: Bearer <token>`。查询 `GET /api/v1/users/me`，或带此请求头发码，正文只传 `{"purpose":"set_password"}`。用新验证码和 `new_password` 请求 `PUT /api/v1/users/me/password`。
3. 设置或重置密码后，各设备需要重新登录。找回密码使用 `reset_password` 用途。字段和路径见 [API 定义](../../backend/api/touchvideo.api)，密码长度、验证码时效、限流和会话期限见 [Auth 配置](../../backend/etc/touchvideo-api.yaml)。

本地直连时按请求来源 IP 限流。同一邮箱的不同用途共用发信冷却时间，更换用途前需等冷却结束。

## Android 本地联调

用 Android Studio 打开仓库内的 [apps/android](../../apps/android/)，准备 JDK 17、Android SDK Platform 36 和 Build Tools 36.0.0。使用项目自带的 Gradle Wrapper。先在仓库根目录执行 `make up`，真实收信按上节配置。发信凭证只放在后端。

1. 连接开启 USB 调试的手机并允许本机调试，或启动模拟器。执行 `adb devices` 确认设备状态为 `device`。Windows 连接手机、WSL 运行后端时，在 WSL 使用 `adb.exe`。
2. 执行 `adb reverse tcp:8080 tcp:8080`，让调试版访问本机 API。右侧端口对应后端的 `API_PORT`。
3. 在 Android Studio 运行 `app`，或在 `apps/android/` 执行 `./gradlew assembleDebug`，再执行 `adb install -r app/build/outputs/apk/debug/app-debug.apk`。Windows 终端使用 `gradlew.bat`。在手机上确认安装后打开 TouchVideo。

**手机提示连接失败时**，先在电脑执行 `curl http://127.0.0.1:8080/readyz`。若服务正常，执行 `adb reverse --list` 检查端口转发。USB 重连或 ADB 重启后转发可能丢失，此时重新执行第 2 步，再在原页面重试，无需重装或清除数据。

在 `apps/android/` 执行 `./gradlew testDebugUnitTest lintDebug` 检查客户端。单元测试使用模拟接口，无需设备或真实邮件。真机验收见 [Android 邮箱登录开发说明](../delivery/records/2026-12-22-android-email-login.md#验收要点)。

### 选校联调

登录后打开「我的账号 → 我的学校」。在 [API 配置](../../backend/etc/touchvideo-api.yaml) 的 `Schools` 中维护本地测试名单，修改后执行 `make up` 并重新打开「我的学校」。学校 ID 必须唯一，改名时保留 ID，停用时将 `Enabled` 设为 `false`。已选账号可在原学校停用后重选。请用测试账号验证确认操作。

### 视频上传联调

在「我的账号 → 上传视频」选择一段 [符合本地规则的 MP4](../delivery/records/2026-12-22-video-upload.md#本地上传规则)，预览、填写描述并确认学校。上传期间保持在前台。进度到 100% 后等待服务端确认，再到「我的上传」刷新。中断后重新进入上传页，客户端会按账号查原任务，允许重试时从头发送。

**首次升级执行 `make up` 后，已有待处理作品也会自动转码。** 当前只运行一个 API 实例，启动时回收中断的任务，使用镜像内置的 FFprobe 和 FFmpeg 逐条处理。上传完成后在「我的上传」点「刷新」。处理成功的作品默认仅自己可见，可点开预览、暂停和拖动进度。升级前已处理但未主动提交的作品也保持私有。处理失败时按提示重新处理，原件缺失时需要重新上传。

MySQL 的 `uploads` 记录上传结果，`videos` 记录处理状态。原件存放在 `video_data` 卷的 `/var/lib/touchvideo/videos`，成片和封面在其 `processed/` 子目录。保留卷重建容器会保留这些文件。转码前要求卷上至少有 96 MiB 可用空间。

`make test` 使用隔离卷验证上传、处理重试、并发审核、同校访问、下架后分段读取被拒和重建容器后的文件保留。可用 `TOUCHVIDEO_SLOW_UPLOAD=1 make test` 追加 100 MiB、2 Mbit/s 的上传测试，约多用 7 分钟。

### 视频审核联调

1. 在 Android 用测试账号登录并设置密码，从「我的账号」或 `GET /api/v1/users/me` 的返回值确认账号 ID。在仓库根目录 `.env` 设置 `ADMIN_USER_IDS` 并执行 `make up`。多个已有账号 ID 用英文逗号分隔，留空时无人有审核权限。
2. 使用 Node.js 22.12+ 在 [apps/admin](../../apps/admin/) 执行 `npm ci` 和 `npm run dev`，打开终端显示的本机地址，用管理员邮箱和密码登录。默认代理到 `http://127.0.0.1:8080`。后端改端口时可用 `API_PROXY_TARGET=http://127.0.0.1:8081 npm run dev`。后台只在内存保存会话，刷新浏览器需重新登录。执行 `npm run build` 做类型检查并构建。
3. 用作者账号在「我的上传」确认学校并提交审核。后台刷新后预览并处理，拒绝和下架时填写原因。作者刷新查看结果。作品状态和操作记录分别存入 `videos` 和 `video_reviews`。
4. 用同校、异校测试账号分别请求 [封面与播放接口](../../backend/api/touchvideo.api)，带各自的 Bearer 会话。已发布作品的同校播放请求带 `Range: bytes=0-99` 应返回 206，异校或下架后的相同请求应返回 404。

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
make generate   # 从 .api 初始化新接口分组
make model      # 从 backend/internal/model/<模块>/*.sql 初始化同目录下的模型
```

具体命令行为以根目录 [Makefile](../../Makefile) 和 [开发脚本](../../scripts/dev.sh) 为准；后端 CI 复用这些入口。

`make check` 和 `make test` 都会先构建当前源码。`make test` 创建 `touchvideo-test-*` 独立 Compose 项目、数据库和数据卷，API 使用随机本机端口。结束时只清理该测试项目，保留开发数据卷。集成测试通过 `integration` 构建标签启用，并要求测试环境标记。宿主机已安装 Go 时，可从仓库根目录运行 `go -C backend test ./...` 执行单元测试。

`make fmt`、`make generate` 和 `make model` 共用容器工具链，以宿主机用户身份写入 `backend/`。首次构建后可离线运行，无需启动数据服务。

[API 模板](../../backend/tpls/api/) 和 [模型模板](../../backend/tpls/model/) 只用于首次初始化。两个生成命令都跳过已有模块，保留同名文件。后续手动扩展代码，避免直接在源码目录运行 goctl 覆盖手写逻辑。

## 新增或修改模型

1. 在 `backend/internal/model/<模块>/` 编写 MySQL 表定义，参见 [users.sql](../../backend/internal/model/account/users.sql)。执行 `make model` 在同目录生成 Go 模型，包名与模块目录名一致。已有 Go 文件的目录会被跳过，后续新增表和字段时手动维护 SQL 和 Go 代码。
2. 核对可空字段类型、GORM 标签和索引。SQL 的 `COMMENT` 只生成注释，AutoMigrate 以 Go 模型为准。自定义查询写在 `*_model.go`，参见 [users_model.go](../../backend/internal/model/account/users_model.go)。
3. 在 [migration.Run](../../backend/internal/migration/migrate.go) 注册模型构造函数，在 [ServiceContext](../../backend/internal/svc/service_context.go) 组装模型和依赖。执行 `make up` 验证。开发配置默认开启 `MySQL.AutoMigrate`，关闭后可用 `make migrate` 单独迁移。改名、删除和数据转换需要单独设计。

## 开始修改代码

账号接口的业务流程放在 [logic/account](../../backend/internal/logic/account/)。handler 将请求上下文和 `svcCtx.Account` 传入对应的 logic。共享逻辑写在 [common_logic.go](../../backend/internal/logic/account/common_logic.go)。`CommonLogic` 由所有请求共用，当前用户和请求 ID 只放在请求上下文中。

1. 先运行 `make up`，确认 `/readyz` 返回 200，再沿 [工程基础](../delivery/modules/foundation.md#代码从哪里读) 中的请求链路阅读代码。
2. 修改 [API 定义](../../backend/api/touchvideo.api)。新分组执行 `make generate`，已有分组手动扩展。新 handler 使用 `httpx.Parse` 解析请求，业务校验按需补充。手动同步[路由](../../backend/internal/handler/routes.go)、[请求响应类型](../../backend/internal/types/types.go)和[服务依赖](../../backend/internal/svc/service_context.go)。
3. 表结构变化时按 [新增或修改模型](#新增或修改模型) 更新定义和模型。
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
- 停止与恢复：`make down` 保留 MySQL、Redis 和视频文件的命名卷；再次 `make up` 使用原数据。Redis 启用 AOF 持久化。
- 复制到其他主机：准备 Docker/Compose、Make、Bash，获取仓库并准备目标开发配置，再执行 `make up`。使用兼容 CPU 架构的镜像，已有数据通过独立备份恢复迁移。

复现验证可以使用新的检出目录和独立项目名，例如 `COMPOSE_PROJECT_NAME=touchvideo-repro API_PORT=18080 make up`。这会创建单独的开发容器和数据卷；常规 `make down` 也需要指定相同项目名。实际服务器部署、离线分发和生产数据迁移在后续阶段验证。

已有能力与后续工作见 [工程基础](../delivery/modules/foundation.md)，选型背景见 [关键决策记录](../decisions.md)。
