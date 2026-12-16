-- One durable reservation per old wallet. An active hold cannot be spent or
-- silently changed by delayed billing, a cache write, a refund or a recharge.
CREATE TABLE IF NOT EXISTS geili_wallet_flows (
    id varchar(64) PRIMARY KEY,
    challenge varchar(64) NOT NULL,
    target text NOT NULL,
    target_balance text NOT NULL,
    expires_at timestamptz NOT NULL,
    phase text NOT NULL DEFAULT 'open',
    user_id bigint REFERENCES users(id),
    amount decimal(20,8),
    identity_tag text,
    code_hash text,
    code_expires timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS geili_wallet_expiry ON geili_wallet_flows (expires_at);
CREATE UNIQUE INDEX IF NOT EXISTS geili_one_wallet_per_user ON geili_wallet_flows(user_id)
    WHERE phase IN ('reserved','done');
ALTER TABLE users ADD COLUMN IF NOT EXISTS geili_wallet_flow varchar(64)
    CHECK (geili_wallet_flow IS NULL OR (balance=0 AND coalesce(frozen_balance,0)=0));
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS geili_retired boolean NOT NULL DEFAULT false
    CHECK (NOT geili_retired OR status='disabled' OR deleted_at IS NOT NULL);
