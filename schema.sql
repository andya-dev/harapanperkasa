-- ============================================================
--  SCHEMA: warehouse
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ----------------------------------------------------------
--  ROLES / AUTHORITIES
-- ----------------------------------------------------------
CREATE TABLE roles (
    id   SERIAL       PRIMARY KEY,
    name VARCHAR(50)  NOT NULL UNIQUE  -- 'owner' | 'head_warehouse' | 'admin_warehouse'
);

INSERT INTO roles (name) VALUES
    ('owner'),
    ('head_warehouse'),
    ('admin_warehouse');

-- ----------------------------------------------------------
--  USERS
-- ----------------------------------------------------------
CREATE TABLE users (
    id         UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(100)  NOT NULL,
    email      VARCHAR(150)  NOT NULL UNIQUE,
    password   TEXT          NOT NULL,          -- argon2i hash
    role_id    INT           NOT NULL REFERENCES roles(id),
    is_active  BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email   ON users(email);
CREATE INDEX idx_users_role_id ON users(role_id);

-- ----------------------------------------------------------
--  REFRESH TOKENS  (optional — for token revocation)
-- ----------------------------------------------------------
CREATE TABLE refresh_tokens (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token      TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
