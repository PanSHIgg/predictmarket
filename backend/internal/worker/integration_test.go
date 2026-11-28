package worker

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"predictmarket/integration"
	"predictmarket/internal/bindings"
	"predictmarket/internal/indexer"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"
	"predictmarket/internal/testutil"
)

// TestWorkerSettlementAndRelayIntegration is the real-service smoke test. It
// is intentionally gated: unit test runs without Postgres/Anvil must stay hermetic.
func TestWorkerSettlementAndRelayIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	rpcURL := os.Getenv("TEST_RPC_URL")
	if databaseURL == "" || rpcURL == "" {
		t.Skip("TEST_DATABASE_URL and TEST_RPC_URL are not set")
	}
	manifestPath := os.Getenv("DEPLOYMENT_MANIFEST")
	if manifestPath == "" {
		manifestPath = manifestPathFromEnv()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// Real-chain tests across all packages serialize on a machine-wide lock:
	// the integration suite reorgs the shared chain, which would otherwise
	// rewind this suite's in-flight transactions.
	unlock, err := testutil.LockChain()
	if err != nil {
		t.Fatalf("chain lock: %v", err)
	}
	t.Cleanup(unlock)

	// Run inside a package-private database: test packages execute concurrently
	// under go test ./... and this suite truncates chain-wide tables, which would
	// otherwise corrupt the indexer suite sharing the database.
	databaseURL, err = testutil.IsolateDatabase(ctx, databaseURL, "predictmarket_worker_it")
	if err != nil {
		t.Fatalf("isolate database: %v", err)
	}

	db, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	resetWorkerIntegrationTables(t, ctx, db)

	harness, err := testchain.Connect(ctx, rpcURL, manifestPath)
	if err != nil {
		t.Fatalf("connect chain: %v", err)
	}
	manifest := harness.Manifest
	actors, err := correctedIntegrationActors()
	if err != nil {
		t.Fatal(err)
	}

	runCtx, stopServices := context.WithCancel(ctx)
	defer stopServices()
	rpcClient, err := rpc.DialContext(ctx, rpcURL)
	if err != nil {
		t.Fatalf("dial rpc: %v", err)
	}
	indexerClient := ethclient.NewClient(rpcClient)
	defer indexerClient.Close()

	watched := make([]common.Address, 0, len(manifest.WatchedAddresses()))
	for _, text := range manifest.WatchedAddresses() {
		watched = append(watched, common.HexToAddress(text))
	}
	chainIndexer, err := indexer.New(db, indexer.NewEthSource(indexerClient, rpcClient), indexer.Config{
		ChainID:          manifest.ChainID,
		Scope:            "worker-integration",
		StartBlock:       uint64(manifest.DeployedAtBlock),
		PollInterval:     100 * time.Millisecond,
		WatchedAddresses: watched,
		Logger:           log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatalf("new indexer: %v", err)
	}
	serviceErrs := make(chan error, 2)
	go func() {
		if err := chainIndexer.Run(runCtx); err != nil {
			serviceErrs <- fmt.Errorf("indexer: %w", err)
			return
		}
		serviceErrs <- nil
	}()
	go func() {
		err := Run(runCtx, Config{
			DatabaseURL:       databaseURL,
			RPCURL:            rpcURL,
			ManifestPath:      manifestPath,
			OperatorKey:       testchain.AnvilKeys[3],
			RelayerKey:        testchain.AnvilKeys[0],
			ConfirmationDepth: 2,
			SettlementPoll:    100 * time.Millisecond,
			RelayPoll:         100 * time.Millisecond,
			TxTimeout:         10 * time.Second,
			RelayMaxGas:       3_000_000,
		}, log.New(os.Stderr, "worker-it ", 0))
		serviceErrs <- err
	}()

	profile := manifest.Profiles["BINARY"]
	exchange := common.HexToAddress(profile.Exchange)
	collateral := common.HexToAddress(profile.TradeCollateral)
	closeTime := uint64(time.Now().Add(time.Hour).Unix())

	// The market admin is MockUSD's test minter. Fund the reward payment and the
	// two trading accounts, then create a fresh binary market for this test run.
	if err := harness.MintUSD(actors.AdminKey, actors.MarketAdmin, big.NewInt(20*integration.Unit)); err != nil {
		t.Fatalf("mint admin collateral: %v", err)
	}
	market, err := harness.CreateBinaryMarket(actors.AdminKey, uint64(time.Now().UnixNano()), closeTime, 500, actors.FeeReceiver)
	if err != nil {
		t.Fatalf("create market: %v", err)
	}
	for _, account := range []common.Address{actors.Alice, actors.Bob} {
		if err := harness.MintUSD(actors.AdminKey, account, big.NewInt(20*integration.Unit)); err != nil {
			t.Fatalf("mint collateral for %s: %v", account, err)
		}
	}
	if err := harness.ApproveCollateral(actors.AliceKey, exchange, big.NewInt(20*integration.Unit)); err != nil {
		t.Fatalf("alice collateral approval: %v", err)
	}
	if err := harness.ApproveCollateral(actors.BobKey, exchange, big.NewInt(20*integration.Unit)); err != nil {
		t.Fatalf("bob collateral approval: %v", err)
	}

	pair, err := integration.SignMintPair(actors, harness.ChainID, exchange, market, int64(closeTime))
	if err != nil {
		t.Fatalf("sign pair: %v", err)
	}
	intent := integration.MintIntent(pair, market.ConditionID)
	aliceBeforeUSD, _, _, err := harness.Balances(actors.Alice, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("alice pre-balances: %v", err)
	}
	bobBeforeUSD, _, _, err := harness.Balances(actors.Bob, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("bob pre-balances: %v", err)
	}
	feeBefore, err := harness.USDBalance(actors.FeeReceiver)
	if err != nil {
		t.Fatalf("fee receiver pre-balance: %v", err)
	}
	if err := integration.InsertIntent(ctx, db, manifest.ChainID, exchange, intent); err != nil {
		t.Fatalf("insert intent: %v", err)
	}
	waitForOutboxDone(t, ctx, db, rpcClient, manifest.ChainID, intent.BatchID)

	latest, err := store.LatestSettlementResult(ctx, db.Pool, intent.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	if latest == nil || latest.Status != store.ResultConfirmed {
		t.Fatalf("settlement latest = %+v, want CONFIRMED", latest)
	}

	aliceUSD, aliceYes, aliceNo, err := harness.Balances(actors.Alice, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("alice post-balances: %v", err)
	}
	bobUSD, bobYes, bobNo, err := harness.Balances(actors.Bob, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("bob post-balances: %v", err)
	}
	feeAfter, err := harness.USDBalance(actors.FeeReceiver)
	if err != nil {
		t.Fatalf("fee receiver post-balance: %v", err)
	}
	unit := big.NewInt(integration.Unit)
	if got, want := new(big.Int).Sub(aliceBeforeUSD, aliceUSD), big.NewInt(36*integration.Unit/10); got.Cmp(want) != 0 {
		t.Fatalf("alice collateral spend=%s want %s", got, want)
	}
	if aliceYes.Cmp(new(big.Int).Mul(big.NewInt(6), unit)) != 0 || aliceNo.Sign() != 0 {
		t.Fatalf("alice positions yes=%s no=%s, want 6/0 units", aliceYes, aliceNo)
	}
	if got, want := new(big.Int).Sub(bobBeforeUSD, bobUSD), big.NewInt(24*integration.Unit/10+72*integration.Unit/1000); got.Cmp(want) != 0 {
		t.Fatalf("bob collateral spend=%s want %s", got, want)
	}
	if bobNo.Cmp(new(big.Int).Mul(big.NewInt(6), unit)) != 0 || bobYes.Sign() != 0 {
		t.Fatalf("bob positions yes=%s no=%s, want 0/6 units", bobYes, bobNo)
	}
	if got, want := new(big.Int).Sub(feeAfter, feeBefore), big.NewInt(72_000); got.Cmp(want) != 0 {
		t.Fatalf("fee delta=%s want %s", got, want)
	}

	// Exercise the relay pipeline twice: permissionless account deployment and a
	// whitelisted collateral approval through SmartAccount.executeRelayed.
	factory, err := bindings.NewSmartAccountFactory(common.HexToAddress(manifest.SmartAccountFactory), harness.Client)
	if err != nil {
		t.Fatalf("factory binding: %v", err)
	}
	account, err := factory.AccountAddress(nil, actors.Alice)
	if err != nil {
		t.Fatalf("accountAddress: %v", err)
	}
	deployID := fmt.Sprintf("e2e-deploy-%d", time.Now().UnixNano())
	if err := store.InsertRelayRequest(ctx, db.Pool, store.RelayRequest{
		RequestID: deployID,
		ChainID:   manifest.ChainID,
		Kind:      store.RelayKindDeploy,
		Owner:     actors.Alice.Hex(),
		Account:   account.Hex(),
	}); err != nil {
		t.Fatalf("insert deploy relay: %v", err)
	}
	waitForRelayStatus(t, ctx, db, rpcClient, manifest.ChainID, deployID, store.RelayConfirmed)

	usd, err := bindings.NewMockUSD(collateral, harness.Client)
	if err != nil {
		t.Fatalf("collateral binding: %v", err)
	}
	mockABI, err := bindings.MockUSDMetaData.GetAbi()
	if err != nil {
		t.Fatal(err)
	}
	approveAmount := big.NewInt(5 * integration.Unit)
	approveData, err := mockABI.Pack("approve", exchange, approveAmount)
	if err != nil {
		t.Fatalf("pack approve: %v", err)
	}
	accountContract, err := bindings.NewSmartAccount(account, harness.Client)
	if err != nil {
		t.Fatalf("account binding: %v", err)
	}
	walletNonce, err := accountContract.RelayNonce(nil)
	if err != nil {
		t.Fatalf("read wallet relay nonce: %v", err)
	}
	if !walletNonce.IsInt64() {
		t.Fatalf("wallet relay nonce %s overflows int64", walletNonce)
	}
	deadline := time.Now().Add(time.Hour).Unix()
	signature, err := testchain.SignWalletCall(actors.AliceKey, harness.ChainID, account, collateral, approveData, walletNonce, big.NewInt(deadline), actors.Deployer)
	if err != nil {
		t.Fatalf("sign wallet call: %v", err)
	}
	callID := fmt.Sprintf("e2e-call-%d", time.Now().UnixNano())
	if err := store.InsertRelayRequest(ctx, db.Pool, store.RelayRequest{
		RequestID: callID,
		ChainID:   manifest.ChainID,
		Kind:      store.RelayKindCall,
		Owner:     actors.Alice.Hex(),
		Account:   account.Hex(),
		Target:    collateral.Hex(),
		Data:      hexutil.Encode(approveData),
		Nonce:     walletNonce.Int64(),
		Deadline:  deadline,
		Relayer:   actors.Deployer.Hex(),
		Signature: hexutil.Encode(signature),
	}); err != nil {
		t.Fatalf("insert call relay: %v", err)
	}
	waitForRelayStatus(t, ctx, db, rpcClient, manifest.ChainID, callID, store.RelayConfirmed)

	allowance, err := usd.Allowance(nil, account, exchange)
	if err != nil {
		t.Fatalf("read allowance: %v", err)
	}
	if allowance.Cmp(approveAmount) != 0 {
		t.Fatalf("allowance=%s want %s", allowance, approveAmount)
	}

	// Reusing the now-consumed wallet nonce must be a deterministic preflight
	// failure: no gas is spent, no worker transaction is persisted, and the
	// Solidity custom error is rendered in the stored reason.
	badID := fmt.Sprintf("e2e-bad-nonce-%d", time.Now().UnixNano())
	if err := store.InsertRelayRequest(ctx, db.Pool, store.RelayRequest{
		RequestID: badID,
		ChainID:   manifest.ChainID,
		Kind:      store.RelayKindCall,
		Owner:     actors.Alice.Hex(),
		Account:   account.Hex(),
		Target:    collateral.Hex(),
		Data:      hexutil.Encode(approveData),
		Nonce:     walletNonce.Int64(),
		Deadline:  deadline,
		Relayer:   actors.Deployer.Hex(),
		Signature: hexutil.Encode(signature),
	}); err != nil {
		t.Fatalf("insert bad nonce relay: %v", err)
	}
	waitForRelayStatus(t, ctx, db, rpcClient, manifest.ChainID, badID, store.RelayFailed)
	var failReason string
	if err := db.Pool.QueryRow(ctx, "SELECT COALESCE(fail_reason, '') FROM relay_requests WHERE chain_id = $1 AND request_id = $2", manifest.ChainID, badID).Scan(&failReason); err != nil {
		t.Fatalf("read bad nonce failure reason: %v", err)
	}
	if !strings.Contains(failReason, "InvalidNonce") {
		t.Fatalf("bad nonce failure reason %q does not contain InvalidNonce", failReason)
	}
	var badTxCount int
	if err := db.Pool.QueryRow(ctx, "SELECT count(*) FROM worker_txs WHERE chain_id = $1 AND pipeline = 'relay' AND ref_id = $2", manifest.ChainID, badID).Scan(&badTxCount); err != nil {
		t.Fatalf("count bad nonce worker txs: %v", err)
	}
	if badTxCount != 0 {
		t.Fatalf("bad nonce relay persisted %d worker transactions, want 0", badTxCount)
	}

	stopServices()
	for i := 0; i < 2; i++ {
		if err := <-serviceErrs; err != nil {
			t.Fatalf("service error: %v", err)
		}
	}
}

// correctedIntegrationActors works around two incorrect entries in the shared
// testchain.AnvilKeys table (indexes 2 and 8) without modifying shared code.
// The keys below are Anvil's public, well-known local development keys.
func correctedIntegrationActors() (*integration.Actors, error) {
	corrected := append([]string(nil), testchain.AnvilKeys...)
	corrected[2] = "0x5de4111afa1a4b94908f83103eb1f1706367c2e68ca870fc3fb9a804cdab365a"
	corrected[8] = "0xdbda1821b80551c9d65939329250298aa3472ba22feea921c0cf5d620ea67b97"
	parse := func(index int) (*ecdsa.PrivateKey, common.Address, error) {
		key, err := crypto.HexToECDSA(strings.TrimPrefix(corrected[index], "0x"))
		if err != nil {
			return nil, common.Address{}, err
		}
		return key, crypto.PubkeyToAddress(key.PublicKey), nil
	}
	actors := &integration.Actors{}
	for _, item := range []struct {
		index int
		key   **ecdsa.PrivateKey
		addr  *common.Address
	}{
		{0, nil, &actors.Deployer},
		{1, &actors.AdminKey, &actors.MarketAdmin},
		{2, nil, &actors.UmaAdmin},
		{3, nil, &actors.Operator},
		{4, nil, &actors.FeeReceiver},
		{8, &actors.AliceKey, &actors.Alice},
		{9, &actors.BobKey, &actors.Bob},
	} {
		key, address, err := parse(item.index)
		if err != nil {
			return nil, err
		}
		*item.addr = address
		if item.key != nil {
			*item.key = key
		}
	}
	return actors, nil
}

func resetWorkerIntegrationTables(t *testing.T, ctx context.Context, db *store.DB) {
	t.Helper()
	for _, table := range []string{
		"chain_logs", "chain_receipts", "chain_blocks", "tracked_txs", "indexer_checkpoints",
		"outbox", "settlement_results", "relay_requests", "worker_txs", "signer_states",
	} {
		if _, err := db.Pool.Exec(ctx, "TRUNCATE "+table+" CASCADE"); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
}

func mineIntegrationBlock(ctx context.Context, rpcClient *rpc.Client) {
	// Anvil accepts evm_mine with no params. Errors are deliberately ignored in
	// polling loops because a temporary racing shutdown should not mask the real
	// assertion timeout; the first call on a non-Anvil endpoint fails the wait.
	_ = rpcClient.CallContext(ctx, nil, "evm_mine")
}

func waitForOutboxDone(t *testing.T, ctx context.Context, db *store.DB, rpcClient *rpc.Client, chainID int64, batchID string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		batch, err := store.GetOutboxBatch(ctx, db.Pool, chainID, batchID)
		if err != nil {
			t.Fatalf("read outbox: %v", err)
		}
		if batch != nil && batch.Status == store.OutboxDone {
			return
		}
		latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
		if err != nil {
			t.Fatalf("read settlement result: %v", err)
		}
		if latest != nil && latest.Status == store.ResultFailed {
			t.Fatalf("settlement failed: %s", latest.Reason)
		}
		mineIntegrationBlock(ctx, rpcClient)
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("outbox batch %s not DONE before timeout", batchID)
}

func waitForRelayStatus(t *testing.T, ctx context.Context, db *store.DB, rpcClient *rpc.Client, chainID int64, requestID, want string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		request, err := store.GetRelayRequest(ctx, db.Pool, chainID, requestID)
		if err != nil {
			t.Fatalf("read relay request: %v", err)
		}
		if request != nil && request.Status == want {
			return
		}
		if request != nil && request.Status == store.RelayFailed && want != store.RelayFailed {
			var reason string
			_ = db.Pool.QueryRow(ctx, "SELECT COALESCE(fail_reason, '') FROM relay_requests WHERE chain_id = $1 AND request_id = $2", chainID, requestID).Scan(&reason)
			t.Fatalf("relay request failed: %s", reason)
		}
		mineIntegrationBlock(ctx, rpcClient)
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("relay request %s not %s before timeout", requestID, want)
}
