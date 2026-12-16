# 文档导航

文档按主题存储，阅读顺序由本页提供，重要选择的演变保存在 [关键决策记录](decisions.md)。文件名保持稳定，执行顺序和时间由任务依赖、里程碑及 Git 历史表达。

本次开发入口：[工程基础建设计划](delivery/modules/foundation.md) 中的 E0-A 本地后端基础。实现约定见 [技术方案](engineering/architecture.md)，Makefile 与容器运行约定见 [CI/CD 方案](engineering/ci-cd.md)；Android/后台、远程 CI 和测试部署在后续阶段安排。

运行代码从 [本地后端开发](engineering/local-development.md) 开始，包含 Docker Desktop、Makefile、配置与常见故障说明。

## 推荐阅读顺序

| 顺序 | 文档 | 主要内容 |
| --- | --- | --- |
| 1 | [项目简报](product/brief.md) | 目标用户、产品价值、人员投入、资源约束 |
| 2 | [MVP 需求与验收](product/mvp.md) | 首版范围、用户流程、需求编号和验收条件 |
| 3 | [技术方案与接口约定](engineering/architecture.md) | 当前选型、模块职责、数据状态与接口边界 |
| 4 | [里程碑与任务清单](delivery/roadmap.md) | 当前阶段、总体依赖、任务入口和交付安排 |
| 5 | [工程基础建设计划](delivery/modules/foundation.md) | 初期子任务、估时、检查点和模块验收 |
| 6 | [CI/CD 与部署方案](engineering/ci-cd.md) | 构建、镜像、测试部署、正式交付和回滚 |
| 7 | [发布与运行验收](delivery/release-checklist.md) | 发布条件及验收证据 |

首次加入项目按上述顺序了解全貌；执行工程基础任务时结合模块计划和 CI/CD 方案。阅读顺序不代表任务必须完全串行完成，实际依赖见任务清单。

## 内容维护位置

| 信息 | 主要维护位置 | 其他文档如何引用 |
| --- | --- | --- |
| 产品定位、人员与资源约束 | `product/brief.md` | 摘要和链接，不复制完整约束表 |
| 用户行为、业务规则和验收 | `product/mvp.md` | 使用需求编号和链接 |
| 当前技术选型与架构 | `engineering/architecture.md` | 链接到选型记录，详细部署流程放 CI/CD 文档 |
| 构建、部署和运行流程 | `engineering/ci-cd.md` | 任务引用交付物，发布检查引用验收步骤 |
| 本地启动、配置与故障处理 | `engineering/local-development.md` | 首页直接链接，具体命令以 Makefile 和脚本为准 |
| 总体里程碑及工作包 | `delivery/roadmap.md` | 使用任务编号和链接 |
| 单个模块的子任务与工期 | `delivery/modules/` | 总计划链接到模块计划，不复制详细估时表 |
| 发布验收及执行证据 | `delivery/release-checklist.md` | 模块完成后提供证据链接 |
| 重要决定的背景与变化 | `decisions.md` | 保留历史，当前方案仍以对应主题文档为准 |

技术和范围变化时，先修改主要维护文档，再更新受影响的接口、任务和验收条件；涉及重要取舍时补充决策记录。各文档明确区分已确定、建议和待定内容。

## 新增文档与任务追踪

- 新增模块计划放入 `delivery/modules/`，使用稳定的业务名称，例如后续的 `account.md`；只在实际规划该模块时创建。
- 保留 `R-*`、`T-*`、`INIT-*` 等现有编号，不因文件移动或阅读顺序变化而重新编号。
- 追踪关系为需求编号 → 任务编号 → PR/提交 → 验收证据。
- 任务状态的维护入口以总任务计划中的约定为准。若迁移到 Issue 或项目管理工具，仓库保留入口，避免维护两份状态。
- 文档内部使用相对链接；移动文件时同步修复引用。只有独立执行记录或复盘需要按日期命名，当前需求和方案保持单一版本。

返回 [项目首页](../README.md)。
