-- Add indexes for calendar ranges, audit pagination and default list ordering.
CREATE INDEX birth_records_actual_birth_date_created_at
    ON birth_records (actual_birth_date, created_at);

CREATE INDEX audit_logs_created_at ON audit_logs (created_at);
CREATE INDEX audit_logs_entity_id_created_at ON audit_logs (entity_id, created_at);

CREATE INDEX sheep_created_at ON sheep (created_at);
CREATE INDEX breeding_records_created_at ON breeding_records (created_at);
