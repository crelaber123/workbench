# 备忘文件夹 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 备忘嵌套文件夹（单归属、重命名、删夹归未分类）。

**Architecture:** `wb_memo_folder` 邻接表 + `wb_memo.folder_id`；用户隔离；列表按 folderId 精确筛选。

**Tech Stack:** Go/GORM、React、MySQL 迁移 SQL

**Note:** SQL 须用户确认后执行；本 session 直接实现代码。

---

### Task 1: SQL + model/dao/service/api

### Task 2: 备忘 list/create/update 支持 folderId

### Task 3: 前端文件夹树 + 筛选 + 编辑归属

### Task 4: 用户确认执行 SQL → 冒烟
