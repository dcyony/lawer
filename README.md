# 法律案件管理系统

这是一个面向单团队内部使用的法律案件管理系统。

## 当前设计决策

- 后端：Go + Gin + GORM + PostgreSQL
- 前端：Next.js + TypeScript
- 部署：Docker Compose
- 文件存储：本地磁盘
- 不做多租户
- 不搭独立监控服务
- 第一版优先案件、任务、文档、审计日志

## 文档

- [数据库设计](docs/database-schema.md)
- [API 契约](docs/api-contract.md)
- [开发计划](docs/development-plan.md)
- [Codex 开发约束](AGENTS.md)

## 第一版范围

- 登录认证
- 用户与角色
- 案件管理
- 客户管理
- 当事人管理
- 案件成员
- 任务与截止日期
- 案件时间线
- 文档上传下载
- 审计日志
- 健康检查
- 数据库和文件备份脚本
- Docker Compose 部署

## 后端当前状态

已创建 Go 后端 M1 骨架：

- Gin HTTP 服务
- GORM PostgreSQL 连接
- 统一响应结构
- JSON 结构化日志
- `/healthz`
- `/readyz`
- Dockerfile
- Docker Compose PostgreSQL + backend

当前本机未检测到 Go 命令，后续需要安装 Go 或通过 Docker 构建后再执行编译校验。

WSL 中已检测到 Docker CLI，但当前 WSL 用户缺少 Docker socket 权限。可在 WSL 中执行：

```bash
sudo usermod -aG docker $USER
```

然后在 PowerShell 中执行：

```powershell
wsl --shutdown
```

重新打开 WSL 后再运行：

```bash
docker compose build backend
```

## WSL Docker 端口访问

在 WSL 中运行 Docker Compose 后，Windows 宿主机应通过以下地址访问后端：

```text
http://127.0.0.1:8080/healthz
http://localhost:8080/healthz
```

不要直接使用 WSL 内网 IP（如 `172.x.x.x`）访问；NAT 模式下该地址在 Windows 宿主机上通常不可达。

若 `localhost:8080` 无法访问，按顺序尝试：

1. 确认容器已启动：

```bash
cd /mnt/d/space/lawer
docker compose ps
```

2. 重启 WSL 使网络配置生效（已将 `%USERPROFILE%\.wslconfig` 调整为 `networkingMode=mirrored`）：

```powershell
wsl --shutdown
```

3. 若 mirrored 模式不可用，在 PowerShell（管理员）执行端口转发脚本：

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\fix-wsl-docker-ports.ps1
```

## 前端约束

前端页面开发前，先使用 Pencil 完成主要页面原型设计；原型确认后再进入 Next.js 实现。

### Pencil 原型（当前阶段）

设计文件位于 `design/`：

- `design/lawer-app.pen` — 8 个必做页面线框
- `design/components.pen` — 可复用组件
- `docs/frontend-pencil-brief.md` — 页面规格说明

在 Cursor 中安装 [Pencil 扩展](https://docs.pencil.dev/getting-started/installation) 后，双击 `.pen` 文件即可打开画布编辑。
