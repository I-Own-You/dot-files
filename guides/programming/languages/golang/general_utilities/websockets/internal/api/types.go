package api

import (
	"sync"

	"github.com/gorilla/websocket"
)

type client struct {
	conn   *websocket.Conn
	userID string
	mutex  sync.Mutex // guards writes
	done   chan struct{}
}

type UserPayload struct {
	UserId string `json:"userId"` // the RECIPIENT
	Data   string `json:"data"`
}
