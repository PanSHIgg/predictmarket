package indexer

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type fakeSource struct {
	mu       sync.Mutex
	head     uint64
	blocks   map[uint64]Header
	logs     map[common.Hash][]types.Log
	receipts map[common.Hash]*types.Receipt
	failLogs map[common.Hash]bool
}

func newFakeSource() *fakeSource {
	return &fakeSource{
		blocks:   make(map[uint64]Header),
		logs:     make(map[common.Hash][]types.Log),
		receipts: make(map[common.Hash]*types.Receipt),
	}
}

func (f *fakeSource) BlockNumber(context.Context) (uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.head, nil
}

func (f *fakeSource) HeaderByNumber(_ context.Context, number uint64) (*Header, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	header, ok := f.blocks[number]
	if !ok {
		return nil, nil
	}
	copyValue := copyHeader(&header)
	return &copyValue, nil
}

func (f *fakeSource) Logs(_ context.Context, blockHash common.Hash, addresses []common.Address) ([]types.Log, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failLogs[blockHash] {
		return nil, fmt.Errorf("injected logs failure for %s", blockHash)
	}
	allowed := make(map[common.Address]bool, len(addresses))
	for _, address := range addresses {
		allowed[address] = true
	}
	var result []types.Log
	for _, log := range f.logs[blockHash] {
		if !allowed[log.Address] {
			continue
		}
		copyValue := log
		copyValue.Topics = append([]common.Hash(nil), log.Topics...)
		copyValue.Data = append([]byte(nil), log.Data...)
		result = append(result, copyValue)
	}
	return result, nil
}

func (f *fakeSource) TransactionReceipt(_ context.Context, txHash common.Hash) (*types.Receipt, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	receipt := f.receipts[txHash]
	if receipt == nil {
		return nil, nil
	}
	copyValue := *receipt
	if receipt.BlockNumber != nil {
		copyValue.BlockNumber = new(big.Int).Set(receipt.BlockNumber)
	}
	if receipt.EffectiveGasPrice != nil {
		copyValue.EffectiveGasPrice = new(big.Int).Set(receipt.EffectiveGasPrice)
	}
	return &copyValue, nil
}

func (f *fakeSource) setChain(blocks map[uint64]Header, head uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blocks = copyChain(blocks)
	f.head = head
}

func (f *fakeSource) setHead(head uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.head = head
}

func (f *fakeSource) setLogs(blockHash common.Hash, logs []types.Log) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.logs[blockHash] = append([]types.Log(nil), logs...)
}

func (f *fakeSource) setReceipt(receipt *types.Receipt) {
	f.mu.Lock()
	defer f.mu.Unlock()
	copyValue := *receipt
	f.receipts[receipt.TxHash] = &copyValue
}

func (f *fakeSource) deleteReceipt(txHash common.Hash) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.receipts, txHash)
}

func copyChain(blocks map[uint64]Header) map[uint64]Header {
	result := make(map[uint64]Header, len(blocks))
	for number, header := range blocks {
		result[number] = copyHeader(&header)
	}
	return result
}

func testHash(seed byte, number uint64) common.Hash {
	var hash common.Hash
	hash[0] = seed
	binary.BigEndian.PutUint64(hash[24:], number)
	return hash
}

func testAddress(seed byte) common.Address {
	var address common.Address
	address[0] = seed
	address[19] = seed
	return address
}

func makeBranch(start, end uint64, seed byte, parent common.Hash) (map[uint64]Header, common.Hash) {
	blocks := make(map[uint64]Header)
	for number := start; number <= end; number++ {
		hash := testHash(seed, number)
		blocks[number] = Header{
			Number:     number,
			Hash:       hash,
			ParentHash: parent,
		}
		parent = hash
	}
	return blocks, parent
}

func mergeChain(parts ...map[uint64]Header) map[uint64]Header {
	result := make(map[uint64]Header)
	for _, part := range parts {
		for number, header := range part {
			result[number] = header
		}
	}
	return result
}

func storedChain(blocks map[uint64]Header) map[uint64]storedHeader {
	result := make(map[uint64]storedHeader, len(blocks))
	for number, header := range blocks {
		result[number] = storedHeader{Number: number, Hash: header.Hash, ParentHash: header.ParentHash}
	}
	return result
}

func addTx(blocks map[uint64]Header, number uint64, txHash common.Hash) {
	header := blocks[number]
	header.TxHashes = append(append([]common.Hash(nil), header.TxHashes...), txHash)
	blocks[number] = header
}

func makeLog(txHash common.Hash, header Header, address common.Address, index uint, data byte) types.Log {
	return types.Log{
		Address:     address,
		Topics:      []common.Hash{testHash(0x70+data, uint64(index))},
		Data:        []byte{data},
		BlockNumber: header.Number,
		TxHash:      txHash,
		BlockHash:   header.Hash,
		Index:       index,
	}
}

func makeReceipt(txHash common.Hash, header Header) *types.Receipt {
	return &types.Receipt{
		Status:            types.ReceiptStatusSuccessful,
		TxHash:            txHash,
		GasUsed:           21_000,
		EffectiveGasPrice: big.NewInt(1_000_000_000),
		BlockHash:         header.Hash,
		BlockNumber:       new(big.Int).SetUint64(header.Number),
	}
}
