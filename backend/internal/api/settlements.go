package api

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/jackc/pgx/v5"

	"predictmarket/internal/matcher"
	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
)

func (w *orderWriter) persistIntent(ctx context.Context, tx pgx.Tx, frames *[]streamFrame, intent *protocol.SettlementIntent, m market, cmd matcher.Command) error {
	if m.ConditionID != intent.ConditionID || m.SigningDomain.VerifyingContract == "" {
		return fmt.Errorf("intent %s has no market configuration", intent.BatchID)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO outbox (batch_id, chain_id, exchange, condition_id, intent)
		VALUES ($1,$2,$3,$4,$5)`, intent.BatchID, w.s.manifest.ChainID,
		m.SigningDomain.VerifyingContract, intent.ConditionID, intent); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO api_batches (batch_id) VALUES ($1)`, intent.BatchID); err != nil {
		return err
	}
	taker, err := findOrder(ctx, tx, intent.Taker.OrderHash)
	if err != nil {
		return err
	}
	for i, f := range intent.Fills {
		maker, err := findOrder(ctx, tx, f.Maker.OrderHash)
		if err != nil {
			return err
		}
		shares, err := strconv.ParseInt(f.Shares, 10, 64)
		if err != nil {
			return err
		}
		for _, role := range []string{"MAKER", "TAKER"} {
			order, fee := maker, "0"
			if role == "TAKER" {
				order, fee = taker, fillFee(shares, f.YesPriceTick, m.FeeRateBps)
			}
			state := fillState{
				FillID: fmt.Sprintf("%s:%02d:%s", intent.BatchID, i, role), MarketID: order.state.MarketID,
				OrderHash: order.state.OrderHash, OutcomeLabel: order.state.OutcomeLabel, Side: order.state.Side,
				Role: role, MatchKind: matchKinds[f.Kind], Shares: f.Shares, YesPriceTick: f.YesPriceTick,
				FeeAmount: fee, Status: protocol.Matched, Revision: "0", CreatedAt: time.Unix(cmd.AtUnix, 0).UTC(),
			}
			if _, err := tx.Exec(ctx, `INSERT INTO api_fills (fill_id, batch_id, order_hash, owner, fill_index, state)
				VALUES ($1,$2,$3,$4,$5,$6)`, state.FillID, intent.BatchID, state.OrderHash, order.owner, i, state); err != nil {
				return err
			}
			*frames = append(*frames, streamFrame{Topic: "user", Kind: "fill.updated", Revision: state.Revision, Fill: &state, owner: order.owner})
		}
	}
	return nil
}

var matchKinds = [...]string{"COMPLEMENTARY", "MINT", "MERGE"}

func fillFee(shares int64, yesTick uint8, rate uint16) string {
	tick := int64(yesTick)
	// The fee curve is symmetric in YES and NO.
	n := new(big.Int).Mul(big.NewInt(shares), big.NewInt(int64(rate)*tick*(100-tick)))
	return n.Quo(n, big.NewInt(100_000_000)).String()
}

type resultFact struct {
	store.SettlementResultRow
	condition, exchange string
	intent              protocol.SettlementIntent
}

