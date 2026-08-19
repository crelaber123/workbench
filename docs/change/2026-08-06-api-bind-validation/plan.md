# API 入参校验 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 全接口绑定校验 + 明确中文错误提示。

**Architecture:** bindmsg 格式化 → BindParamError；request 标签；handler 补齐 bind。

**Tech Stack:** Gin、go-playground/validator/v10

---

### Task 1: bindmsg + BindParamError
### Task 2: request 标签（memo/auth/favorite/life/tool）
### Task 3: 修复零散 Query/忽略绑定的 handler
### Task 4: 测试、编译、重启 API 冒烟
