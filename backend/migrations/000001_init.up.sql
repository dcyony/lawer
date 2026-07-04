create table roles (
    id bigserial primary key,
    code varchar(32) not null unique,
    name varchar(64) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table users (
    id bigserial primary key,
    name varchar(64) not null,
    email varchar(128) not null,
    phone varchar(32),
    password_hash varchar(255) not null,
    status varchar(32) not null default 'active',
    last_login_at timestamptz,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create unique index idx_users_email on users(email) where deleted_at is null;
create index idx_users_status on users(status);

create table user_roles (
    user_id bigint not null references users(id),
    role_id bigint not null references roles(id),
    created_at timestamptz not null default now(),
    primary key (user_id, role_id)
);

create table clients (
    id bigserial primary key,
    name varchar(128) not null,
    client_type varchar(32) not null,
    phone varchar(32),
    email varchar(128),
    id_number varchar(64),
    address varchar(255),
    notes text,
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create index idx_clients_name on clients(name);
create index idx_clients_phone on clients(phone);

create table cases (
    id bigserial primary key,
    case_no varchar(64) not null,
    court_case_no varchar(128),
    title varchar(255) not null,
    case_type varchar(64) not null,
    cause_of_action varchar(128),
    status varchar(32) not null,
    court_name varchar(128),
    judge_name varchar(64),
    filing_date date,
    trial_date timestamptz,
    closed_at timestamptz,
    lead_lawyer_id bigint references users(id),
    client_id bigint references clients(id),
    description text,
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create unique index idx_cases_case_no on cases(case_no) where deleted_at is null;
create index idx_cases_status on cases(status);
create index idx_cases_client_id on cases(client_id);
create index idx_cases_lead_lawyer_id on cases(lead_lawyer_id);
create index idx_cases_trial_date on cases(trial_date);
create index idx_cases_created_at on cases(created_at);

create table case_members (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    user_id bigint not null references users(id),
    role varchar(32) not null,
    created_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    unique(case_id, user_id)
);

create table parties (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    name varchar(128) not null,
    party_type varchar(32) not null,
    entity_type varchar(32) not null,
    phone varchar(32),
    email varchar(128),
    id_number varchar(64),
    address varchar(255),
    representative varchar(128),
    notes text,
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create index idx_parties_case_id on parties(case_id);
create index idx_parties_name on parties(name);

create table tasks (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    title varchar(255) not null,
    description text,
    status varchar(32) not null default 'todo',
    priority varchar(32) not null default 'normal',
    assignee_id bigint references users(id),
    due_at timestamptz,
    completed_at timestamptz,
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create index idx_tasks_case_id on tasks(case_id);
create index idx_tasks_assignee_id on tasks(assignee_id);
create index idx_tasks_due_at on tasks(due_at);
create index idx_tasks_status on tasks(status);

create table case_events (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    event_type varchar(64) not null,
    title varchar(255) not null,
    content text,
    occurred_at timestamptz not null,
    created_by bigint not null references users(id),
    created_at timestamptz not null default now()
);

create index idx_case_events_case_id on case_events(case_id);
create index idx_case_events_occurred_at on case_events(occurred_at);

create table documents (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    title varchar(255) not null,
    document_type varchar(64) not null,
    original_name varchar(255) not null,
    storage_path varchar(512) not null,
    mime_type varchar(128) not null,
    size_bytes bigint not null,
    sha256 char(64) not null,
    uploaded_by bigint not null references users(id),
    downloaded_count integer not null default 0,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create index idx_documents_case_id on documents(case_id);
create index idx_documents_document_type on documents(document_type);
create index idx_documents_sha256 on documents(sha256);

create table audit_logs (
    id bigserial primary key,
    user_id bigint references users(id),
    action varchar(64) not null,
    resource_type varchar(64) not null,
    resource_id bigint,
    ip varchar(64),
    user_agent text,
    detail jsonb,
    created_at timestamptz not null default now()
);

create index idx_audit_logs_user_id on audit_logs(user_id);
create index idx_audit_logs_resource on audit_logs(resource_type, resource_id);
create index idx_audit_logs_created_at on audit_logs(created_at);

insert into roles (code, name)
values
    ('admin', '管理员'),
    ('lawyer', '律师'),
    ('assistant', '助理'),
    ('viewer', '只读用户');

