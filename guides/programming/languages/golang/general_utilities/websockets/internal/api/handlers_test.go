package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestMessageIsRouted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(HandleWS))
	defer server.Close()

	dial := func(user string) *websocket.Conn {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "?user=" + user
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}

	alice, bob := dial("alice"), dial("bob")

	// Dial can return before the server registered bob
	for range 100 {
		connsMutex.RLock()
		_, ok := conns["bob"]
		connsMutex.RUnlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := alice.WriteJSON(UserPayload{UserId: "bob", Data: "hi"}); err != nil {
		t.Fatal(err)
	}
	if err := bob.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	_, data, err := bob.ReadMessage()
	if err != nil || string(data) != "hi" {
		t.Fatalf("got %q, %v", data, err)
	}
}
