package api

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/jackc/pgx/v5"

	"predictmarket/internal/bindings"
	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

const (
	binaryKind      = "BINARY"
	negRiskKind     = "NEGRISK"
	exchangeName    = "PredictMarket CTF Exchange"
	exchangeVersion = "2"
)

var (
	chainNotReady = problem(http.StatusServiceUnavailable, "CHAIN_NOT_READY", "Confirmed chain state is not available")
	marketMissing = problem(http.StatusNotFound, "MARKET_NOT_FOUND", "Market was not found")
)

type chainContracts struct {
	exchanges      map[string]*bindings.DemoExchange
	profiles       map[string]chaincfg.Profile
	ctf            map[string]*bindings.ConditionalTokensCaller
	adapter        map[string]*bindings.MarketUmaCtfAdapterCaller
	collateral     *bindings.MockUSDCaller
	binary         *bindings.BinaryMarketRegistryCaller
	negRisk        *bindings.FixedEventRegistryCaller
	operator       *bindings.NegRiskEventOperatorCaller
	factory        *bindings.SmartAccountFactoryCaller
	oracle         *bindings.OptimisticOracleV2Caller
	marketTopic    common.Hash
	fillTopic      common.Hash
	finalizedTopic common.Hash
}

func loadContracts(client *ethclient.Client, manifest *chaincfg.Manifest) (chainContracts, error) {
	c := chainContracts{
		exchanges: make(map[string]*bindings.DemoExchange),
		profiles:  make(map[string]chaincfg.Profile),
		ctf:       make(map[string]*bindings.ConditionalTokensCaller),
		adapter:   make(map[string]*bindings.MarketUmaCtfAdapterCaller),
	}
	for kind, key := range map[string]string{binaryKind: "BINARY", negRiskKind: "NEG_RISK"} {
		p := manifest.Profiles[key]
		for _, addr := range []string{p.Exchange, p.CTF, p.Registry, p.UmaCtfAdapter, p.TradeCollateral, p.PositionCollateral} {
			if !validAddress(addr) {
				return c, fmt.Errorf("manifest has invalid %s profile addresses", key)
			}
		}
		for _, field := range []*string{&p.Exchange, &p.CTF, &p.Registry, &p.UmaCtfAdapter, &p.TradeCollateral, &p.PositionCollateral, &p.NegRiskAdapter, &p.NegRiskOperator} {
			*field = strings.ToLower(*field)
		}
		var err error
		c.profiles[kind] = p
		if c.exchanges[kind], err = bindings.NewDemoExchange(common.HexToAddress(p.Exchange), client); err != nil {
			return c, err
		}
		if c.ctf[kind], err = bindings.NewConditionalTokensCaller(common.HexToAddress(p.CTF), client); err != nil {
			return c, err
		}
		if c.adapter[kind], err = bindings.NewMarketUmaCtfAdapterCaller(common.HexToAddress(p.UmaCtfAdapter), client); err != nil {
			return c, err
		}
	}
	bin, neg := c.profiles[binaryKind], c.profiles[negRiskKind]
	if bin.TradeCollateral != neg.TradeCollateral || !validAddress(neg.NegRiskAdapter) || !validAddress(neg.NegRiskOperator) ||
		!validAddress(manifest.SmartAccountFactory) || !validAddress(manifest.Uma.OptimisticOracle) {
		return c, errors.New("manifest must describe both profiles with a shared trade collateral, factory and oracle")
	}
	var err error
	if c.binary, err = bindings.NewBinaryMarketRegistryCaller(common.HexToAddress(bin.Registry), client); err != nil {
		return c, err
	}
	if c.negRisk, err = bindings.NewFixedEventRegistryCaller(common.HexToAddress(neg.Registry), client); err != nil {
		return c, err
	}
	if c.operator, err = bindings.NewNegRiskEventOperatorCaller(common.HexToAddress(neg.NegRiskOperator), client); err != nil {
		return c, err
	}
	if c.collateral, err = bindings.NewMockUSDCaller(common.HexToAddress(bin.TradeCollateral), client); err != nil {
		return c, err
	}
	if c.factory, err = bindings.NewSmartAccountFactoryCaller(common.HexToAddress(manifest.SmartAccountFactory), client); err != nil {
		return c, err
	}
	if c.oracle, err = bindings.NewOptimisticOracleV2Caller(common.HexToAddress(manifest.Uma.OptimisticOracle), client); err != nil {
		return c, err
	}
	exchangeABI, err := bindings.DemoExchangeMetaData.GetAbi()
	if err != nil {
		return c, err
	}
	operatorABI, err := bindings.NegRiskEventOperatorMetaData.GetAbi()
	if err != nil {
		return c, err
	}
	c.marketTopic = exchangeABI.Events["MarketRegistered"].ID
	c.fillTopic = exchangeABI.Events["OrderFill"].ID
	c.finalizedTopic = operatorABI.Events["EventFinalized"].ID
	return c, nil
}

