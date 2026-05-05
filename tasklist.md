# Implementation Task List

Feature: Couple Emotion Journal
Date: 2026-05-05

## Phase 1: Project Setup

- [x] 1.1 初始化后端 Go 项目结构（go.mod、main.go、目录结构）
- [x] 1.2 初始化前端 Vue 3 项目结构（Vite、Vue Router、Pinia、Bootstrap）
- [x] 1.3 配置数据库连接和 GORM 自动迁移

## Phase 2: 用户认证与关系

- [x] 2.1 实现用户注册 API（邮箱+密码+邀请码生成）
- [x] 2.2 实现用户登录 API（JWT token 颁发）
- [x] 2.3 实现 JWT 认证中间件
- [x] 2.4 实现情侣配对 API（生成和使用邀请码）
- [x] 2.5 前端实现登录/注册页面

## Phase 3: 日记核心功能

- [x] 3.1 实现日记 CRUD API
- [x] 3.2 实现照片上传和存储 API
- [x] 3.3 实现日记可见性过滤逻辑
- [x] 3.4 前端实现日记列表和详情页面
- [x] 3.5 前端实现日记编辑器（含照片上传和情绪选择）

## Phase 4: 情绪系统

- [x] 4.1 实现情绪日历数据 API
- [x] 4.2 实现情绪趋势数据 API
- [x] 4.3 前端实现情绪日历组件
- [x] 4.4 前端实现情绪趋势折线图

## Phase 5: 互动系统

- [x] 5.1 实现点赞/取消点赞 API
- [x] 5.2 实现评论 CRUD API
- [x] 5.3 实现通知系统（数据库 + API）
- [x] 5.4 实现 WebSocket 实时推送
- [x] 5.5 前端实现点赞、评论和通知 UI

## Phase 6: 纪念日与时间轴

- [x] 6.1 实现纪念日 CRUD API
- [x] 6.2 实现时间轴数据 API（支持筛选）
- [x] 6.3 前端实现纪念日管理页面
- [x] 6.4 前端实现时间轴页面（含筛选功能）

## Phase 7: 个性化设置

- [x] 7.1 实现背景上传和设置 API
- [x] 7.2 前端实现个人设置页面（背景自定义）

## Phase 8: 整合与部署

- [x] 8.1 前后端联调与集成测试
- [x] 8.2 配置部署环境变量和 Dockerfile
- [x] 8.3 编写部署文档
