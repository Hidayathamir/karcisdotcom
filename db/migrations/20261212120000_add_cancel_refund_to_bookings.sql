-- +migrate Up
alter table bookings
    drop constraint chk_bookings_paid_at_consistency,
    drop constraint chk_bookings_payment_status;

alter table bookings
    add constraint chk_bookings_status check (
        status in ('PENDING_PAYMENT', 'PAID', 'CANCELLED', 'REFUND_PENDING', 'REFUNDED')
    ),
    add constraint chk_bookings_payment_status check (
        (payment_status in ('UNPAID', 'FAILED') and status in ('PENDING_PAYMENT', 'CANCELLED'))
        or (payment_status = 'PAID' and status in ('PAID', 'REFUND_PENDING', 'REFUNDED'))
        or (payment_status = 'REFUNDED' and status in ('REFUNDED', 'CANCELLED'))
    ),
    add constraint chk_bookings_paid_at_consistency check (
        (payment_status = 'PAID' and paid_at is not null)
        or (payment_status in ('UNPAID', 'FAILED') and paid_at is null)
        or (payment_status = 'REFUNDED' and paid_at is not null)
    );

alter table bookings
    add column cancel_reason varchar,
    add column cancelled_at timestamptz null,
    add column refund_amount_cents bigint not null default 0,
    add column refunded_at timestamptz null,
    add constraint chk_bookings_refund_amount_non_negative check (refund_amount_cents >= 0);

-- +migrate Down
alter table bookings
    drop constraint if exists chk_bookings_refund_amount_non_negative,
    drop constraint if exists chk_bookings_paid_at_consistency,
    drop constraint if exists chk_bookings_payment_status,
    drop constraint if exists chk_bookings_status;

alter table bookings
    drop column if exists refunded_at,
    drop column if exists refund_amount_cents,
    drop column if exists cancelled_at,
    drop column if exists cancel_reason;

alter table bookings
    add constraint chk_bookings_payment_status check (payment_status in ('UNPAID', 'PAID', 'FAILED')),
    add constraint chk_bookings_paid_at_consistency check (
        (payment_status = 'PAID' and paid_at is not null)
        or (payment_status in ('UNPAID', 'FAILED') and paid_at is null)
    );
