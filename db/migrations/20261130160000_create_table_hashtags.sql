-- +migrate Up
create table hashtags
(
    id         bigserial   primary key,
    name       text        not null,
    created_at timestamptz not null default now(),

    constraint uq_hashtags_name
        unique (name)
);

-- +migrate Down
drop table hashtags;