type anchor struct {
	number int64
	hash   common.Hash
}

func (a anchor) opts(ctx context.Context) *bind.CallOpts {
	return &bind.CallOpts{Context: ctx, BlockHash: a.hash}
}

func (s *Server) confirmed(ctx context.Context, q store.Querier) (anchor, error) {
	var a anchor
	var hash string
	err := q.QueryRow(ctx, `SELECT number, hash FROM chain_blocks WHERE chain_id = $1 AND canonical
		AND number >= $3 AND number = (SELECT max(number) - $2::bigint FROM chain_blocks WHERE chain_id = $1 AND canonical)`,
		s.manifest.ChainID, s.config.ConfirmationDepth, s.manifest.DeployedAtBlock).Scan(&a.number, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, chainNotReady
	}
	a.hash = common.HexToHash(hash)
	return a, err
}

func (s *Server) checkAnchor(ctx context.Context, a anchor) error {
	_, err := s.viewTime(ctx, a)
	return err
}

func (s *Server) viewTime(ctx context.Context, a anchor) (time.Time, error) {
	header, err := s.chain.HeaderByNumber(ctx, big.NewInt(a.number))
	if err != nil || header.Hash() != a.hash {
		return time.Time{}, chainNotReady
	}
	return time.Unix(max(time.Now().Unix(), int64(header.Time)), 0).UTC(), nil
}

