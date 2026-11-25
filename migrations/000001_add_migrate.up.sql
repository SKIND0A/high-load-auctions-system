CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS accounts(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(91) UNIQUE NOT NULL, 
    balance BIGINT DEFAULT 0 CHECK(balance >= 0),
    lock_balance BIGINT DEFAULT 0 CHECK(lock_balance >= 0),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auctions(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
    winner_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type VARCHAR(20) NOT NULL CHECK(type IN ('english', 'dutch', 'sealed_bid')),
    status VARCHAR(20) NOT NULL CHECK(status IN ('draft', 'active', 'finished', 'canceled')),
    start_price BIGINT NOT NULL CHECK (start_price >= 0),
    current_price BIGINT NOT NULL CHECK (current_price >= 0),
    min_step BIGINT NOT NULL DEFAULT 0 CHECK (min_step >= 0),
    reserve_price BIGINT NOT NULL DEFAULT 0 CHECK (reserve_price >= 0),
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT valid_auction_dates CHECK (end_at > start_at)
);

CREATE TABLE IF NOT EXISTS bids(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auction_id UUID REFERENCES auctions(id) ON DELETE CASCADE,
    account_id UUID REFERENCES accounts(id) ON DELETE CASCADE,
    amount BIGINT NOT NULL DEFAULT 0 CHECK(amount >= 0),
    status VARCHAR(20) NOT NULL CHECK(status IN ('pending', 'accepted', 'rejected', 'outbid')),
    create_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_active_auc ON auctions(status, end_at);

CREATE INDEX IF NOT EXISTS idx_user_auc ON auctions(account_id);

CREATE INDEX IF NOT EXISTS idx_bid_in_auc ON bids (auction_id, create_at DESC);

CREATE INDEX IF NOT EXISTS idx_account_in_bid ON bids (account_id);