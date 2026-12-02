-- +goose Up
-- Статус «выпускник» был словом студенческого клуба. У платформы для любых
-- организаций его нет: кто ходил, тот участник. Бывших выпускников
-- переводим в участники, чтобы они не потеряли запись на походы.
update organization_members set status = 'member' where status = 'alumni';

alter table organization_members drop constraint organization_members_status_check;
alter table organization_members add constraint organization_members_status_check
  check (status in ('guest', 'pending', 'member'));

-- +goose Down
alter table organization_members drop constraint organization_members_status_check;
alter table organization_members add constraint organization_members_status_check
  check (status in ('guest', 'pending', 'member', 'alumni'));
