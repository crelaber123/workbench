# 多主题切换（预设）

## 目标

设置页选择 7 套预设主题；点选即时预览，离开设置页再持久化到 `localStorage`。

## 预设

| id | 名称 |
|----|------|
| `default` | 默认蓝 |
| `dark` | 暗色 |
| `forest` | 墨绿 |
| `sand` | 暖砂 |
| `violet` | 紫罗兰 |
| `graphite` | 石墨灰 |
| `sunrise` | 日出橙 |
| `cyan` | 青瓷 |
| `rose` | 玫瑰 |
| `ink` | 水墨 |
| `sakura` | 樱粉 |
| `amber` | 琥珀 |
| `glacier` | 冰川 |
| `matcha` | 抹茶 |
| `coral` | 珊瑚 |
| `dusk` | 暮色 |
| `starnight` | 星夜 |

## 行为

- 点选：`document.documentElement.dataset.theme` 立即切换。
- 离开设置（unmount）+ `beforeunload`：写入 `workbench.prefs.theme`。
- App 启动：`loadPrefs` → `applyTheme`。
- 纯前端；不改后端。

## 实现要点

- CSS：`html[data-theme="…"]` 覆盖 `:root` 变量；body 渐变/网格改用变量。
- Mermaid：暗色系主题用 `dark`，其余 `default`。
