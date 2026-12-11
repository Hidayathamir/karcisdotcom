-- +migrate Up
create table bookings
(
    id                          bigserial primary key,
    code                        varchar not null,
    user_id                     bigint not null references users (id) on delete cascade,
    schedule_id                 bigint not null references flight_schedules (id) on delete cascade,
    fare_class_id               bigint null references fare_classes (id) on delete cascade,
    airline_code                varchar not null,
    flight_number               varchar not null,
    origin_code                 varchar(3) not null,
    destination_code            varchar(3) not null,
    departure_at                timestamptz not null,
    arrival_at                  timestamptz not null,
    cabin_class                 varchar not null,
    fare_basis_code             varchar not null,
    base_price_cents            bigint not null,
    tax_cents                   bigint not null,
    fee_cents                   bigint not null,
    total_per_passenger_cents   bigint not null,
    total_price_cents           bigint not null,
    passenger_count             integer not null,
    status                      varchar not null default 'PENDING_PAYMENT',
    hold_expires_at             timestamptz not null,
    created_at                  timestamptz not null default now(),
    updated_at                  timestamptz not null default now(),
    deleted_at                  timestamptz null,
    constraint chk_bookings_passenger_count_positive check (passenger_count > 0),
    constraint chk_bookings_non_negative_amounts check (
        base_price_cents >= 0 and tax_cents >= 0 and fee_cents >= 0
        and total_per_passenger_cents >= 0 and total_price_cents >= 0
    ),
    constraint chk_bookings_total_consistency check (
        total_per_passenger_cents = base_price_cents + tax_cents + fee_cents
        and total_price_cents = total_per_passenger_cents * passenger_count
    ),
    constraint chk_bookings_arrival_after_departure check (arrival_at > departure_at)
);

create unique index idx_bookings_code_active
    on bookings (code)
    where deleted_at is null;

create index idx_bookings_user_id
    on bookings (user_id)
    where deleted_at is null;

create index idx_bookings_schedule_id
    on bookings (schedule_id)
    where deleted_at is null;

create index idx_bookings_deleted_at
    on bookings (deleted_at);

-- +migrate Down
drop index if exists idx_bookings_deleted_at;
drop index if exists idx_bookings_schedule_id;
drop index if exists idx_bookings_user_id;
drop index if exists idx_bookings_code_active;
drop table if exists bookings;
