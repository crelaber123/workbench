# 收藏：小红书链接解析

## 目标

capture 支持小红书：识别 `source=xhs`，解析分享口令标题/摘要，短链跟重定向并尽量 EnrichMeta；失败至少存链与口令标题。

## 方案

沿用现有管线，扩展 `DetectSource` / `ParseShareText` / 弱标题与前端筛选项。无新表、无新 API。

| 项 | 约定 |
|----|------|
| source | `xhs` |
| host | `xiaohongshu.com`、`xhslink.com` |
| 口令 | 过滤「打开小红书」等 junk；【】或首行作标题 |
| DB | 无需迁移（varchar 已够） |

## 非目标

正文全文、图集批量下载、登录态抓取。
