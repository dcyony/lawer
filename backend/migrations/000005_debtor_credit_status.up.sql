-- Move credit_status from case parties to debtor master record
alter table debtors add column if not exists credit_status varchar(32) not null default 'normal';

update debtors d
set credit_status = 'dishonest'
from cases c
join parties p on p.case_id = c.id and p.party_type = 'defendant' and p.credit_status = 'dishonest'
where c.debtor_id = d.id and d.deleted_at is null;
