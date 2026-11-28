package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"predictmarket/internal/matcher"
	"predictmarket/internal/protocol"
)

const writerLockID int64 = 0x70726564617069

type orderWriter struct {
	s       *Server
	conn    *pgxpool.Conn
	engine  *matcher.Engine
	markets map[string]bool
	jobs    chan writerJob
	done    chan struct{}
	ready   atomic.Bool
}

type writerJob struct {
	ctx   context.Context
	apply mutation
	reply chan writerReply
}

type writerReply struct {
	value any
	err   error
}

type mutation func(context.Context, pgx.Tx, *[]streamFrame) (any, error)

func startWriter(startup, lifetime context.Context, s *Server) (*orderWriter, error) {
	conn, err := s.db.Pool.Acquire(startup)
	if err != nil {
		return nil, err
	}
	w := &orderWriter{s: s, conn: conn, jobs: make(chan writerJob, 64), done: make(chan struct{})}
	var locked bool
	if err = conn.QueryRow(startup, `SELECT pg_try_advisory_lock($1)`, writerLockID).Scan(&locked); err == nil {
		if !locked {
			err = errors.New("another API order writer holds this database")
		} else {
			err = w.replay(startup)
		}
	}
	if err != nil {
		conn.Hijack().Close(context.Background())
		return nil, fmt.Errorf("start order writer: %w", err)
	}
	go w.run(lifetime)
	return w, nil
}

func (w *orderWriter) run(ctx context.Context) {
	defer close(w.done)
	defer func() { _ = w.conn.Hijack().Close(context.Background()) }()
	defer w.ready.Store(false)
	defer w.s.stream.close()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	cleanup := time.NewTicker(15 * time.Minute)
	defer cleanup.Stop()
	for ctx.Err() == nil && !w.conn.Conn().IsClosed() {
		select {
		case <-ctx.Done():
			return
		case job := <-w.jobs:
			jobCtx, cancel := context.WithCancel(job.ctx)
			stop := context.AfterFunc(ctx, cancel)
			value, err := w.mutate(jobCtx, job.apply)
			stop()
			cancel()
			job.reply <- writerReply{value, err}
		case <-poll.C:
			jobCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			if err := w.maintain(jobCtx); err != nil && ctx.Err() == nil {
				log.Printf("API writer maintenance: %v", err)
			}
			cancel()
		case <-cleanup.C:
			jobCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			_, err := w.conn.Exec(jobCtx, `WITH expired AS (DELETE FROM api_challenges WHERE expires_at <= now())
				DELETE FROM api_sessions WHERE expires_at <= now()`)
			if err != nil && ctx.Err() == nil {
				log.Printf("API session cleanup: %v", err)
			}
			cancel()
		}
	}
}

func (w *orderWriter) submit(ctx context.Context, fn mutation) (any, error) {
	job := writerJob{ctx, fn, make(chan writerReply, 1)}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-w.done:
		return nil, writerUnavailable
	case w.jobs <- job:
	default:
		return nil, writerUnavailable
	}
	select {
	case reply := <-job.reply:
		return reply.value, reply.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-w.done:
		return nil, writerUnavailable
	}
}

