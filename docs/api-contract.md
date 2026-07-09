# 法律案件管理系统 API 契约

## 通用约定

Base URL:

```text
/api
```

认证方式：

```text
Authorization: Bearer <access_token>
```

统一响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

分页响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [],
    "page": 1,
    "page_size": 20,
    "total": 100
  }
}
```

错误响应：

```json
{
  "code": 40001,
  "message": "invalid request",
  "data": null
}
```

## 错误码范围

```text
0      成功
400xx  请求参数错误
401xx  未登录或 token 无效
403xx  权限不足
404xx  资源不存在
409xx  资源冲突
500xx  服务端错误
```

## Auth

安全约束：

- 密码必须使用 bcrypt 或 argon2 哈希存储。
- 禁用用户不可登录。
- 登录成功和退出登录写入审计日志。
- 修改密码或重置密码后，后续实现应让旧 token 失效。

### POST /auth/login

请求：

```json
{
  "email": "admin@example.com",
  "password": "password"
}
```

响应：

```json
{
  "access_token": "xxx",
  "refresh_token": "yyy",
  "expires_in": 7200,
  "user": {
    "id": 1,
    "name": "管理员",
    "email": "admin@example.com",
    "roles": ["admin"]
  }
}
```

### POST /auth/refresh

请求：

```json
{
  "refresh_token": "yyy"
}
```

### POST /auth/logout

退出登录。第一版可由前端删除 token，后端只记录审计日志。

### GET /auth/me

返回当前登录用户信息。

## Users

### GET /users

查询参数：

```text
page
page_size
keyword
status
role
```

### POST /users

请求：

```json
{
  "name": "张律师",
  "email": "zhang@example.com",
  "phone": "13800000000",
  "password": "InitialPassword123",
  "roles": ["lawyer"]
}
```

### GET /users/:id

获取用户详情。

### PUT /users/:id

请求：

```json
{
  "name": "张律师",
  "phone": "13800000000",
  "status": "active",
  "roles": ["lawyer"]
}
```

### POST /users/:id/reset-password

请求：

```json
{
  "new_password": "NewPassword123"
}
```

## Cases

案件编号约束：

- `case_no` 是内部案件编号，格式为 `CASE-{year}-{6位递增序号}`。
- `court_case_no` 是法院案号，可以为空。
- 两者必须分开存储和展示。

案件状态流转（14 态业务工作流）：

```text
pending_assignment -> assigned -> communicating
communicating -> mediation_success | litigation
mediation_success -> repayment_monitoring
litigation -> filed -> trial
trial -> mediation_success | awaiting_judgment
awaiting_judgment -> judgment
judgment -> repayment_monitoring | closed
repayment_monitoring -> closed | enforcement_pending
enforcement_pending -> enforcement_filed -> enforcing -> closed
closed -> archived
```

状态代码与中文：待分配 / 已分配 / 沟通中 / 调解成功 / 起诉中 / 立案成功 / 开庭 / 待判决 / 判决 / 还款监控 / 待申请执行 / 执行立案 / 执行中 / 结案 / 归档

状态流转由后端 FSM 校验；详情接口返回 `available_actions` 供前端展示操作按钮。

### GET /cases

查询参数：

```text
page
page_size
keyword
status
case_type
lead_lawyer_id
debtor_id
import_batch_id
source
trial_date_from
trial_date_to
```

响应 item：

```json
{
  "id": 1,
  "case_no": "CASE-2026-0001",
  "court_case_no": "(2026)沪0101民初1号",
  "title": "某某合同纠纷案",
  "case_type": "civil",
  "cause_of_action": "合同纠纷",
  "status": "trial",
  "court_name": "上海市黄浦区人民法院",
  "trial_date": "2026-08-01T09:30:00+08:00",
  "lead_lawyer": {
    "id": 2,
    "name": "张律师"
  },
  "debtor": {
    "id": 1,
    "name": "上海某某公司"
  },
  "created_at": "2026-07-03T10:00:00+08:00"
}
```

### POST /cases

请求：

```json
{
  "case_no": "CASE-2026-0001",
  "court_case_no": "(2026)沪0101民初1号",
  "title": "某某合同纠纷案",
  "case_type": "civil",
  "cause_of_action": "合同纠纷",
  "status": "filing",
  "court_name": "上海市黄浦区人民法院",
  "judge_name": "王法官",
  "filing_date": "2026-07-01",
  "trial_date": "2026-08-01T09:30:00+08:00",
  "lead_lawyer_id": 2,
  "debtor_id": 1,
  "description": "案件摘要"
}
```

### GET /cases/:id

返回案件详情，包括 `available_actions`、客户、当事人、成员、最近任务、最近文档和时间线摘要。

### POST /cases/:id/transitions

状态流转（按 `action` 执行，后端校验 FSM 与角色权限）。

请求示例：

```json
{
  "action": "filing_approved",
  "court_case_no": "(2026)沪0101民初1号",
  "court_name": "上海市黄浦区人民法院",
  "filing_date": "2026-07-01"
}
```

`action` 枚举：`start_communicating`、`mediation_success`、`start_litigation`、`filing_approved`、`start_trial`、`trial_mediation_success`、`trial_mediation_failed`、`record_judgment`、`create_repayment_plan`、`complete_repayment`、`start_enforcement`、`enforcement_filed`、`start_enforcing`、`enforcement_close`、`archive`

### POST /cases/import-preview

Excel 导入预览（admin，不写库）。返回每行债务人匹配动作、警告及汇总统计。

### POST /cases/import

Excel 批量导入（admin）。multipart `file` 字段。建议先调用 preview 确认后再导入。

导入债务人规则：

- 按 **债务人编号**（trim + 大写）唯一匹配；兼容旧列名「客户号」
- 不存在则创建；已存在则关联，**名称不一致仅警告不阻断**
- 不再单独创建 `parties` 被告记录，案件当事人信息来自关联债务人
- 同一债务人可有多条同类型案件

响应含 `debtor_summary`：`debtors_created`、`debtors_linked`、`name_mismatch_warnings`、`placeholder_names`

### GET /cases/import-template

下载导入模板（admin）。模板列含：序号、债务人编号、债务人名称、债务人类型、案件类型等。

导入时按「债务人编号」匹配已有债务人；不存在则自动创建，编号原样保存。名称优先使用「债务人名称」列，未填时默认 `债务人-{编号}`；类型未填时默认「个人」。旧模板列名（客户号/客户名称/对方当事人姓名）仍兼容。

### GET /cases/import-batches

导入批次列表（admin）。

### POST /cases/batch-assign

批量分配助理与执行律师（admin）。

```json
{
  "case_ids": [1, 2],
  "assistant_id": 3,
  "lead_lawyer_id": 4
}
```

### POST /cases/batch-close

批量结案（admin）。

### GET/POST /cases/:id/communications

沟通记录列表 / 新增。

### GET /cases/:id/mediations

调解记录列表。

### GET/POST /cases/:id/repayment-plans

还款计划列表 / 创建。

### PATCH /cases/repayment-installments/:id

登记某期还款。

### GET /cases/:id/enforcements

执行记录列表。

### PUT /cases/:id

更新案件基础信息。

### DELETE /cases/:id

软删除案件，仅 `admin` 或案件主办律师可操作。

## Case Members

### GET /cases/:id/members

获取案件成员。

### POST /cases/:id/members

请求：

```json
{
  "user_id": 3,
  "role": "assistant"
}
```

### PUT /cases/:id/members/:userId

请求：

```json
{
  "role": "member_lawyer"
}
```

### DELETE /cases/:id/members/:userId

移除案件成员。

## Debtors

### GET /debtors

查询参数：

```text
page
page_size
keyword
debtor_type
```

### POST /debtors

请求：

```json
{
  "debtor_no": "D20260001",
  "name": "张三",
  "debtor_type": "individual",
  "phone": "13800000000",
  "email": "zhang@example.com",
  "id_number": "310101199001011234",
  "address": "上海市...",
  "notes": "备注"
}
```

字段说明：

- `debtor_no`：债务人编号，创建后不可修改；与 Excel 导入「债务人编号」列保持一致，系统内唯一。
- `debtor_type`：`individual`（个人）或 `company`（公司）；导入模板可填「个人」「公司」，未填默认个人。

响应 `DebtorItem` 包含 `debtor_no`、`name`、`debtor_type` 及联系方式字段。

### GET /debtors/:id

返回债务人详情，含关联案件与导入批次汇总。

响应 `DebtorDetail` 在 `DebtorItem` 基础上扩展：

```json
{
  "id": 1,
  "debtor_no": "D20260001",
  "name": "张三",
  "debtor_type": "individual",
  "credit_status": "normal",
  "case_count": 3,
  "cases": [
    {
      "id": 10,
      "case_no": "CASE-2026-000010",
      "title": "借款合同纠纷",
      "case_type": "loan",
      "status": "in_progress",
      "source": "import",
      "created_at": "2026-01-15T10:00:00+08:00",
      "import_batch": {
        "id": 2,
        "batch_no": "BATCH-2026-000002",
        "file_name": "cases-jan.xlsx",
        "imported_at": "2026-01-15T09:30:00+08:00"
      }
    }
  ],
  "import_batches": [
    {
      "id": 2,
      "batch_no": "BATCH-2026-000002",
      "file_name": "cases-jan.xlsx",
      "imported_at": "2026-01-15T09:30:00+08:00",
      "case_count": 2
    }
  ]
}
```

说明：

- `case_count`：该债务人关联案件总数。
- `cases`：按创建时间倒序，最多返回 100 条；每条可含嵌套 `import_batch`（手动创建案件无此字段）。
- `import_batches`：从关联案件中聚合的导入批次列表，含该批次下本债务人的案件数 `case_count`，按导入时间倒序。

### PUT /debtors/:id

更新债务人信息（不含 `debtor_no`，编号创建后锁定）。

请求体：

```json
{
  "name": "张三",
  "debtor_type": "individual",
  "phone": "13800000000"
}
```

### DELETE /debtors/:id

软删除债务人。有关联未结案件时应禁止删除。

## Parties

### GET /cases/:id/parties

获取案件当事人。

### POST /cases/:id/parties

请求：

```json
{
  "name": "李某",
  "party_type": "plaintiff",
  "entity_type": "individual",
  "phone": "13900000000",
  "email": "li@example.com",
  "id_number": "310101XXXXXXXXXXXX",
  "address": "上海市...",
  "representative": "",
  "notes": ""
}
```

### PUT /parties/:id

更新当事人信息。

### DELETE /parties/:id

软删除当事人。

## Tasks

### GET /cases/:id/tasks

查询参数：

```text
status
assignee_id
due_from
due_to
```

### GET /tasks

任务中心列表，默认返回当前用户相关任务。

查询参数：

```text
page
page_size
status
assignee_id
overdue
due_from
due_to
```

### POST /cases/:id/tasks

请求：

```json
{
  "title": "提交证据目录",
  "description": "整理第一组证据并提交法院",
  "priority": "high",
  "assignee_id": 3,
  "due_at": "2026-07-20T18:00:00+08:00"
}
```

### PUT /tasks/:id

更新任务。

### POST /tasks/:id/complete

完成任务。

### DELETE /tasks/:id

软删除任务。

## Case Events

### GET /cases/:id/events

获取案件时间线。

### POST /cases/:id/events

请求：

```json
{
  "title": "第一次庭前会议",
  "content": "与客户确认争议焦点和证据材料。",
  "occurred_at": "2026-07-18T14:00:00+08:00"
}
```

## Documents

上传约束：

- 第一版单文件最大 50MB。
- 允许扩展名：`pdf`、`doc`、`docx`、`xls`、`xlsx`、`jpg`、`jpeg`、`png`、`txt`。
- 后端必须计算 SHA-256。
- 删除文档只软删除记录，第一版不物理删除文件。

### GET /cases/:id/documents

查询参数：

```text
document_type
keyword
```

### POST /cases/:id/documents

`multipart/form-data`

字段：

```text
file
title
document_type
```

后端处理：

- 校验文件大小。
- 计算 SHA-256。
- 保存到本地 uploads。
- 写入 documents。
- 写入 case_events。
- 写入 audit_logs。

### GET /documents/:id/download

下载文档，下载次数加 1，并写审计日志。

### DELETE /documents/:id

软删除文档记录，物理文件第一版不删除。

## Audit Logs

### GET /audit-logs

仅 `admin` 可访问。

查询参数：

```text
page
page_size
user_id
action
resource_type
resource_id
created_from
created_to
```

## Dashboard

### GET /dashboard/summary

返回：

```json
{
  "case_count": 120,
  "active_case_count": 86,
  "overdue_task_count": 5,
  "today_task_count": 8,
  "upcoming_trial_count": 3
}
```

### GET /dashboard/my-tasks

返回当前用户最近任务。

### GET /dashboard/upcoming-trials

返回近期庭审。

## Health

### GET /healthz

服务存活检查。

### GET /readyz

检查数据库连接、上传目录可写。
