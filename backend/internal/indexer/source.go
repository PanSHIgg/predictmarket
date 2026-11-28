package indexer

import (
	"context"
	"errors"
	"fmt"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// Header is the block data the sync engine needs. Transactions are hashes
// because the indexer only fetches receipts for worker-tracked transactions.
type Header struct {
	Number     uint64
	Hash       common.Hash
	ParentHash common.Hash
	TxHashes   []common.Hash
}

// Source is the read-only chain data dependency used by the indexer. A nil
// Header or Receipt means the object does not exist on the currently canonical
// chain. Implementations must not mutate returned values after the call.
type Source interface {
	BlockNumber(ctx context.Context) (uint64, error)
	HeaderByNumber(ctx context.Context, number uint64) (*Header, error)
	Logs(ctx context.Context, blockHash common.Hash, addresses []common.Address) ([]types.Log, error)
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
}

// EthSource implements Source against a standard Ethereum JSON-RPC endpoint.
type EthSource struct {
	eth *ethclient.Client
	rpc *rpc.Client
}

// NewEthSource wraps an ethclient and its underlying RPC client. The caller
// remains responsible for closing ethClient (which closes rpcClient).
func NewEthSource(ethClient *ethclient.Client, rpcClient *rpc.Client) *EthSource {
	return &EthSource{eth: ethClient, rpc: rpcClient}
}

// BlockNumber returns the latest canonical block number.
func (s *EthSource) BlockNumber(ctx context.Context) (uint64, error) {
	number, err := s.eth.BlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("eth_blockNumber: %w", err)
	}
	return number, nil
}

type rpcBlockHeader struct {
	Number       hexutil.Uint64 `json:"number"`
	Hash         common.Hash    `json:"hash"`
	ParentHash   common.Hash    `json:"parentHash"`
	Transactions []common.Hash  `json:"transactions"`
}

// HeaderByNumber fetches eth_getBlockByNumber with full transactions disabled,
// so the transactions field is already the hash list the indexer needs.
func (s *EthSource) HeaderByNumber(ctx context.Context, number uint64) (*Header, error) {
	var raw *rpcBlockHeader
	if err := s.rpc.CallContext(ctx, &raw, "eth_getBlockByNumber", hexutil.EncodeUint64(number), false); err != nil {
		return nil, fmt.Errorf("eth_getBlockByNumber %d: %w", number, err)
	}
	if raw == nil {
		return nil, nil
	}
	txHashes := append([]common.Hash(nil), raw.Transactions...)
	return &Header{
		Number:     uint64(raw.Number),
		Hash:       raw.Hash,
		ParentHash: raw.ParentHash,
		TxHashes:   txHashes,
	}, nil
}

// Logs fetches logs with an EIP-234 blockHash filter, never a number range, so
// a response cannot mix blocks across a reorg boundary.
func (s *EthSource) Logs(ctx context.Context, blockHash common.Hash, addresses []common.Address) ([]types.Log, error) {
	if len(addresses) == 0 {
		return nil, nil
	}
	logs, err := s.eth.FilterLogs(ctx, ethereum.FilterQuery{
		BlockHash: &blockHash,
		Addresses: addresses,
	})
	if err != nil {
		return nil, fmt.Errorf("eth_getLogs block %s: %w", blockHash.Hex(), err)
	}
	return logs, nil
}

// TransactionReceipt returns nil when the transaction is pending, unknown, or
// currently reorged out.
func (s *EthSource) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	receipt, err := s.eth.TransactionReceipt(ctx, txHash)
	if errors.Is(err, ethereum.NotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("eth_getTransactionReceipt %s: %w", txHash.Hex(), err)
	}
	return receipt, nil
}
