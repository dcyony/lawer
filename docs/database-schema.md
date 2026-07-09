# 法律案件管理系统数据库设计

## 设计约束

- 单团队内部使用，不做多租户。
- 使用 PostgreSQL。
- 关键业务表保留 `created_at`、`updated_at`、`deleted_at`。
- 删除默认采用软删除，审计日志不做物理删除。
- 文件存储第一版使用本地磁盘，数据库只保存文件元数据和存储路径。
- 内部案件编号格式为 `CASE-{year}-{6位递增序号}`，例如 `CASE-2026-000001`。
- 内部案件编号 `case_no` 和法院案号 `court_case_no` 分开存储。
- 文档上传第一版限制单文件最大 50MB。
- 文档上传第一版只允许 `pdf`、`doc`、`docx`、`xls`、`xlsx`、`jpg`、`jpeg`、`png`、`txt`。

## 枚举建议

### 用户状态

```text
active
disabled
```

### 系统角色

```text
admin
lawyer
assistant
partner_lawyer
```

展示名称：系统管理员 / 在职律师 / 助理 / 合作律师

### 案件状态

```text
pending_assignment
assigned
communicating
mediation_success
litigation
filed
trial
awaiting_judgment
judgment
repayment_monitoring
enforcement_pending
enforcement_filed
enforcing
closed
archived
```

推荐状态流转：

```text
pending_assignment -> assigned -> communicating
communicating -> mediation_success | litigation
mediation_success -> repayment_monitoring
litigation -> filed -> trial -> mediation_success | awaiting_judgment
awaiting_judgment -> judgment -> repayment_monitoring | closed
repayment_monitoring -> closed | enforcement_pending -> enforcement_filed -> enforcing -> closed
closed -> archived
```

### 案件成员角色

```text
lead_lawyer
member_lawyer
assistant
viewer
```

### 当事人类型

```text
plaintiff
defendant
third_party
applicant
respondent
agent
court_contact
other
```

### 任务状态

```text
todo
in_progress
done
cancelled
```

### 文档类型

```text
complaint
answer
evidence
contract
judgment
notice
power_of_attorney
other
```

## 核心表

### users

系统用户表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 用户 ID |
| name | varchar(64) | 姓名 |
| email | varchar(128), unique | 登录邮箱 |
| phone | varchar(32), nullable | 手机号 |
| password_hash | varchar(255) | 密码哈希 |
| status | varchar(32) | active / disabled |
| last_login_at | timestamptz, nullable | 最近登录时间 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create unique index idx_users_email on users(email) where deleted_at is null;
create index idx_users_status on users(status);
```

### roles

角色表，第一版可初始化固定角色。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 角色 ID |
| code | varchar(32), unique | admin / lawyer / assistant / partner_lawyer |
| name | varchar(64) | 展示名称 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

### user_roles

用户角色关联表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| user_id | bigint fk users.id | 用户 ID |
| role_id | bigint fk roles.id | 角色 ID |
| created_at | timestamptz | 创建时间 |

联合唯一：

```sql
unique(user_id, role_id)
```

### debtors

债务人档案表（原 clients 表，迁移 000004 重命名）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 债务人 ID |
| debtor_no | varchar(64), nullable | 债务人编号（与导入一致，唯一） |
| name | varchar(128) | 债务人名称 |
| debtor_type | varchar(32) | individual（个人）/ company（公司） |
| credit_status | varchar(32) | normal / dishonest（失信） |
| phone | varchar(32), nullable | 电话 |
| email | varchar(128), nullable | 邮箱 |
| id_number | varchar(64), nullable | 证件号/统一社会信用代码 |
| address | varchar(255), nullable | 地址 |
| notes | text, nullable | 备注 |
| created_by | bigint fk users.id | 创建人 |
| updated_by | bigint fk users.id | 更新人 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create index idx_debtors_name on debtors(name);
create index idx_debtors_phone on debtors(phone);
create unique index idx_debtors_debtor_no on debtors(debtor_no) where deleted_at is null and debtor_no is not null;
```

### cases

