CREATE TABLE roles (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_system   BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE UNIQUE INDEX roles_name_unique ON roles (LOWER(name));

CREATE TABLE role_permissions (
    role_id    BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission TEXT NOT NULL,
    PRIMARY KEY (role_id, permission)
);

CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          TEXT NOT NULL,
    username      TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role_id       BIGINT NOT NULL REFERENCES roles (id),
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    token_version INT NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX users_username_unique ON users (LOWER(username));
CREATE INDEX users_role_id ON users (role_id);

CREATE TABLE units (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    type              TEXT NOT NULL,
    brand             TEXT NOT NULL,
    model             TEXT NOT NULL,
    serial_number     TEXT NOT NULL,
    year              INT NOT NULL,
    hour_meter        INT NOT NULL CHECK (hour_meter >= 0),
    owner_name        TEXT NOT NULL,
    owner_phone       TEXT NOT NULL,
    interval_months   INT NOT NULL CHECK (interval_months BETWEEN 1 AND 60),
    last_service_date DATE NOT NULL
);
CREATE UNIQUE INDEX units_serial_number_unique ON units (serial_number);

CREATE TABLE service_orders (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    unit_id        BIGINT NOT NULL REFERENCES units (id),
    mechanic_id    BIGINT NOT NULL REFERENCES users (id),
    description    TEXT NOT NULL,
    scheduled_date DATE NOT NULL,
    status         TEXT NOT NULL CHECK (status IN ('ditugaskan', 'dikerjakan', 'selesai')),
    notes          TEXT NOT NULL DEFAULT '',
    hour_meter     INT NOT NULL DEFAULT 0,
    started_at     TIMESTAMPTZ,
    completed_at   TIMESTAMPTZ
);
CREATE INDEX service_orders_unit_id ON service_orders (unit_id);
CREATE INDEX service_orders_mechanic_id ON service_orders (mechanic_id);
-- Satu unit hanya boleh memiliki satu service yang belum selesai.
CREATE UNIQUE INDEX service_orders_one_active ON service_orders (unit_id) WHERE status <> 'selesai';
