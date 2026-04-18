# Lab-X

企业级 AI 知识工程平台。将分散在多个业务团队的非结构化文档转化为结构化知识，让 AI agent 能准确回答业务问题。

## 架构

```
文档上传 → LLM 提取知识原子 → 向量嵌入 → pgvector 存储
                                            ↓
自然语言查询 → 向量检索 + 图遍历 → LLM 综合答案 → 知识卡片
```

**技术栈：**
- 后端：Go + Gin + PostgreSQL (pgvector)
- LLM/Embedding：SiliconFlow API (DeepSeek-V3.2 + BAAI/bge-large-zh-v1.5)
- 前端：React + TypeScript + Vite（深色翡翠主题）
- 部署：Docker Compose

## 快速开始

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填入 SILICONFLOW_API_KEY

# 2. 启动服务
docker compose up --build -d

# 3. 访问
open http://localhost:8080
```

## API

所有 `/api` 路由需要 API Key 认证（Header `X-API-Key` 或 Query `api_key`）。

### 查询模式约定

`POST /api/query` 现在显式支持两种查询模式：

- `mode: "document"`
  适合找原文、最新版本、权威来源、团队归属和证据文档。
- `mode: "relation"`
  适合查依赖关系、知识连接、综合答案和结构化知识卡片。

如果不传 `mode`，后端仍会兼容性地默认走 `relation`，但产品层已经不建议依赖这个隐式行为。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/upload | 上传文档（.md/.txt），返回 task_id |
| GET | /api/tasks/:id | 查询上传任务状态 |
| POST | /api/query | 知识查询 `{"query": "...", "mode": "document|relation"}` |
| GET | /api/atoms/pending | 获取待验证知识原子 |
| PUT | /api/atoms/:id/validate | 验证知识原子 |

### 关系模式示例

查依赖、关联和综合理解：

```bash
curl -X POST "http://localhost:8080/api/query?api_key=dev" \
  -H "Content-Type: application/json" \
  -d '{"query": "PaymentService 依赖哪些服务？", "mode": "relation"}'
```

预期返回：

- `answer`：综合回答
- `card`：结构化知识卡片
- `sources`：支撑答案的证据片段
- `degraded / warnings`：当图扩展失败、来源不完整或结果包含过期来源时给出显式提示

### 文档模式示例

查原文、版本和权威来源：

```bash
curl -X POST "http://localhost:8080/api/query?api_key=dev" \
  -H "Content-Type: application/json" \
  -d '{"query": "支付服务的最新设计文档在哪里？", "mode": "document"}'
```

预期返回：

- `documents`：匹配文档列表
- `mode`：`document`
- `degraded / warnings`：当结果包含过期文档时给出显式提示

### 上传任务语义

上传任务不再只有“成功 / 失败”两个有意义状态。

- `completed`
  所有核心步骤完成，但仍可能带 `warnings`
- `failed`
  上传、嵌入、建文档或抽取主流程失败
- `warnings`
  表示本次上传是**部分完成**，例如部分原子因低置信度或处理失败被跳过

这意味着 `completed` 不再等于“毫无损耗地完成”，调用方需要同时看 `warnings`。

### 上传示例

```bash
curl -X POST "http://localhost:8080/api/upload?api_key=dev" \
  -F "file=@testdata/sample-service.md"
```

## 项目结构

```
cmd/server/       # HTTP 服务器入口
internal/
  extract/        # LLM 知识提取
  ingest/         # 文档上传处理
  query/          # 双模式查询（document / relation）+ trust-aware rerank
  store/          # PostgreSQL 数据层
  model/          # 数据模型
migrations/       # 数据库迁移
web/              # React 前端
testdata/         # 测试文档样本
```

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| DATABASE_URL | PostgreSQL 连接串 | postgres://labx:labx@localhost:5433/labx?sslmode=disable |
| SILICONFLOW_API_KEY | SiliconFlow API Key（必填） | - |
| LLM_MODEL | LLM 模型 | deepseek-ai/DeepSeek-V3.2 |
| LABX_API_KEY | API 认证密钥 | dev |
| PORT | 服务端口 | 8080 |

## 开发

```bash
# 后端（需要本地 PostgreSQL）
go run ./cmd/server

# 前端开发服务器（代理到后端）
cd web && npm run dev
```