func (w *orderWriter) replay(ctx context.Context) error {
	rows, err := w.conn.Query(ctx, `SELECT seq, command FROM api_commands ORDER BY seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	engine, markets := matcher.NewEngine(), make(map[string]bool)
	for rows.Next() {
		var seq uint64
		var cmd matcher.Command
		if err := rows.Scan(&seq, &cmd); err != nil {
			return err
		}
		if seq != cmd.Seq {
			return fmt.Errorf("command log sequence %d does not match payload %d", seq, cmd.Seq)
		}
		if err := registerMarket(engine, markets, cmd.ConditionID); err != nil {
			return err
		}
		if _, err := engine.Apply(cmd); err != nil {
			return fmt.Errorf("replay command %d: %w", seq, err)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	w.engine, w.markets = engine, markets
	w.ready.Store(true)
	return nil
}

func registerMarket(engine *matcher.Engine, markets map[string]bool, condition string) error {
	if markets[condition] {
		return nil
	}
	if err := engine.RegisterMarket(condition); err != nil {
		return err
	}
	markets[condition] = true
	return nil
}

func (w *orderWriter) mutate(ctx context.Context, fn mutation) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if w.engine == nil {
		if err := w.replay(ctx); err != nil {
			return nil, err
		}
	}
	prior := w.engine.LastSeq()
	tx, err := w.conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		_ = tx.Rollback(context.Background())
		if !committed && w.engine.LastSeq() != prior {
			// Apply mutates memory before commit. Never use a speculative or
			// ambiguously committed engine after any persistence failure.
			w.engine = nil
			w.ready.Store(false)
		}
	}()
	var frames []streamFrame
	result, err := fn(ctx, tx, &frames)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		if len(frames) != 0 {
			w.s.stream.disconnectAll()
		}
		return nil, err
	}
	committed = true
	w.s.stream.publish(frames)
	return result, nil
}

func (w *orderWriter) apply(
	ctx context.Context, tx pgx.Tx, frames *[]streamFrame, cmd matcher.Command, order *storedOrder, m market,
) (matcher.Output, error) {
	cmd.Seq = w.engine.LastSeq() + 1
	cmd.AtUnix = max(time.Now().Unix(), w.engine.LastAtUnix())
	if err := registerMarket(w.engine, w.markets, cmd.ConditionID); err != nil {
		return matcher.Output{}, err
	}
	output, err := w.engine.Apply(cmd)
	if err != nil {
		return output, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO api_commands (seq, command) VALUES ($1,$2)`, cmd.Seq, cmd); err != nil {
		return output, err
	}
	if order != nil && output.Rejected == "" {
		order.state.CreatedAt = time.Unix(cmd.AtUnix, 0).UTC()
		if _, err := tx.Exec(ctx, `INSERT INTO api_orders (order_hash, owner, account, market_id, condition_id,
			exchange, asset, token_id, deadline, limit_tick, created_seq, reserved, request, state)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,0,$12,$13)`,
			order.state.OrderHash, order.owner, order.request.Order.Maker, m.MarketID, m.ConditionID,
			m.SigningDomain.VerifyingContract, order.asset, order.token, order.deadline, order.limit, cmd.Seq, order.request, order.state); err != nil {
			return output, err
		}
	}
	if output.Delta != nil {
		if err := persistBook(ctx, tx, output.Delta); err != nil {
			return output, err
		}
		*frames = append(*frames, streamFrame{Topic: "book", Kind: "book.delta", ConditionID: output.Delta.ConditionID,
			BookSeq: output.Delta.BookSeq, Changes: output.Delta.Changes})
	}
	for _, update := range output.OrderUpdates {
		record, err := findOrder(ctx, tx, update.OrderHash)
		if err != nil {
			return output, err
		}
		record.state.UnmatchedShares = decimal(update.UnmatchedShares)
		record.state.PendingShares = decimal(update.PendingShares)
		record.state.ConfirmedShares = decimal(update.ConfirmedShares)
		record.state.ClosedUnfilledShares = decimal(update.ClosedUnfilledShares)
		record.state.OpenState = "OPEN"
		record.state.Canceled = update.Canceled
		if update.Closed {
			record.state.OpenState = "CLOSED"
		}
		reserved, fee := reserve(record.request.Order, record.limit, update.UnmatchedShares+update.PendingShares)
		record.state.ReservedFeeAmount = decimal(fee)
		record.state.Revision = strconv.FormatUint(cmd.Seq, 10)
		if _, err := tx.Exec(ctx, `UPDATE api_orders SET state=$2, reserved=$3 WHERE order_hash=$1`,
			update.OrderHash, record.state, reserved); err != nil {
			return output, err
		}
		*frames = append(*frames, streamFrame{Topic: "user", Kind: "order.updated", Order: &record.state,
			Revision: record.state.Revision, owner: record.owner})
	}
	for _, intent := range output.Intents {
		if err := w.persistIntent(ctx, tx, frames, intent, m, cmd); err != nil {
			return output, err
		}
	}
	return output, nil
}

func persistBook(ctx context.Context, tx pgx.Tx, delta *protocol.BookDelta) error {
	b, err := readBook(ctx, tx, delta.ConditionID)
	if err != nil {
		return err
	}
	b.BookSeq = delta.BookSeq
	b.Bids = updateLevels(b.Bids, "BID", delta.Changes)
	b.Asks = updateLevels(b.Asks, "ASK", delta.Changes)
	_, err = tx.Exec(ctx, `INSERT INTO api_books (condition_id, snapshot) VALUES ($1,$2)
		ON CONFLICT (condition_id) DO UPDATE SET snapshot=EXCLUDED.snapshot`, delta.ConditionID, b)
	return err
}

func updateLevels(levels []level, side string, changes []protocol.BookLevel) []level {
	byTick := make(map[uint8]string, len(levels))
	for _, l := range levels {
		byTick[l.Tick] = l.Shares
	}
	for _, l := range changes {
		if l.Side != side {
			continue
		}
		if l.Shares == "0" {
			delete(byTick, l.Tick)
		} else {
			byTick[l.Tick] = l.Shares
		}
	}
	result := make([]level, 0, len(byTick))
	for tick, shares := range byTick {
		result = append(result, level{tick, shares})
	}
	sort.Slice(result, func(i, j int) bool {
		if side == "BID" {
			return result[i].Tick > result[j].Tick
		}
		return result[i].Tick < result[j].Tick
	})
	return result
}
