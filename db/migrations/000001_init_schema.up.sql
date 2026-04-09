BEGIN;

CREATE TABLE accounts (
    account_id   BIGSERIAL    PRIMARY KEY,
    document_number VARCHAR(20) NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE operation_types (
    operation_type_id SMALLINT    PRIMARY KEY,
    description       VARCHAR(60) NOT NULL,
    is_debit          BOOLEAN     NOT NULL
);

INSERT INTO operation_types (operation_type_id, description, is_debit) VALUES
    (1, 'PURCHASE',             true),
    (2, 'INSTALLMENT PURCHASE', true),
    (3, 'WITHDRAWAL',           true),
    (4, 'PAYMENT',              false);

CREATE TABLE transactions (
    transaction_id    BIGSERIAL    PRIMARY KEY,
    account_id        BIGINT       NOT NULL REFERENCES accounts(account_id),
    operation_type_id SMALLINT     NOT NULL REFERENCES operation_types(operation_type_id),
    amount            NUMERIC(18,2) NOT NULL,
    event_date        TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_event_date ON transactions(event_date);

COMMIT;
