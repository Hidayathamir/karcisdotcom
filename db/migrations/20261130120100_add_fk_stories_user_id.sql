-- +migrate Up
alter table stories add constraint 
fk_stories_user_id foreign key (user_id) references users (id) on delete cascade;

-- +migrate Down
alter table stories drop constraint fk_stories_user_id;
