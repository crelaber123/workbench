# 工具集扩展

## 目标

在现有 4 个开发工具之上，补齐文本 / 效率 / 转换类常用工具；工具页改为「顶部分组 + 组内工具」；一律 `POST /api/tools/{name}` 并写入 `wb_tool_usage`。

## UI

- 一级 Tab：开发 | 文本 | 效率 | 转换
- 二级：组内工具切换（按钮/小 Tab）
- 今日总览 `TOOL_LABEL` 覆盖全部 `tool` 标识

## 工具清单

| 分组 | tool | 能力 |
|------|------|------|
| 开发 | json / timestamp / base64 / uuid | 保持不变 |
| 文本 | textstat | 字/词/行/字符统计 |
| 文本 | textcase | upper / lower / trim / collapse |
| 文本 | urlcodec | encode / decode |
| 文本 | markdown | MD → HTML（安全，默认不开 raw HTML） |
| 效率 | pomodoro | 返回 workSec/breakSec；计时在前端；调用记 usage |
| 效率 | lottery | 多行选项随机一项 |
| 效率 | unitconv | 长度/重量/温度 |
| 效率 | color | hex ↔ rgb ↔ hsl |
| 转换 | qrcode | 文本 → PNG base64 |
| 转换 | hash | md5 / sha1 / sha256 |
| 转换 | password | 长度 + 字符集生成 |
| 转换 | regex | 匹配与捕获组 |

## API

每个工具独立 `POST /api/tools/{name}`；请求体用 `XxxReq`；成功记 `wb_tool_usage.tool`；无新表/无 SQL 迁移。

## 依赖

- Markdown：`github.com/yuin/goldmark`
- 二维码：`github.com/skip2/go-qrcode`

## 非目标

账号、工具市场、自定义工具、番茄钟服务端持久会话。