案件主表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 案件 ID |
| case_no | varchar(64), unique | 内部案件编号 |
| court_case_no | varchar(128), nullable | 法院案号 |
| title | varchar(255) | 案件标题 |
| case_type | varchar(64) | 民事/刑事/行政/执行/非诉等 |
| cause_of_action | varchar(128), nullable | 案由 |
| status | varchar(32) | 案件状态 |
| court_name | varchar(128), nullable | 法院 |
| judge_name | varchar(64), nullable | 法官 |
| filing_date | date, nullable | 立案日期 |
| trial_date | timestamptz, nullable | 开庭时间 |
| closed_at | timestamptz, nullable | 结案时间 |
| lead_lawyer_id | bigint fk users.id, nullable | 主办律师 |
| debtor_id | bigint fk debtors.id, nullable | 债务人 |
| description | text, nullable | 案情摘要 |
| created_by | bigint fk users.id | 创建人 |
| updated_by | bigint fk users.id | 更新人 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create unique index idx_cases_case_no on cases(case_no) where deleted_at is null;
create index idx_cases_status on cases(status);
create index idx_cases_debtor_id on cases(debtor_id);
create index idx_cases_lead_lawyer_id on cases(lead_lawyer_id);
create index idx_cases_trial_date on cases(trial_date);
create index idx_cases_created_at on cases(created_at);
```

### case_members

案件成员表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 成员记录 ID |
| case_id | bigint fk cases.id | 案件 ID |
| user_id | bigint fk users.id | 用户 ID |
| role | varchar(32) | lead_lawyer / member_lawyer / assistant / viewer |
| created_by | bigint fk users.id | 添加人 |
| created_at | timestamptz | 创建时间 |

联合唯一：

```sql
unique(case_id, user_id)
```

### parties

案件当事人及相关联系人。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 当事人 ID |
| case_id | bigint fk cases.id | 案件 ID |
| name | varchar(128) | 名称 |
| party_type | varchar(32) | plaintiff / defendant / third_party 等 |
| entity_type | varchar(32) | individual / company / organization |
| phone | varchar(32), nullable | 电话 |
| email | varchar(128), nullable | 邮箱 |
| id_number | varchar(64), nullable | 证件号/统一社会信用代码 |
| address | varchar(255), nullable | 地址 |
| representative | varchar(128), nullable | 法定代表人/代理人 |
| notes | text, nullable | 备注 |
| created_by | bigint fk users.id | 创建人 |
| updated_by | bigint fk users.id | 更新人 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create index idx_parties_case_id on parties(case_id);
create index idx_parties_name on parties(name);
```

### tasks

案件任务表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 任务 ID |
| case_id | bigint fk cases.id | 案件 ID |
| title | varchar(255) | 任务标题 |
| description | text, nullable | 任务说明 |
| status | varchar(32) | todo / in_progress / done / cancelled |
| priority | varchar(32) | low / normal / high / urgent |
| assignee_id | bigint fk users.id, nullable | 负责人 |
| due_at | timestamptz, nullable | 截止时间 |
| completed_at | timestamptz, nullable | 完成时间 |
| created_by | bigint fk users.id | 创建人 |
| updated_by | bigint fk users.id | 更新人 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create index idx_tasks_case_id on tasks(case_id);
create index idx_tasks_assignee_id on tasks(assignee_id);
create index idx_tasks_due_at on tasks(due_at);
create index idx_tasks_status on tasks(status);
```

### case_events

案件时间线事件表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 事件 ID |
| case_id | bigint fk cases.id | 案件 ID |
| event_type | varchar(64) | created / status_changed / document_uploaded / manual 等 |
| title | varchar(255) | 事件标题 |
| content | text, nullable | 事件内容 |
| occurred_at | timestamptz | 发生时间 |
| created_by | bigint fk users.id | 创建人 |
| created_at | timestamptz | 创建时间 |

索引：

```sql
create index idx_case_events_case_id on case_events(case_id);
create index idx_case_events_occurred_at on case_events(occurred_at);
```

### documents

文件元数据表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 文档 ID |
| case_id | bigint fk cases.id | 案件 ID |
| title | varchar(255) | 文档标题 |
| document_type | varchar(64) | 文档类型 |
| original_name | varchar(255) | 原始文件名 |
| storage_path | varchar(512) | 存储路径 |
| mime_type | varchar(128) | MIME 类型 |
| size_bytes | bigint | 文件大小 |
| sha256 | char(64) | 文件哈希 |
| uploaded_by | bigint fk users.id | 上传人 |
| downloaded_count | integer | 下载次数 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz, nullable | 软删除时间 |

索引：

```sql
create index idx_documents_case_id on documents(case_id);
create index idx_documents_document_type on documents(document_type);
create index idx_documents_sha256 on documents(sha256);
```

### audit_logs

审计日志表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 日志 ID |
| user_id | bigint fk users.id, nullable | 操作人 |
| action | varchar(64) | 操作类型 |
| resource_type | varchar(64) | 资源类型 |
| resource_id | bigint, nullable | 资源 ID |
| ip | varchar(64), nullable | IP |
| user_agent | text, nullable | User-Agent |
| detail | jsonb, nullable | 详情 |
| created_at | timestamptz | 创建时间 |

索引：

```sql
create index idx_audit_logs_user_id on audit_logs(user_id);
create index idx_audit_logs_resource on audit_logs(resource_type, resource_id);
create index idx_audit_logs_created_at on audit_logs(created_at);
```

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

## 后续扩展表

第二阶段再加入：

- `evidence`：证据目录、证明目的、关联文档。
- `fees`：律师费、诉讼费、差旅费、开票状态。
- `document_templates`：文书模板。
- `notifications`：站内通知。
