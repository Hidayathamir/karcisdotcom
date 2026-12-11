-- +migrate Up
alter table users
    add column bio varchar(150) not null default '';

-- +migrate Down
alter table users
    drop column bio;
