package transfer

import (
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHeartbeat(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	id, err := a.Connect(addr(b), "")
	must(t, err)
	c, _, err := websocket.DefaultDialer.Dial("ws://"+addr(b)+endpoint, nil)
	must(t, err)
	defer c.Close()
	var challenge, ack hello
	must(t, c.ReadJSON(&challenge))
	must(t, c.WriteJSON(hello{Version: proto, ID: token(), Name: "无响应测试", Port: 9001, Proof: proof("", challenge.Nonce)}))
	must(t, c.ReadJSON(&ack))
	wait(t, func() bool { return b.View().Online == 2 })
	// The idle healthy connection responds to pings. Stop reading on c
	// to simulate a second peer that no longer responds.
	start := time.Now()
	wait(t, func() bool { return b.View().Online == 1 })
	if d := time.Since(start); d < 8*time.Second || d > 13*time.Second {
		t.Fatalf("heartbeat timeout %v", d)
	}
	must(t, a.Text(id, "在线"))
	if b.View().Text != "在线" {
		t.Fatal("healthy peer disconnected")
	}
}
