# 备忘录嵌套文件夹

## 目标

备忘支持树形文件夹分类：单归属、最多三级嵌套、可重命名；删除文件夹时备忘归「未分类」。

## 数据

- `wb_memo_folder`：`user_id, parent_id(0=根), name, sort, deleted_at…`
- `wb_memo.folder_id` 默认 `0`

## API

- `GET/POST /api/memo-folders`；`PATCH/DELETE /api/memo-folders/:id`
- `GET /api/memos?folderId=`：不传=全部；`0`=未分类；`>0`=该夹（不含子孙）
- 创建/更新备忘可带 `folderId`

## UI

备忘页左侧：全部 / 未分类 / 文件夹树；新建子夹、重命名、删除；编辑备忘可选文件夹。

## 非目标

含下级筛选、拖拽排序（可用 sort 字段，UI 本期可简）。
