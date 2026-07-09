# 法律案件管理系统开发计划

## 项目边界

第一版目标是可投产的单团队内部案件管理系统。

包含：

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

暂不包含：

- 多租户
- 客户门户
- AI 文书生成
- 费用管理
- 证据目录自动生成
- 独立监控服务
- Redis
- MinIO
- Kubernetes

前端实现约束：

- 前端页面开发前必须先使用 Pencil 完成主要页面原型设计。
- Pencil 原型至少覆盖登录页、Dashboard、案件列表、案件详情、客户管理、任务中心、文档管理、用户管理。
- 原型确认后再进入 Next.js 页面开发。

## 技术架构

### 前端

```text
Next.js
TypeScript
Tailwind CSS
shadcn/ui
React Hook Form
Zod
```

### 后端

```text
Go
Gin
GORM
PostgreSQL
JWT
slog 或 zap
golang-migrate
```

### 安全与业务约束

```text
密码哈希：bcrypt 或 argon2
内部案件编号：CASE-{year}-{6位递增序号}
单文件大小限制：50MB
允许上传类型：pdf/doc/docx/xls/xlsx/jpg/jpeg/png/txt
删除策略：业务数据默认软删除
审计策略：关键写操作、登录、文档下载必须留痕
```

### 部署

```text
Docker Compose
PostgreSQL
Backend container
Frontend container
本地 uploads 挂载目录
```

## 目录结构

```text
lawer/
  backend/
    cmd/
      server/
        main.go
    internal/
      auth/
      audit/
      case/
      client/
      config/
      database/
      document/
      middleware/
      party/
      router/
      task/
      timeline/
      user/
    pkg/
      jwt/
      logger/
      response/
      storage/
      validator/
    migrations/
    uploads/
    go.mod

  frontend/
    app/
      login/
      dashboard/
      cases/
      clients/
      tasks/
      documents/
      users/
      settings/
    components/
    hooks/
    lib/
    types/
    package.json

  deploy/
    backup/
    nginx/
    scripts/

  docs/
  docker-compose.yml
  README.md
```

## 里程碑

### M1：项目骨架

交付：

- 后端 Go 项目初始化
- 前端 Next.js 项目初始化
- Docker Compose 启动 PostgreSQL
- 后端 `/healthz`、`/readyz`
- 统一响应结构
- 配置加载
- 基础日志

验收：

- `docker compose up` 能启动数据库。
- 后端能连接数据库。
- `/healthz` 返回成功。
- `/readyz` 能检查数据库和上传目录。

### M2：数据库迁移和认证

交付：

- migrations 创建核心表
- 初始化角色
- 初始化管理员账号
- 登录接口
- JWT 中间件
- `/auth/me`
- 登录审计日志

验收：

- 可以使用管理员账号登录。
- 无 token 访问受保护接口返回 401。
- 登录成功写入审计日志。

### M3：用户与权限

交付：

- 用户 CRUD
- 用户启用/禁用
- 重置密码
- 角色分配
- 基础 RBAC 中间件

验收：

- admin 可以管理用户。
- disabled 用户无法登录。
- partner_lawyer 无法访问用户管理接口。
- 合作律师仅可见被加入为案件成员的案件。

### M4：案件核心

交付：

- 案件 CRUD
- 案件列表搜索与筛选
- 案件详情
- 案件成员管理
- 案件状态流转
- 案件创建和状态变更自动写入时间线

验收：

- 可以创建、编辑、软删除案件。
- 律师只能访问自己参与的案件，admin 可访问全部案件。
- 案件变更写入审计日志。

### M5：客户与当事人

交付：

- 客户 CRUD
- 客户关联案件
- 案件当事人 CRUD

验收：

- 案件详情中可查看客户和当事人。
- 有未结案件的客户不能删除。

### M6：任务和时间线

交付：

- 案件任务 CRUD
- 任务中心
- 完成任务
- 逾期任务查询
- 手动添加时间线事件

验收：

- 用户可查看分配给自己的任务。
- 案件详情可查看任务和时间线。
- 完成任务写入时间线和审计日志。

### M7：文档管理

交付：

- 文件上传
- 文件下载
- 文件分类
- 文件哈希
- 文件大小限制
- 文档软删除
- 下载审计日志

验收：

- 案件详情可上传和下载文档。
- 上传文档自动写入案件时间线。
- 删除文档不物理删除文件。

### M8：前端业务页面

交付：

- Pencil 页面原型
- 登录页
- Dashboard
- 案件列表
- 案件新建/编辑
- 案件详情页
- 客户列表和详情
- 任务中心
- 文档列表
- 用户管理

验收：

- Pencil 原型已确认，页面实现不得明显偏离已确认原型。
- 常用办案流程可在前端完成。
- 表单有基础校验。
- 权限不足时前端隐藏入口，后端仍做强校验。

### M9：投产准备

交付：

- Docker Compose 完整部署
- 环境变量示例
- 数据库备份脚本
- uploads 备份脚本
- README 部署说明
- 基础测试
- 错误码整理

验收：

- 新机器按 README 可部署。
- 能完成一次备份和恢复验证。
- 核心 API 有基础测试覆盖。

## 开发优先级

第一优先级：

- 认证
- 权限
- 案件
- 文档
- 审计日志
- 备份

第二优先级：

- Dashboard
- 任务中心
- 时间线
- 客户和当事人体验优化

后置：

- AI
- 费用
- 证据目录
- 全文搜索
- 复杂报表

## 质量要求

- 后端所有写操作必须记录 `created_by` 或 `updated_by`。
- 关键操作必须写审计日志。
- 所有业务删除默认软删除。
- 文件上传必须限制大小和类型。
- 所有受保护 API 必须校验登录状态。
- 案件相关 API 必须校验案件成员权限。
- 后端错误信息不暴露敏感堆栈。
- 前端表单和后端 DTO 都要做校验。
- 内部案件编号和法院案号必须分开。
- 案件状态流转必须由后端校验。
- 密码必须使用 bcrypt 或 argon2 哈希。
- 文档上传必须校验白名单类型、大小并计算 SHA-256。
- 文档删除第一版只软删除记录，不物理删除文件。

## 审计动作

第一版固定审计动作：

```text
auth.login
auth.logout
user.create
user.update
user.disable
user.reset_password
case.create
case.update
case.delete
case.status_change
case.member_add
case.member_update
case.member_remove
document.upload
document.download
document.delete
task.create
task.update
task.complete
task.delete
```
