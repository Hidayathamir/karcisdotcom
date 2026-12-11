-- +migrate Up
insert into airports (code, name, city, country)
values ('CGK', 'Soekarno-Hatta International Airport', 'Jakarta', 'Indonesia'),
       ('DPS', 'Ngurah Rai International Airport', 'Denpasar', 'Indonesia'),
       ('SUB', 'Juanda International Airport', 'Surabaya', 'Indonesia'),
       ('SIN', 'Singapore Changi Airport', 'Singapore', 'Singapore'),
       ('KUL', 'Kuala Lumpur International Airport', 'Kuala Lumpur', 'Malaysia')
on conflict do nothing;

insert into airlines (code, name)
values ('GA', 'Garuda Indonesia'),
       ('ID', 'Batak Air'),
       ('JT', 'Lion Air'),
       ('QG', 'Citilink')
on conflict do nothing;

insert into flight_schedules (airline_code, flight_number, origin_code, destination_code, departure_at, arrival_at)
values ('GA', 'GA401', 'CGK', 'DPS', '2026-12-20 08:00:00+07', '2026-12-20 10:55:00+08'),
       ('GA', 'GA402', 'DPS', 'CGK', '2026-12-20 14:00:00+08', '2026-12-20 16:55:00+07'),
       ('ID', 'ID6511', 'CGK', 'SUB', '2026-12-20 09:30:00+07', '2026-12-20 11:20:00+07'),
       ('JT', 'JT781', 'CGK', 'SIN', '2026-12-21 07:15:00+07', '2026-12-21 10:10:00+08'),
       ('QG', 'QG317', 'SUB', 'DPS', '2026-12-21 12:00:00+07', '2026-12-21 13:05:00+08')
on conflict do nothing;

insert into fare_classes (schedule_id, cabin_class, fare_basis_code, base_price_cents, tax_cents, fee_cents, baggage_allowance_kg, refundable, seats_left)
select fs.id, f.cabin_class, f.fare_basis_code, f.base_price_cents, f.tax_cents, f.fee_cents, f.baggage_allowance_kg, f.refundable, f.seats_left
from flight_schedules fs
join (values ('ECONOMY'::varchar, 'Y'::varchar, 850000::bigint, 120000::bigint, 35000::bigint, 20.00::numeric, true, 42),
             ('BUSINESS'::varchar, 'J'::varchar, 2450000::bigint, 320000::bigint, 75000::bigint, 30.00::numeric, true, 8)) as f(cabin_class, fare_basis_code, base_price_cents, tax_cents, fee_cents, baggage_allowance_kg, refundable, seats_left)
  on true
where fs.deleted_at is null
on conflict do nothing;

-- +migrate Down
delete from fare_classes where schedule_id in (select id from flight_schedules where flight_number in ('GA401', 'GA402', 'ID6511', 'JT781', 'QG317'));
delete from flight_schedules where flight_number in ('GA401', 'GA402', 'ID6511', 'JT781', 'QG317');
delete from airlines where code in ('GA', 'ID', 'JT', 'QG');
delete from airports where code in ('CGK', 'DPS', 'SUB', 'SIN', 'KUL');
