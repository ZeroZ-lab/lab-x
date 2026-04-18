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

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/upload | 上传文档（.md/.txt），返回 task_id |
| GET | /api/tasks/:id | 查询上传任务状态 |
| POST | /api/query | 知识查询 `{"query": "..."}` |
| GET | /api/atoms/pending | 获取待验证知识原子 |
| PUT | /api/atoms/:id/validate | 验证知识原子 |

### 查询示例

```bash
curl -X POST "http://localhost:8080/api/query?api_key=dev" \
  -H "Content-Type: application/json" \
  -d '{"query": "PaymentService 依赖哪些服务？"}'
```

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
  query/          # 向量检索 + LLM 综合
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
