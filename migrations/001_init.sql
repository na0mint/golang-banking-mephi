CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username    VARCHAR(50)  UNIQUE NOT NULL,
    email       VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS accounts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance     NUMERIC(15,2) NOT NULL DEFAULT 0.00,
    currency    VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    created_at  TIMESTAMP     NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cards (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id           UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    user_id              UUID NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    card_number_encrypted TEXT NOT NULL,
    card_number_hmac      TEXT NOT NULL,
    expiry_encrypted      TEXT NOT NULL,
    cvv_hash              TEXT NOT NULL,
    created_at            TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_account_id UUID REFERENCES accounts(id),
    to_account_id   UUID REFERENCES accounts(id),
    amount          NUMERIC(15,2) NOT NULL,
    type            VARCHAR(50)   NOT NULL,
    description     TEXT,
    created_at      TIMESTAMP     NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS credits (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id)     ON DELETE CASCADE,
    account_id      UUID NOT NULL REFERENCES accounts(id)  ON DELETE CASCADE,
    amount          NUMERIC(15,2) NOT NULL,
    interest_rate   NUMERIC(5,2)  NOT NULL,
    term_months     INTEGER       NOT NULL,
    monthly_payment NUMERIC(15,2) NOT NULL,
    remaining_debt  NUMERIC(15,2) NOT NULL,
    status          VARCHAR(20)   NOT NULL DEFAULT 'active',
    created_at      TIMESTAMP     NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_schedules (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_id    UUID NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    payment_date DATE          NOT NULL,
    amount       NUMERIC(15,2) NOT NULL,
    status       VARCHAR(20)   NOT NULL DEFAULT 'pending',
    paid_at      TIMESTAMP,
    created_at   TIMESTAMP     NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounts_user_id    ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_cards_account_id    ON cards(account_id);
CREATE INDEX IF NOT EXISTS idx_cards_user_id       ON cards(user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_from   ON transactions(from_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_to     ON transactions(to_account_id);
CREATE INDEX IF NOT EXISTS idx_credits_user_id     ON credits(user_id);
CREATE INDEX IF NOT EXISTS idx_schedules_credit_id ON payment_schedules(credit_id);
CREATE INDEX IF NOT EXISTS idx_schedules_date      ON payment_schedules(payment_date);