func (w *orderWriter) maintain(ctx context.Context) error {
	if w.engine == nil {
		if err := w.replay(ctx); err != nil {
			return err
		}
	}
	rows, err := w.conn.Query(ctx, `SELECT DISTINCT condition_id FROM api_orders WHERE deadline<=$1
		AND state->>'openState'='OPEN' AND state->>'unmatchedShares'<>'0' ORDER BY condition_id LIMIT 32`,
		max(time.Now().Unix(), w.engine.LastAtUnix()))
	if err != nil {
		return err
	}
	expired, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, condition := range expired {
		if _, err := w.mutate(ctx, func(ctx context.Context, tx pgx.Tx, frames *[]streamFrame) (any, error) {
			_, err := w.apply(ctx, tx, frames, matcher.Command{ConditionID: condition, Kind: protocol.ExpireCommand}, nil, market{})
			return nil, err
		}); err != nil {
			return err
		}
	}

	rows, err = w.conn.Query(ctx, `SELECT o.condition_id, o.exchange, o.intent,
			r.batch_id, r.revision, r.status, COALESCE(r.tx_hash,''), COALESCE(r.block_hash,'')
		FROM api_batches b JOIN outbox o USING (batch_id)
		JOIN LATERAL (
			SELECT * FROM settlement_results r WHERE r.batch_id=b.batch_id AND r.revision>b.result_revision
			ORDER BY r.revision LIMIT 1
		) r ON true
		WHERE NOT b.terminal ORDER BY r.created_at, r.batch_id LIMIT 32`)
	if err != nil {
		return err
	}
	facts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (resultFact, error) {
		var fact resultFact
		err := row.Scan(&fact.condition, &fact.exchange, &fact.intent, &fact.BatchID,
			&fact.Revision, &fact.Status, &fact.TxHash, &fact.BlockHash)
		return fact, err
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, fact := range facts {
		if _, err := w.mutate(ctx, func(ctx context.Context, tx pgx.Tx, frames *[]streamFrame) (any, error) {
			return nil, w.applyFact(ctx, tx, frames, fact)
		}); err != nil {
			errs = append(errs, fmt.Errorf("settlement %s/%d: %w", fact.BatchID, fact.Revision, err))
			if w.engine == nil || ctx.Err() != nil {
				break
			}
		}
	}
	return errors.Join(errs...)
}

func (w *orderWriter) applyFact(ctx context.Context, tx pgx.Tx, frames *[]streamFrame, fact resultFact) error {
	status := protocol.SettlementStatus(fact.Status)
	terminal := status == protocol.Confirmed || status == protocol.Failed
	switch status {
	case protocol.Matched, protocol.Submitted, protocol.Mined, protocol.Confirmed, protocol.Failed:
	default:
		return fmt.Errorf("unknown settlement status %q", status)
	}
	var fees []string
	if terminal {
		a, err := w.s.confirmed(ctx, tx)
		if err != nil {
			return err
		}
		m, err := w.s.marketByCondition(ctx, tx, a, fact.condition)
		if err != nil && !(err == marketMissing && status == protocol.Failed) {
			return err
		}
		result := matcher.SettlementResultInput{BatchID: fact.BatchID, Status: status}
		if status == protocol.Failed {
			result.Restores, err = w.recoverFailed(ctx, tx, frames, a, m, fact)
			if err != nil {
				return err
			}
		}
		if fact.BlockHash != "" || status == protocol.Confirmed {
			if err := w.requireFinalReceipt(ctx, tx, fact); err != nil {
				return err
			}
		}
		if status == protocol.Confirmed {
			fees, err = w.confirmedFees(ctx, tx, fact, m)
			if err != nil {
				return err
			}
		}
		cmd := matcher.Command{ConditionID: fact.condition, Kind: protocol.SettlementCommand, Settlement: &result}
		out, err := w.apply(ctx, tx, frames, cmd, nil, m)
		if err != nil {
			return err
		}
		if status == protocol.Failed && out.Rejected == matcher.RejectBadRestores {
			// A re-queued share can exceed a price level's capacity or expire
			// while its funds are being checked. Release the failed shares
			// rather than leaving this batch frozen indefinitely.
			for i := range result.Restores {
				result.Restores[i].Shares = 0
			}
			out, err = w.apply(ctx, tx, frames, cmd, nil, m)
			if err != nil {
				return err
			}
		}
		if out.Rejected != "" {
			return fmt.Errorf("matcher rejected settlement: %s", out.Rejected)
		}
	}
	rows, err := tx.Query(ctx, `SELECT fill_index, owner, state FROM api_fills WHERE batch_id=$1 ORDER BY fill_index, fill_id`, fact.BatchID)
	if err != nil {
		return err
	}
	type indexedFill struct {
		index int
		owner string
		state fillState
	}
	fills, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (indexedFill, error) {
		var f indexedFill
		err := row.Scan(&f.index, &f.owner, &f.state)
		return f, err
	})
	if err != nil {
		return err
	}
	for _, f := range fills {
		state := f.state
		state.Status, state.TxHash, state.Revision = status, fact.TxHash, decimal(fact.Revision+1)
		switch {
		case status == protocol.Failed:
			state.FeeAmount = "0"
		case status == protocol.Confirmed && state.Role == "TAKER":
			state.FeeAmount = fees[f.index]
		}
		if _, err := tx.Exec(ctx, `UPDATE api_fills SET state=$2 WHERE fill_id=$1`, state.FillID, state); err != nil {
			return err
		}
		*frames = append(*frames, streamFrame{Topic: "user", Kind: "fill.updated", Revision: state.Revision, Fill: &state, owner: f.owner})
	}
	_, err = tx.Exec(ctx, `UPDATE api_batches SET result_revision=$2, terminal=$3 WHERE batch_id=$1`, fact.BatchID, fact.Revision, terminal)
	return err
}

func (w *orderWriter) requireFinalReceipt(ctx context.Context, tx pgx.Tx, fact resultFact) error {
	if err := store.LockChainWrites(ctx, tx, w.s.manifest.ChainID); err != nil {
		return err
	}
	snap, err := store.ReadReceiptSnapshot(ctx, tx, w.s.manifest.ChainID, w.s.config.ConfirmationDepth, fact.TxHash)
	if err != nil {
		return err
	}
	r := snap.Receipt
	if r == nil || !r.Canonical || r.BlockHash != fact.BlockHash || r.BlockNumber > snap.ConfirmedTip ||
		(fact.Status == store.ResultConfirmed && r.Status != int64(types.ReceiptStatusSuccessful)) ||
		(fact.Status == store.ResultFailed && r.Status != int64(types.ReceiptStatusFailed)) {
		return errors.New("terminal receipt is not confirmed on the indexed canonical chain")
	}
	return nil
}

