package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func connect(w http.ResponseWriter, r *http.Request) (*client, error) {
	user := r.URL.Query().Get("user")
	if user == "" {
		http.Error(w, "missing user", http.StatusBadRequest)
		return nil, errMissingUser
	}

	// Upgrade writes the HTTP error response itself
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}

	return &client{conn: conn, userID: user, done: make(chan struct{})}, nil
}

func register(c *client) {
	connsMutex.Lock()
	defer connsMutex.Unlock()

	// same user connected twice: the new one wins
	if old, ok := conns[c.userID]; ok {
		_ = old.conn.Close()
	}
	conns[c.userID] = c
	log.Printf("connected %q, total: %d", c.userID, len(conns))
}

func unregister(c *client) {
	connsMutex.Lock()
	// delete only OUR entry, a newer connection may have replaced it
	if conns[c.userID] == c {
		delete(conns, c.userID)
	}
	connsMutex.Unlock()

	close(c.done) // stops pingLoop
	_ = c.conn.Close()
}

// write is the only way to send data messages: gorilla allows one concurrent writer,
// and defer guarantees the lock is released on every path
func (c *client) write(msgType int, data []byte) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return c.conn.WriteMessage(msgType, data)
}

// browsers answer ping frames with a pong automatically (no JS needed),
// so this detects dead connections while idle users stay connected
func (c *client) pingLoop() {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			// WriteControl is safe to call concurrently with other writes
			err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout))
			if err != nil {
				_ = c.conn.Close() // makes ReadMessage fail, which cleans up
				return
			}
		}
	}
}

// readLoop is the only reader of the connection
func (c *client) readLoop() {
	c.conn.SetReadLimit(maxMessageSize)

	extend := func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	}
	if err := extend(""); err != nil {
		return
	}
	c.conn.SetPongHandler(extend)

	for {
		msgType, data, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("read from %q: %v", c.userID, err)
			return
		}
		if err := extend(""); err != nil {
			return
		}

		var recv UserPayload
		if err := json.Unmarshal(data, &recv); err != nil {
			log.Printf("bad payload from %q: %v", c.userID, err)
			continue
		}
		if !isDataValid(recv.Data) {
			continue
		}

		connsMutex.RLock()
		recipient, ok := conns[recv.UserId]
		connsMutex.RUnlock()

		if !ok {
			continue
		}
		// a failed recipient must not kill the senders connection
		if err := recipient.write(msgType, []byte(recv.Data)); err != nil {
			log.Printf("write to %q: %v", recipient.userID, err)
			_ = recipient.conn.Close()
		}
	}
}
