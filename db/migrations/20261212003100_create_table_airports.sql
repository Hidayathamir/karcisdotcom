-- +migrate Up
create table airports
(
    id         bigserial primary key,
    code       varchar(3) not null,
    name       varchar not null,
    city       varchar not null,
    country    varchar not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);

create unique index idx_airports_code_active
    on airports (code)
    where deleted_at is null;

-- +migrate Down
drop index if exists idx_airports_code_active;
drop table if exists airports;
