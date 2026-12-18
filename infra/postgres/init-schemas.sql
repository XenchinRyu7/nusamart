-- =============================================================================
-- NusaMart — Single-Database Schema-per-Service Bootstrap (PostgreSQL)
-- =============================================================================
-- Use this when you have access to ONE PostgreSQL database (e.g. playground,
-- staging, or intern cluster). Every microservice isolates its own tables via
-- PostgreSQL schemas (DB_SCHEMA / search_path) with ZERO cross-schema queries:
--
--   1. auth-service            (:8081) -> DB_SCHEMA=auth     (users, shops, shop_members)
--   2. internal-iam-service    (:8087) -> DB_SCHEMA=iam      (staff, audit_logs)
--   3. product-catalog-service (:8082) -> DB_SCHEMA=catalog  (products)
--   4. cart-service            (:8084) -> DB_SCHEMA=cart     (cart_items)
--   5. order-service           (:8083) -> DB_SCHEMA=orders   (orders)
--   6. payment-service         (:8085) -> DB_SCHEMA=payments (payments)
--   7. shipping-service        (:8086) -> DB_SCHEMA=shipping (shipments)
--
-- Usage:
--   psql "host=<HOST> port=5432 user=<USER> dbname=<DB> sslmode=require" \
--     -f infra/postgres/init-schemas.sql
--
-- Idempotent: safe to re-run without dropping existing data.
-- =============================================================================

BEGIN;

