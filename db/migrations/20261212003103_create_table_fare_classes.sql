-- +migrate Up
create table fare_classes
(
    id                  bigserial primary key,
    schedule_id         bigint not null references flight_schedules (id) on delete cascade,
    cabin_class         varchar not null,
    fare_basis_code     varchar not null,
    base_price_cents    bigint not null,
    tax_cents           bigint not null,
    fee_cents           bigint not null,
    baggage_allowance_kg numeric(6,2) not null default 0,
    refundable          boolean not null default false,
    seats_left          integer not null default 0,
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now(),
    deleted_at          timestamptz null,
    constraint chk_fare_classes_non_negative_amounts check (
        base_price_cents >= 0 and tax_cents >= 0 and fee_cents >= 0 and baggage_allowance_kg >= 0 and seats_left >= 0
    )
);

create unique index idx_fare_classes_schedule_cabin_basis_active
    on fare_classes (schedule_id, cabin_class, fare_basis_code)
    where deleted_at is null;

create index idx_fare_classes_schedule_id
    on fare_classes (schedule_id)
    where deleted_at is null;

-- +migrate Down
drop index if exists idx_fare_classes_schedule_id;
drop index if exists idx_fare_classes_schedule_cabin_basis_active;
drop table if exists fare_classes;
