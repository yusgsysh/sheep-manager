-- 20261211000000_init.sql
-- Initial Sheep Manager schema.
--
-- Business dates (mating_date, due_date, birth_date, actual_birth_date) are
-- stored as ISO-8601 calendar dates ("YYYY-MM-DD"). Timestamps are UTC.
-- Column names and nullability mirror the ent schemas in backend/ent/schema.

CREATE TABLE admin_users (
    id            text NOT NULL PRIMARY KEY,
    username      text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    datetime NOT NULL,
    updated_at    datetime NOT NULL
);

CREATE TABLE auth_sessions (
    id                 text NOT NULL PRIMARY KEY,
    admin_user_id      text NOT NULL REFERENCES admin_users (id),
    refresh_token_hash text NOT NULL,
    device_name        text,
    user_agent         text,
    ip_address         text,
    created_at         datetime NOT NULL,
    last_used_at       datetime NOT NULL,
    expires_at         datetime NOT NULL,
    revoked_at         datetime
);

CREATE INDEX auth_sessions_expires_at ON auth_sessions (expires_at);

CREATE TABLE sheep (
    id         text NOT NULL PRIMARY KEY,
    sheep_code text NOT NULL UNIQUE,
    name       text,
    sex        text NOT NULL CHECK (sex IN ('male', 'female', 'unknown')),
    birth_date text,
    status     text NOT NULL DEFAULT 'active'
               CHECK (status IN ('active', 'sold', 'deceased', 'culled')),
    notes      text,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE INDEX sheep_status_sex ON sheep (status, sex);
CREATE INDEX sheep_birth_date ON sheep (birth_date);

CREATE TABLE sheep_photos (
    id            text NOT NULL PRIMARY KEY,
    sheep_id      text NOT NULL REFERENCES sheep (id),
    storage_key   text NOT NULL UNIQUE,
    original_name text,
    mime_type     text NOT NULL,
    file_size     integer NOT NULL,
    is_current    boolean NOT NULL DEFAULT 0,
    notes         text,
    uploaded_at   datetime NOT NULL
);

CREATE INDEX sheep_photos_sheep_id ON sheep_photos (sheep_id);
CREATE UNIQUE INDEX sheep_photos_current_unique
    ON sheep_photos (sheep_id) WHERE is_current = 1;

CREATE TABLE breeding_records (
    id                  text NOT NULL PRIMARY KEY,
    sheep_id            text NOT NULL REFERENCES sheep (id),
    mating_date         text NOT NULL,
    gestation_days      integer NOT NULL DEFAULT 147 CHECK (gestation_days > 0),
    calculated_due_date text NOT NULL,
    due_date            text NOT NULL,
    due_date_adjusted   boolean NOT NULL DEFAULT 0,
    confirmed_at        datetime,
    status              text NOT NULL DEFAULT 'pending_confirmation'
                        CHECK (status IN ('pending_confirmation', 'confirmed',
                                          'not_pregnant', 'birthed', 'cancelled')),
    notes               text,
    created_at          datetime NOT NULL,
    updated_at          datetime NOT NULL
);

CREATE INDEX breeding_records_sheep_id_mating_date
    ON breeding_records (sheep_id, mating_date);
CREATE INDEX breeding_records_status_due_date
    ON breeding_records (status, due_date);

CREATE TABLE birth_records (
    id                  text NOT NULL PRIMARY KEY,
    breeding_record_id  text NOT NULL UNIQUE REFERENCES breeding_records (id),
    sheep_id            text NOT NULL REFERENCES sheep (id),
    actual_birth_date   text NOT NULL,
    notes               text,
    created_at          datetime NOT NULL,
    updated_at          datetime NOT NULL
);

CREATE INDEX birth_records_sheep_id_actual_birth_date
    ON birth_records (sheep_id, actual_birth_date);

CREATE TABLE birth_lambs (
    id             text NOT NULL PRIMARY KEY,
    birth_record_id text NOT NULL REFERENCES birth_records (id),
    lamb_sheep_id  text UNIQUE REFERENCES sheep (id),
    sex            text NOT NULL CHECK (sex IN ('male', 'female', 'unknown')),
    outcome        text NOT NULL CHECK (outcome IN ('live', 'stillborn')),
    notes          text,
    created_at     datetime NOT NULL
);

CREATE INDEX birth_lambs_birth_record_id ON birth_lambs (birth_record_id);

CREATE TABLE sheep_status_history (
    id              text NOT NULL PRIMARY KEY,
    sheep_id        text NOT NULL REFERENCES sheep (id),
    previous_status text NOT NULL CHECK (previous_status IN ('active', 'sold', 'deceased', 'culled')),
    new_status      text NOT NULL CHECK (new_status IN ('active', 'sold', 'deceased', 'culled')),
    changed_at      datetime NOT NULL,
    notes           text
);

CREATE INDEX sheep_status_history_sheep_id_changed_at
    ON sheep_status_history (sheep_id, changed_at);

CREATE TABLE due_date_history (
    id                 text NOT NULL PRIMARY KEY,
    breeding_record_id text NOT NULL REFERENCES breeding_records (id),
    old_due_date       text NOT NULL,
    new_due_date       text NOT NULL,
    reason             text,
    changed_at         datetime NOT NULL
);

CREATE INDEX due_date_history_breeding_record_id_changed_at
    ON due_date_history (breeding_record_id, changed_at);

CREATE TABLE audit_logs (
    id            text NOT NULL PRIMARY KEY,
    admin_user_id text REFERENCES admin_users (id),
    action        text NOT NULL,
    entity_type   text NOT NULL,
    entity_id     text NOT NULL,
    old_values    json,
    new_values    json,
    created_at    datetime NOT NULL
);

CREATE INDEX audit_logs_entity_type_entity_id_created_at
    ON audit_logs (entity_type, entity_id, created_at);

CREATE TABLE app_settings (
    id         text NOT NULL PRIMARY KEY,
    key        text NOT NULL UNIQUE,
    value      json NOT NULL,
    updated_at datetime NOT NULL
);
