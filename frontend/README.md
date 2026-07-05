# Frontend

Next.js 前端，对接 Go 后端 API。

## 环境要求

- **Node.js >= 18.17**（Next.js 14 不支持 Node 14）
- 后端服务运行在 `http://localhost:8080`

## 本地开发

```bash
cd frontend
npm install
npm run dev
```

浏览器访问 http://localhost:3000

默认管理员账号（后端 seed）：

- 邮箱：`admin@example.com`
- 密码：`Admin123456`

## 环境变量

| 变量 | 说明 | 默认 |
|------|------|------|
| `BACKEND_URL` | API 代理目标 | `http://localhost:8080` |

开发模式下，`next.config.mjs` 将 `/api/*` 代理到后端。

## 页面

| 路由 | 说明 |
|------|------|
| `/login` | 登录页 |
| `/dashboard` | 工作台 |
| `/cases` | 案件列表 |
| `/clients` | 客户列表 |
| `/tasks` | 任务中心 |
| `/documents` | 文档说明 |
| `/users` | 用户管理（admin） |

## Docker

```bash
docker compose up -d --build frontend
```
