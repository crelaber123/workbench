# API 入参校验与明确错误提示

## 目标

所有业务接口入参经 `XxxReq` + `bind.*` 校验；失败时返回**可读中文明细**（字段 + 原因），不再统一「参数错误」。

## 方案

1. **`util/bindmsg`**：将 Gin/validator/`json.UnmarshalTypeError` 等转为中文（多字段用 `；` 拼接）。
2. **`response.BindParamError`**：`message` 使用 `bindmsg.Format(err)`，`code` 仍为 `400`。
3. **`api/request/*`**：为必填、枚举、`gt`/`gte`/`oneof`、长度等补 `binding` 标签；数字类型靠 JSON 反序列化拒文字。
4. **补齐绑定**：Habit 列表/统计/取消打卡、Anniversary 列表、Ledger 分类列表、MediaProxy 等改为 `bind.*`，禁止忽略 `ShouldBind*` 错误。
5. **URI `!Valid()`**：回「ID 须为正整数」。

## 非目标

- 不改业务错误码体系；领域校验仍在 service。
- 不强制备忘标题必填（允许空标题）。
- 前端表单 UX 另议。

## 验证

- 单元测试：`bindmsg.Format`（required / oneof / 类型不匹配）。
- 手工：`amount:"abc"`、缺 `title`/`day` 等返回明确文案。