-- -----------------------------------------------------------------------------
-- 1. Schema: auth (auth-service — External Identity & Shop Membership RBAC)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.users (
    id            VARCHAR(64)  PRIMARY KEY,
    name          VARCHAR(120) NOT NULL,
    email         VARCHAR(160) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    salt          VARCHAR(64)  NOT NULL,
    role          VARCHAR(32)  NOT NULL DEFAULT 'BUYER'
                  CHECK (role IN ('BUYER', 'SELLER')),
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE'
                  CHECK (status IN ('ACTIVE', 'FROZEN')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth.shops (
    id            VARCHAR(64)  PRIMARY KEY,
    name          VARCHAR(160) NOT NULL,
    city          VARCHAR(120) NOT NULL,
    tier          VARCHAR(32)  NOT NULL DEFAULT 'REGULAR'
                  CHECK (tier IN ('REGULAR', 'OFFICIAL_STORE')),
    owner_user_id VARCHAR(64)  NOT NULL REFERENCES auth.users(id),
    active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth.shop_members (
    id         VARCHAR(64) PRIMARY KEY,
    shop_id    VARCHAR(64) NOT NULL REFERENCES auth.shops(id) ON DELETE CASCADE,
    user_id    VARCHAR(64) NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    role       VARCHAR(32) NOT NULL
               CHECK (role IN ('SELLER_OWNER', 'SELLER_CATALOG_ADMIN', 'SELLER_WAREHOUSE_ADMIN', 'SELLER_CHAT_ADMIN')),
    active     BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (shop_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_users_email        ON auth.users(email);
CREATE INDEX IF NOT EXISTS idx_shop_members_user  ON auth.shop_members(user_id);
CREATE INDEX IF NOT EXISTS idx_shop_members_shop  ON auth.shop_members(shop_id);

-- -----------------------------------------------------------------------------
-- 2. Schema: iam (internal-iam-service — Internal Staff Identity & Audit Trail)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS iam;

CREATE TABLE IF NOT EXISTS iam.staff (
    id            VARCHAR(64)  PRIMARY KEY,
    name          VARCHAR(120) NOT NULL,
    email         VARCHAR(160) NOT NULL UNIQUE,
    role          VARCHAR(32)  NOT NULL
                  CHECK (role IN (
                      'SUPER_ADMIN',
                      'CS_AGENT',
                      'TRUST_SAFETY',
                      'FRAUD_RISK',
                      'FINANCE_OPS',
                      'CATEGORY_MERCH',
                      'LOGISTICS_OPS'
                  )),
    active        BOOLEAN      NOT NULL DEFAULT TRUE,
    password_hash TEXT         NOT NULL,
    salt          VARCHAR(64)  NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS iam.audit_logs (
    id         VARCHAR(64) PRIMARY KEY,
    actor_id   VARCHAR(64) NOT NULL,
    actor_role VARCHAR(32) NOT NULL,
    method     VARCHAR(10) NOT NULL,
    path       TEXT        NOT NULL,
    status     INT         NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_staff_email   ON iam.staff(email);
CREATE INDEX IF NOT EXISTS idx_audit_actor   ON iam.audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON iam.audit_logs(created_at DESC);

-- -----------------------------------------------------------------------------
-- 3. Schema: catalog (product-catalog-service — Product Catalog & Inventory)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE IF NOT EXISTS catalog.products (
    id          VARCHAR(64)  PRIMARY KEY,
    merchant_id VARCHAR(64)  NOT NULL,
    name        VARCHAR(200) NOT NULL,
    category    VARCHAR(80)  NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    price_idr   BIGINT       NOT NULL CHECK (price_idr > 0),
    stock       INT          NOT NULL CHECK (stock >= 0),
    status      VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE'
                CHECK (status IN ('ACTIVE', 'BLOCKED')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_status   ON catalog.products(status);
CREATE INDEX IF NOT EXISTS idx_products_merchant ON catalog.products(merchant_id);
CREATE INDEX IF NOT EXISTS idx_products_category ON catalog.products(category);

-- -----------------------------------------------------------------------------
-- 4. Schema: cart (cart-service — Buyer Shopping Cart)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS cart;

CREATE TABLE IF NOT EXISTS cart.cart_items (
    buyer_id     VARCHAR(64)  NOT NULL,
    product_id   VARCHAR(64)  NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    price_idr    BIGINT       NOT NULL CHECK (price_idr > 0),
    quantity     INT          NOT NULL CHECK (quantity > 0),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (buyer_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_cart_items_buyer ON cart.cart_items(buyer_id);

-- -----------------------------------------------------------------------------
-- 5. Schema: orders (order-service — Core Order Management)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS orders;

CREATE TABLE IF NOT EXISTS orders.orders (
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

CREATE INDEX IF NOT EXISTS idx_orders_buyer    ON orders.orders(buyer_id);
CREATE INDEX IF NOT EXISTS idx_orders_merchant ON orders.orders(merchant_id);
CREATE INDEX IF NOT EXISTS idx_orders_status   ON orders.orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created  ON orders.orders(created_at DESC);

-- -----------------------------------------------------------------------------
-- 6. Schema: payments (payment-service — Payment & Escrow Ledger)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS payments;

CREATE TABLE IF NOT EXISTS payments.payments (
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

CREATE INDEX IF NOT EXISTS idx_payments_order  ON payments.payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_buyer  ON payments.payments(buyer_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments.payments(status);

-- -----------------------------------------------------------------------------
-- 7. Schema: shipping (shipping-service — Courier & Shipment Tracking)
-- -----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS shipping;

CREATE TABLE IF NOT EXISTS shipping.shipments (
    id         VARCHAR(64) PRIMARY KEY,
    order_id   VARCHAR(64) NOT NULL,
    courier    VARCHAR(64) NOT NULL,
    awb_number VARCHAR(64) NOT NULL UNIQUE,
    cost_idr   BIGINT      NOT NULL CHECK (cost_idr >= 0),
    status     VARCHAR(32) NOT NULL DEFAULT 'PICKUP_REQUESTED'
               CHECK (status IN ('PICKUP_REQUESTED', 'IN_TRANSIT', 'DELIVERED', 'RETURNED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shipments_order_id ON shipping.shipments(order_id);
CREATE INDEX IF NOT EXISTS idx_shipments_status   ON shipping.shipments(status);

COMMIT;
