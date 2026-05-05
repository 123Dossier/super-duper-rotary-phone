# Couple Emotion Journal - Technical Design

Feature Name: couple-emotion-journal
Updated: 2026-05-05

## Description

一个面向情侣的情绪分享与日记平台，采用前后端分离架构。前端使用 Vue 3 + Vite + Bootstrap，后端使用 Go + Gin，数据库使用 PostgreSQL，图片存储使用 Supabase Storage 或本地文件系统。支持开放式注册、日记撰写、情绪追踪、双人互动、纪念日管理和时间轴浏览。

## Architecture

```mermaid
graph TB
    subgraph Client
        SPA[Vue 3 SPA]
        Router[Vue Router]
        Store[Pinia State]
        API[API Client - axios]
    end

    subgraph Server
        Gateway[Gin HTTP Server]
        Auth[Auth Middleware]
        Diary[Diary Handler]
        Emotion[Emotion Handler]
        Interact[Interaction Handler]
        Anniversary[Anniversary Handler]
        Upload[Upload Handler]
        WS[WebSocket Handler]
    end

    subgraph Data
        DB[(PostgreSQL)]
        FS[File Storage]
    end

    SPA --> Router
    Router --> Store
    Store --> API
    API --> Gateway
    Gateway --> Auth
    Auth --> Diary
    Auth --> Emotion
    Auth --> Interact
    Auth --> Anniversary
    Auth --> Upload
    Auth --> WS
    Diary --> DB
    Emotion --> DB
    Interact --> DB
    Anniversary --> DB
    Upload --> FS
    Upload --> DB
    WS --> DB
```

### 架构说明

- **前端**: 单页应用，Vue 3 Composition API + Pinia 状态管理 + Vue Router 路由
- **后端**: RESTful API + WebSocket 实时通知，Gin 框架处理 HTTP 请求
- **数据库**: PostgreSQL 存储所有业务数据，使用 GORM ORM
- **文件存储**: 照片和图片存储在本地文件系统或对象存储

## Components and Interfaces

### 前端组件

| 组件 | 路径 | 说明 |
|------|------|------|
| App | / | 根组件，路由容器 |
| Auth | /login, /register | 登录注册页面 |
| Home | / | 首页，展示日记列表和通知 |
| DiaryEditor | /diary/new, /diary/edit/:id | 日记创建/编辑页面 |
| DiaryDetail | /diary/:id | 日记详情页，含评论 |
| EmotionCalendar | /emotions | 情绪日历和趋势图 |
| Timeline | /timeline | 时间轴页面，支持筛选 |
| Anniversaries | /anniversaries | 纪念日管理页面 |
| Profile | /profile | 个人设置，自定义背景 |
| Navbar | 全局 | 顶部导航栏 |

### 后端路由

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | /api/auth/register | 注册 | 否 |
| POST | /api/auth/login | 登录 | 否 |
| GET | /api/diaries | 获取日记列表 | 是 |
| POST | /api/diaries | 创建日记 | 是 |
| GET | /api/diaries/:id | 获取日记详情 | 是 |
| PUT | /api/diaries/:id | 更新日记 | 是 |
| DELETE | /api/diaries/:id | 删除日记 | 是 |
| GET | /api/emotions/calendar | 获取情绪日历数据 | 是 |
| GET | /api/emotions/trend | 获取情绪趋势数据 | 是 |
| POST | /api/diaries/:id/like | 点赞/取消点赞 | 是 |
| POST | /api/diaries/:id/comments | 发表评论 | 是 |
| GET | /api/diaries/:id/comments | 获取评论列表 | 是 |
| GET | /api/notifications | 获取通知列表 | 是 |
| PUT | /api/notifications/read | 标记通知已读 | 是 |
| GET | /api/anniversaries | 获取纪念日列表 | 是 |
| POST | /api/anniversaries | 创建纪念日 | 是 |
| PUT | /api/anniversaries/:id | 更新纪念日 | 是 |
| DELETE | /api/anniversaries/:id | 删除纪念日 | 是 |
| POST | /api/upload/image | 上传图片 | 是 |
| PUT | /api/profile/background | 更新背景 | 是 |
| WS | /ws | WebSocket 连接 | 是 |

## Data Models

### User

