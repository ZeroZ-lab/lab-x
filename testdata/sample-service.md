# PaymentService

团队：支付团队 (Team Pay)
负责人：张三

## 概述

PaymentService 是公司的核心支付服务，提供在线支付、退款、查询等功能。

## API 端点

- `POST /api/v2/charge` — 发起支付
- `POST /api/v2/refund` — 发起退款
- `GET /api/v2/status/:id` — 查询支付状态
- `GET /api/v2/transactions` — 查询交易列表

## 依赖

- OrderService — 获取订单信息
- UserService — 验证用户身份
- NotificationService — 发送支付通知

## 技术栈

- Go 1.23 + Gin
- PostgreSQL
- Redis (缓存)

## 部署

部署在内网 `pay-svc.internal:8080`，通过 API Gateway 对外暴露。
