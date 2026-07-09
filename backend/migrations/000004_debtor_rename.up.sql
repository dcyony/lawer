-- Rename clients (mislabeled) to debtors
alter table clients rename to debtors;
alter table debtors rename column client_no to debtor_no;
alter table debtors rename column client_type to debtor_type;

alter index if exists idx_clients_client_no rename to idx_debtors_debtor_no;
alter index if exists idx_clients_name rename to idx_debtors_name;
alter index if exists idx_clients_phone rename to idx_debtors_phone;

alter table cases rename column client_id to debtor_id;
alter index if exists idx_cases_client_id rename to idx_cases_debtor_id;

update case_communications set contact_target = 'debtor' where contact_target = 'client';
