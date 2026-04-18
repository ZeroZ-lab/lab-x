# OrderService

团队：交易团队 (Team Trade)
负责人：李四

## 概述

OrderService 是订单管理系统，处理用户下单、订单状态流转、库存扣减等功能。

## API 端点

- `POST /api/v1/orders` — 创建订单
- `GET /api/v1/orders/:id` — 查询订单详情
- `PUT /api/v1/orders/:id/status` — 更新订单状态
- `GET /api/v1/orders` — 订单列表查询

## 依赖

- PaymentService — 发起支付
- InventoryService — 扣减库存
- UserService — 获取用户信息
- NotificationService — 发送订单通知

## 技术栈

- Go 1.23 + Gin
- PostgreSQL
- Redis (缓存 + 分布式锁)

## 部署

部署在内网 `order-svc.internal:8081`，通过 API Gateway 对外暴露。
