package api

import (
	"errors"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	// CheckOrigin is left nil on purpose: the safe default only accepts same origin requests.
	// returning true for everything lets ANY website open a socket with your users cookies.
	upgrader = websocket.Upgrader{}

	// NOTE: ?user= is trusted blindly, a real app takes the user from an authenticated session
	conns      = make(map[string]*client)
	connsMutex sync.RWMutex

	errMissingUser = errors.New("missing user")
)
