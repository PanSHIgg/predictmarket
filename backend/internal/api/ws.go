package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"predictmarket/internal/protocol"
)

const (
	maxConnections = 256
	maxBookTopics  = 64
	wsWriteTimeout = 5 * time.Second
)

type streamFrame struct {
	Topic        string               `json:"topic,omitempty"`
	Kind         string               `json:"kind"`
	Subscription string               `json:"subscription,omitempty"`
	ConditionID  string               `json:"conditionId,omitempty"`
	BookSeq      string               `json:"bookSeq,omitempty"`
	Changes      []protocol.BookLevel `json:"changes,omitempty"`
	Code         string               `json:"code,omitempty"`
	Revision     string               `json:"revision,omitempty"`
	Order        *orderState          `json:"order,omitempty"`
	Fill         *fillState           `json:"fill,omitempty"`
	owner        string
}

type subscriber struct {
	ready chan streamFrame
	done  chan struct{}
	books map[string]bool
	owner string
}

type hub struct {
	mu      sync.Mutex
	clients map[*subscriber]bool
	closed  bool
}

func newHub() *hub { return &hub{clients: make(map[*subscriber]bool)} }

func (h *hub) add() *subscriber {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.clients) >= maxConnections {
		return nil
	}
	c := &subscriber{ready: make(chan streamFrame, 128), done: make(chan struct{}), books: make(map[string]bool)}
	h.clients[c] = true
	return c
}

func (h *hub) remove(c *subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.drop(c)
}

func (h *hub) drop(c *subscriber) {
	if h.clients[c] {
		delete(h.clients, c)
		close(c.done)
	}
}

func (h *hub) disconnectAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		h.drop(c)
	}
}

func (h *hub) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for c := range h.clients {
		h.drop(c)
	}
}

func (h *hub) send(c *subscriber, frame streamFrame) {
	select {
	case c.ready <- frame:
	default:
		// A slow reader must take fresh REST snapshots, not miss a frame in
		// an apparently healthy connection.
		h.drop(c)
	}
}

func (h *hub) publish(frames []streamFrame) {
	if len(frames) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, f := range frames {
		for c := range h.clients {
			if (f.Topic == "book" && c.books[f.ConditionID]) ||
				(f.Topic == "user" && c.owner != "" && c.owner == f.owner) {
				h.send(c, f)
			}
		}
	}
}

func (h *hub) reject(c *subscriber, code string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c] {
		h.send(c, streamFrame{Kind: "error", Code: code})
	}
}

func (h *hub) change(c *subscriber, op, topic, condition, owner string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.clients[c] {
		return
	}
	kind := "subscribed"
	if op == "unsubscribe" {
		kind = "unsubscribed"
		if topic == "book" {
			delete(c.books, condition)
		} else {
			c.owner = ""
		}
	} else if topic == "book" {
		if len(c.books) >= maxBookTopics && !c.books[condition] {
			h.send(c, streamFrame{Kind: "error", Code: "SUBSCRIPTION_LIMIT"})
			return
		}
		c.books[condition] = true
	} else {
		c.owner = owner
	}
	h.send(c, streamFrame{Kind: kind, Subscription: topic, ConditionID: condition})
}

func (s *Server) websocket(w http.ResponseWriter, r *http.Request) error {
	if !s.allowedOrigin(r) {
		return problem(http.StatusForbidden, "BAD_ORIGIN", "WebSocket origin is not allowed")
	}
	if !websocket.IsWebSocketUpgrade(r) {
		return problem(http.StatusUpgradeRequired, "UPGRADE_REQUIRED", "Expected a WebSocket upgrade")
	}
	client := s.stream.add()
	if client == nil {
		return problem(http.StatusServiceUnavailable, "WS_UNAVAILABLE", "WebSocket server is busy or unavailable")
	}
	defer s.stream.remove(client)
	upgrader := websocket.Upgrader{CheckOrigin: s.allowedOrigin, HandshakeTimeout: wsWriteTimeout}
	conn, err := upgrader.Upgrade(w, r, w.Header())
	if err != nil {
		return nil // Upgrade has already written the response.
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go s.receiveWS(ctx, r, conn, client)
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for ctx.Err() == nil {
		select {
		case <-client.done:
			return nil
		default:
		}
		select {
		case <-ctx.Done():
			return nil
		case <-client.done:
			return nil
		case frame := <-client.ready:
			if frame.Topic == "user" {
				authCtx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
				info, err := s.session(authCtx, r)
				cancel()
				if err != nil || info.Wallet != frame.owner {
					_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "Session ended"), time.Now().Add(wsWriteTimeout))
					return nil
				}
			}
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
			if err := conn.WriteJSON(frame); err != nil {
				return nil
			}
		case <-ping.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteTimeout)); err != nil {
				return nil
			}
		}
	}
	return nil
}

func (s *Server) receiveWS(ctx context.Context, r *http.Request, conn *websocket.Conn, client *subscriber) {
	defer s.stream.remove(client)
	conn.SetReadLimit(4096)
	const pongWait = 60 * time.Second
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(pongWait)) })
	for ctx.Err() == nil {
		kind, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req struct {
			Op          string `json:"op"`
			Topic       string `json:"topic"`
			ConditionID string `json:"conditionId"`
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if kind != websocket.TextMessage || decoder.Decode(&req) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF ||
			(req.Op != "subscribe" && req.Op != "unsubscribe") {
			s.stream.reject(client, "BAD_SUBSCRIPTION")
			continue
		}
		call, cancel := context.WithTimeout(ctx, wsWriteTimeout)
		switch req.Topic {
		case "book":
			condition := strings.ToLower(req.ConditionID)
			if !validHash(condition) {
				s.stream.reject(client, "BAD_SUBSCRIPTION")
			} else if req.Op == "unsubscribe" {
				s.stream.change(client, req.Op, req.Topic, condition, "")
			} else if err := s.subscribeBook(call, condition); err != nil {
				if p, ok := err.(*apiError); ok {
					s.stream.reject(client, p.code)
				} else {
					s.stream.reject(client, "SUBSCRIPTION_UNAVAILABLE")
				}
			} else {
				s.stream.change(client, req.Op, req.Topic, condition, "")
			}
		case "user":
			if req.ConditionID != "" {
				s.stream.reject(client, "BAD_SUBSCRIPTION")
			} else if req.Op == "unsubscribe" {
				s.stream.change(client, req.Op, req.Topic, "", "")
			} else if info, err := s.session(call, r); err != nil {
				s.stream.reject(client, "UNAUTHENTICATED")
			} else {
				s.stream.change(client, req.Op, req.Topic, "", info.Wallet)
			}
		default:
			s.stream.reject(client, "BAD_SUBSCRIPTION")
		}
		cancel()
	}
}

func (s *Server) subscribeBook(ctx context.Context, condition string) error {
	tx, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	a, err := s.confirmed(ctx, tx)
	if err != nil {
		return err
	}
	_, err = s.marketByCondition(ctx, tx, a, condition)
	return err
}
