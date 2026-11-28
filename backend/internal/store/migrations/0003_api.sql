CREATE TABLE api_challenges (
    message_hash bytea PRIMARY KEY,
    wallet       text NOT NULL,
    chain_id     bigint NOT NULL,
    origin       text NOT NULL,
    expires_at   timestamptz NOT NULL
);
CREATE INDEX api_challenges_expiry ON api_challenges (expires_at);

CREATE TABLE api_sessions (
    token_hash bytea PRIMARY KEY,
    wallet     text NOT NULL,
    chain_id   bigint NOT NULL,
    origin     text NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX api_sessions_expiry ON api_sessions (expires_at);

-- The API has one writer per database. The command log is the source for
-- rebuilding its matcher; the other tables are committed read projections.
CREATE TABLE api_commands (
    seq     bigint PRIMARY KEY CHECK (seq > 0),
    command jsonb NOT NULL
);

CREATE TABLE api_books (
    condition_id text PRIMARY KEY,
    snapshot     jsonb NOT NULL
);

CREATE TABLE api_orders (
    order_hash   text PRIMARY KEY,
    owner        text NOT NULL,
    account      text NOT NULL,
    market_id    text NOT NULL,
    condition_id text NOT NULL,
    exchange     text NOT NULL,
    asset        text NOT NULL,
    token_id     text NOT NULL, -- empty for ERC20, decimal uint256 for ERC1155
    deadline     bigint NOT NULL,
    limit_tick   smallint NOT NULL CHECK (limit_tick BETWEEN 1 AND 99),
    created_seq  bigint NOT NULL UNIQUE REFERENCES api_commands (seq),
    reserved     bigint NOT NULL CHECK (reserved >= 0),
    request      jsonb NOT NULL,
    state        jsonb NOT NULL
);
CREATE INDEX api_orders_owner ON api_orders (owner, created_seq DESC);
CREATE INDEX api_orders_reservations ON api_orders (account, asset, token_id) WHERE reserved > 0;
CREATE INDEX api_orders_expiry ON api_orders (deadline, condition_id)
    WHERE state->>'openState' = 'OPEN' AND state->>'unmatchedShares' <> '0';

CREATE TABLE api_batches (
    batch_id        text PRIMARY KEY REFERENCES outbox (batch_id),
    result_revision bigint NOT NULL DEFAULT -1,
    terminal        boolean NOT NULL DEFAULT false
);
CREATE INDEX api_batches_pending ON api_batches (batch_id) WHERE NOT terminal;

CREATE TABLE api_fills (
    fill_id    text PRIMARY KEY,
    batch_id   text NOT NULL REFERENCES api_batches (batch_id),
    order_hash text NOT NULL REFERENCES api_orders (order_hash),
    owner      text NOT NULL,
    fill_index smallint NOT NULL,
    state      jsonb NOT NULL
);
CREATE INDEX api_fills_owner ON api_fills (owner, fill_id);
CREATE INDEX api_fills_batch ON api_fills (batch_id);
CREATE INDEX api_fills_order ON api_fills (order_hash);
