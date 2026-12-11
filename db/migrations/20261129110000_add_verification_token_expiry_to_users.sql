-- +migrate Up
alter table users
    add column verification_token_expires_at timestamptz null;
create index idx_users_verification_token on users (verification_token) where verification_token <> '';

-- +migrate Down
drop index idx_users_verification_token;

alter table users
    drop column verification_token_expires_at;