```go
type User struct {
    ID           uint      `gorm:"primaryKey"`
    Email        string    `gorm:"uniqueIndex;size:255"`
    PasswordHash string    `gorm:"size:255"`
    Nickname     string    `gorm:"size:100"`
    AvatarURL    string    `gorm:"size:500"`
    BackgroundURL string   `gorm:"size:500"`
    BackgroundColor string `gorm:"size:20"`
    InviteCode   string    `gorm:"uniqueIndex;size:10"`
    PairedWith   *uint     `gorm:"index"`
    PairedAt     *time.Time
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

### Diary

```go
type Diary struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      uint      `gorm:"index"`
    User        User
    Title       string    `gorm:"size:200"`
    Content     string    `gorm:"type:text"`
    Visibility  string    `gorm:"size:20"` // private, partner, shared
    Emotion     string    `gorm:"size:50"`
    PostDate    time.Time `gorm:"index"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### Photo

```go
type Photo struct {
    ID      uint   `gorm:"primaryKey"`
    DiaryID uint   `gorm:"index"`
    Diary   Diary
    URL     string `gorm:"size:500"`
    Caption string `gorm:"size:200"`
    Order   int
}
```

### Comment

```go
type Comment struct {
    ID        uint      `gorm:"primaryKey"`
    DiaryID   uint      `gorm:"index"`
    Diary     Diary
    UserID    uint      `gorm:"index"`
    User      User
    Content   string    `gorm:"type:text"`
    CreatedAt time.Time
}
```

### Like

```go
type Like struct {
    ID      uint      `gorm:"primaryKey"`
    DiaryID uint      `gorm:"index"`
    UserID  uint      `gorm:"index"`
    Diary   Diary
    User    User
    CreatedAt time.Time
}
```

### Notification

```go
type Notification struct {
    ID       uint      `gorm:"primaryKey"`
    UserID   uint      `gorm:"index"`
    User     User
    Type     string    `gorm:"size:50"` // like, comment, system
    Title    string    `gorm:"size:200"`
    Content  string    `gorm:"type:text"`
    IsRead   bool
    RelatedID uint     `gorm:"index"`
    CreatedAt time.Time
}
```

### Anniversary

```go
type Anniversary struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      `gorm:"index"`
    User      User
    Name      string    `gorm:"size:100"`
    Date      time.Time `gorm:"index"`
    Type      string    `gorm:"size:50"` // yearly, once
    CreatedAt time.Time
}
```

## Correctness Properties

1. **可见性约束**: 日记查询必须根据 visibility 字段和情侣关系进行过滤
2. **唯一性约束**: 用户邮箱和邀请码必须唯一
3. **关系约束**: 情侣关系是双向且一对一的
4. **时间约束**: 日记发布日期不能晚于当前时间
5. **权限约束**: 用户只能编辑和删除自己的日记和纪念日

## Error Handling

| 场景 | HTTP 状态码 | 响应格式 |
|------|-------------|----------|
| 认证失败 | 401 | `{"error": "unauthorized", "message": "..."}` |
| 权限不足 | 403 | `{"error": "forbidden", "message": "..."}` |
| 资源不存在 | 404 | `{"error": "not_found", "message": "..."}` |
| 参数校验失败 | 400 | `{"error": "validation_error", "message": "...", "details": [...]}` |
| 服务器内部错误 | 500 | `{"error": "internal_error", "message": "..."}` |

### 前端错误处理

- API 调用失败时显示 toast 通知
- 表单校验错误在输入框下方即时提示
- 网络断开时显示离线提示并缓存草稿

## Test Strategy

### 后端测试

- **单元测试**: 使用 `testing` 包测试 service 层逻辑
- **集成测试**: 使用 `httptest` 测试 API 路由和 handler
- **数据库测试**: 使用事务回滚保证测试隔离

### 前端测试

- **组件测试**: 使用 Vitest + Vue Test Utils 测试组件渲染
- **E2E 测试**: 使用 Playwright 测试核心用户流程

### 测试覆盖目标

- 后端 API handler 覆盖率 > 80%
- 核心业务逻辑覆盖率 > 90%
- 前端关键组件覆盖率 > 70%

## Deployment

### 免费部署方案

| 组件 | 平台 | 说明 |
|------|------|------|
| 前端 | Vercel / Cloudflare Pages | 自动 CI/CD，自定义域名 |
| 后端 | Render 免费版 | 每月 750 小时免费额度 |
| 数据库 | Supabase 免费版 | PostgreSQL + 对象存储 |

### 环境变量

```
DATABASE_URL=postgresql://...
JWT_SECRET=...
STORAGE_TYPE=local|supabase
STORAGE_PATH=./uploads
```

## References

[^1]: (Vue 3 Docs) - https://vuejs.org/guide/introduction.html
[^2]: (Gin Framework) - https://gin-gonic.com/docs/
[^3]: (GORM) - https://gorm.io/docs/
[^4]: (Bootstrap 5) - https://getbootstrap.com/docs/5.3/
