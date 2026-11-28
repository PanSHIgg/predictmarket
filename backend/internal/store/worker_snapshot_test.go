package store

import (
	"context"
	"testing"
	"time"
)

func TestReadReceiptSnapshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := Open(ctx, testDatabaseURL(t))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	if _, err := db.Pool.Exec(ctx, `TRUNCATE chain_logs, chain_receipts, chain_blocks CASCADE`); err != nil {
		t.Fatalf("truncate chain tables: %v", err)
	}

	const chainID = int64(31337)
	const depth = int64(2)
	const txHash = "0x00000000000000000000000000000000000000000000000000000000000000aa"
	const blockHash = "0x0000000000000000000000000000000000000000000000000000000000000bb0"
	const parentHash = "0x0000000000000000000000000000000000000000000000000000000000000cc0"

	snapshot, err := ReadReceiptSnapshot(ctx, db.Pool, chainID, depth, txHash)
	if err != nil {
		t.Fatalf("read empty snapshot: %v", err)
	}
	if snapshot.Receipt != nil {
		t.Fatalf("empty snapshot receipt=%+v, want nil", snapshot.Receipt)
	}
	if snapshot.ConfirmedTip != -3 {
		t.Fatalf("empty chain confirmed tip=%d, want -3", snapshot.ConfirmedTip)
	}

	for number := int64(10); number <= 11; number++ {
		if err := UpsertCanonicalBlock(ctx, db.Pool, chainID, number, blockHash, parentHash); err != nil {
			t.Fatalf("upsert block %d: %v", number, err)
		}
	}
	if err := UpsertReceipt(ctx, db.Pool, Receipt{
		ChainID:           chainID,
		TxHash:            txHash,
		BlockNumber:       10,
		BlockHash:         blockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("upsert receipt: %v", err)
	}

	snapshot, err = ReadReceiptSnapshot(ctx, db.Pool, chainID, depth, txHash)
	if err != nil {
		t.Fatalf("read canonical snapshot: %v", err)
	}
	if snapshot.ConfirmedTip != 9 {
		t.Fatalf("confirmed tip=%d, want 9", snapshot.ConfirmedTip)
	}
	if snapshot.Receipt == nil {
		t.Fatal("canonical snapshot receipt is nil")
	}
	if !snapshot.Receipt.Canonical || snapshot.Receipt.BlockHash != blockHash || snapshot.Receipt.BlockNumber != 10 {
		t.Fatalf("unexpected receipt snapshot: %+v", snapshot.Receipt)
	}

	if err := MarkBlockNonCanonical(ctx, db.Pool, chainID, 10, blockHash); err != nil {
		t.Fatalf("mark receipt block non-canonical: %v", err)
	}
	snapshot, err = ReadReceiptSnapshot(ctx, db.Pool, chainID, depth, txHash)
	if err != nil {
		t.Fatalf("read reorged snapshot: %v", err)
	}
	if snapshot.Receipt == nil || snapshot.Receipt.Canonical {
		t.Fatalf("reorged receipt snapshot=%+v, want non-canonical receipt", snapshot.Receipt)
	}
	if snapshot.ConfirmedTip != 9 {
		t.Fatalf("reorged chain confirmed tip=%d, want 9 from the remaining tip row", snapshot.ConfirmedTip)
	}
}
