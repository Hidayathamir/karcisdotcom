-- +migrate Up
create table stories
(
    id         bigserial   primary key,
    user_id    bigint      not null,
    image_url  text        not null,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null,
    deleted_at timestamptz null
);

-- +migrate Down
drop table stories;
