# Lab-X

企业级 AI 知识工程平台。把团队文档变成可检索、可验证、可解释的知识底座。

这个仓库现在的核心体验目标很简单：

- 从根目录能把整套系统跑起来
- 第一次来的贡献者能快速知道后端在哪、前端在哪
- 未来目录会收敛到 `api/ + web/`，但当前分支还处在迁移前阶段

## Start Here

第一次打开这个仓库，先做这三件事：

```bash
cp .env.example .env
# 编辑 .env，填入 SILICONFLOW_API_KEY

make dev
```

然后访问：

```bash
open http://localhost:8080
```

如果你只想看有哪些统一命令：

```bash
make help
```

## Repository Map

### Today

当前结构还没完成 `api/` 物理搬迁：

```text
cmd/server/   # Go API entrypoint
internal/     # Go backend implementation
web/          # React frontend
migrations/   # database schema
testdata/     # sample docs and fixtures
```

### Target

这个项目正在收敛到更适合开源贡献者的结构：

```text
api/          # backend root
web/          # frontend root
migrations/   # shared migration assets
README.md     # root onboarding
Makefile      # root command surface
```

现在 README 和命令入口已经按这个目标结构来组织，代码物理搬迁会在后续步骤完成。

## Common Commands

```bash
make dev         # start full stack with Docker Compose
make dev-api     # run the Go API locally
make dev-web     # run the frontend locally
make test        # run backend tests
make web-build   # build the frontend
make build       # build frontend then backend binary
```

## Where To Edit

### I want to change the backend

从这里开始：

- entrypoint: `cmd/server/main.go`
- app logic: `internal/`
- migrations: `migrations/`

当前后端主要模块：

- `internal/ingest`：上传和入库
- `internal/query`：`document / relation` 双模式查询
- `internal/extract`：LLM 抽取与综合
- `internal/store`：PostgreSQL 访问
- `internal/permission`：API key 与 team 权限
- `internal/model`：响应与领域模型

### I want to change the frontend

从这里开始：

- app root: `web/src/App.tsx`
- query UI: `web/src/pages/QueryPage.tsx`
- upload UI: `web/src/pages/UploadPage.tsx`
- shared layout: `web/src/components/Layout.tsx`
- styles: `web/src/index.css`

前端自己的说明见 [web/README.md](./web/README.md)。

## Product Contract

### Query modes

`POST /api/query` 显式支持两种模式：

- `mode: "document"`
  找原文、版本、权威来源、团队归属和证据文档
- `mode: "relation"`
  查依赖关系、知识连接、综合答案和结构化知识卡片

如果不传 `mode`，后端仍会兼容性地默认走 `relation`，但产品层已经不建议依赖这个隐式行为。

### Upload task semantics

上传任务不再只有“成功 / 失败”两个有意义状态。

- `completed`
  主链路完成，但仍可能带 `warnings`
- `failed`
  上传、嵌入、建文档或抽取主流程失败
- `warnings`
  表示本次上传是**部分完成**

这意味着 `completed` 不再等于“零损耗成功”。

## API Examples

### Relation mode

```bash
curl -X POST "http://localhost:8080/api/query?api_key=dev" \
  -H "Content-Type: application/json" \
  -d '{"query": "PaymentService 依赖哪些服务？", "mode": "relation"}'
```

预期返回：

- `answer`
- `card`
- `sources`
- 可选 `degraded / warnings`

### Document mode

```bash
curl -X POST "http://localhost:8080/api/query?api_key=dev" \
  -H "Content-Type: application/json" \
  -d '{"query": "支付服务的最新设计文档在哪里？", "mode": "document"}'
```

预期返回：

- `documents`
- `mode: "document"`
- 可选 `degraded / warnings`

### Upload

```bash
curl -X POST "http://localhost:8080/api/upload?api_key=dev" \
  -F "file=@testdata/sample-service.md"
```

## Tech Stack

- Backend: Go + Gin + PostgreSQL (pgvector)
- LLM / Embedding: SiliconFlow API, DeepSeek-V3.2, BAAI/bge-large-zh-v1.5
- Frontend: React + TypeScript + Vite
- Local orchestration: Docker Compose

## Environment

| Variable | Meaning | Default |
|---|---|---|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://labx:labx@localhost:5433/labx?sslmode=disable` |
| `SILICONFLOW_API_KEY` | SiliconFlow API key | required |
| `LLM_MODEL` | LLM model | `deepseek-ai/DeepSeek-V3.2` |
| `LABX_API_KEY` | API auth key | `dev` |
| `PORT` | API server port | `8080` |

## Contributor Notes

- `Makefile` is the human-friendly entrypoint.
- `Dockerfile` and `docker-compose.yml` still point at the pre-`api/` backend layout for now.
- If you see docs referring to `api/`, treat that as the target structure, not the fully migrated current state.
