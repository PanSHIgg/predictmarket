package worker

import (
	"context"
	"math/big"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"predictmarket/internal/store"
)

// relayOwnerOfETHAPI is the narrow JSON-RPC surface needed by the ownership
// preflight. eth_call always returns the configured address as an ABI-encoded
// ownerOf(address) result; the real production path must prove that it makes
// this call before building the sponsored transaction.
type relayOwnerOfETHAPI struct {
	owner common.Address
}

func (api *relayOwnerOfETHAPI) Call(_ context.Context, _ map[string]any, _ *rpc.BlockNumberOrHash) (hexutil.Bytes, error) {
	return hexutil.Bytes(common.BytesToHash(api.owner.Bytes()).Bytes()), nil
}

func TestValidateCallAccountOwnership(t *testing.T) {
	owner := common.HexToAddress("0x0000000000000000000000000000000000000a01")
	account := common.HexToAddress("0x0000000000000000000000000000000000000a02")
	other := common.HexToAddress("0x0000000000000000000000000000000000000a03")

	tests := []struct {
		name            string
		registeredOwner common.Address
		wantErr         bool
	}{
		{name: "factory registered owner matches", registeredOwner: owner},
		{name: "factory registered owner mismatch", registeredOwner: other, wantErr: true},
		{name: "account is not registered", registeredOwner: common.Address{}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			rpcServer := rpc.NewServer()
			if err := rpcServer.RegisterName("eth", &relayOwnerOfETHAPI{owner: test.registeredOwner}); err != nil {
				t.Fatalf("register fake eth API: %v", err)
			}
			httpServer := httptest.NewServer(rpcServer)
			defer httpServer.Close()
			client, err := ethclient.DialContext(ctx, httpServer.URL)
			if err != nil {
				t.Fatalf("dial fake rpc: %v", err)
			}
			defer client.Close()

			pipeline := &relayPipeline{
				executor: &executor{eth: client},
				manifest: whitelistTestManifest(),
			}
			err = pipeline.validateCallAccountOwnership(ctx, &store.RelayRequest{
				Kind:    store.RelayKindCall,
				Owner:   owner.Hex(),
				Account: account.Hex(),
			})
			if test.wantErr && err == nil {
				t.Fatal("expected ownership validation error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("ownership validation failed: %v", err)
			}
		})
	}
}

func TestRelayCallRequiresFactoryOwnedAccount(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	owner := common.HexToAddress("0x0000000000000000000000000000000000000a01")
	account := common.HexToAddress("0x0000000000000000000000000000000000000a02")
	wrongOwner := common.HexToAddress("0x0000000000000000000000000000000000000bad")

	rpcServer := rpc.NewServer()
	if err := rpcServer.RegisterName("eth", &relayOwnerOfETHAPI{owner: wrongOwner}); err != nil {
		t.Fatalf("register fake eth API: %v", err)
	}
	httpServer := httptest.NewServer(rpcServer)
	defer httpServer.Close()
	client, err := ethclient.DialContext(ctx, httpServer.URL)
	if err != nil {
		t.Fatalf("dial fake rpc: %v", err)
	}
	defer client.Close()

	key := regressionKey(t)
	exec := &executor{
		db:         db,
		eth:        client,
		chainID:    31337,
		chainIDBig: big.NewInt(31337),
		pipeline:   pipelineRelay,
		key:        key,
		signer:     crypto.PubkeyToAddress(key.PublicKey),
	}
	manifest := whitelistTestManifest()
	whitelist, err := buildRelayWhitelist(manifest)
	if err != nil {
		t.Fatalf("build whitelist: %v", err)
	}
	pipeline := &relayPipeline{
		db:        db,
		executor:  exec,
		manifest:  manifest,
		whitelist: whitelist,
	}

	mockABI := mustContractABI(t, "mock")
	calldata := whitelistCalldata(t, mockABI, "approve", 2)
	request := &store.RelayRequest{
		RequestID: "factory-owner-mismatch",
		ChainID:   exec.chainID,
		Kind:      store.RelayKindCall,
		Owner:     owner.Hex(),
		Account:   account.Hex(),
		Target:    manifest.Profiles["BINARY"].TradeCollateral,
		Data:      hexutil.Encode(calldata),
		Nonce:     0,
		Deadline:  time.Now().Add(time.Hour).Unix(),
		Relayer:   exec.signer.Hex(),
		Signature: "0x01",
	}
	if err := store.InsertRelayRequest(ctx, db.Pool, *request); err != nil {
		t.Fatalf("insert relay request: %v", err)
	}

	// A missing ownerOf check lets execution proceed into chain preflight and
	// leaves the row retryable. The fixed worker must instead reject the request
	// deterministically before any sponsored transaction is created.
	_ = pipeline.processRequest(ctx, request)
	current, err := store.GetRelayRequest(ctx, db.Pool, exec.chainID, request.RequestID)
	if err != nil {
		t.Fatalf("read relay request: %v", err)
	}
	if current == nil {
		t.Fatal("relay request disappeared")
	}
	if current.Status != store.RelayFailed {
		t.Fatalf("relay request status=%s, want FAILED for account whose factory owner is %s instead of %s", current.Status, wrongOwner, owner)
	}
	var reason string
	if err := db.Pool.QueryRow(ctx, `SELECT COALESCE(fail_reason, '') FROM relay_requests WHERE chain_id = $1 AND request_id = $2`, exec.chainID, request.RequestID).Scan(&reason); err != nil {
		t.Fatalf("read failure reason: %v", err)
	}
	if !strings.Contains(reason, "does not belong to owner") {
		t.Fatalf("failure reason %q does not explain the factory ownership mismatch", reason)
	}
}
