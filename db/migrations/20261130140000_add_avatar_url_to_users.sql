-- +migrate Up
alter table users
    add column avatar_url varchar(2048) not null default '';

-- +migrate Down
alter table users
    drop column avatar_url;
