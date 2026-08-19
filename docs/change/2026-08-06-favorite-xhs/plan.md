# 小红书收藏解析 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 收藏 capture 支持小红书口令与链接，source=`xhs`。

**Architecture:** 扩展 `server/util/capture` 识别与口令解析；`isWeakTitle` 与前端来源筛选项同步。

**Tech Stack:** Go capture 包、React Favorites 筛选

**Note:** 本 session 直接实现；不强制 commit。

---

### Task 1: DetectSource + ParseShareText + 测试

**Files:**
- Modify: `server/util/capture/source.go`
- Modify: `server/util/capture/og.go`（junkLine、口令）
- Modify: `server/util/capture/extract_test.go` 或新建用例
- Modify: `server/service/favorite.go`（`isWeakTitle`）

**Steps:**
1. host / 原文识别 `xhs`
2. junk 含小红书；ParseShareText 覆盖典型口令
3. 弱标题：`小红书` / `xiaohongshu` / `xhs`
4. `go test ./util/capture/ ./service/ -count=1`

### Task 2: 前端来源

**Files:**
- Modify: `web/src/pages/Favorites.tsx`（及任何 source 文案映射）
- Rebuild static if needed

### Task 3: 冒烟

本地 unit 通过即可；可选 curl capture（若有样例链）。
