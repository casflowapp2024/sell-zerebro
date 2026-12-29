package websocket

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	"github.com/gorilla/websocket"
)

// Hub manages per-organization WebSocket rooms and implements port.RealtimeBroadcaster.
type Hub struct {
	mu    sync.RWMutex
	rooms map[int64]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[int64]map[*Client]struct{}),
	}
}

func (h *Hub) Register(orgID int64, conn *websocket.Conn) *Client {
	c := &Client{
		hub:   h,
		orgID: orgID,
		conn:  conn,
		send:  make(chan []byte, enums.WSSendBufferSize),
	}
	h.mu.Lock()
	if h.rooms[orgID] == nil {
		h.rooms[orgID] = make(map[*Client]struct{})
	}
	h.rooms[orgID][c] = struct{}{}
	h.mu.Unlock()

	go c.writePump()
	go c.readPump()
	return c
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	if clients, ok := h.rooms[c.orgID]; ok {
		if _, exists := clients[c]; exists {
			delete(clients, c)
			close(c.send)
		}
		if len(clients) == 0 {
			delete(h.rooms, c.orgID)
		}
	}
	h.mu.Unlock()
}

// Publish serializes and broadcasts a realtime event to all connected clients of an org.
func (h *Hub) Publish(orgID int64, event domain.RealtimeEvent) {
	raw, err := json.Marshal(event)
	if err != nil {
		slog.Warn("ws hub marshal failed", "org_id", orgID, "error", err)
		return
	}

	h.mu.RLock()
	clients := h.rooms[orgID]
	targets := make([]*Client, 0, len(clients))
	for c := range clients {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- raw:
		default:
			// Slow consumer; drop and let it reconnect cleanly.
			go h.unregister(c)
		}
	}
}

type Client struct {
	hub   *Hub
	orgID int64
	conn  *websocket.Conn
	send  chan []byte
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(enums.WSMaxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(enums.WSPongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(enums.WSPongWait))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(enums.WSPingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(enums.WSWriteWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(msg)
			// Coalesce queued messages separated by newline.
			for i := 0; i < len(c.send); i++ {
				_, _ = w.Write([]byte{'\n'})
				_, _ = w.Write(<-c.send)
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(enums.WSWriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
