-- Schema: cart (Buyer Shopping Cart)

CREATE SCHEMA IF NOT EXISTS cart;
SET search_path TO cart;

CREATE TABLE IF NOT EXISTS cart_items (
    buyer_id     VARCHAR(64)  NOT NULL,
    product_id   VARCHAR(64)  NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    price_idr    BIGINT       NOT NULL CHECK (price_idr > 0),
    quantity     INT          NOT NULL CHECK (quantity > 0),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (buyer_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_cart_items_buyer ON cart_items(buyer_id);
