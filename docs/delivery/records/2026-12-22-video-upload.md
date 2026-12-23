# Android 视频选择与上传

2026-12-22 创建，2026-12-23 完成本地开发与自动化验证，待真机验收。对应 [R-02 上传](../../product/mvp.md#需求清单)，接续[账号选校](2026-12-22-campus-selection.md)。

## 本步交付

用户从 Android「我的账号」进入「上传视频」，从相册选一段视频，预览并填写描述，确认学校后上传。服务端校验并保存成功后，作者能在「我的上传」看到“已上传，待处理”，重启应用后仍可查询。

本步仅在本地联调，作品只对作者显示。转码、生成封面、审核和公开播放分别留给后续发布与内容流开发。

## 本地上传规则

- 单次上传一个 MP4，视频编码 H.264，音频可选 AAC。时长大于 0 且不超过 60 秒，文件不超过 100 MiB。描述选填，最多 100 字。预览使用本地视频画面。服务端限制每帧不超过 8,847,360 像素（4096 × 2160），以控制解码内存。
- 未选校或原学校停用时引导选校。服务端从会话确定作者，从账号读取学校。上传期间学校发生变化，需要重新确认。已完成的作品保留原学校。
- 首版前台单文件上传，失败后支持手动整文件重传。暂缓后台上传、分片续传、拍摄和剪辑。

## 上传流程

**进度到 100% 只表示客户端写完请求体。** 此时显示“等待服务端确认”。只有服务端返回已完成状态和作品 ID，页面才显示“已上传，待处理”。

| 接口（统一前缀 `/api/v1`） | 两端约定 |
| --- | --- |
| `POST /uploads` | Android 提交随机 `client_upload_id`、文件大小、SHA-256、描述和待确认学校。服务端核对学校，按作者与该标识建立唯一索引。重复创建返回原任务，同标识不同参数返回 409 |
| `PUT /uploads/{id}/content` | 直接发送 `video/mp4` 文件流。MySQL 条件更新保证只有一次尝试能写入。并发提交返回当前状态，已完成则返回原作品 ID |
| `GET /uploads/{id}`、`GET /uploads` | 只允许本人查询任务或列表，返回状态、失败原因和是否允许重传。每次请求使用独立的 `X-Request-ID` 排查问题 |

### Android 如何恢复上传

1. 从[系统选片器](https://developer.android.com/reference/androidx/activity/result/contract/ActivityResultContracts.PickVisualMedia)取得 URI，通过 [ContentResolver](https://developer.android.com/reference/android/content/ContentResolver#openInputStream(android.net.Uri)) 在后台线程分块复制到应用私有目录，边复制边计数和计算摘要。超限、权限失效或空间不足时停止并清理残留。
2. 发请求前按账号保存提交标识、参数和文件引用，拿到任务 ID 后补存。OkHttp `RequestBody` 流式写出，限制进度刷新频率。页面旋转复用 ViewModel，切换账号停止传输并隔离任务。
3. 断网、超时、5xx 或重启后先查任务。若创建响应丢失，用原标识重新创建。上传或校验中等待，已完成直接展示，允许重试才重传。取消时停止本地发送，再查服务端结果，避免把已保存的作品报为失败。
4. 401 提示原账号重新登录，413 或格式不合格提示换文件，429 按服务端提示等待。即使响应体为空，也能按 HTTP 状态提示。成功或放弃时删除私有副本，再次进入上传页时清理超过 24 小时的草稿。若副本丢失，重选后核对摘要，换文件则新建任务。

### Go 如何接收和保存

1. 校验会话和任务归属，每个账号限一个并发上传，本地最多同时接收 3 个文件、解码 1 个文件。检查剩余磁盘空间，由服务端生成每次尝试的独立文件路径，存入[非公开目录](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)。日志只留请求与任务标识、耗时、字节数和错误码。
2. 仅文件路由设置 `WithMaxBytes(100 << 20)`。[go-zero 中间件](https://github.com/zeromicro/go-zero/blob/v1.11.0/rest/handler/maxbyteshandler.go)只检查声明长度，再用 [MaxBytesReader](https://pkg.go.dev/net/http#MaxBytesReader) 限制实际读取量。拒绝压缩请求体，边写临时文件边核对字节数和摘要。
3. 用 [ffprobe](https://ffmpeg.org/ffprobe.html) 核验封装、音视频轨和时长，再用 [FFmpeg 空输出](https://ffmpeg.org/ffmpeg-formats.html#null)解码检查损坏。仅允许本地输入，校验超时终止子进程。
4. 校验通过后在同一卷内原子改名，再用 MySQL 事务复核账号、学校和写入版本，创建作品并标记完成，作品表对任务 ID 加唯一约束。单实例启动时回收中断的写入，运行中每 5 分钟扫描超过 12 分钟的写入及 24 小时未重试的任务。先使旧写入版本失效，再清理无活跃写入、无作品引用的残留文件。

保留[账号客户端](../../../apps/android/app/src/main/java/com/touchvideo/app/account/AccountApi.kt) 15 秒和 [Go 默认请求](../../../backend/etc/touchvideo-api.yaml) 5 秒的设置。文件上传的客户端总超时为 11 分钟、写超时 30 秒、读超时 90 秒，服务端路由超时 10 分钟、媒体校验上限 60 秒。[go-zero 按最长路由超时设置共享连接读写时限](https://github.com/zeromicro/go-zero/blob/v1.11.0/rest/engine.go)，收包窗口约 8 分钟。

## 2026-12-23 本地验证

按原计划先验证媒体工具，再实现任务和文件保存、Android 上传与恢复，最后联调。首轮没有连接手机，先用合成样片验证。原估时为 1 人全职 7～10 个工作日，含真机验收。

- [服务端集成测试](../../../backend/internal/handler/account/upload_integration_test.go) 使用隔离的 MySQL、Redis 和视频卷。1 MiB、60 秒样片上传通过。重复提交只生成一条作品，同校和异校账号均不可访问。模拟改名后写库失败，文件被回收，随后重试成功。`make check` 和 `make test` 通过，已验证未知长度超限 1 字节、传输期间换校或退出登录，以及保留卷重建后的作品和原件。
- 100 MiB 样片按 2 Mbit/s 限速，耗时 420.06 秒，Go 进程峰值常驻内存约 28 MiB，API 容器峰值约 85 MiB。样片为 320 × 180、10 fps 的 60 秒纯色视频，用 MP4 空闲块补足大小。单独复测探测和解码用时 186 毫秒，实际手机高码率视频的耗时待测。
- 在临时容器中补测了磁盘写满和子进程超时，均返回预期错误。H.264 加 AAC 样片通过，纯音频、61 秒和损坏的视频均未通过。
- Android 调试包构建和签名验证通过，18 项单元测试通过，Lint 只有 6 条依赖更新提示。[客户端测试](../../../apps/android/app/src/test/java/com/touchvideo/app/video/UploadTest.kt) 覆盖副本丢失、响应丢失、停止发送和进度确认。
- Android 网络层在 JVM 上对接隔离 API，上传后按原任务查询和读取列表通过。临时 Robolectric 测试覆盖 Android 8 和 15 的账号入口、上传页、记录展示及返回操作，使用模拟接口。
- **待真机验收**。连接手机后按[联调步骤](../../engineering/local-development.md#视频上传联调)验证系统选片、播放预览、旋转、切后台、断网和重启恢复。还需实测手机空间不足及真实复杂视频的解码耗时。
