# TouchVideo

面向校园学生同校互动的短视频项目，首发 Android App，配套运营管理后台。

完整文档入口：[文档导航与阅读顺序](docs/README.md)。文档按产品、技术和交付分类，当前方案在对应主题文档中维护。

当前首批代码：Go/go-zero 模块化单体 + GORM AutoMigrate，Go 工具链与 MySQL/Redis 全部容器化。测试服务器部署后置；任务与验收状态见 [工程基础建设计划](docs/delivery/modules/foundation.md)。

本地准备 Docker/Compose、Make 和 Bash 后，从仓库根目录执行：

```bash
make up
make ps
```

默认 API 地址：`http://127.0.0.1:8080`，提供 `/healthz` 与 `/readyz`。首次自动创建仅供开发使用的 `.env`；`make down` 停止服务并保留数据。环境设置、检查命令和故障处理见 [本地后端开发](docs/engineering/local-development.md)。

| 想了解什么 | 入口 |
| --- | --- |
| 产品定位、首版范围和人员投入 | [项目简报](docs/product/brief.md)、[MVP 需求](docs/product/mvp.md) |
| 技术选型与部署方式 | [技术方案](docs/engineering/architecture.md)、[CI/CD 方案](docs/engineering/ci-cd.md) |
| 当前工作、依赖及下一阶段 | [里程碑与任务清单](docs/delivery/roadmap.md) |
| 工程基础建设的子任务和工期 | [工程基础建设计划](docs/delivery/modules/foundation.md) |
| 发布准备与验收 | [发布检查表](docs/delivery/release-checklist.md) |
| 重要决定的原因与演变 | [关键决策记录](docs/decisions.md) |

当前实现状态和执行顺序以任务计划为准；具体代码与文档改动由 Git 历史追溯。
