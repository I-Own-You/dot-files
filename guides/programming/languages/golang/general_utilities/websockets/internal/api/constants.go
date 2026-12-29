package api

import "time"

const (
	writeTimeout   = 10 * time.Second
	pongTimeout    = 60 * time.Second
	pingInterval   = pongTimeout * 9 / 10 // must be shorter than pongTimeout
	maxMessageSize = 4 << 10
)
