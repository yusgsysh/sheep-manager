-- Idempotency ownership prevents a stale request from completing or releasing
-- a key that has already been taken over by a newer request.

ALTER TABLE idempotency_keys ADD COLUMN owner text NOT NULL DEFAULT '';
