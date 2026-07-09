update case_communications set contact_target = 'client' where contact_target = 'debtor';

alter index if exists idx_cases_debtor_id rename to idx_cases_client_id;
alter table cases rename column debtor_id to client_id;

alter index if exists idx_debtors_phone rename to idx_clients_phone;
alter index if exists idx_debtors_name rename to idx_clients_name;
alter index if exists idx_debtors_debtor_no rename to idx_clients_client_no;

alter table debtors rename column debtor_type to client_type;
alter table debtors rename column debtor_no to client_no;
alter table debtors rename to clients;
