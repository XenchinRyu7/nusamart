-- Schema: payments (Fintech, Payment & Escrow Ledger)

CREATE SCHEMA IF NOT EXISTS payments;
SET search_path TO payments;

CREATE TABLE IF NOT EXISTS payments (
    id             VARCHAR(64) PRIMARY KEY,
    order_id       VARCHAR(64) NOT NULL,
    buyer_id       VARCHAR(64) NOT NULL,
    method         VARCHAR(32) NOT NULL,
    virtual_number VARCHAR(64) NOT NULL,
    amount_idr     BIGINT      NOT NULL CHECK (amount_idr > 0),
    status         VARCHAR(24) NOT NULL DEFAULT 'PENDING'
                   CHECK (status IN ('PENDING', 'PAID', 'EXPIRED', 'FAILED')),
    escrow_status  VARCHAR(32) NOT NULL DEFAULT 'WAITING_PAYMENT',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_payments_order ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_buyer ON payments(buyer_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
