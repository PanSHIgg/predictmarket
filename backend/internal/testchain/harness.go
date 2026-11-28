package testchain

import (
	"context"
	"crypto/ecdsa"
	"encoding/binary"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"predictmarket/internal/bindings"
	"predictmarket/internal/chaincfg"
)

// Harness wraps chain access for the integration harness. Transactions sent
// through it use the abigen transactor path; correctness is verified by
// assertions on receipts and contract state, not by the sender.
type Harness struct {
	Client   *ethclient.Client
	ChainID  *big.Int
	Manifest *chaincfg.Manifest
}

// Connect dials the RPC and loads the deployment manifest, validating the chain id.
func Connect(ctx context.Context, rpcURL, manifestPath string) (*Harness, error) {
	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", rpcURL, err)
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("chain id: %w", err)
	}
	manifest, err := chaincfg.Load(manifestPath)
	if err != nil {
		return nil, err
	}
	if manifest.ChainID != chainID.Int64() {
		return nil, fmt.Errorf("manifest chain %d does not match rpc chain %d", manifest.ChainID, chainID)
	}
	return &Harness{Client: client, ChainID: chainID, Manifest: manifest}, nil
}

// Transactor builds transact options for a development key.
func (h *Harness) Transactor(key *ecdsa.PrivateKey) (*bind.TransactOpts, error) {
	opts, err := bind.NewKeyedTransactorWithChainID(key, h.ChainID)
	if err != nil {
		return nil, fmt.Errorf("transactor: %w", err)
	}
	return opts, nil
}

