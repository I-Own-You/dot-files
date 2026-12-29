package api

import (
	"log"
	"net/http"
)

func MainPage(w http.ResponseWriter, r *http.Request) {
	// the page is static, no template needed. (if it ever needs data, use html/template)
	http.ServeFile(w, r, "./static/html/index.html")
}

func HandleWS(w http.ResponseWriter, r *http.Request) {
	c, err := connect(w, r)
	if err != nil {
		log.Printf("websocket upgrade: %v", err)
		return
	}

	register(c)
	defer unregister(c)

	go c.pingLoop()
	c.readLoop()
}
