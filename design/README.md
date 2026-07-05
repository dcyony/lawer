# Pencil 前端原型

本目录存放 [Pencil.dev](https://pencil.dev) 设计文件，作为 Next.js 实现前的唯一 UI 依据。

## 前置条件

1. 在 Cursor 扩展市场安装 **Pencil**
2. 按提示完成激活（pencil.dev 邮箱验证）
3. 打开 **Settings → Tools & MCP**，确认 Pencil MCP 已连接
4. 设计系统建议选用 **shadcn/ui**（与开发计划一致）

## 文件说明

| 文件 | 内容 |
|------|------|
| `lawer-app.pen` | 主画布：8 个必做页面（登录页、工作台已按凯耀品牌风格细化） |
| `components.pen` | 可复用组件（侧栏、顶栏、表格、表单） |
| `assets/kaiyao-logo.png` | 北京凯耀律师事务所 Logo（登录页、侧栏引用） |

## 必做页面（与 AGENTS.md 一致）

- 登录页
- Dashboard
- 案件列表 / 案件详情
- 客户管理
- 任务中心
- 文档管理
- 用户管理

详细交互与字段见 [docs/frontend-pencil-brief.md](../docs/frontend-pencil-brief.md)。

## 工作流

1. 双击 `.pen` 文件在 Pencil 画布中打开
2. 在画布上完善布局、组件与中文文案
3. 保存并提交 Git
4. 原型确认后，再创建 `frontend/` 并用 Next.js 实现

## 从原型到代码

原型确认后，在 Cursor 中提示：

```text
根据 design/lawer-app.pen 中的「案件列表」页面，用 Next.js + shadcn/ui 实现 /cases 路由。
API 契约见 docs/api-contract.md，文案使用中文。
```
