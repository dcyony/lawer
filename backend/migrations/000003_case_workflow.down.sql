drop table if exists enforcement_records;
drop table if exists mediation_records;
drop table if exists repayment_installments;
drop table if exists repayment_plans;
drop table if exists case_communications;

alter table cases drop column if exists import_batch_id;
alter table cases drop column if exists source;
alter table cases drop column if exists proxy_stage;
alter table cases drop column if exists entrusted_at;
alter table cases drop column if exists overdue_days;
alter table cases drop column if exists base_agency_fee;
alter table cases drop column if exists agency_fee_rate;
alter table cases drop column if exists proxy_lawyer_name;
alter table cases drop column if exists proxy_lawyer_phone;

drop table if exists case_import_batches;
alter table clients drop column if exists client_no;
alter table parties drop column if exists credit_status;

update cases set status = 'consulting' where status = 'pending_assignment';
update cases set status = 'filing' where status = 'litigation';
update cases set status = 'mediation' where status = 'mediation_success';
update cases set status = 'enforcement' where status = 'enforcing';
