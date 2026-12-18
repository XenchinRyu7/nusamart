-- shipping-service schema (isolated via PostgreSQL schema-per-service)
CREATE SCHEMA IF NOT EXISTS shipping;
SET search_path TO shipping;

CREATE TABLE IF NOT EXISTS shipments (
    id         VARCHAR(64) PRIMARY KEY,
    order_id   VARCHAR(64) NOT NULL,
    courier    VARCHAR(64) NOT NULL,
    awb_number VARCHAR(64) NOT NULL UNIQUE,
    cost_idr   BIGINT      NOT NULL CHECK (cost_idr >= 0),
    status     VARCHAR(32) NOT NULL DEFAULT 'PICKUP_REQUESTED'
                           CHECK (status IN ('PICKUP_REQUESTED', 'IN_TRANSIT', 'DELIVERED', 'RETURNED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shipments_order_id ON shipments (order_id);
CREATE INDEX IF NOT EXISTS idx_shipments_status   ON shipments (status);
