-- Preserve legacy affiliate balance (available + frozen), inviter chain,
-- and historical activity flag during one-shot wallet handoff.
ALTER TABLE geili_wallet_flows
    ADD COLUMN IF NOT EXISTS aff_amount decimal(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS inviter_id bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS source_active boolean NOT NULL DEFAULT false;
