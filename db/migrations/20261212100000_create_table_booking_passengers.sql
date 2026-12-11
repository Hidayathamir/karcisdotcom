-- +migrate Up
create table booking_passengers
(
    id          bigserial primary key,
    booking_id  bigint not null references bookings (id) on delete cascade,
    type        varchar not null,
    title       varchar not null,
    first_name  varchar not null,
    last_name   varchar not null,
    id_number   varchar null,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now(),
    deleted_at  timestamptz null,
    constraint chk_booking_passengers_type check (type in ('ADULT', 'CHILD', 'INFANT')),
    constraint chk_booking_passengers_last_name check (last_name <> '')
);

create index idx_booking_passengers_booking_id
    on booking_passengers (booking_id)
    where deleted_at is null;

create index idx_booking_passengers_deleted_at
    on booking_passengers (deleted_at);

-- +migrate Down
drop index if exists idx_booking_passengers_deleted_at;
drop index if exists idx_booking_passengers_booking_id;
drop table if exists booking_passengers;
