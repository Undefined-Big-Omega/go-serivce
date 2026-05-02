CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL       PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS accounts (
    id         SERIAL         PRIMARY KEY,
    user_id    INT            NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance    NUMERIC(15,2)  NOT NULL DEFAULT 0.00 CHECK (balance >= 0),
    currency   VARCHAR(3)     NOT NULL DEFAULT 'RUB',
    status     VARCHAR(20)    NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cards (
    id          SERIAL       PRIMARY KEY,
    account_id  INT          NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    number_enc  TEXT         NOT NULL,
    number_hmac TEXT         NOT NULL,
    expiry_enc  TEXT         NOT NULL,
    cvv_hash    TEXT         NOT NULL,
    holder_name VARCHAR(100) NOT NULL,
    status      VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'transaction_type') THEN
        CREATE TYPE transaction_type AS ENUM (
            'deposit', 'withdraw', 'transfer',
            'card_payment', 'loan_issue', 'loan_repay', 'penalty'
        );
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS transactions (
    id              SERIAL           PRIMARY KEY,
    from_account_id INT              REFERENCES accounts(id) ON DELETE SET NULL,
    to_account_id   INT              REFERENCES accounts(id) ON DELETE SET NULL,
    amount          NUMERIC(15,2)    NOT NULL CHECK (amount > 0),
    type            transaction_type NOT NULL,
    description     TEXT,
    created_at      TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS credits (
    id              SERIAL        PRIMARY KEY,
    user_id         INT           NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      INT           NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount          NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    interest_rate   NUMERIC(5,2)  NOT NULL,
    term_months     INT           NOT NULL CHECK (term_months > 0),
    monthly_payment NUMERIC(15,2) NOT NULL,
    remaining_debt  NUMERIC(15,2) NOT NULL,
    status          VARCHAR(20)   NOT NULL DEFAULT 'active',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_status') THEN
        CREATE TYPE payment_status AS ENUM ('pending', 'paid', 'overdue');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS payment_schedules (
    id         SERIAL         PRIMARY KEY,
    credit_id  INT            NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    due_date   DATE           NOT NULL,
    amount     NUMERIC(15,2)  NOT NULL CHECK (amount > 0),
    paid       BOOLEAN        NOT NULL DEFAULT FALSE,
    paid_at    TIMESTAMPTZ,
    penalty    NUMERIC(15,2)  NOT NULL DEFAULT 0.00
);

CREATE INDEX IF NOT EXISTS idx_accounts_user_id        ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_cards_account_id        ON cards(account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_from       ON transactions(from_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_to         ON transactions(to_account_id);
CREATE INDEX IF NOT EXISTS idx_credits_user_id         ON credits(user_id);
CREATE INDEX IF NOT EXISTS idx_schedules_credit_id     ON payment_schedules(credit_id);
CREATE INDEX IF NOT EXISTS idx_schedules_due_date      ON payment_schedules(due_date);
