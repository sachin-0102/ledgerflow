-- Phase 0 warm-up table. Phase 1 replaces this with the full ledger schema
-- (accounts, transfers, ledger entries, holds).
CREATE TABLE accounts (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL UNIQUE,
    currency   CHAR(3)     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
