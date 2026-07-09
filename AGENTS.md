# Codex 开发约束

## 项目定位

这是一个单团队内部使用的法律案件管理系统，第一版目标是低成本可投产。

## 固定技术栈

- 后端使用 Go + Gin + GORM + PostgreSQL。
- 前端使用 Next.js + TypeScript。
- 部署使用 Docker Compose。
- **本地开发环境统一在 WSL 中使用 Docker Compose 部署与验证**；项目根目录为 `/mnt/d/space/lawer`（Windows 路径 `D:\space\lawer`）。
- 文件存储第一版使用本地磁盘。
- 数据库迁移使用 `golang-migrate`。
- 后端日志使用 Go `slog` 或 `zap`。

## 暂不引入

- 不做多租户，不设计 `tenant_id` 或 `organization_id`。
- 不搭独立监控服务。
- 不引入 Redis。
- 不引入 MinIO。
- 不引入 Kubernetes。
- 不做客户门户。
- 不做 AI 文书生成。

## 前端设计约束

- 前端页面开发前必须先使用 Pencil 完成主要页面原型设计。
- Pencil 原型至少覆盖登录页、Dashboard、案件列表、案件详情、客户管理、任务中心、文档管理、用户管理。
- 原型确认后再进入 Next.js 页面开发。

## 命名约定

- 代码、数据库、API 使用英文命名。
- 前端展示文案使用中文。
- 数据库表名使用复数蛇形命名，例如 `cases`、`case_members`。
- API 路径使用复数资源名，例如 `/api/cases`。
- Go 包名使用简短小写英文。

## 后端约束

- 所有受保护 API 必须校验登录状态。
- 案件相关 API 必须校验案件成员权限。
- 前端权限隐藏只用于体验，安全控制必须在后端完成。
- 所有业务删除默认软删除。
- 审计日志不做物理删除。
- 关键写操作必须记录审计日志。
- 后端所有写操作必须记录 `created_by` 或 `updated_by`。
- API 使用统一响应结构。
- 错误响应不能暴露敏感堆栈。
- 密码必须使用 bcrypt 或 argon2 哈希。

## 案件规则

- 内部案件编号格式：`CASE-{year}-{6位递增序号}`，例如 `CASE-2026-000001`。
- 内部案件编号 `case_no` 和法院案号 `court_case_no` 必须分开。
- 案件状态必须使用固定枚举。
- 案件状态流转必须由后端校验。

## 文档规则

- 文档上传必须限制大小和类型。
- 第一版单文件最大 50MB。
- 第一版允许：`pdf`、`doc`、`docx`、`xls`、`xlsx`、`jpg`、`jpeg`、`png`、`txt`。
- 上传文件必须计算 SHA-256。
- 删除文档只软删除数据库记录，第一版不物理删除文件。
- 文档上传、下载、删除必须写审计日志。

## 质量要求

- 前端表单和后端 DTO 都要做校验。
- 新增核心接口时同步更新 `docs/api-contract.md`。
- 新增或调整表结构时同步更新 `docs/database-schema.md`。
- 开发阶段按 `docs/development-plan.md` 的里程碑推进。

## 本地开发与发布

- 本地环境使用 **WSL + Docker Compose**；所有 `docker compose` 命令在 WSL 内、项目根目录 `/mnt/d/space/lawer` 执行。
- 功能开发完成后必须重新构建镜像并发布：
  ```bash
  cd /mnt/d/space/lawer
  docker compose up -d --build
  ```
- 仅改动后端或前端时可只重建对应服务：
  ```bash
  docker compose up -d --build backend frontend
  ```
- 发布后在 Windows 访问 `http://127.0.0.1:3000`（前端）、`http://127.0.0.1:8080/healthz`（后端）验收。
