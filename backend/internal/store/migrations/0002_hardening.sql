-- Schema hardening invariants found wanting in audit: the exactly-one-signed
-- transaction invariant and the exactly-one-canonical-block-per-height
-- invariant were enforced only procedurally. Both writers already maintain
-- them in a single transaction, so the database can enforce them directly.

-- Exactly one signed transaction per business reference. A second allocation
-- for the same reference now fails inside the allocation transaction, before
-- anything is broadcast, instead of surfacing as corruption after the fact.
CREATE UNIQUE INDEX worker_txs_ref_unique
    ON worker_txs (chain_id, pipeline, ref_id);

-- At most one canonical block per height. Non-canonical fork/audit rows at the
-- same height remain permitted. writeBlock retires the competing hash before
-- upserting the winner inside the same transaction, so the per-statement
-- constraint is compatible with the existing write order.
CREATE UNIQUE INDEX chain_blocks_one_canonical_per_height
    ON chain_blocks (chain_id, number)
    WHERE canonical;

-- Queue claim shapes filter chain_id and order by created_at.
DROP INDEX outbox_queued_idx;
CREATE INDEX outbox_queued_idx ON outbox (chain_id, created_at) WHERE status = 'QUEUED';
DROP INDEX relay_requests_queued_idx;
CREATE INDEX relay_requests_queued_idx ON relay_requests (chain_id, created_at) WHERE status = 'QUEUED';
