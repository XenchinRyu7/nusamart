-- Schema: orders (Core Order Management)

CREATE SCHEMA IF NOT EXISTS orders;
SET search_path TO orders;

CREATE TABLE IF NOT EXISTS orders (
    id              VARCHAR(64)  PRIMARY KEY,
    buyer_id        VARCHAR(64)  NOT NULL,
    merchant_id     VARCHAR(64)  NOT NULL,
    product_id      VARCHAR(64)  NOT NULL,
    product_name    VARCHAR(200) NOT NULL,
    quantity        INT          NOT NULL CHECK (quantity > 0),
    unit_price_idr  BIGINT       NOT NULL CHECK (unit_price_idr > 0),
    total_price_idr BIGINT       NOT NULL CHECK (total_price_idr > 0),
    status          VARCHAR(32)  NOT NULL DEFAULT 'PENDING_PAYMENT'
                    CHECK (status IN (
                        'PENDING_PAYMENT',
                        'PROCESSING',
                        'SHIPPED',
                        'DELIVERED',
                        'COMPLETED',
                        'CANCELLED',
                        'DISPUTED'
                    )),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_buyer ON orders(buyer_id);
CREATE INDEX IF NOT EXISTS idx_orders_merchant ON orders(merchant_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created ON orders(created_at DESC);
