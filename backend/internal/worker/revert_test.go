package worker

import (
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/crypto"

	"predictmarket/internal/bindings"
)

func packRevertPayload(t *testing.T, selectorText string, value any) []byte {
	t.Helper()
	var typeName string
	switch value.(type) {
	case string:
		typeName = "string"
	case *big.Int:
		typeName = "uint256"
	default:
		t.Fatalf("unsupported test value %T", value)
	}
	typ, err := abi.NewType(typeName, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := (abi.Arguments{{Type: typ}}).Pack(value)
	if err != nil {
		t.Fatal(err)
	}
	selector := crypto.Keccak256([]byte(selectorText))[:4]
	return append(append([]byte{}, selector...), payload...)
}

func TestFormatRevertDataErrorString(t *testing.T) {
	data := packRevertPayload(t, "Error(string)", "boom")
	if got := formatRevertData(data); !strings.Contains(got, "boom") {
		t.Fatalf("Error(string) not decoded: %q", got)
	}
}

func TestFormatRevertDataPanic(t *testing.T) {
	data := packRevertPayload(t, "Panic(uint256)", big.NewInt(0x11))
	if got := formatRevertData(data); !strings.Contains(got, "arithmetic") {
		t.Fatalf("Panic(uint256) not decoded: %q", got)
	}
}

func TestFormatRevertDataCustomError(t *testing.T) {
	parsed, err := bindings.DemoExchangeMetaData.GetAbi()
	if err != nil {
		t.Fatal(err)
	}
	custom, ok := parsed.Errors["Unauthorized"]
	if !ok {
		t.Fatal("Unauthorized custom error missing from DemoExchange ABI")
	}
	data := append([]byte{}, custom.ID[:4]...)
	got := formatRevertData(data)
	if !strings.Contains(got, "Unauthorized") {
		t.Fatalf("custom error not decoded: %q", got)
	}
	if !strings.Contains(got, "data=0x"+hex.EncodeToString(data)) {
		t.Fatalf("custom error hex missing: %q", got)
	}
}

func TestFormatRevertDataUnknownKeepsHex(t *testing.T) {
	got := formatRevertData([]byte{0xde, 0xad, 0xbe, 0xef, 1, 2})
	if !strings.Contains(got, "0xdeadbeef0102") {
		t.Fatalf("unknown revert data hex missing: %q", got)
	}
}
