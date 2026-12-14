-- 20261217000000_farm_economics.sql
-- Farm economics: categories, flocks/batches, double-entry style ledger of
-- income and cost, cost allocations, biological asset valuation and periods.
-- Money is stored as integer cents; quantities as integer thousandths.


CREATE TABLE flocks (
    id         text NOT NULL PRIMARY KEY,
    name       text NOT NULL UNIQUE,
    location   text,
    notes      text,
    active     boolean NOT NULL DEFAULT 1,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE TABLE production_batches (
    id         text NOT NULL PRIMARY KEY,
    code       text NOT NULL UNIQUE,
    name       text NOT NULL,
    start_date text NOT NULL,
    end_date   text,
    status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed')),
    notes      text,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE INDEX productionbatch_status_start_date ON production_batches (status, start_date);

ALTER TABLE sheep ADD COLUMN flock_id text REFERENCES flocks (id);
ALTER TABLE sheep ADD COLUMN batch_id text REFERENCES production_batches (id);
ALTER TABLE sheep ADD COLUMN breed text;
ALTER TABLE sheep ADD COLUMN birth_weight_grams integer;
ALTER TABLE sheep ADD COLUMN current_weight_grams integer;

CREATE TABLE cost_categories (
    id         text NOT NULL PRIMARY KEY,
    code       text NOT NULL UNIQUE,
    name       text NOT NULL,
    kind       text NOT NULL DEFAULT 'direct' CHECK (kind IN ('direct', 'indirect')),
    is_system  boolean NOT NULL DEFAULT 0,
    active     boolean NOT NULL DEFAULT 1,
    sort_order integer NOT NULL DEFAULT 100,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE INDEX costcategory_kind_active ON cost_categories (kind, active);

CREATE TABLE revenue_categories (
    id         text NOT NULL PRIMARY KEY,
    code       text NOT NULL UNIQUE,
    name       text NOT NULL,
    is_system  boolean NOT NULL DEFAULT 0,
    active     boolean NOT NULL DEFAULT 1,
    sort_order integer NOT NULL DEFAULT 100,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE INDEX revenuecategory_active ON revenue_categories (active);

CREATE TABLE economic_transactions (
    id                    text NOT NULL PRIMARY KEY,
    type                  text NOT NULL CHECK (type IN ('expense', 'revenue')),
    cost_category_id      text REFERENCES cost_categories (id) ON DELETE SET NULL,
    revenue_category_id   text REFERENCES revenue_categories (id) ON DELETE SET NULL,
    amount_cents          integer NOT NULL,
    transaction_date      text NOT NULL,
    quantity_milli        integer NOT NULL DEFAULT 0,
    quantity_unit         text,
    unit_price_cents      integer NOT NULL DEFAULT 0,
    description           text,
    notes                 text,
    supplier              text,
    buyer                 text,
    document_ref          text,
    status                text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'reversed', 'cancelled')),
    accounting_status     text NOT NULL DEFAULT 'posted' CHECK (accounting_status IN ('pending', 'posted')),
    payment_status        text NOT NULL DEFAULT 'paid' CHECK (payment_status IN ('unpaid', 'paid')),
    payment_date          text,
    recurrence            text NOT NULL DEFAULT 'one_time' CHECK (recurrence IN ('one_time', 'monthly', 'quarterly', 'yearly')),
    recurrence_group_id   text,
    recurrence_end_date   text,
    reversal_of_id        text,
    sheep_id              text REFERENCES sheep (id) ON DELETE SET NULL,
    flock_id              text REFERENCES flocks (id) ON DELETE SET NULL,
    batch_id              text REFERENCES production_batches (id) ON DELETE SET NULL,
    source_type           text,
    source_id             text,
    reversed_at           datetime,
    created_at            datetime NOT NULL,
    updated_at            datetime NOT NULL,
    CHECK ((type = 'expense' AND cost_category_id IS NOT NULL) OR (type = 'revenue' AND revenue_category_id IS NOT NULL))
);

CREATE INDEX economictransaction_transaction_date ON economic_transactions (transaction_date);
CREATE INDEX economictransaction_type_transaction_date ON economic_transactions (type, transaction_date);
CREATE INDEX economictransaction_status_transaction_date ON economic_transactions (status, transaction_date);
CREATE INDEX economictransaction_accounting_status_transaction_date ON economic_transactions (accounting_status, transaction_date);
CREATE INDEX economictransaction_cost_category_id_transaction_date ON economic_transactions (cost_category_id, transaction_date);
CREATE INDEX economictransaction_revenue_category_id_transaction_date ON economic_transactions (revenue_category_id, transaction_date);
CREATE INDEX economictransaction_sheep_id_transaction_date ON economic_transactions (sheep_id, transaction_date);
CREATE INDEX economictransaction_flock_id_transaction_date ON economic_transactions (flock_id, transaction_date);
CREATE INDEX economictransaction_batch_id_transaction_date ON economic_transactions (batch_id, transaction_date);
CREATE INDEX economictransaction_recurrence_group_id ON economic_transactions (recurrence_group_id);
CREATE INDEX economictransaction_reversal_of_id ON economic_transactions (reversal_of_id);

CREATE TABLE cost_allocations (
    id             text NOT NULL PRIMARY KEY,
    transaction_id text NOT NULL REFERENCES economic_transactions (id),
    target_type    text NOT NULL CHECK (target_type IN ('sheep', 'flock', 'batch')),
    sheep_id       text REFERENCES sheep (id) ON DELETE SET NULL,
    flock_id       text REFERENCES flocks (id) ON DELETE SET NULL,
    batch_id       text REFERENCES production_batches (id) ON DELETE SET NULL,
    amount_cents   integer NOT NULL,
    note           text,
    created_at     datetime NOT NULL
);

CREATE INDEX costallocation_transaction_id ON cost_allocations (transaction_id);
CREATE INDEX costallocation_sheep_id ON cost_allocations (sheep_id);
CREATE INDEX costallocation_flock_id ON cost_allocations (flock_id);
CREATE INDEX costallocation_batch_id ON cost_allocations (batch_id);
CREATE INDEX costallocation_target_type ON cost_allocations (target_type);

CREATE TABLE livestock_valuations (
    id                         text NOT NULL PRIMARY KEY,
    sheep_id                   text NOT NULL REFERENCES sheep (id),
    valuation_date             text NOT NULL,
    entry_type                 text NOT NULL DEFAULT 'manual_adjustment'
                               CHECK (entry_type IN ('purchase', 'self_raised', 'cost_accumulation', 'manual_adjustment', 'write_off', 'reversal')),
    amount_cents               integer NOT NULL,
    estimated_sale_value_cents integer,
    basis                      text,
    source_type                text,
    source_id                  text,
    transaction_id             text REFERENCES economic_transactions (id) ON DELETE SET NULL,
    created_at                 datetime NOT NULL
);

CREATE INDEX livestockvaluation_sheep_id_valuation_date ON livestock_valuations (sheep_id, valuation_date);
CREATE INDEX livestockvaluation_valuation_date ON livestock_valuations (valuation_date);
CREATE INDEX livestockvaluation_transaction_id ON livestock_valuations (transaction_id);

CREATE TABLE accounting_periods (
    id         text NOT NULL PRIMARY KEY,
    month      text NOT NULL UNIQUE,
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    closed_at  datetime,
    notes      text,
    created_at datetime NOT NULL,
    updated_at datetime NOT NULL
);

CREATE INDEX accountingperiod_status ON accounting_periods (status);

CREATE INDEX sheep_flock_id ON sheep (flock_id);
CREATE INDEX sheep_batch_id ON sheep (batch_id);
CREATE INDEX sheep_breed ON sheep (breed);
