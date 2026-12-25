# 视频上传后端源码导读

Android 显示 100% 时，客户端刚刚写完请求体。**上传成功要看 `status=completed` 和 `video_id`，能否播放还要看 `video_status`。** 原件保存成功后，后台才开始转码和生成封面。

第一次读代码，建议打开 [UploadContent](../../backend/internal/logic/video/upload_content_logic.go)，顺着 `Claim → save → writeFile → Verify → inspect → Complete` 读一遍。想先跑通流程，可直接看[本地联调步骤](local-development.md#视频上传联调)。

## 跟着一条视频走一遍

假设用户选了一段 10 MiB 的视频。下面用上传任务 `42` 和作品 `17` 举例，两个 ID 分别由各自的表生成。所有接口都带 `/api/v1` 前缀，图中省略。

```mermaid
sequenceDiagram
    participant App as Android
    participant API as Go API
    participant DB as MySQL
    participant Disk as 视频卷
    participant Worker as 后台转码
    App->>API: POST /uploads 提交文件信息
    API->>DB: 创建或查找上传任务
    API-->>App: id=42, status=pending
    App->>API: PUT /uploads/42/content 发送 MP4
    API->>DB: Claim 领取任务并记录 attempt
    API->>Disk: 流式写入 .part 并计算摘要
    API->>DB: Verify 标记为 verifying
    API->>API: 校验媒体、会话和学校
    API->>Disk: 将 .part 改名为 .mp4
    API->>DB: 同一事务创建作品 17 并完成任务 42
    API-->>App: status=completed, video_id=17
    Worker->>DB: ClaimNext 领取待处理作品
    Worker->>Disk: 读取原件，生成成片和封面
    Worker->>DB: Finish 更新为 private
    App->>API: GET /uploads/42 刷新状态
    API-->>App: status=completed, video_status=private
```

为什么分两张表？如果传到一半断网，用户需要一条可查询、可重试的[上传任务](../../backend/internal/model/video/uploads.sql)。只有原件通过校验且事务提交后，才有一条[作品记录](../../backend/internal/model/video/videos.sql)。`videos.upload_id` 有唯一索引，同一个任务最多生成一条作品。

| 想查什么 | 本例用哪个 ID | 代码入口 |
| --- | --- | --- |
| 上传是否完成、失败后能否重传 | `GET /uploads/42` | [GetUpload](../../backend/internal/logic/video/get_upload_logic.go) |
| 「我的上传」里每条作品的进度 | `GET /uploads`，按账号分页 | [ListUploads](../../backend/internal/logic/video/list_uploads_logic.go) 批量查作品，[item](../../backend/internal/logic/video/common_logic.go) 合并两张表的状态 |
| 重新处理、预览、提审 | `POST /videos/17/retry`、`GET /videos/17/playback`、`POST /videos/17/submit` | [预览和重试](../../backend/internal/logic/video/preview_logic.go) · [审核](../../backend/internal/logic/video/review_logic.go) |

## 第一步　创建上传任务

[路由](../../backend/internal/handler/routes.go)为上传接口挂载 `Session` 中间件。[CreateUploadHandler](../../backend/internal/handler/video/create_upload_handler.go) 解析 JSON，把请求上下文和 `svcCtx.Video` 交给 [CreateUpload](../../backend/internal/logic/video/create_upload_logic.go)。

客户端在 `POST /uploads` 中发送 `client_upload_id`、`school_id`、`description`、`size_bytes` 和 `sha256`。服务端从会话取作者，核对账号当前学校与请求一致且学校仍启用，再用账号里的学校 ID 建任务。字段约定见 [API 定义](../../backend/api/touchvideo.api)。

**如果数据库已经写入，但客户端没收到响应怎么办？** 客户端保留同一个 `client_upload_id` 重发请求。[CreateOrFind](../../backend/internal/model/video/uploads_model.go) 先尝试插入，遇到 MySQL 唯一键冲突后，按 `(user_id, client_upload_id)` 查回原任务。

- 参数一致时返回原任务，包括它当前的状态和已有的作品 ID。
- 通过基本校验和学校校验后，若同一标识对应的大小、摘要、描述或学校与原任务不同，返回 `409 UPLOAD_CONFLICT`。
- 重新选择同一份文件并生成新标识，可以创建新任务。SHA-256 用于核对传输内容，幂等性由任务标识和唯一索引保证。

## 第二步　领取任务并接收文件

[UploadContentHandler](../../backend/internal/handler/video/upload_content_handler.go) 从路径取任务 ID，要求请求体直接携带 `video/mp4`，拒绝带 `Content-Encoding` 的请求。它把 `r.Body` 包装成有大小上限的 `io.Reader`，交给 [UploadContent](../../backend/internal/logic/video/upload_content_logic.go)。

排查慢网络上传时，注意区分[路由超时和连接读写时限](../../backend/internal/handler/routes.go)。文件路由超时为 10 分钟，`NetworkTimeouts` 将连接读取时限设为 8 分钟、写入时限设为 11 分钟。上传请求体需要在读取时限内传完。

### 谁可以写入

服务端先按用户 ID 和任务 ID 查询。只有本人的 `pending` 或 `failed` 任务可以开始写入，其他状态直接返回当前结果。请求通过学校校验后，还要满足以下条件。

| 可能发生的情况 | 代码如何处理 |
| --- | --- |
| 多个用户同时上传 | [CommonLogic](../../backend/internal/logic/video/common_logic.go) 在进程内共享容量为 3 的 `receiving` 通道。名额用完返回 `429 UPLOAD_BUSY`，请求结束后释放名额 |
| 一个账号同时上传两个任务 | [Claim](../../backend/internal/model/video/uploads_model.go) 将 `active_user_id` 设为用户 ID。唯一索引只允许该账号占一个名额，完成或失败后置为 `NULL` |
| 两个请求同时上传任务 42 | `Claim` 只更新仍处于 `pending` 或 `failed` 的行。影响行数为零的请求重新查询任务，避免两个请求都写文件 |
| 旧请求在重试后才结束 | 每次领取生成新的 `attempt`。文件名包含这个标识，后续数据库更新也检查它，旧请求不能改写新尝试的结果 |

因此，同一次上传重试时，**客户端保留 `client_upload_id`，服务端更换 `attempt`**。前者找到原任务，后者区分每次写入。

### 文件如何写入磁盘

`save` 先检查卷上是否还容得下声明的文件大小和额外 32 MiB 空间。`writeFile` 用 `O_EXCL` 创建独占临时文件，随后执行这两行。

```go
hash := sha256.New()
n, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(body, u.SizeBytes+1))
```

- `io.LimitReader` 最多读到声明大小再加 1 字节。假设声明 1,000 字节，读到第 1,001 字节就足以发现超量。外层 `http.MaxBytesReader` 还会限制实际接收量，整份文件上限为 100 MiB。
- `io.MultiWriter` 将同一批字节写入文件和摘要计算器。`io.Copy` 持续搬运数据，内存中只需保留当前缓冲区。
- 字节数符合预期时，代码调用 `f.Sync()`，随后关闭文件并检查错误和摘要。少传通常返回 `UPLOAD_INTERRUPTED`，实际内容与声明不一致可能返回 `CONTENT_MISMATCH`。

### 文件完整后为什么还要解码

摘要相同只能说明收到的内容与声明相符。视频本身可能已经损坏。[Verify](../../backend/internal/model/video/uploads_model.go) 把任务从 `uploading` 改为 `verifying`，实际媒体检查由 [inspect 和 checkMedia](../../backend/internal/logic/video/media.go) 完成。

1. FFprobe 读取封装、时长和轨道。当前允许指定的 MP4 品牌，要求恰好一条 H.264 视频轨，最多一条 AAC 音轨，时长大于 0 且不超过 60 秒，每帧最多 8,847,360 像素。
2. FFmpeg 解码音视频并将输出丢弃，用于发现元数据正常但实际无法解码的文件。上传校验共享一个 `decoding` 名额，等待和检查合计最多 1 分钟。

这部分在上传请求内同步执行，解释了手机进度达到 100% 后为什么还会显示「等待服务端确认」。

## 第三步　保存原件并提交数据库事务

传输期间用户可能退出、修改密码或变更学校。`save` 在媒体检查后再次验证会话和学校，再用 `os.Rename` 将同一卷内的临时文件改名为正式原件。

随后 [Complete](../../backend/internal/model/video/uploads_model.go) 开启一个短事务。它锁定用户记录，复核账号状态、认证版本和学校，插入状态为 `pending_processing` 的作品，再把仍处于 `verifying` 且 `attempt` 匹配的任务改成 `completed`，回填 `video_id` 并释放账号名额。如果最后一步没有恰好更新一行，刚插入的作品也会回滚。

**文件改名和 MySQL 提交之间可能发生故障。** 如果数据库已经提交，连接却在返回结果前断开，直接删除原件会造成作品有记录却无法播放。错误分支会先调用 `Fail`，只有成功将本次尝试标为失败后才删除对应原件。若结果无法确认，就留给清理任务检查引用。代码用 `context.WithoutCancel` 和 `context.WithTimeout` 为失败处理单独留出最多 5 秒，即使客户端断开也能尝试释放上传名额。

## 第四步　生成成片和封面

[服务初始化](../../backend/internal/svc/service_context.go)为所有请求创建共享的 `Video` 依赖。[程序入口](../../backend/touchvideo.go)调用 [Video.Start](../../backend/internal/logic/video/cleanup.go)，先检查 FFprobe 和 FFmpeg，回收中断任务，再启动转码和定期清理两个后台协程。

[worker](../../backend/internal/logic/video/processing.go) 从 MySQL 查询待处理作品。没有任务时等待 2 秒，处理完一条后立即查下一条。[ClaimNext](../../backend/internal/model/video/videos_model.go) 通过条件更新领取作品，写入 `process_key` 后开始转码。执行 FFmpeg 期间不占用数据库事务。

`render` 最多运行 5 分钟。它先生成保持宽高比、宽高均不超过 1280 像素的 H.264 成片，重新校验成片，再从第 1 秒附近提取封面。时长不超过 1 秒时从中间取帧，失败后再尝试首帧。`Finish` 只接受仍在处理且 `process_key` 匹配的结果。

原件、成片和封面保存在 [Compose 的 video_data 卷](../../deploy/compose.dev.yaml)。按开头的例子，文件布局如下，尖括号表示服务端生成的随机值。

```text
/var/lib/touchvideo/videos/
├── 42-<attempt>.mp4
└── processed/
    └── 17-<process_key>/
        ├── preview.mp4
        └── cover.jpg
```

处理成功后作品为 `private`，仅作者可见。作者主动提审后进入 `pending_review`。审核通过后为 `published`，允许已登录的有效同校用户观看。拒绝后为 `review_rejected`，仅作者可回看。下架后为 `taken_down`，[canView](../../backend/internal/logic/video/preview_logic.go) 会拒绝所有新的封面和播放请求，包括拖动进度时发出的分段请求。

## 排查上传失败与恢复

网络断开时，有任务 ID 就先查询 `GET /uploads/{id}`。若创建任务的响应丢失，用原标识和参数重发创建请求。根据返回的两个状态决定下一步。

| 上传状态 `status` | 作品状态 `video_status` | 下一步 |
| --- | --- | --- |
| `pending` 或 `failed` | 尚无作品 | 查看 `error_code` 和 `retryable`。允许重试时沿用原任务，从头发送整个文件 |
| `uploading` 或 `verifying` | 尚无作品 | 等待并刷新，避免重复发送 |
| `rejected` | 尚无作品 | 任务已过期或校验未通过等。按错误原因处理后新建任务 |
| `completed` | `pending_processing` 或 `processing` | 原件已保存，等待后台处理 |
| `completed` | `processing_failed` | 看 `processing_error` 和 `processing_retryable`。允许时按作品 ID 重新处理，缺少原件时需要重新上传 |
| `completed` | `review_rejected` 或 `taken_down` | 查看 `review_reason`，上传和转码均已成功 |

在本地 MySQL 中检查任务和作品的对应关系时，可将下方的 `42` 替换为要排查的任务 ID。使用 `LEFT JOIN` 能保留尚未生成作品的上传任务。

```sql
SELECT u.id AS upload_id, u.status AS upload_status, u.error_code,
       v.id AS video_id, v.status AS video_status, v.processing_error
FROM uploads AS u
LEFT JOIN videos AS v ON v.upload_id = u.id
WHERE u.id = 42;
```

**重启后如何恢复？** [清理任务](../../backend/internal/logic/video/cleanup.go)每 5 分钟运行一次。上传或校验超过 12 分钟未更新时，任务标为可重试的失败。等待上传或失败超过 24 小时未更新时，任务过期。清理文件前会检查活跃写入和作品引用。[转码恢复逻辑](../../backend/internal/logic/video/processing.go)将超时未完成的作品重新排队，并清理失效的转码目录。

当前 Compose 运行单个 API 实例，启动时会直接回收上个进程遗留的任务。扩展到多个实例前，需要让各实例能判断其他实例是否仍在写文件或转码，避免一次重启打断其他实例的工作。

进一步验证可在仓库根目录运行 `make test`。重点看[上传与身份复核测试](../../backend/internal/handler/account/upload_integration_test.go)、[转码恢复测试](../../backend/internal/handler/account/processing_integration_test.go)和[审核权限测试](../../backend/internal/handler/account/review_integration_test.go)。
