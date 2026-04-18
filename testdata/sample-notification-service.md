# NotificationService

团队：基础架构团队 (Team Infra)
负责人：王五

## 概述

NotificationService 是统一通知服务，支持邮件、短信、App Push、WebSocket 实时推送。

## API 端点

- `POST /api/v1/notify` — 发送通知
- `POST /api/v1/notify/batch` — 批量发送通知
- `GET /api/v1/notify/templates` — 获取通知模板列表

## 依赖

- UserService — 获取用户联系方式
- MessageQueueService — 异步消息投递

## 技术栈

- Go 1.22 + Gin
- PostgreSQL
- Kafka (消息队列)
- WebSocket (实时推送)

## 部署

部署在内网 `notify-svc.internal:8082`，通过 API Gateway 对外暴露。
