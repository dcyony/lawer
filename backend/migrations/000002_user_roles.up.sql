update roles set code = 'partner_lawyer', name = '合作律师' where code = 'viewer';
update roles set name = '系统管理员' where code = 'admin';
update roles set name = '在职律师' where code = 'lawyer';
update roles set name = '助理' where code = 'assistant';
