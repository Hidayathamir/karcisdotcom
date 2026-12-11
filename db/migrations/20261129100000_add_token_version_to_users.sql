-- +migrate Up
alter table users
    add column token_version bigint not null default 0;

-- +migrate Down
alter table users
    drop column token_version;
