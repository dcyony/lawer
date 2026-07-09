update cases set status = 'pending_assignment' where status = 'consulting';
update cases set status = 'litigation' where status = 'filing';
update cases set status = 'mediation_success' where status = 'mediation';
update cases set status = 'enforcing' where status = 'enforcement';

alter table clients add column if not exists client_no varchar(64);
create unique index if not exists idx_clients_client_no on clients(client_no) where deleted_at is null and client_no is not null;

create table if not exists case_import_batches (
    id bigserial primary key,
    batch_no varchar(32) not null unique,
    file_name varchar(255) not null,
    imported_at timestamptz not null,
    total_rows integer not null default 0,
    success_count integer not null default 0,
    fail_count integer not null default 0,
    imported_by bigint not null references users(id),
    created_at timestamptz not null default now()
);
create index if not exists idx_case_import_batches_imported_at on case_import_batches(imported_at);

alter table cases add column if not exists import_batch_id bigint references case_import_batches(id);
alter table cases add column if not exists source varchar(16) not null default 'manual';
alter table cases add column if not exists proxy_stage varchar(64);
alter table cases add column if not exists entrusted_at date;
alter table cases add column if not exists overdue_days integer;
alter table cases add column if not exists base_agency_fee numeric(12,2);
alter table cases add column if not exists agency_fee_rate numeric(8,4);
alter table cases add column if not exists proxy_lawyer_name varchar(64);
alter table cases add column if not exists proxy_lawyer_phone varchar(32);

create index if not exists idx_cases_import_batch_id on cases(import_batch_id);
create index if not exists idx_cases_source on cases(source);

alter table parties add column if not exists credit_status varchar(32) not null default 'normal';

create table if not exists case_communications (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    contact_target varchar(32) not null,
    contact_method varchar(32) not null,
    communicated_at timestamptz not null,
    summary text not null,
    notes text,
    result varchar(32) not null default 'none',
    created_by bigint not null references users(id),
    created_at timestamptz not null default now()
);
create index if not exists idx_case_communications_case_id on case_communications(case_id);

create table if not exists repayment_plans (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    source varchar(32) not null,
    total_amount numeric(14,2) not null,
    start_date date not null,
    status varchar(32) not null default 'active',
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);
create index if not exists idx_repayment_plans_case_id on repayment_plans(case_id);

create table if not exists repayment_installments (
    id bigserial primary key,
    plan_id bigint not null references repayment_plans(id),
    period_no int not null,
    due_date date not null,
    amount numeric(14,2) not null,
    paid_amount numeric(14,2) not null default 0,
    status varchar(32) not null default 'pending',
    paid_at timestamptz,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index if not exists idx_repayment_installments_plan_id on repayment_installments(plan_id);

create table if not exists mediation_records (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    stage varchar(32) not null,
    result varchar(32) not null,
    conclusion text not null,
    mediated_at date not null,
    plan_id bigint references repayment_plans(id),
    created_by bigint not null references users(id),
    created_at timestamptz not null default now()
);
create index if not exists idx_mediation_records_case_id on mediation_records(case_id);

create table if not exists enforcement_records (
    id bigserial primary key,
    case_id bigint not null references cases(id),
    enforcement_court_case_no varchar(128),
    judge_name varchar(64),
    measure varchar(64),
    conclusion text,
    closed_at timestamptz,
    created_by bigint not null references users(id),
    updated_by bigint not null references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index if not exists idx_enforcement_records_case_id on enforcement_records(case_id);