// marketRows only uses registrations on the indexed canonical chain through
// the confirmation anchor. No API route can create or change a market.
func (s *Server) marketRows(ctx context.Context, q store.Querier, a anchor, condition string) ([]market, error) {
	bin, neg := s.chainAPI.profiles[binaryKind], s.chainAPI.profiles[negRiskKind]
	rows, err := q.Query(ctx, `SELECT l.address, l.topic1, l.topic2, l.data
		FROM chain_logs l JOIN chain_blocks b ON b.chain_id = l.chain_id AND b.number = l.block_number AND b.hash = l.block_hash
		WHERE l.chain_id = $1 AND l.block_number <= $2 AND b.canonical
		AND l.address IN ($3,$4) AND l.topic0 = $5 AND ($6 = '' OR l.topic1 = $6)
		ORDER BY l.block_number, l.log_index`,
		s.manifest.ChainID, a.number, bin.Exchange, neg.Exchange, s.chainAPI.marketTopic.Hex(), condition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []market
	for rows.Next() {
		var address, conditionID, questionID, data string
		if err := rows.Scan(&address, &conditionID, &questionID, &data); err != nil {
			return nil, err
		}
		kind, p := binaryKind, bin
		if address == neg.Exchange {
			kind, p = negRiskKind, neg
		}
		raw, err := hexutil.Decode(data)
		if err != nil {
			return nil, err
		}
		reg, err := s.chainAPI.exchanges[kind].ParseMarketRegistered(types.Log{Data: raw,
			Topics: []common.Hash{s.chainAPI.marketTopic, common.HexToHash(conditionID), common.HexToHash(questionID)}})
		if err != nil {
			return nil, fmt.Errorf("decode market registration: %w", err)
		}
		if reg.CloseTime > math.MaxInt64 {
			return nil, errors.New("market close time exceeds the supported range")
		}
		result = append(result, market{
			MarketID: "m-" + conditionID[2:], ConditionID: conditionID, QuestionID: questionID,
			YesTokenID: reg.YesTokenId.String(), NoTokenID: reg.NoTokenId.String(),
			Kind: kind, ClosesAt: time.Unix(int64(reg.CloseTime), 0).UTC(), TickSize: "0.01", SizeStep: "0.01",
			FeeRateBps: reg.FeeRateBps, FeeReceiver: strings.ToLower(reg.FeeReceiver.Hex()),
			SigningDomain: signingDomain{exchangeName, exchangeVersion, s.manifest.ChainID, p.Exchange},
			CTF:           p.CTF, TradeCollateral: p.TradeCollateral, PositionCollateral: p.PositionCollateral,
			NegRiskAdapter: p.NegRiskAdapter, NegRiskOperator: p.NegRiskOperator, UmaCtfAdapter: p.UmaCtfAdapter,
		})
	}
	return result, rows.Err()
}

func (s *Server) marketByCondition(ctx context.Context, q store.Querier, a anchor, condition string) (market, error) {
	rows, err := s.marketRows(ctx, q, a, condition)
	if err != nil {
		return market{}, err
	}
	if len(rows) == 0 {
		return market{}, marketMissing
	}
	if len(rows) != 1 {
		return market{}, fmt.Errorf("condition %s registered more than once", condition)
	}
	return rows[0], nil
}

func conditionForMarket(id string) (string, bool) {
	if !strings.HasPrefix(id, "m-") || !validHash("0x"+id[2:]) {
		return "", false
	}
	return "0x" + strings.ToLower(id[2:]), true
}

func (s *Server) describeMarket(ctx context.Context, a anchor, m market, now time.Time) (market, event, error) {
	opts := a.opts(ctx)
	qid := common.HexToHash(m.QuestionID)
	e := event{Kind: m.Kind, ClosesAt: m.ClosesAt, Markets: []market{}}
	questionID := qid
	if m.Kind == binaryKind {
		meta, err := s.chainAPI.binary.GetMarket(opts, qid)
		if err != nil {
			return m, e, err
		}
		e.EventID = "e-b-" + common.Hash(meta.MarketKey).Hex()[2:]
		e.RulesHash = common.Hash(meta.RulesHash).Hex()
	} else {
		option, err := s.chainAPI.negRisk.GetOptionByQuestion(opts, qid)
		if err != nil {
			return m, e, err
		}
		meta, err := s.chainAPI.negRisk.GetEvent(opts, option.MarketId)
		if err != nil {
			return m, e, err
		}
		questionID = option.RequestId
		m.OutcomeIndex = option.OptionIndex
		e.EventID = "e-n-" + common.Hash(meta.EventKey).Hex()[2:]
		e.AdapterMarketID = common.Hash(option.MarketId).Hex()
		e.RulesHash = common.Hash(meta.RulesHash).Hex()
		e.TotalOutcomes = meta.OptionCount
	}
	question, err := s.chainAPI.adapter[m.Kind].GetQuestion(opts, questionID)
	if err != nil {
		return m, e, err
	}
	m.EventID = e.EventID
	m.OracleQuestionID = common.Hash(questionID).Hex()
	e.Title, e.ResolutionSource, e.Rules = ancillaryMetadata(string(question.AncillaryData))
	if e.Title == "" {
		e.Title = m.QuestionID
	}
	m.OutcomeLabel = e.Title
	if m.Kind == binaryKind {
		m.OutcomeLabel = "Yes / No"
	}
	m.Resolution, err = s.resolutionAt(opts, m, question, now)
	if err != nil {
		return m, e, err
	}
	switch m.Resolution.Phase {
	case "TRADING":
		m.Status = "OPEN"
	case "RESOLVED":
		m.Status = "RESOLVED"
	default:
		m.Status = "CLOSED"
	}
	e.Status = m.Status
	return m, e, nil
}

func ancillaryMetadata(text string) (title, source, rules string) {
	title, rules, _ = strings.Cut(strings.TrimPrefix(text, "q: title: "), ", description: ")
	rules, _, _ = strings.Cut(rules, ",initializer:")
	if _, tail, ok := strings.Cut(rules, ". Resolution source: "); ok {
		source, _, _ = strings.Cut(tail, ". Result evaluation time:")
	}
	return title, source, rules
}

func (s *Server) resolutionAt(opts *bind.CallOpts, m market, question bindings.UmaQuestionData, now time.Time) (resolution, error) {
	condition := common.HexToHash(m.ConditionID)
	ctf := s.chainAPI.ctf[m.Kind]
	denominator, err := ctf.PayoutDenominator(opts, condition)
	if err != nil {
		return resolution{}, err
	}
	if denominator.Sign() != 0 {
		yes, err := ctf.PayoutNumerators(opts, condition, big.NewInt(0))
		if err != nil {
			return resolution{}, err
		}
		no, err := ctf.PayoutNumerators(opts, condition, big.NewInt(1))
		if err != nil {
			return resolution{}, err
		}
		r := resolution{Phase: "RESOLVED", YesPayout: yes.String(), NoPayout: no.String(), Denominator: denominator.String()}
		switch {
		case no.Sign() == 0:
			r.WinningOutcome = "YES"
		case yes.Sign() == 0:
			r.WinningOutcome = "NO"
		}
		return r, nil
	}
	if now.Before(m.ClosesAt) {
		return resolution{Phase: "TRADING"}, nil
	}
	if question.Resolved {
		return resolution{Phase: "AWAITING_FINALIZATION"}, nil
	}
	var identifier [32]byte
	copy(identifier[:], "YES_OR_NO_QUERY")
	request, err := s.chainAPI.oracle.GetRequest(opts, common.HexToAddress(s.chainAPI.profiles[m.Kind].UmaCtfAdapter),
		identifier, question.RequestTimestamp, question.AncillaryData)
	if err != nil {
		return resolution{}, err
	}
	r := resolution{Phase: "AWAITING_PROPOSAL", Paused: question.Paused}
	switch {
	case request.Disputer != (common.Address{}):
		r.Phase = "DISPUTED"
	case request.Proposer != (common.Address{}):
		r.Phase = "PROPOSED"
		if request.ExpirationTime.IsInt64() {
			expiry := time.Unix(request.ExpirationTime.Int64(), 0).UTC()
			r.LivenessEndsAt = &expiry
		}
	}
	if r.Phase == "PROPOSED" || r.Phase == "DISPUTED" {
		if request.ProposedPrice.Sign() == 0 {
			r.ProposedOutcome = "NO"
		} else if request.ProposedPrice.Cmp(big.NewInt(1e18)) == 0 {
			r.ProposedOutcome = "YES"
		} else if request.ProposedPrice.Cmp(big.NewInt(5e17)) == 0 {
			r.ProposedOutcome = "UNKNOWN"
		}
	}
	return r, nil
}

func (s *Server) describeEvents(ctx context.Context, tx pgx.Tx, a anchor, items []market, kind string) ([]event, error) {
	index := make(map[string]int)
	result := []event{}
	now, err := s.viewTime(ctx, a)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if kind != "" && item.Kind != kind {
			continue
		}
		m, e, err := s.describeMarket(ctx, a, item, now)
		if err != nil {
			return nil, err
		}
		idx, exists := index[e.EventID]
		if !exists {
			idx = len(result)
			index[e.EventID] = idx
			result = append(result, e)
		}
		result[idx].Markets = append(result[idx].Markets, m)
	}
	for i := range result {
		e := &result[i]
		if e.Kind != negRiskKind {
			continue
		}
		sort.Slice(e.Markets, func(i, j int) bool { return e.Markets[i].OutcomeIndex < e.Markets[j].OutcomeIndex })
		// The registry commits option titles and an event key, not a separate
		// human-readable title for the parent event.
		e.Title = "Fixed event: " + e.Markets[0].OutcomeLabel
		ids, err := s.chainAPI.negRisk.GetQuestionIds(a.opts(ctx), common.HexToHash(e.AdapterMarketID))
		if err != nil {
			return nil, err
		}
		count := 0
		var latest int64
		for _, id := range ids {
			at, err := s.chainAPI.operator.ReportedAt(a.opts(ctx), id)
			if err != nil {
				return nil, err
			}
			if at.Sign() > 0 {
				count++
				latest = max(latest, at.Int64())
			}
		}
		e.ReportedOutcomes = &count
		var winner string
		err = tx.QueryRow(ctx, `SELECT l.topic2
			FROM chain_logs l JOIN chain_blocks b ON b.chain_id=l.chain_id AND b.number=l.block_number AND b.hash=l.block_hash
			WHERE l.chain_id=$1 AND l.block_number<=$2 AND b.canonical AND l.address=$3 AND l.topic0=$4 AND l.topic1=$5`,
			s.manifest.ChainID, a.number, s.chainAPI.profiles[negRiskKind].NegRiskOperator, s.chainAPI.finalizedTopic.Hex(), e.AdapterMarketID).Scan(&winner)
		if err == nil {
			v := uint8(common.HexToHash(winner)[31])
			e.WinningOutcomeIndex = &v
			e.Status = "RESOLVED"
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if e.Status != "RESOLVED" && count > 0 && count == int(e.TotalOutcomes) {
			opts := a.opts(ctx)
			winners := 0
			for _, id := range ids {
				yes, err := s.chainAPI.operator.Results(opts, id)
				if err != nil {
					return nil, err
				}
				if yes {
					winners++
				}
			}
			e.ReportedWinners = &winners
			state, err := s.chainAPI.operator.Events(opts, common.HexToHash(e.AdapterMarketID))
			if err != nil {
				return nil, err
			}
			if winners == 1 && state.EmergencyReadyAt.Sign() == 0 {
				delay, err := s.chainAPI.operator.DELAYPERIOD(opts)
				if err != nil {
					return nil, err
				}
				at := time.Unix(latest+delay.Int64(), 0).UTC()
				e.FinalizableAt = &at
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].EventID < result[j].EventID })
	return result, nil
}

func (s *Server) events(r *http.Request, kind string) ([]event, error) {
	ctx := r.Context()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	a, err := s.confirmed(ctx, tx)
	if err != nil {
		return nil, err
	}
	items, err := s.marketRows(ctx, tx, a, "")
	if err != nil {
		return nil, err
	}
	events, err := s.describeEvents(ctx, tx, a, items, kind)
	if err != nil {
		return nil, err
	}
	return events, s.checkAnchor(ctx, a)
}

func (s *Server) listEvents(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	kind, filter, cursor := query.Get("kind"), query.Get("status"), query.Get("cursor")
	if kind == "NEG_RISK" {
		kind = negRiskKind
	}
	if kind != "" && kind != binaryKind && kind != negRiskKind {
		return badInput("Unknown event kind")
	}
	if filter != "" && filter != "OPEN" && filter != "CLOSED" && filter != "RESOLVED" {
		return badInput("Unknown event status")
	}
	limit, err := pageLimit(query.Get("limit"))
	if err != nil {
		return err
	}
	events, err := s.events(r, kind)
	if err != nil {
		return err
	}
	page := struct {
		Events     []event `json:"events"`
		NextCursor string  `json:"nextCursor,omitempty"`
	}{Events: []event{}}
	for _, e := range events {
		if e.EventID <= cursor || (filter != "" && e.Status != filter) {
			continue
		}
		if len(page.Events) == limit {
			page.NextCursor = page.Events[limit-1].EventID
			break
		}
		page.Events = append(page.Events, e)
	}
	respond(w, http.StatusOK, page)
	return nil
}

func (s *Server) getEvent(w http.ResponseWriter, r *http.Request) error {
	events, err := s.events(r, "")
	if err != nil {
		return err
	}
	for _, e := range events {
		if e.EventID == r.PathValue("eventId") {
			respond(w, http.StatusOK, e)
			return nil
		}
	}
	return problem(http.StatusNotFound, "EVENT_NOT_FOUND", "Event was not found")
}

func (s *Server) getMarket(w http.ResponseWriter, r *http.Request) error {
	condition, ok := conditionForMarket(r.PathValue("marketId"))
	if !ok {
		return marketMissing
	}
	ctx := r.Context()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	a, err := s.confirmed(ctx, tx)
	if err != nil {
		return err
	}
	item, err := s.marketByCondition(ctx, tx, a, condition)
	if err != nil {
		return err
	}
	now, err := s.viewTime(ctx, a)
	if err != nil {
		return err
	}
	m, _, err := s.describeMarket(ctx, a, item, now)
	if err != nil {
		return err
	}
	if err := s.checkAnchor(ctx, a); err != nil {
		return err
	}
	respond(w, http.StatusOK, m)
	return nil
}

func readBook(ctx context.Context, q store.Querier, condition string) (book, error) {
	var b book
	err := q.QueryRow(ctx, `SELECT snapshot FROM api_books WHERE condition_id=$1`, condition).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return book{ConditionID: condition, BookSeq: "0", Bids: []level{}, Asks: []level{}}, nil
	}
	return b, err
}

func (s *Server) getBook(w http.ResponseWriter, r *http.Request) error {
	condition := strings.ToLower(r.PathValue("conditionId"))
	if !validHash(condition) {
		return marketMissing
	}
	ctx := r.Context()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	a, err := s.confirmed(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := s.marketByCondition(ctx, tx, a, condition); err != nil {
		return err
	}
	b, err := readBook(ctx, tx, condition)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, b)
	return nil
}
