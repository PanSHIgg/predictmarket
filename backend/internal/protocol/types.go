// Package protocol defines shared wire types for the API, matcher, and worker.
package protocol

type Side uint8

const (
	Buy Side = iota
	Sell
)

type MatchKind uint8

const (
	Complementary MatchKind = iota
	Mint
	Merge
)

// Order encodes EIP-712 uint256 fields as decimal strings.
type Order struct {
	Salt          string `json:"salt"`
	Maker         string `json:"maker"`
	TokenID       string `json:"tokenId"`
	Side          Side   `json:"side"`
	MakerAmount   string `json:"makerAmount"`
	TakerAmount   string `json:"takerAmount"`
	Deadline      string `json:"deadline"`
	MaxFeeRateBps uint16 `json:"maxFeeRateBps"`
}

type SignedOrder struct {
	OrderHash string `json:"orderHash"`
	Order     Order  `json:"order"`
	Signature string `json:"signature"`
}

type PlaceOrder struct {
	MarketID    string `json:"marketId"`
	TimeInForce string `json:"timeInForce"`
	Order       Order  `json:"order"`
	Signature   string `json:"signature"`
}

type MakerFill struct {
	Maker        SignedOrder `json:"maker"`
	Shares       string      `json:"shares"`
	YesPriceTick uint8       `json:"yesPriceTick"`
	Kind         MatchKind   `json:"kind"`
}

type SettlementIntent struct {
	BatchID     string      `json:"batchId"`
	ConditionID string      `json:"conditionId"`
	Taker       SignedOrder `json:"taker"`
	Fills       []MakerFill `json:"fills"`
}

type SettlementStatus string

const (
	Matched   SettlementStatus = "MATCHED"
	Submitted SettlementStatus = "SUBMITTED"
	Mined     SettlementStatus = "MINED"
	Confirmed SettlementStatus = "CONFIRMED"
	Failed    SettlementStatus = "FAILED"
)

type SettlementResult struct {
	BatchID   string           `json:"batchId"`
	Revision  string           `json:"revision"`
	Status    SettlementStatus `json:"status"`
	TxHash    string           `json:"txHash,omitempty"`
	BlockHash string           `json:"blockHash,omitempty"`
}

type CommandKind string

const (
	PlaceCommand      CommandKind = "PLACE"
	CancelCommand     CommandKind = "CANCEL"
	ExpireCommand     CommandKind = "EXPIRE"
	SettlementCommand CommandKind = "SETTLEMENT_RESULT"
)

type Command struct {
	Seq         string            `json:"seq"`
	ConditionID string            `json:"conditionId"`
	Kind        CommandKind       `json:"kind"`
	AtUnix      string            `json:"atUnix"`
	OrderHash   string            `json:"orderHash,omitempty"`
	Place       *PlaceOrder       `json:"place,omitempty"`
	Settlement  *SettlementResult `json:"settlement,omitempty"`
}

type BookLevel struct {
	Side   string `json:"side"`
	Tick   uint8  `json:"tick"`
	Shares string `json:"shares"`
}

type BookDelta struct {
	ConditionID string      `json:"conditionId"`
	BookSeq     string      `json:"bookSeq"`
	Changes     []BookLevel `json:"changes"`
}

type MatchResult struct {
	Deltas  []BookDelta        `json:"deltas"`
	Intents []SettlementIntent `json:"intents"`
}
