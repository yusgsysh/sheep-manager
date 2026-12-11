-- 20261216000000_sheep_code_sequence.sql
-- Allocate sheep codes from a singleton sequence instead of scanning the sheep
-- table on every insert. Seed above every existing numeric SHEEP-NNN code so
-- upgrades preserve the permanent-code guarantee.

CREATE TABLE sheep_code_sequences (
    id         integer NOT NULL PRIMARY KEY CHECK (id = 1),
    next_value integer NOT NULL CHECK (next_value > 0)
);

INSERT INTO sheep_code_sequences (id, next_value)
SELECT 1,
       COALESCE(MAX(CASE
           WHEN length(sheep_code) > 6
            AND substr(sheep_code, 1, 6) = 'SHEEP-'
            AND substr(sheep_code, 7) NOT GLOB '*[^0-9]*'
           THEN CAST(substr(sheep_code, 7) AS INTEGER)
       END), 0) + 1
FROM sheep;
