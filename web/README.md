# Lab-X Web

Lab-X 前端是一个 Vite + React + TypeScript 应用，负责把双模式知识查询和文档上传流程显式暴露给用户。

## 当前产品面

前端现在有三块核心页面：

- `知识查询`
  暴露 `relation` 和 `document` 两种模式
- `文档上传`
  上传 `.md/.txt` 文档并轮询任务状态
- `知识原子`
  查看待验证原子并人工确认

## 查询模式 contract

### `relation` 模式

适合：

- 查依赖关系
- 查服务之间的连接
- 让系统给出综合答案和知识卡片

前端期望响应包含：

- `answer`
- `card`
- `sources`
- 可选 `degraded`
- 可选 `warnings`

当图扩展失败、来源不完整、或结果包含可能过期的来源时，前端会显示黄色 warning 条，而不是静默吞掉。

### `document` 模式

适合：

- 找原始文档
- 查版本
- 看 authority / access level / owner team
- 验证哪份文档更值得信

前端期望响应包含：

- `documents`
- `mode: "document"`
- 可选 `degraded`
- 可选 `warnings`

## 上传任务 contract

上传任务除了 `status` 之外，还要看 `warnings`：

- `completed` + 无 `warnings`
  基本表示完整成功
- `completed` + 有 `warnings`
  表示部分完成，例如部分原子被跳过
- `failed`
  表示主链路失败

不要把 `completed` 直接等价理解为“零损耗成功”。

## 本地开发

```bash
npm install
npm run dev
```

默认通过 `/api` 代理访问后端。API key 来自 `VITE_API_KEY`，未配置时默认使用 `dev`。

## 接下来该补的东西

- 查询页的 contract 测试
- 双模式的更明确文案和示例问题
- 上传任务 warning 的视觉层级优化
- 将 `mode` 和记入查询行为埋点，观察用户是否频繁切换重试
