# 账号登录与用户数据隔离

## 决策

- 不开自助注册；管理员在设置页开户
- JWT + `Authorization: Bearer`
- 旧数据归属种子管理员 `admin`
- 业务表用 `user_id`（不用 `tenant_id`）

## 范围

- 表：`wb_user`；memo/tag/favorite/fav_category/fav_tag/tool_usage 加 `user_id`
- API：login / me / 用户管理（admin）；业务接口鉴权 + 按用户过滤
- Web：登录页、token、设置「用户管理」

## 管理员种子

- 用户名：`admin`
- 初始密码：`admin123`（登录后请修改）
