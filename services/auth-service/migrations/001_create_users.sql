-- Schema: auth (External Identity & Shop Membership RBAC)
-- Compatible with both single-DB schema-per-service and dedicated auth_db deployments.

CREATE SCHEMA IF NOT EXISTS auth;
SET search_path TO auth;

CREATE TABLE IF NOT EXISTS users (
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

CREATE TABLE IF NOT EXISTS shops (
    id            VARCHAR(64)  PRIMARY KEY,
    name          VARCHAR(160) NOT NULL,
    city          VARCHAR(120) NOT NULL,
    tier          VARCHAR(32)  NOT NULL DEFAULT 'REGULAR'
                  CHECK (tier IN ('REGULAR', 'OFFICIAL_STORE')),
    owner_user_id VARCHAR(64)  NOT NULL REFERENCES users(id),
    active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS shop_members (
    id         VARCHAR(64) PRIMARY KEY,
    shop_id    VARCHAR(64) NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    user_id    VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role       VARCHAR(32) NOT NULL
               CHECK (role IN ('SELLER_OWNER', 'SELLER_CATALOG_ADMIN', 'SELLER_WAREHOUSE_ADMIN', 'SELLER_CHAT_ADMIN')),
    active     BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (shop_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_shop_members_user ON shop_members(user_id);
CREATE INDEX IF NOT EXISTS idx_shop_members_shop ON shop_members(shop_id);