// WaitMined waits for a transaction receipt and requires success.
func (h *Harness) WaitMined(ctx context.Context, tx *types.Transaction) (*types.Receipt, error) {
	receipt, err := bind.WaitMined(ctx, h.Client, tx)
	if err != nil {
		return nil, fmt.Errorf("wait mined %s: %w", tx.Hash(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return receipt, fmt.Errorf("transaction %s reverted", tx.Hash())
	}
	return receipt, nil
}

func (h *Harness) binaryProfile() chaincfg.Profile { return h.Manifest.Profiles["BINARY"] }

func (h *Harness) mockUSD() (*bindings.MockUSD, error) {
	return bindings.NewMockUSD(common.HexToAddress(h.binaryProfile().TradeCollateral), h.Client)
}

func (h *Harness) registry() (*bindings.BinaryMarketRegistry, error) {
	return bindings.NewBinaryMarketRegistry(common.HexToAddress(h.binaryProfile().Registry), h.Client)
}

func (h *Harness) exchange() (*bindings.DemoExchange, error) {
	return bindings.NewDemoExchange(common.HexToAddress(h.binaryProfile().Exchange), h.Client)
}

func (h *Harness) ctf() (*bindings.ConditionalTokens, error) {
	return bindings.NewConditionalTokens(common.HexToAddress(h.binaryProfile().CTF), h.Client)
}

// MintUSD mints test collateral; the key must belong to the market admin minter.
func (h *Harness) MintUSD(key *ecdsa.PrivateKey, to common.Address, amount *big.Int) error {
	usd, err := h.mockUSD()
	if err != nil {
		return err
	}
	opts, err := h.Transactor(key)
	if err != nil {
		return err
	}
	tx, err := usd.Mint(opts, to, amount)
	if err != nil {
		return fmt.Errorf("mint: %w", err)
	}
	_, err = h.WaitMined(context.Background(), tx)
	return err
}

// ApproveCollateral approves the exchange to move a user's collateral.
func (h *Harness) ApproveCollateral(key *ecdsa.PrivateKey, spender common.Address, amount *big.Int) error {
	usd, err := h.mockUSD()
	if err != nil {
		return err
	}
	opts, err := h.Transactor(key)
	if err != nil {
		return err
	}
	tx, err := usd.Approve(opts, spender, amount)
	if err != nil {
		return fmt.Errorf("approve: %w", err)
	}
	_, err = h.WaitMined(context.Background(), tx)
	return err
}

// ApprovePositions grants the exchange ERC-1155 operator approval.
func (h *Harness) ApprovePositions(key *ecdsa.PrivateKey, operator common.Address) error {
	ctf, err := h.ctf()
	if err != nil {
		return err
	}
	opts, err := h.Transactor(key)
	if err != nil {
		return err
	}
	tx, err := ctf.SetApprovalForAll(opts, operator, true)
	if err != nil {
		return fmt.Errorf("setApprovalForAll: %w", err)
	}
	_, err = h.WaitMined(context.Background(), tx)
	return err
}

// SplitPosition mints YES+NO inventory for a binary condition.
func (h *Harness) SplitPosition(key *ecdsa.PrivateKey, conditionID common.Hash, amount *big.Int) error {
	ctf, err := h.ctf()
	if err != nil {
		return err
	}
	opts, err := h.Transactor(key)
	if err != nil {
		return err
	}
	partition := []*big.Int{big.NewInt(1), big.NewInt(2)}
	tx, err := ctf.SplitPosition(opts, common.HexToAddress(h.binaryProfile().TradeCollateral), [32]byte{}, conditionID, partition, amount)
	if err != nil {
		return fmt.Errorf("splitPosition: %w", err)
	}
	_, err = h.WaitMined(context.Background(), tx)
	return err
}

// CreatedMarket carries the identifiers of a freshly created binary market.
type CreatedMarket struct {
	QuestionID  common.Hash
	ConditionID common.Hash
	YesTokenID  *big.Int
	NoTokenID   *big.Int
}

// CreateBinaryMarket runs the full market creation flow: reward approval,
// registry.createMarket (parsing MarketCreated for the identifiers), then
// exchange.registerMarket with the given fee parameters.
func (h *Harness) CreateBinaryMarket(adminKey *ecdsa.PrivateKey, seed uint64, closeTime uint64, feeRateBps uint16, feeReceiver common.Address) (*CreatedMarket, error) {
	registry, err := h.registry()
	if err != nil {
		return nil, err
	}
	exchange, err := h.exchange()
	if err != nil {
		return nil, err
	}
	opts, err := h.Transactor(adminKey)
	if err != nil {
		return nil, err
	}

	reward, err := registry.Reward(nil)
	if err != nil {
		return nil, fmt.Errorf("read reward: %w", err)
	}
	if reward.Sign() > 0 {
		// The registry pulls the reward collateral from the market admin. The
		// admin is the MockUSD minter in this deployment, so fund the reward
		// directly instead of depending on balances left over from earlier runs.
		admin := crypto.PubkeyToAddress(adminKey.PublicKey)
		if err := h.MintUSD(adminKey, admin, reward); err != nil {
			return nil, fmt.Errorf("mint reward: %w", err)
		}
		if err := h.ApproveCollateral(adminKey, common.HexToAddress(h.binaryProfile().Registry), reward); err != nil {
			return nil, fmt.Errorf("approve reward: %w", err)
		}
	}

	var marketKey, rulesHash [32]byte
	// The seed carries the full nanosecond clock so repeated test runs against
	// the persistent local chain never collide on a market key.
	binary.BigEndian.PutUint64(marketKey[24:], seed)
	marketKey[22] = 0x42
	binary.BigEndian.PutUint64(rulesHash[24:], seed)
	rulesHash[22] = 0x99
	tx, err := registry.CreateMarket(opts, marketKey, "Will the integration test pass?", "https://example.invalid/resolution", rulesHash, closeTime)
	if err != nil {
		return nil, fmt.Errorf("createMarket: %w", err)
	}
	receipt, err := h.WaitMined(context.Background(), tx)
	if err != nil {
		return nil, err
	}

	market := &CreatedMarket{}
	found := false
	for _, log := range receipt.Logs {
		event, err := registry.ParseMarketCreated(*log)
		if err != nil {
			continue
		}
		market.QuestionID = event.QuestionId
		market.ConditionID = event.ConditionId
		found = true
		break
	}
	if !found {
		return nil, fmt.Errorf("MarketCreated event missing in %s", tx.Hash())
	}

	ids, err := registry.GetMarketIds(nil, market.QuestionID)
	if err != nil {
		return nil, fmt.Errorf("getMarketIds: %w", err)
	}
	market.YesTokenID = ids.YesTokenId
	market.NoTokenID = ids.NoTokenId

	tx, err = exchange.RegisterMarket(opts, market.QuestionID, feeRateBps, feeReceiver)
	if err != nil {
		return nil, fmt.Errorf("registerMarket: %w", err)
	}
	if _, err := h.WaitMined(context.Background(), tx); err != nil {
		return nil, err
	}
	return market, nil
}

// Balances reads collateral and position balances for assertions.
func (h *Harness) Balances(account common.Address, yesTokenID, noTokenID *big.Int) (usd, yes, no *big.Int, err error) {
	usdContract, err := h.mockUSD()
	if err != nil {
		return nil, nil, nil, err
	}
	ctf, err := h.ctf()
	if err != nil {
		return nil, nil, nil, err
	}
	if usd, err = usdContract.BalanceOf(nil, account); err != nil {
		return nil, nil, nil, fmt.Errorf("usd balance: %w", err)
	}
	if yes, err = ctf.BalanceOf(nil, account, yesTokenID); err != nil {
		return nil, nil, nil, fmt.Errorf("yes balance: %w", err)
	}
	if no, err = ctf.BalanceOf(nil, account, noTokenID); err != nil {
		return nil, nil, nil, fmt.Errorf("no balance: %w", err)
	}
	return usd, yes, no, nil
}

// AnvilRPC calls a raw anvil/evm RPC method, returning the raw result.
func (h *Harness) AnvilRPC(ctx context.Context, method string, args ...any) error {
	return h.Client.Client().CallContext(ctx, nil, method, args...)
}

// Snapshot captures the chain state for fork simulations.
func (h *Harness) Snapshot(ctx context.Context) (string, error) {
	var id string
	if err := h.Client.Client().CallContext(ctx, &id, "evm_snapshot"); err != nil {
		return "", fmt.Errorf("snapshot: %w", err)
	}
	return id, nil
}

// Revert rolls the chain back to a snapshot, enabling manual fork creation.
func (h *Harness) Revert(ctx context.Context, snapshotID string) error {
	var reverted bool
	if err := h.Client.Client().CallContext(ctx, &reverted, "evm_revert", snapshotID); err != nil {
		return fmt.Errorf("revert: %w", err)
	}
	if !reverted {
		return fmt.Errorf("revert to %s rejected", snapshotID)
	}
	return nil
}

// MineEmptyBlocks advances the chain without transactions.
func (h *Harness) MineEmptyBlocks(ctx context.Context, count int) error {
	for range count {
		if err := h.AnvilRPC(ctx, "evm_mine"); err != nil {
			return err
		}
	}
	return nil
}

// WaitForChain advances until the chain reaches the target height or the timeout hits.
func (h *Harness) WaitForChain(ctx context.Context, height uint64, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		current, err := h.Client.BlockNumber(ctx)
		if err != nil {
			return err
		}
		if current >= height {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("chain did not reach height %d within %s", height, timeout)
}

// USDBalance reads just the collateral balance for assertions.
func (h *Harness) USDBalance(account common.Address) (*big.Int, error) {
	usd, err := h.mockUSD()
	if err != nil {
		return nil, err
	}
	return usd.BalanceOf(nil, account)
}

// PositionBalance reads one ERC1155 balance for assertions.
func (h *Harness) PositionBalance(account common.Address, tokenID *big.Int) (*big.Int, error) {
	ctf, err := h.ctf()
	if err != nil {
		return nil, err
	}
	return ctf.BalanceOf(nil, account, tokenID)
}
