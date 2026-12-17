# TouchVideo

面向校园学生同校互动的短视频项目，首发 Android App，配套运营管理后台。

新人先读 [工程基础](docs/delivery/modules/foundation.md)，了解已有能力、代码入口和后续工作，再按下面的步骤启动项目。产品规则在开发对应功能时查阅 [MVP 需求](docs/product/mvp.md)。

本地准备 Docker/Compose、Make 和 Bash 后，从仓库根目录执行：

```bash
make up
make ps
```

默认 API 地址：`http://127.0.0.1:8080`，提供 `/healthz` 与 `/readyz`。首次自动创建仅供开发使用的 `.env`；`make down` 停止服务并保留数据。环境设置、检查命令和故障处理见 [本地后端开发](docs/engineering/local-development.md)。

| 想了解什么 | 入口 |
| --- | --- |
| 项目做到哪里、代码从哪里读 | [工程基础](docs/delivery/modules/foundation.md) |
| 配置环境、修改代码和运行检查 | [本地后端开发](docs/engineering/local-development.md) |
| 产品定位与具体功能 | [项目简报](docs/product/brief.md)、[MVP 需求](docs/product/mvp.md) |
| 其他资料与文档维护方式 | [文档导航](docs/README.md) |

开发时先跑通 `/readyz`，再沿工程基础中的请求链路阅读代码；第一个改动的操作步骤见 [开始修改代码](docs/engineering/local-development.md#开始修改代码)。
