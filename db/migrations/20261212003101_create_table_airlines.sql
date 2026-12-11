-- +migrate Up
create table airlines
(
    id         bigserial primary key,
    code       varchar(2) not null,
    name       varchar not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);

create unique index idx_airlines_code_active
    on airlines (code)
    where deleted_at is null;

-- +migrate Down
drop index if exists idx_airlines_code_active;
drop table if exists airlines;
