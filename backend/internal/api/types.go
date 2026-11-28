package api

import (
	"time"

	"predictmarket/internal/protocol"
)

type signingDomain struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	ChainID           int64  `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
}

type market struct {
	MarketID           string        `json:"marketId"`
	EventID            string        `json:"eventId"`
	Kind               string        `json:"kind"`
	ConditionID        string        `json:"conditionId"`
	QuestionID         string        `json:"questionId"`
	OracleQuestionID   string        `json:"oracleQuestionId"`
	YesTokenID         string        `json:"yesTokenId"`
	NoTokenID          string        `json:"noTokenId"`
	OutcomeIndex       uint8         `json:"outcomeIndex"`
	OutcomeLabel       string        `json:"outcomeLabel"`
	Status             string        `json:"status"`
	ClosesAt           time.Time     `json:"closesAt"`
	TickSize           string        `json:"tickSize"`
	SizeStep           string        `json:"sizeStep"`
	FeeRateBps         uint16        `json:"feeRateBps"`
	FeeReceiver        string        `json:"feeReceiver"`
	SigningDomain      signingDomain `json:"signingDomain"`
	CTF                string        `json:"ctf"`
	TradeCollateral    string        `json:"tradeCollateral"`
	PositionCollateral string        `json:"positionCollateral"`
	NegRiskAdapter     string        `json:"negRiskAdapter,omitempty"`
	NegRiskOperator    string        `json:"negRiskOperator,omitempty"`
	UmaCtfAdapter      string        `json:"umaCtfAdapter"`
	Resolution         resolution    `json:"resolution"`
}

type event struct {
	EventID             string     `json:"eventId"`
	Kind                string     `json:"kind"`
	Title               string     `json:"title"`
	Rules               string     `json:"rules"`
	RulesHash           string     `json:"rulesHash"`
	ResolutionSource    string     `json:"resolutionSource"`
	Status              string     `json:"status"`
	ClosesAt            time.Time  `json:"closesAt"`
	Markets             []market   `json:"markets"`
	AdapterMarketID     string     `json:"adapterMarketId,omitempty"`
	TotalOutcomes       uint8      `json:"totalOutcomes,omitempty"`
	ReportedOutcomes    *int       `json:"reportedOutcomes,omitempty"`
	ReportedWinners     *int       `json:"reportedWinners,omitempty"`
	FinalizableAt       *time.Time `json:"finalizableAt,omitempty"`
	WinningOutcomeIndex *uint8     `json:"winningOutcomeIndex,omitempty"`
}

type resolution struct {
	Phase           string     `json:"phase"`
	ProposedOutcome string     `json:"proposedOutcome,omitempty"`
	WinningOutcome  string     `json:"winningOutcome,omitempty"`
	LivenessEndsAt  *time.Time `json:"livenessEndsAt,omitempty"`
	YesPayout       string     `json:"yesPayout,omitempty"`
	NoPayout        string     `json:"noPayout,omitempty"`
	Denominator     string     `json:"denominator,omitempty"`
	Paused          bool       `json:"paused,omitempty"`
}

type level struct {
	Tick   uint8  `json:"tick"`
	Shares string `json:"shares"`
}

type book struct {
	ConditionID string  `json:"conditionId"`
	BookSeq     string  `json:"bookSeq"`
	Bids        []level `json:"bids"`
	Asks        []level `json:"asks"`
}

type orderState struct {
	OrderHash            string        `json:"orderHash"`
	MarketID             string        `json:"marketId"`
	OutcomeLabel         string        `json:"outcomeLabel"`
	Side                 protocol.Side `json:"side"`
	TimeInForce          string        `json:"timeInForce"`
	YesPriceTick         uint8         `json:"yesPriceTick"`
	TotalShares          string        `json:"totalShares"`
	UnmatchedShares      string        `json:"unmatchedShares"`
	PendingShares        string        `json:"pendingShares"`
	ConfirmedShares      string        `json:"confirmedShares"`
	ClosedUnfilledShares string        `json:"closedUnfilledShares"`
	ReservedFeeAmount    string        `json:"reservedFeeAmount"`
	OpenState            string        `json:"openState"`
	Canceled             bool          `json:"canceled"`
	CreatedAt            time.Time     `json:"createdAt"`
	Revision             string        `json:"revision"`
}

type orderResult struct {
	OrderHash     string     `json:"orderHash"`
	Status        orderState `json:"status"`
	MatchedShares string     `json:"matchedShares"`
	QueuedShares  string     `json:"queuedShares"`
}

type fillState struct {
	FillID       string                    `json:"fillId"`
	OrderHash    string                    `json:"orderHash"`
	MarketID     string                    `json:"marketId"`
	OutcomeLabel string                    `json:"outcomeLabel"`
	Side         protocol.Side             `json:"side"`
	Role         string                    `json:"role"`
	MatchKind    string                    `json:"matchKind"`
	Shares       string                    `json:"shares"`
	YesPriceTick uint8                     `json:"yesPriceTick"`
	FeeAmount    string                    `json:"feeAmount"`
	Status       protocol.SettlementStatus `json:"status"`
	TxHash       string                    `json:"txHash,omitempty"`
	Revision     string                    `json:"revision"`
	CreatedAt    time.Time                 `json:"createdAt"`
}
