-- Migrations for subscriptions table

CREATE TABLE IF NOT EXISTS subscriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    user_id     UUID NOT NULL,
    date_start  DATE NOT NULL,
    date_end    DATE
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions (user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_name ON subscriptions (name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_date_start ON subscriptions (date_start);
