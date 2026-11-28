package indexer

import (
	"fmt"
	"math"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"

	"predictmarket/internal/store"
)

func parseHash32(value string) (common.Hash, error) {
	if len(value) != 66 {
		return common.Hash{}, fmt.Errorf("hash %q is not 32 bytes", value)
	}
	decoded, err := hexutil.Decode(value)
	if err != nil {
		return common.Hash{}, fmt.Errorf("decode hash %q: %w", value, err)
	}
	if len(decoded) != 32 {
		return common.Hash{}, fmt.Errorf("hash %q is %d bytes, want 32", value, len(decoded))
	}
	return common.BytesToHash(decoded), nil
}

func uint64ToInt64(value uint64, field string) (int64, error) {
	if value > math.MaxInt64 {
		return 0, fmt.Errorf("%s %d exceeds int64", field, value)
	}
	return int64(value), nil
}

func logRows(chainID int64, header *Header, logs []types.Log) ([]store.Log, error) {
	blockNumber, err := uint64ToInt64(header.Number, "block number")
	if err != nil {
		return nil, err
	}
	rows := make([]store.Log, 0, len(logs))
	for _, log := range logs {
		if log.BlockNumber != header.Number || log.BlockHash != header.Hash {
			return nil, fmt.Errorf("log %s/%d belongs to block %d/%s, not %d/%s",
				log.TxHash.Hex(), log.Index, log.BlockNumber, log.BlockHash.Hex(), header.Number, header.Hash.Hex())
		}
		if len(log.Topics) > 4 {
			return nil, fmt.Errorf("log %s/%d has %d topics, schema supports 4", log.TxHash.Hex(), log.Index, len(log.Topics))
		}
		if uint64(log.Index) > uint64(math.MaxInt) {
			return nil, fmt.Errorf("log index %d exceeds int", log.Index)
		}
		var topics [4]*string
		for topicIndex, topic := range log.Topics {
			text := topic.Hex()
			topics[topicIndex] = &text
		}
		rows = append(rows, store.Log{
			ChainID:     chainID,
			TxHash:      log.TxHash.Hex(),
			LogIndex:    int(log.Index),
			BlockNumber: blockNumber,
			BlockHash:   log.BlockHash.Hex(),
			Address:     log.Address.Hex(),
			Topics:      topics,
			Data:        hexutil.Encode(log.Data),
		})
	}
	return rows, nil
}

func receiptRow(chainID int64, expectedTxHash common.Hash, receipt *types.Receipt) (store.Receipt, error) {
	if receipt == nil {
		return store.Receipt{}, fmt.Errorf("receipt is nil")
	}
	if receipt.TxHash != expectedTxHash {
		return store.Receipt{}, fmt.Errorf("receipt tx hash %s does not match requested %s", receipt.TxHash.Hex(), expectedTxHash.Hex())
	}
	if receipt.BlockNumber == nil {
		return store.Receipt{}, fmt.Errorf("receipt %s has no block number", expectedTxHash.Hex())
	}
	if !receipt.BlockNumber.IsInt64() {
		return store.Receipt{}, fmt.Errorf("receipt %s block number exceeds int64", expectedTxHash.Hex())
	}
	gasUsed, err := uint64ToInt64(receipt.GasUsed, "gas used")
	if err != nil {
		return store.Receipt{}, fmt.Errorf("receipt %s: %w", expectedTxHash.Hex(), err)
	}
	status, err := uint64ToInt64(receipt.Status, "status")
	if err != nil {
		return store.Receipt{}, fmt.Errorf("receipt %s: %w", expectedTxHash.Hex(), err)
	}
	effectiveGasPrice := int64(0)
	if receipt.EffectiveGasPrice != nil {
		if !receipt.EffectiveGasPrice.IsInt64() {
			return store.Receipt{}, fmt.Errorf("receipt %s effective gas price exceeds int64", expectedTxHash.Hex())
		}
		effectiveGasPrice = receipt.EffectiveGasPrice.Int64()
	}
	return store.Receipt{
		ChainID:           chainID,
		TxHash:            receipt.TxHash.Hex(),
		BlockNumber:       receipt.BlockNumber.Int64(),
		BlockHash:         receipt.BlockHash.Hex(),
		Status:            status,
		GasUsed:           gasUsed,
		EffectiveGasPrice: effectiveGasPrice,
	}, nil
}
