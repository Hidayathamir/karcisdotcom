-- +migrate Up
create table flight_schedules
(
    id              bigserial primary key,
    airline_code    varchar(2) not null,
    flight_number   varchar not null,
    origin_code     varchar(3) not null,
    destination_code varchar(3) not null,
    departure_at    timestamptz not null,
    arrival_at      timestamptz not null,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    deleted_at      timestamptz null,
    constraint chk_flight_schedules_arrival_after_departure check (arrival_at > departure_at),
    constraint chk_flight_schedules_origin_not_destination check (origin_code <> destination_code)
);

create index idx_flight_schedules_route_departure
    on flight_schedules (origin_code, destination_code, departure_at)
    where deleted_at is null;

create unique index idx_flight_schedules_flight_number_departure_active
    on flight_schedules (flight_number, departure_at)
    where deleted_at is null;

-- +migrate Down
drop index if exists idx_flight_schedules_flight_number_departure_active;
drop index if exists idx_flight_schedules_route_departure;
drop table if exists flight_schedules;
