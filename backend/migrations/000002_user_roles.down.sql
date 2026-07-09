update roles set name = '管理员' where code = 'admin';
update roles set name = '律师' where code = 'lawyer';
update roles set name = '助理' where code = 'assistant';
update roles set code = 'viewer', name = '只读用户' where code = 'partner_lawyer';
