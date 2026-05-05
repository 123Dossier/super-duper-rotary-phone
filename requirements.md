# Requirements Document

## Introduction

一个面向情侣的情绪分享与日记平台，支持多对情侣注册使用。核心功能包括：日记撰写与照片上传、情绪标记与可视化、双人互动（点赞/评论/通知）、纪念日管理、隐私权限控制和时间轴浏览。

## Glossary

- **用户**: 注册并登录系统的个人
- **情侣关系**: 两个用户通过邀请码或配对建立的关联关系
- **日记**: 用户创建的包含文字、照片和情绪标签的记录
- **情绪**: 日记关联的心情标签（开心、难过、生气、思念、平静、兴奋等）
- **纪念日**: 用户创建的重要日期记录，支持倒计时显示
- **可见性**: 日记的隐私级别：仅自己可见、仅对方可见、共同可见

## Requirements

### REQ-1: 用户注册与登录

**User Story:** AS 访客, I want 注册并登录账号, so that 我可以使用平台的全部功能

#### Acceptance Criteria

1. WHEN 访客填写邮箱和密码并点击注册，系统 SHALL 创建账号并提示登录
2. WHEN 用户输入正确的邮箱和密码，系统 SHALL 颁发 JWT token 并允许访问
3. IF 密码长度少于 8 个字符，系统 SHALL 拒绝注册并提示密码要求
4. WHILE 用户持有有效 JWT token，系统 SHALL 允许访问受保护的资源

### REQ-2: 情侣关系配对

**User Story:** AS 已注册用户, I want 与另一半建立情侣关系, so that 我可以共享日记和互动

#### Acceptance Criteria

1. WHEN 用户生成配对邀请码，系统 SHALL 创建唯一 6 位字母数字组合码
2. WHEN 用户输入有效的配对邀请码，系统 SHALL 建立双向情侣关系
3. WHILE 情侣关系已建立，双方 SHALL 看到对方的公开日记和互动内容
4. IF 配对邀请码已被使用，系统 SHALL 拒绝二次使用并提示

### REQ-3: 日记创建与管理

**User Story:** AS 已登录用户, I want 创建、编辑和删除日记, so that 我可以记录生活点滴

#### Acceptance Criteria

1. WHEN 用户填写标题、正文并选择可见性后点击发布，系统 SHALL 保存日记记录
2. WHEN 用户上传照片附加到日记，系统 SHALL 存储图片并关联到该日记
3. WHEN 用户编辑自己的日记，系统 SHALL 更新内容并保留修改时间戳
4. WHEN 用户删除自己的日记，系统 SHALL 移除日记及关联的互动数据

### REQ-4: 情绪标记与可视化

**User Story:** AS 已登录用户, I want 在写日记时标记心情并查看情绪趋势, so that 我可以追踪自己和伴侣的情感状态

#### Acceptance Criteria

1. WHEN 用户创建或编辑日记，系统 SHALL 提供至少 6 种情绪标签供选择
2. WHEN 用户选择情绪标签并发布日记，系统 SHALL 将情绪关联到日记记录
3. WHEN 用户查看情绪日历，系统 SHALL 以月份为维度展示每日情绪色块
4. WHEN 用户查看情绪趋势图，系统 SHALL 以折线图展示最近 30 天的情绪变化

### REQ-5: 双人互动

**User Story:** AS 已登录用户, I want 点赞和评论对方的日记, so that 我可以与伴侣互动

#### Acceptance Criteria

1. WHEN 用户点击点赞按钮，系统 SHALL 切换点赞状态并通知日记作者
2. WHEN 用户提交评论，系统 SHALL 保存评论并附加到对应日记
3. WHEN 日记作者有点赞或新评论，系统 SHALL 在通知中心展示未读提醒
4. WHILE 用户浏览通知列表，系统 SHALL 标记已读和未读状态

### REQ-6: 纪念日管理

**User Story:** AS 已登录用户, I want 创建和管理纪念日, so that 我可以记住重要日子并查看倒计时

#### Acceptance Criteria

1. WHEN 用户填写纪念日名称和日期并保存，系统 SHALL 创建纪念日记录
2. WHEN 用户查看纪念日列表，系统 SHALL 显示距离每个纪念日的天数
3. WHEN 纪念日日期到达当天，系统 SHALL 在首页展示庆祝提醒
4. WHEN 用户编辑或删除纪念日，系统 SHALL 更新或移除对应记录

### REQ-7: 隐私权限控制

**User Story:** AS 已登录用户, I want 设置每篇日记的可见性, so that 我可以控制谁可以看到我的内容

#### Acceptance Criteria

1. WHEN 用户创建日记并选择"仅自己可见"，系统 SHALL 仅对创建者返回该日记
2. WHEN 用户创建日记并选择"仅对方可见"，系统 SHALL 仅对情侣对方返回该日记
3. WHEN 用户创建日记并选择"共同可见"，系统 SHALL 对双方返回该日记
4. IF 未建立情侣关系的用户访问受限日记，系统 SHALL 拒绝访问并返回空结果

### REQ-8: 时间轴浏览

**User Story:** AS 已登录用户, I want 按时间线浏览回忆, so that 我可以回顾过去的美好时刻

#### Acceptance Criteria

1. WHEN 用户打开时间轴页面，系统 SHALL 按时间倒序展示所有可见日记
2. WHEN 用户选择情绪筛选条件，系统 SHALL 仅展示匹配情绪的日记
3. WHEN 用户选择照片筛选条件，系统 SHALL 仅展示包含照片的日记
4. WHEN 用户选择日期范围，系统 SHALL 仅展示该时间范围内的日记

### REQ-9: 自定义背景

**User Story:** AS 已登录用户, I want 自定义个人主页背景图片, so that 我可以个性化我的空间

#### Acceptance Criteria

1. WHEN 用户上传背景图片，系统 SHALL 存储图片并应用为个人主页背景
2. WHEN 用户选择预设背景颜色，系统 SHALL 将背景切换为指定颜色
3. WHILE 用户浏览个人主页，系统 SHALL 加载并展示自定义背景
