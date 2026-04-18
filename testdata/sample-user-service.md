# UserService

团队：用户团队 (Team User)
负责人：赵六

## 概述

UserService 管理用户注册、登录、个人信息、权限等核心用户数据。

## API 端点

- `POST /api/v1/users` — 注册用户
- `POST /api/v1/users/login` — 用户登录
- `GET /api/v1/users/:id` — 查询用户信息
- `PUT /api/v1/users/:id` — 更新用户信息
- `GET /api/v1/users/:id/permissions` — 查询用户权限

## 依赖

- AuthService — 认证鉴权
- CacheService — 用户信息缓存

## 技术栈

- Go 1.23 + Gin
- PostgreSQL
- Redis (缓存)
- JWT (认证)

## 部署

部署在内网 `user-svc.internal:8083`，通过 API Gateway 对外暴露。
