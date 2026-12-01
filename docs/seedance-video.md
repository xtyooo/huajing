# Seedance-P 视频生成渠道

本次接入基于 dev `a165765d3`，未发布、未调用真实付费生成。协议依据用户提供的
《Seedance-P系列 视频生成 API》文档。

## 后台配置

| 项目 | 值 |
| --- | --- |
| 渠道类型 | 87 `seedance` |
| 默认地址 | 空；填写控制台提供的平台 `BASE_URL` |
| 密钥 | 控制台创建的 API Key |
| 模型 | 内置 5 个推荐名，可映射平台已开通的任意模型 |
| 端点 | `POST /v1/videos`、`GET /v1/videos/{id}`、`GET /v1/videos/{id}/content` |

推荐模型名仅用于后台展示：

- `seedance2.0-P`
- `seedance2.5-P`
- `seedance2.0-mini-P`
- `seedance2.0-fast-P`
- `seedance2.5-flash-P`

“获取模型”返回上述推荐名，不请求上游。平台是否开放某个模型、分辨率或时长由上游校验，
本地不维护型号能力表。Base URL 可带或不带 `/v1`，网关只拼一次 `/v1/videos`。

## 客户端请求

继续使用标准 `POST /v1/videos` 与 New API 用户令牌。以下为占位示例，不会自动执行。

文生视频：

```json
{
  "model": "my-seedance-720p",
  "prompt": "雨夜霓虹街道，镜头缓慢推进",
  "seconds": 8,
  "resolution": "720p",
  "aspect_ratio": "16:9"
}
```

参考素材：

```json
{
  "model": "my-seedance-720p",
  "prompt": "以图1为人物参考，跟随视频1的节奏跳舞，镜头固定",
  "seconds": 8,
  "resolution": "720p",
  "aspect_ratio": "9:16",
  "image_url": "https://media.example.com/person.png",
  "reference_image_urls": ["https://media.example.com/style.png"],
  "reference_videos": ["https://media.example.com/motion.mp4"],
  "audio_urls": ["https://media.example.com/music.mp3"]
}
```

上游最终使用项目格式 `references`：

```json
[
  {"type": "image", "role": "reference_image", "source": "https://media.example.com/person.png"},
  {"type": "image", "role": "reference_image", "source": "https://media.example.com/style.png"},
  {"type": "video", "role": "reference_video", "source": "https://media.example.com/motion.mp4"},
  {"type": "audio", "role": "reference_audio", "source": "https://media.example.com/music.mp3"}
]
```

首帧 / 首尾帧：

```json
{
  "model": "my-seedance-720p",
  "prompt": "从第一张画面平滑过渡到第二张",
  "seconds": 8,
  "image_url": "https://media.example.com/start.png",
  "reference_image_urls": ["https://media.example.com/end.png"],
  "video_config": {"reference_mode": "start_end"}
}
```

- `start_frame`：恰好一张图片，转换为 `first_frame`。
- `start_end`：恰好两张图片，转换为 `first_frame` + `last_frame`；不得同时提供视频或音频。
- `frame`：一或两张图片，分别转换为 `first_frame` 或 `first_frame` + `last_frame`；
  不得同时提供视频或音频。
- 普通模式（`image`、`auto` 或省略）：按类型转换为 `reference_image`、
  `reference_video`、`reference_audio`。

素材值支持公网 HTTPS URL 或 `asset://<素材ID>`；拒绝 HTTP、`data:`、内嵌凭据、
localhost 和私网地址。Flash 模型仅接受公网 URL 的限制由上游判断。

兼容字段：

- `size` 可传 `1280x720` 这类像素尺寸或 `720p` / `1080p` / `4k` 这类分辨率，
  网关转换为 `aspect_ratio` / `resolution`；与显式字段冲突时返回 400。
  像素尺寸只用于推导画幅，不推导分辨率；启用分辨率价格表时请显式传 `resolution`。
- `generate_audio`、`return_last_frame` 作为可选布尔值原样透传，显式 `false` 保留。
- `callback_url` 不受上游支持，传入会返回 400；请使用轮询查询任务状态。

### 直接使用上游格式

客户端可以直接提交项目格式 `references` 或火山方舟格式 `content`，网关校验结构后原样透传：

```json
{
  "model": "my-seedance-720p",
  "content": [
    {"type": "text", "text": "编辑视频中的场景，保留人物动作"},
    {"type": "video_url", "video_url": {"url": "https://media.example.com/input.mp4"}, "role": "reference_video"}
  ],
  "omni_reference_task_type": "extend",
  "seconds": 8,
  "resolution": "720p",
  "aspect_ratio": "adaptive"
}
```

`references`、`content` 与标准素材字段互斥；`content` 与顶层 `prompt` 互斥。
`references` 为字符串数组时按参考图片别名处理。

### 编辑、延长与样片

- `extend`：必须提供参考视频，`aspect_ratio` 必须为 `adaptive`，`seconds` 为正整数。
- `edit`：必须提供参考视频，`seconds` 必须为 `-1`，`aspect_ratio` 必须为 `adaptive`。
- 含 `draft_task` 的 `content`：时长由样片继承，不得同时传 `seconds`/`duration`。

以上三种请求没有本地可计价的时长，因此仅当后台为该公开模型同时配置了
固定按次价格并启用“跳过秒数”时允许提交；否则返回 400，避免零价或负价计费。
样片生成 `draft: true` 仍按秒计费。

## 查询与缓存

创建成功返回公开任务 ID 和 `queued`；上游 201/202 在适配器内归一为 200。
网关沿用现有 30 秒提交超时；若超时未收到任务 ID，请先查询上游任务列表，
不要直接重复提交，以免产生重复任务或重复扣费。
轮询使用 `GET /v1/videos/{id}`：

- `queued`：20%
- `in_progress`：进行中，进度上限 99%
- `completed`：记录 `metadata.url`，随后进入本地缓存流程
- `failed`：失败，原因脱敏并截断

成片通过 `GET /v1/videos/{upstream_id}/content` 下载，携带任务提交时选中的渠道 Key；
该端点重定向到其他域名时会剥离鉴权。`metadata.url` 只记录在任务私有结果字段中，
不会写入任务公开数据或作为公开地址直接下发。
缓存完成前对外 99%，生成稳定本地地址后才返回 100%。

上游 `usage.total_tokens` 不写入任务计费字段，避免轮询框架按 token 重算并覆盖本地售价；
本渠道只按后台配置的秒数或固定按次价格计费。

## 计费

- 后台启用分辨率价格表：`单价 × 时长 × 分组倍率`，写入绝对额度，不再重复乘秒数。
  启用时必须显式提供可计价分辨率。
- 未启用：返回 `seconds` 倍率，由后台按秒价格计算；固定按次价格通过“跳过秒数”生效。
- 上游默认 Token 单价（含“有/无参考视频”两档）不会自动覆盖本地售价；
  如需区分参考视频成本，请管理员按实际业务设置公开模型价格。
- 时长缺失、冲突、非正数或超过公共上限时，在请求上游和预扣前返回结构化 400。

## 未包含

- 素材库 `/api/v3/assets` 的创建、查询、删除。
- 真人认证 `/api/v3/face-verifications` 与 H5 流程。
- 真实付费生成验证与生产发布。

## 编号

既有 58–81 不变；82–84 继续预留给暂停的官方候选；本次使用 87，计数哨兵顺延为 88。
