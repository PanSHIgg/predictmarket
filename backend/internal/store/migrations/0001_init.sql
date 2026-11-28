-- PredictMarket backend schema: chain indexing, settlement outbox, and relay execution.
-- Hex strings are lowercase 0x-prefixed; token amounts and token ids are decimal strings
-- at the application layer and numeric(78,0) only where arithmetic is required.

-- ---------------------------------------------------------------------------
-- Chain indexing domain (written by the indexer, read by workers and the API)
-- ---------------------------------------------------------------------------

-- One row per observed block header. canonical=false rows belong to reorged-out
-- forks and are kept for audit; a hash may become canonical again after a later
-- reorg, so rows are upserted rather than deleted.
CREATE TABLE chain_blocks (
    chain_id    bigint      NOT NULL,
    number      bigint      NOT NULL,
    hash        text        NOT NULL,
    parent_hash text        NOT NULL,
    canonical   boolean     NOT NULL DEFAULT true,
    indexed_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, number, hash)
);
CREATE INDEX chain_blocks_canonical_idx ON chain_blocks (chain_id, number) WHERE canonical;

-- Idempotent log storage keyed by (chain_id, tx_hash, log_index). When a
-- transaction is re-included in a different block the row is updated in place.
-- Canonicality is derived by joining chain_blocks, never stored here: rows
-- pointing at reorged blocks simply stop matching the canonical chain.
CREATE TABLE chain_logs (
    chain_id     bigint      NOT NULL,
    tx_hash      text        NOT NULL,
    log_index    integer     NOT NULL,
    block_number bigint      NOT NULL,
    block_hash   text        NOT NULL,
    address      text        NOT NULL,
    topic0       text,
    topic1       text,
    topic2       text,
    topic3       text,
    data         text        NOT NULL,
    indexed_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, tx_hash, log_index)
);
CREATE INDEX chain_logs_block_idx ON chain_logs (chain_id, block_number);
CREATE INDEX chain_logs_address_topic_idx ON chain_logs (chain_id, address, topic0);
CREATE INDEX chain_logs_block_hash_idx ON chain_logs (chain_id, block_hash);

-- Receipts for every transaction the indexer is asked to track, including
-- reverted transactions that emit no events.
CREATE TABLE chain_receipts (
    chain_id            bigint      NOT NULL,
    tx_hash             text        NOT NULL,
    block_number        bigint      NOT NULL,
    block_hash          text        NOT NULL,
    status              integer     NOT NULL,
    gas_used            bigint      NOT NULL,
    effective_gas_price bigint      NOT NULL,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, tx_hash)
);
CREATE INDEX chain_receipts_block_hash_idx ON chain_receipts (chain_id, block_hash);

-- Transactions the workers want receipts for. Written by workers, consumed by
-- the indexer; rows are never deleted so re-inclusion after a reorg is picked
-- up again automatically.
CREATE TABLE tracked_txs (
    chain_id   bigint      NOT NULL,
    tx_hash    text        NOT NULL,
    kind       text        NOT NULL,
    ref_id     text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, tx_hash)
);
CREATE INDEX tracked_txs_ref_idx ON tracked_txs (chain_id, kind, ref_id);

-- Resume cursor. block_number is the last fully processed canonical block.
CREATE TABLE indexer_checkpoints (
    chain_id     bigint      NOT NULL,
    scope        text        NOT NULL,
    block_number bigint      NOT NULL,
    block_hash   text        NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, scope)
);

-- ---------------------------------------------------------------------------
-- Settlement domain
-- ---------------------------------------------------------------------------

-- Settlement intents produced by the API order writer, consumed by the worker.
-- QUEUED -> IN_FLIGHT -> DONE; FAILED is terminal for intents that can never
-- execute. The domain writeback for the order writer lives in
-- settlement_results, not here.
CREATE TABLE outbox (
    batch_id     text        NOT NULL PRIMARY KEY,
    chain_id     bigint      NOT NULL,
    exchange     text        NOT NULL,
    condition_id text        NOT NULL,
    intent       jsonb       NOT NULL,
    status       text        NOT NULL DEFAULT 'QUEUED',
    leased_until timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_queued_idx ON outbox (created_at) WHERE status = 'QUEUED';

-- Append-only settlement fact log written by the worker, read by the API order
-- writer. revision is monotonic per batch even when the status regresses after
-- a chain reorg.
CREATE TABLE settlement_results (
    batch_id   text        NOT NULL,
    revision   bigint      NOT NULL,
    status     text        NOT NULL,
    tx_hash    text,
    block_hash text,
    reason     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (batch_id, revision)
);

-- ---------------------------------------------------------------------------
-- Relay domain
-- ---------------------------------------------------------------------------

-- Sponsored wallet operations. Written by the API after signature validation,
-- executed by the relay worker which updates status in place with a monotonic
-- revision. DEPLOY requests carry only owner/account; CALL requests carry the
-- full WalletCall authorization.
CREATE TABLE relay_requests (
    request_id   text        NOT NULL PRIMARY KEY,
    chain_id     bigint      NOT NULL,
    kind         text        NOT NULL,
    owner        text        NOT NULL,
    account      text        NOT NULL,
    target       text,
    data         text,
    nonce        bigint,
    deadline     bigint,
    relayer      text,
    signature    text,
    status       text        NOT NULL DEFAULT 'QUEUED',
    tx_hash      text,
    revision     bigint      NOT NULL DEFAULT 0,
    fail_reason  text,
    leased_until timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX relay_requests_queued_idx ON relay_requests (created_at) WHERE status = 'QUEUED';
CREATE INDEX relay_requests_account_idx ON relay_requests (chain_id, account);

-- ---------------------------------------------------------------------------
-- Worker transaction ledger (shared by settlement and relay pipelines)
-- ---------------------------------------------------------------------------

-- One row per broadcast attempt. The signed transaction is persisted before
-- broadcasting so a crash never loses the nonce/tx pairing.
CREATE TABLE worker_txs (
    chain_id     bigint      NOT NULL,
    tx_hash      text        NOT NULL,
    pipeline     text        NOT NULL,
    ref_id       text        NOT NULL,
    signer       text        NOT NULL,
    nonce        bigint      NOT NULL,
    signed_tx    bytea       NOT NULL,
    broadcast_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, tx_hash)
);
CREATE INDEX worker_txs_ref_idx ON worker_txs (chain_id, pipeline, ref_id);
CREATE UNIQUE INDEX worker_txs_signer_nonce_idx ON worker_txs (chain_id, signer, nonce);

-- Nonce allocation cursor for worker signer accounts. Single-instance workers
-- allocate nonces inside a transaction; startup reconciliation against the
-- chain pending nonce keeps this honest.
CREATE TABLE signer_states (
    chain_id   bigint      NOT NULL,
    address    text        NOT NULL,
    next_nonce bigint      NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, address)
);

-- Schema migration bookkeeping is owned by the migrator itself, not this file.
