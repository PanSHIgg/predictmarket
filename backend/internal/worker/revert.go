package worker

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"predictmarket/internal/bindings"
)

var (
	revertABIsOnce sync.Once
	revertABIs     []abi.ABI
)

// contractRevertABIs parses the project ABIs lazily so custom Solidity errors
// can be rendered by name instead of only as opaque hex.
func contractRevertABIs() []abi.ABI {
	revertABIsOnce.Do(func() {
		metadata := []*bind.MetaData{
			bindings.DemoExchangeMetaData,
			bindings.SmartAccountMetaData,
			bindings.SmartAccountFactoryMetaData,
			bindings.ConditionalTokensMetaData,
			bindings.NegRiskAdapterMetaData,
			bindings.MockUSDMetaData,
		}
		for _, meta := range metadata {
			parsed, err := meta.GetAbi()
			if err == nil {
				revertABIs = append(revertABIs, *parsed)
			}
		}
	})
	return revertABIs
}

// formatRevertData renders Error(string), Panic(uint256), and known custom
// errors. Unknown custom errors still retain the full lowercase hex payload.
func formatRevertData(data []byte) string {
	if len(data) == 0 {
		return "execution reverted without revert data"
	}
	if reason, err := abi.UnpackRevert(data); err == nil {
		return "revert: " + reason
	}
	hexData := "0x" + hex.EncodeToString(data)
	if len(data) >= 4 {
		for _, contractABI := range contractRevertABIs() {
			for _, customError := range contractABI.Errors {
				if !bytes.Equal(data[:4], customError.ID[:4]) {
					continue
				}
				unpacked, err := customError.Unpack(data)
				if err != nil {
					return fmt.Sprintf("%s (malformed error data %s)", customError.Name, hexData)
				}
				values, _ := unpacked.([]any)
				if len(customError.Inputs) == 0 {
					return fmt.Sprintf("%s (data=%s)", customError.Name, hexData)
				}
				return fmt.Sprintf("%s%v (data=%s)", customError.Name, values, hexData)
			}
		}
	}
	return "revert data=" + hexData
}

// revertReasonFromError extracts revert data when the RPC implementation
// exposes it. Geth-compatible nodes use error code 3; Anvil is also commonly
// patched to include the payload in the error data field.
func revertReasonFromError(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	if data, ok := ethclient.RevertErrorData(err); ok {
		return formatRevertData(data), true
	}
	var rpcErr rpc.Error
	if errors.As(err, &rpcErr) && rpcErr.ErrorCode() == 3 {
		return err.Error(), true
	}
	if strings.Contains(strings.ToLower(err.Error()), "execution reverted") {
		return err.Error(), true
	}
	return "", false
}
