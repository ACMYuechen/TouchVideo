# CI/CD 与部署方案

状态：2026-12-16 已采纳 GitHub Actions + Docker Compose，尚未接入实际流水线。本次只建设 Go/go-zero + GORM 的本地全容器开发环境；Android、React 后台、远程 CI 和自有服务器部署按后续阶段实施。

当前已创建后端骨架、开发镜像、Compose 和 Makefile 命令；Docker Desktop WSL 集成已接通。本地操作说明见 [本地后端开发](local-development.md)，验收状态见 [工程基础建设计划](../delivery/modules/foundation.md)。测试服务器暂不部署；用户侧 React Web 与 Swift/iOS 后续再接入。

## 已采纳的组合

GitHub Actions 负责流程编排；检查和构建优先使用 GitHub 托管 Linux runner；镜像优先评估 GHCR；内网部署通过独立、受控的自托管 runner 执行；应用运行在自有服务器上的 Docker Compose 中。

CI 指每次改动后的检查、测试和构建；CD 后续采用测试环境自动部署、生产由发布负责人选择已验证版本后触发的方式。确定方案不等于流水线已实施。

GitHub Actions 支持按 PR、推送和手动事件执行工作流，并提供托管及自托管 runner；因此现有仓库可直接接入。[GitHub Actions 官方说明](https://docs.github.com/en/actions/get-started/understand-github-actions)。

## 本次本地容器环境与 Makefile

Windows 开发机使用 Docker Desktop 的 WSL 2 引擎，在 `Settings > Resources > WSL Integration` 启用当前发行版；使用 Linux 容器。实施时检查 WSL 内的 `docker version` 能同时访问客户端与服务端，且 `docker compose version` 可执行。[Docker Desktop WSL 官方说明](https://docs.docker.com/desktop/features/wsl/)。

Go 开发服务、MySQL 和 Redis 分别使用镜像，由 Compose 管理网络、服务和数据卷；Go 工具链也包含在开发镜像中。Compose 支持用统一配置启动多个服务，符合本项目的一键开发环境目标。[Docker Compose 官方说明](https://docs.docker.com/compose/)。

| 容器/资源 | 本次安排 |
| --- | --- |
| Go 开发服务 | 固定 Go/goctl 版本，在容器中编译、运行和检查；按需挂载源码，依赖与构建缓存独立管理 |
| MySQL | 固定镜像版本，InnoDB，开发数据库与账号由本地配置初始化，使用独立命名卷 |
| Redis | 固定镜像版本，启用开发数据持久化并使用独立命名卷 |
| 配置 | 提供 `.env.example`；首次启动创建仅用于开发的 `.env`，已有文件不覆盖，真实配置忽略提交 |
| 网络 | 服务间使用 Compose 服务名；API 默认供本机访问，MySQL/Redis 默认只在容器网络可达；后续真机联调再配置访问地址 |

仓库根目录提供以下命令，宿主机无需安装 Go/MySQL/Redis：

| 命令 | 约定行为 |
| --- | --- |
| `make help` | 显示可用命令及环境前提 |
| `make up` | 检查 Docker/Compose，准备本地配置，构建或复用镜像，启动 MySQL/Redis 并等待就绪，执行 AutoMigrate，启动 API 并等待 `/readyz` 成功 |
| `make down` | 停止并移除本项目容器与网络，保留数据卷 |
| `make logs` | 查看本项目服务日志 |
| `make ps` | 查看容器运行与健康状态 |
| `make migrate` | 在容器中运行统一 GORM AutoMigrate 入口；需要 MySQL 就绪，重复执行不得破坏已有数据 |
| `make check` | 在容器中执行格式校验、`go vet`、单元测试和编译，任一步失败返回非零退出码 |
| `make test` | 使用独立测试实例/数据库验证迁移、连接及依赖故障，不清理或覆盖开发数据卷 |
| `make fmt` | 在容器内格式化挂载的 Go 源码，文件保留宿主机用户所有权 |
| `make generate` | 用固定版本 goctl 从 `.api` 生成代码，生成后检查差异 |

`make up` 必须支持从干净检出目录启动，也能在已有开发数据上重复运行；等待有超时，拉取、构建、迁移或就绪检查失败均返回非零退出码。它不只报告“容器已创建”。启动命令不执行删除卷、清空数据库或覆盖现有配置等操作。

本地迁移使用 [GORM AutoMigrate 约定](architecture.md)，不引入版本化 SQL 迁移工具。`make up` 自动调用迁移入口，`make migrate` 用于单独执行；后续 CI 复用检查与迁移入口。

移植到其他兼容 Linux 主机时，准备 Docker Engine、Compose、Make 与镜像/依赖访问能力，获取仓库及目标环境配置后复用启动入口。Docker Desktop 是本地 Windows/WSL 的选择，不要求 Linux 服务器安装 Desktop。配置使用相对路径或命名卷，不绑定当前开发机绝对路径；镜像需匹配目标 CPU 架构。

本次验收使用新的检出目录和独立 Compose 项目复现本地环境，实际服务器验证后置。已有数据另行备份恢复，复制镜像不会复制 MySQL/Redis 数据；离线镜像分发、生产部署配置与生产数据迁移另行规划。

## 自有服务器的连接方式

本节为 E0-C 及后续发布的部署方案，本次不创建 runner、不配置服务器凭证、不执行远程部署。

建议在独立主机或隔离虚拟机运行部署 runner，由它在内网访问测试/生产目标，通过受限部署账号执行固定脚本。构建 Go、React、Android 的工作不占用生产应用主机。

runner 主动连接 GitHub 获取任务，但仍需要能访问 GitHub 所需域名和镜像服务。内网部署不要求向 GitHub 托管 runner 开放生产 SSH。[自托管 runner 网络要求](https://docs.github.com/en/actions/reference/runners/self-hosted-runners)。

```mermaid
flowchart LR
    A[PR] --> B[托管 Linux runner 检查与构建]
    C[main 提交] --> D[完整检查与产物构建]
    D --> E[镜像仓库和发布清单]
    D --> F[Android 测试包]
    E --> G[受控部署 runner]
    G --> H[自有测试服务器]
    H --> I[验证并选定发布版本]
    I --> J[生产部署入口]
    J --> K[自有生产服务器]
```

公开代码仓库不直接绑定具有内网或生产权限的持久 runner。若当前仓库公开，部署 runner 建议绑定到独立、限制写入人员的私有部署仓库，只接收核验过的发布清单；PR 在托管 runner 上运行。GitHub 也提示公开仓库的 fork PR 可能使自托管 runner 执行危险代码。[自托管 runner 使用条件](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/add-runners)。

代码仓库若为私有，也要限制能修改部署工作流的人员。runner 标签仅用于路由，不能代替权限隔离。测试与生产使用不同部署身份；生产 runner 所在环境不运行 PR 或任意分支构建。

## 环境与数据安排

| 环境 | 运行内容 | 数据与凭证 |
| --- | --- | --- |
| 本地开发（本次） | 容器内 Go 工具链/API、MySQL、Redis，由 Makefile + Compose 启动 | 独立开发配置与持久化数据卷；React 后续接入 |
| CI | 编译测试、必要的临时 MySQL/Redis | 独立测试数据，不接入生产数据库 |
| 自有测试环境 | API、Worker、运营后台及测试数据实例 | 测试域名、测试视频资源及独立账号 |
| 自有生产环境 | 已验证的应用镜像、正式数据实例 | 独立凭证、持久化目录、备份和告警 |

建议测试与生产使用不同主机或虚拟机。共享物理机时仍需记录资源争用和主机故障影响两个环境的限制。生产 MySQL/Redis 不随应用 Compose 发布一起重建；可以使用独立服务或单独的容器配置，但数据目录、升级和恢复由专人管理。

MySQL 备份保存到不同故障域，并定期恢复验证；需要时间点恢复时配置相应日志与保留策略。Redis 按是否包含不可丢失状态确定持久化及恢复方式。先填写可接受的数据损失和恢复时间，再据此安排备份频率。

Docker 官方提供单服务器 Compose 生产部署方案。它适合初期明确的单机部署，但本方案不承诺主机故障自动切换或更新零中断；有这些目标时需要额外的副本、流量切换与恢复设计。[Compose 生产部署](https://docs.docker.com/compose/how-tos/production/)。

## 流水线与检查范围

| 阶段 | 触发与内容 | 产物或结果 |
| --- | --- | --- |
| PR 检查 | 按变更范围运行 Go、React、Android 检查；共享契约或构建配置改动触发相关模块 | 检查报告、必要的调试 APK；不使用正式签名或部署凭证 |
| main 构建 | 合并后对该提交重新执行相关检查，构建部署镜像和测试包 | 提交 SHA、镜像摘要、APK 及文件校验值 |
| 测试部署 | 接收通过检查的 main 发布清单，串行部署到测试环境 | 健康检查、业务冒烟结果、当前环境版本记录 |
| 生产发布 | 发布负责人选定已在测试环境验证的版本，触发受控部署 | 同一镜像摘要、迁移与配置记录、验证结果 |
| Android 正式交付 | 选择已检查的源码版本，受控构建并签名，再验证正式产物 | 带版本号的签名 APK；渠道需要时另产 AAB |

检查项在模块存在时接入。当前 Go 骨架已具备容器内检查与集成验证，接入 CI 时复用这些入口；未创建的客户端模块不提前配置空检查，不把跳过检查视为该模块已通过。

| 模块 | 首批检查建议 | 后续增加条件 |
| --- | --- | --- |
| Go | 格式检查、`go vet`、单元测试、编译；涉及持久化时用临时 MySQL/Redis 验证关键路径及迁移 | 并发逻辑增加竞态检查；上线前完成真实负载压测 |
| React 后台 | 按锁定文件安装依赖、lint、实际使用 TypeScript 时执行类型检查、关键交互测试、生产构建 | 核心流程就绪后增加审核和下架的端到端验证 |
| Android | Gradle Wrapper、lint、本地单元测试、调试构建 | 发布候选增加设备测试、真实视频 SDK 与弱网验证 |
| 部署配置 | Compose 配置校验、镜像启动、健康检查、AutoMigrate 结果与模型提交检查 | 生产开放前演练失败回滚和备份恢复 |

Go、Node、JDK、Gradle、Android SDK、MySQL/Redis 镜像使用明确版本，并随工程配置维护。按锁定文件和平台缓存依赖；不要把凭证放入缓存。PR 新提交可取消旧的检查，同一环境的部署需要串行，不能直接取消正在执行的数据库迁移。

## 镜像、配置和回滚

GHCR 可保存容器镜像，并支持按摘要拉取；仓库内 Actions 发布可使用相应权限的 `GITHUB_TOKEN`。服务器拉取私有镜像需要配置独立的读取凭证。[GHCR 使用说明](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。

GHCR 是候选镜像仓库，先在实际服务器验证登录、上传及冷拉取耗时。若网络不满足交付需要，再选择双方可访问的其他镜像服务或自建仓库；自建时还需负责认证、TLS、存储、备份和清理。不要把服务器能访问 GitHub 网页当作所有依赖和镜像都可下载的证据。

建议发布步骤：

1. CI 以提交 SHA 标识 Go API/Worker、React 后台镜像，记录不可变镜像摘要、目标 CPU 架构和构建结果。
2. 发布清单关联提交、镜像摘要、配置版本、GORM 模型对应的提交及 AutoMigrate 执行记录。测试完成后生产使用同一摘要，不重新构建镜像或依赖可变的 `latest`。
3. 部署前核验来源仓库、允许的镜像名称、main 提交及对应 CI 结果；在目标环境锁内记录当前成功版本。
4. 在环境锁内由独立步骤串行执行统一 AutoMigrate 入口，失败即停止后续部署。字段改名、删除和数据转换按实际变更设计额外操作；不能假设 AutoMigrate 自动清理旧结构，或所有 DDL 都会整体回滚。先验证新旧应用兼容性，再更新应用。
5. 更新应用，执行进程健康、外部 HTTP 和核心业务冒烟检查。服务刚启动不等于业务已可用。
6. 检查成功才更新成功发布记录；失败时标记发布失败，根据数据库兼容性恢复上一镜像和配置，或执行预先演练的修复方案。应用回滚不自动撤销数据库结构及已写入数据。

React 后台建议使用同源 `/api` 路径或运行时注入的非敏感配置，使同一构建可用于测试和生产。若改用构建时固化环境地址，则必须将不同环境的构建分别验证，不能继续宣称是同一产物晋级。

## Android 签名与分发

Android 可通过 Gradle Wrapper 在命令行构建；正式安装包需要正确签名。APK 适合直接安装测试，AAB 是否生成取决于实际渠道。[Android 命令行构建](https://developer.android.com/build/building-cmdline)、[Android 签名说明](https://developer.android.com/studio/publish/app-signing)。

- PR 的调试 APK 用于开发验证；持续内测需要固定的测试签名，避免每次构建生成不同密钥导致无法覆盖安装。
- 测试版与正式版建议使用不同应用标识或变体，分别连接对应服务环境；记录 API 配置、`versionCode`、`versionName` 和源码提交。
- 正式签名密钥、密码和别名只供受控签名任务使用，构建后清理临时材料；密钥另有独立备份，不能只保存在某位开发者电脑或 CI 配置中。
- 验证正式包的安装、覆盖升级和核心播放流程，再分发同一个已验证文件，不能只测调试包。
- 团队内部可从有权限的构建产物入口下载；校园测试用户需要另选受控分发渠道。自动产包与应用商店审核发布分别安排。

## 权限、套餐与费用

CI 默认只读仓库，发布镜像或部署时才授予对应权限；第三方 Actions 固定到已核验的提交。部署账号使用独立密钥、固定主机指纹和受限命令，不给通用构建任务生产数据库权限。[GitHub Actions 安全配置](https://docs.github.com/en/actions/reference/security/secure-use)。

生产建议手动触发已验证版本；如果套餐支持，可以增加环境审核人。环境密钥、部署分支限制和审核人的可用范围与仓库可见性、套餐有关，实施前逐项核对。手动按钮本身不能替代权限控制；若现有套餐无法满足所需隔离，则通过受限私有部署仓库或发布负责人在受控主机执行同一脚本，生产凭证不放进通用构建流程。[GitHub 环境与部署保护](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)。

预算分别记录托管 runner 用量、构建产物与镜像存储、自有执行机资源、备份和维护时间，按当前套餐核算，不把自有服务器视为零成本。建议普通测试产物保留 7～14 天，正式版本按发布与回滚需要保留，并设置容量告警。[GitHub Actions 计费说明](https://docs.github.com/en/billing/concepts/product-billing/github-actions)。

## 实施顺序与待填信息

| 阶段 | 交付内容 | 关联任务 |
| --- | --- | --- |
| E0-A：本地后端基础（本次） | 全容器 Go/MySQL/Redis、AutoMigrate、Makefile 和本地复现检查；不接远程部署 | T-05 的本地部分；INIT-01～04、INIT-07/10 的本地部分 |
| E0-B：客户端与基础 CI | 后端 PR 检查先接入；Android/后台就绪后补充实际检查和构建产物，故意失败能阻断构建 | INIT-05～08 的对应部分 |
| E0-C：测试部署 | 核实服务器与镜像仓库，main 发布清单、部署与健康检查、Android/后台联调 | INIT-02（服务器）、INIT-09、INIT-10（完整） |
| 对外测试准备 | 自有数据服务备份恢复、生产部署和回滚、正式签名与安装升级 | T-13、T-14 |

建议将工作流拆为检查、镜像构建、测试部署、生产发布和 Android 正式交付；应用仓库与私有部署仓库的实际归属取决于权限方案。部署脚本与 Compose 配置进入版本控制，工作流调用同一套脚本，避免只能在 CI 页面中复现操作。

按阶段补齐以下信息，不将后续服务器资源当作当前本地开发的前置条件：

- 本次：Docker Desktop WSL 集成、Make、Go/goctl/go-zero/GORM 与 MySQL/Redis 兼容版本、镜像及 Go 依赖源连通性、本地端口与卷配置。
- 基础 CI 接入前：GitHub 仓库可见性、套餐、工作流权限、维护人员、构建工具与产物格式。
- Android/后台接入前：Node/JDK/Gradle/SDK 等工具链与依赖源、应用标识、测试包签名及设备联调方式。
- 测试部署前：服务器系统、CPU 架构、容量与访问路径，镜像仓库连通性和读取权限，独立部署执行机或隔离虚拟机、部署 runner 权限及发布清单。
- 生产发布前：测试/生产隔离、生产数据目录与备份恢复目标、正式签名与分发、发布和运维负责人。

验收记录汇总到 [发布与运行验收](../delivery/release-checklist.md)，任务安排见 [里程碑与任务清单](../delivery/roadmap.md)。
