-- +migrate Up
alter table bookings
    drop constraint chk_bookings_status,
    drop constraint chk_bookings_payment_status;

alter table bookings
    add constraint chk_bookings_status check (
        status in ('PENDING_PAYMENT', 'PAID', 'CANCELLED',
                   'REFUND_PENDING', 'REFUNDED', 'EXPIRED')
    ),
    add constraint chk_bookings_payment_status check (
        (payment_status in ('UNPAID', 'FAILED')
            and status in ('PENDING_PAYMENT', 'CANCELLED', 'EXPIRED'))
        or (payment_status = 'PAID'
            and status in ('PAID', 'REFUND_PENDING', 'REFUNDED'))
        or (payment_status = 'REFUNDED'
            and status in ('REFUNDED', 'CANCELLED'))
    );

create index idx_bookings_pending_hold_expiry
    on bookings (hold_expires_at, id)
    where deleted_at is null and status = 'PENDING_PAYMENT';

-- Deploy reconciliation (reviewer finding 1): bookings created before the
-- atomic decrement shipped never claimed seats, so seats_left overstates
-- availability by their passenger counts. Subtract every still-holding
-- booking (PAID, or PENDING_PAYMENT whose hold has not been swept yet),
-- floored at 0 by the CHECK — GREATEST keeps the counter valid even when
-- pre-fix oversell already happened. This runs inside the same migration
-- transaction as the code deploy, so it cannot double-subtract: post-fix
-- bookings are created only after this point and claim their own seats.
update fare_classes fc
set seats_left = greatest(fc.seats_left - coalesce(held.seats, 0), 0)
from (
    select fare_class_id, sum(passenger_count) as seats
    from bookings
    where deleted_at is null
      and fare_class_id is not null
      and (status = 'PAID' or status = 'PENDING_PAYMENT')
    group by fare_class_id
) held
where fc.id = held.fare_class_id
  and fc.deleted_at is null;

-- +migrate Down
-- Fails while EXPIRED rows exist (chk_bookings_status): move them to
-- CANCELLED first (their seats are already returned), then roll back.
drop index if exists idx_bookings_pending_hold_expiry;

alter table bookings
    drop constraint chk_bookings_payment_status,
    drop constraint chk_bookings_status;

alter table bookings
    add constraint chk_bookings_status check (
        status in ('PENDING_PAYMENT', 'PAID', 'CANCELLED', 'REFUND_PENDING', 'REFUNDED')
    ),
    add constraint chk_bookings_payment_status check (
        (payment_status in ('UNPAID', 'FAILED') and status in ('PENDING_PAYMENT', 'CANCELLED'))
        or (payment_status = 'PAID' and status in ('PAID', 'REFUND_PENDING', 'REFUNDED'))
        or (payment_status = 'REFUNDED' and status in ('REFUNDED', 'CANCELLED'))
    );
