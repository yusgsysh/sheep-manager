-- 20261213000000_idempotency_keys.sql
-- Idempotency-Key support for mutating API requests.
--
-- A key is scoped to the authenticated administrator. The first request
-- inserts an in-progress row, and its successful response is stored so a
-- retried request (duplicate click, lost response, network jitter) replays the
-- original result instead of repeating the business write. Failed requests
-- release the row so the client can retry the same key.
--
-- Timestamps are integer Unix seconds so TTL comparisons stay exact in SQL,
-- independent of the driver's datetime text format.

CREATE TABLE idempotency_keys (
    admin_user_id text NOT NULL REFERENCES admin_users (id) ON DELETE CASCADE,
    key           text NOT NULL,
    method        text NOT NULL,
    path          text NOT NULL,
    request_hash  text NOT NULL,
    completed     boolean NOT NULL DEFAULT 0,
    response_code integer,
    content_type  text,
    response_body blob,
    created_at    integer NOT NULL,
    completed_at  integer,
    PRIMARY KEY (admin_user_id, key)
);

CREATE INDEX idempotency_keys_created_at ON idempotency_keys (created_at);
