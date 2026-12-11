-- +migrate Up
alter table bookings
    add column payment_status varchar not null default 'UNPAID',
    add column payment_amount_cents bigint not null default 0,
    add column paid_at timestamptz null;

alter table bookings
    add constraint chk_bookings_payment_status check (payment_status in ('UNPAID', 'PAID', 'FAILED')),
    add constraint chk_bookings_payment_amount_non_negative check (payment_amount_cents >= 0),
    add constraint chk_bookings_paid_at_consistency check (
        (payment_status = 'PAID' and paid_at is not null)
        or (payment_status in ('UNPAID', 'FAILED') and paid_at is null)
    );

-- +migrate Down
alter table bookings
    drop constraint if exists chk_bookings_paid_at_consistency,
    drop constraint if exists chk_bookings_payment_amount_non_negative,
    drop constraint if exists chk_bookings_payment_status,
    drop column if exists paid_at,
    drop column if exists payment_amount_cents,
    drop column if exists payment_status;