func (w *orderWriter) confirmedFees(ctx context.Context, tx pgx.Tx, fact resultFact, m market) ([]string, error) {
	if fact.exchange != m.SigningDomain.VerifyingContract {
		return nil, errors.New("settlement exchange does not match market")
	}
	logs, err := store.CanonicalTxLogs(ctx, tx, w.s.manifest.ChainID, fact.TxHash)
	if err != nil {
		return nil, err
	}
	fees := make([]string, 0, len(fact.intent.Fills))
	topic := w.s.chainAPI.fillTopic.Hex()
	for _, entry := range logs {
		if entry.Address != fact.exchange || entry.Topics[0] == nil || *entry.Topics[0] != topic {
			continue
		}
		if len(fees) >= len(fact.intent.Fills) {
			return nil, errors.New("unexpected extra exchange fill")
		}
		chainLog := types.Log{Topics: make([]common.Hash, 4)}
		for i, t := range entry.Topics {
			if t == nil {
				return nil, errors.New("missing topic in OrderFill")
			}
			chainLog.Topics[i] = common.HexToHash(*t)
		}
		chainLog.Data, err = hexutil.Decode(entry.Data)
		if err != nil {
			return nil, err
		}
		event, err := w.s.chainAPI.exchanges[m.Kind].ParseOrderFill(chainLog)
		if err != nil {
			return nil, err
		}
		f := fact.intent.Fills[len(fees)]
		if common.Hash(event.ConditionId).Hex() != fact.condition || common.Hash(event.TakerOrderHash).Hex() != fact.intent.Taker.OrderHash ||
			common.Hash(event.MakerOrderHash).Hex() != f.Maker.OrderHash || event.Shares.String() != f.Shares ||
			event.YesPriceTick != f.YesPriceTick || event.Kind != uint8(f.Kind) {
			return nil, errors.New("confirmed OrderFill differs from committed intent")
		}
		fees = append(fees, event.FeeAmount.String())
	}
	if len(fees) != len(fact.intent.Fills) {
		return nil, errors.New("confirmed OrderFill logs are incomplete")
	}
	return fees, nil
}

func (w *orderWriter) recoverFailed(ctx context.Context, tx pgx.Tx, frames *[]streamFrame, a anchor, m market, fact resultFact) ([]matcher.Restore, error) {
	live, chainTime, err := w.s.liveAnchor(ctx)
	if err != nil {
		return nil, err
	}
	hashes := []string{fact.intent.Taker.OrderHash}
	for _, f := range fact.intent.Fills {
		hashes = append(hashes, f.Maker.OrderHash)
	}
	// The matcher requires one decision for every participant, including
	// zero shares for a canceled, expired, or unfundable order.
	restores := make([]matcher.Restore, len(hashes))
	eligible := 0
	var closeOrders []storedOrder
	for i, hash := range hashes {
		restores[i].OrderHash = hash
		o, err := findOrder(ctx, tx, hash)
		if err != nil {
			return nil, err
		}
		if o.state.Canceled || o.state.OpenState == "CLOSED" {
			continue
		}
		if m.ConditionID == "" {
			closeOrders = append(closeOrders, o)
			continue
		}
		in, err := parseSigned(&o.request, m.SigningDomain)
		if err != nil {
			return nil, err
		}
		if err := w.s.verifyOrder(ctx, tx, m, a, live, chainTime, o, in, 0); err != nil {
			var p *apiError
			if !errors.As(err, &p) || p.status >= 500 {
				return nil, err
			}
			closeOrders = append(closeOrders, o)
			continue
		}
		pending, err := strconv.ParseInt(o.state.PendingShares, 10, 64)
		if err != nil {
			return nil, err
		}
		restores[i].Shares = pending
		eligible++
	}
	if eligible == len(hashes) {
		// If every participant still validates, closing the taker prevents
		// immediate resubmission of the same otherwise unexplained failure.
		taker, err := findOrder(ctx, tx, hashes[0])
		if err != nil {
			return nil, err
		}
		restores[0].Shares = 0
		closeOrders = append(closeOrders, taker)
	}
	for _, o := range closeOrders {
		out, err := w.apply(ctx, tx, frames, matcher.Command{ConditionID: fact.condition, Kind: protocol.CancelCommand, OrderHash: o.state.OrderHash}, nil, market{})
		if err != nil {
			return nil, err
		}
		if out.Rejected != "" {
			return nil, fmt.Errorf("matcher rejected failed order closure: %s", out.Rejected)
		}
	}
	return restores, nil
}

func (s *Server) listFills(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	limit, err := pageLimit(query.Get("limit"))
	if err != nil {
		return err
	}
	rows, err := s.db.Pool.Query(ctx, `SELECT state FROM api_fills
		WHERE owner=$1 AND ($2='' OR order_hash=$2) AND fill_id>$3 ORDER BY fill_id LIMIT $4`,
		info.Wallet, query.Get("orderHash"), query.Get("cursor"), limit+1)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[fillState])
	if err != nil {
		return err
	}
	if len(list) > limit {
		list = list[:limit]
		w.Header().Set("X-Next-Cursor", list[limit-1].FillID)
	}
	if list == nil {
		list = []fillState{}
	}
	respond(w, http.StatusOK, list)
	return nil
}
