package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSEvent is the JSON envelope pushed to /ws/live subscribers.
type WSEvent struct {
	Type      string    `json:"type"`
	Payload   any       `json:"payload"`
	Timestamp time.Time `json:"timestamp"`
}

// WSHub manages concurrent WebSocket subscribers on /ws/live.
type WSHub struct {
	mu       sync.RWMutex
	clients  map[*websocket.Conn]*sync.Mutex
	upgrader websocket.Upgrader
}

// NewWSHub constructs a WebSocket hub allowing cross-origin local dev connections.
func NewWSHub() *WSHub {
	return &WSHub{
		clients: make(map[*websocket.Conn]*sync.Mutex),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     func(_ *http.Request) bool { return true },
		},
	}
}

// HandleWS upgrades an HTTP connection to WebSocket and registers it in the hub.
func (h *WSHub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	wmu := &sync.Mutex{}
	h.mu.Lock()
	h.clients[conn] = wmu
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		_ = conn.Close()
	}()

	// Emit welcome event immediately.
	welcome, _ := json.Marshal(WSEvent{
		Type:      "connected",
		Payload:   map[string]any{"service": "chronobox-live"},
		Timestamp: time.Now().UTC(),
	})
	wmu.Lock()
	_ = conn.WriteMessage(websocket.TextMessage, welcome)
	wmu.Unlock()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

// Broadcast serializes eventType and payload and writes it to every active subscriber.
func (h *WSHub) Broadcast(eventType string, payload any) {
	data, err := json.Marshal(WSEvent{
		Type:      eventType,
		Payload:   payload,
		Timestamp: time.Now().UTC(),
	})
	if err != nil {
		return
	}
	h.mu.RLock()
	targets := make([]struct {
		conn *websocket.Conn
		mu   *sync.Mutex
	}, 0, len(h.clients))
	for c, m := range h.clients {
		targets = append(targets, struct {
			conn *websocket.Conn
			mu   *sync.Mutex
		}{conn: c, mu: m})
	}
	h.mu.RUnlock()

	for _, t := range targets {
		t.mu.Lock()
		_ = t.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		err := t.conn.WriteMessage(websocket.TextMessage, data)
		t.mu.Unlock()
		if err != nil {
			h.mu.Lock()
			delete(h.clients, t.conn)
			h.mu.Unlock()
			_ = t.conn.Close()
		}
	}
}

// ClientCount returns the number of active WebSocket connections.
func (h *WSHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
