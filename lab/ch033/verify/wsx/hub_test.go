// ch033 教学片段单测：广播扇出 + 心跳超时踢除。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
package wsx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// startTestHub 起 hub+httptest 服务，返回 hub 与 ws url。
func startTestHub(t *testing.T, cfg Config) (*Hub, string) {
	t.Helper()
	hub := NewHub(cfg)
	go hub.Run()
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", hub.ServeWS)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() {
		srv.Close()
		hub.Close()
	})
	return hub, "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
}

// dialClient 用 gorilla 客户端拨入，返回连接。
func dialClient(t *testing.T, url string, opts ...func(*websocket.Conn)) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	for _, opt := range opts {
		opt(conn)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// waitFor 等条件成立或超时（轮询间隔 5ms）。
func waitFor(t *testing.T, d time.Duration, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

// TestBroadcastFanout 广播扇出：N 条连接全部收到同一广播帧。
func TestBroadcastFanout(t *testing.T) {
	const n = 5
	hub, url := startTestHub(t, DefaultConfig())

	conns := make([]*websocket.Conn, n)
	for i := range conns {
		conns[i] = dialClient(t, url)
	}
	waitFor(t, 2*time.Second, func() bool { return hub.Count() == n }, "all clients registered")

	hub.Broadcast([]byte("hello-fanout"))

	for i, conn := range conns {
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("client %d read: %v", i, err)
		}
		if string(msg) != "hello-fanout" {
			t.Fatalf("client %d got %q", i, msg)
		}
	}
}

// TestHeartbeatTimeout 心跳超时踢除：不应答 pong 的连接被踢，正常连接保留。
func TestHeartbeatTimeout(t *testing.T) {
	cfg := Config{PongWait: 400 * time.Millisecond, PingPeriod: 150 * time.Millisecond, SendBuf: 16}
	hub, url := startTestHub(t, cfg)

	// 正常客户端：须持续读帧——gorilla 在读循环内处理 ping 并回 pong（默认 handler）。
	normal := dialClient(t, url)
	normalMsgs := make(chan string, 8)
	go func() {
		for {
			normal.SetReadDeadline(time.Now().Add(5 * time.Second))
			_, msg, err := normal.ReadMessage()
			if err != nil {
				return
			}
			normalMsgs <- string(msg)
		}
	}()
	// 静默客户端：吞掉 ping 不回 pong（模拟假死连接）。
	silent := dialClient(t, url, func(c *websocket.Conn) {
		c.SetPingHandler(func(string) error { return nil })
	})
	_ = silent
	waitFor(t, 2*time.Second, func() bool { return hub.Count() == 2 }, "two clients registered")

	// PongWait=400ms 后静默端读超时被踢；给 3 个窗口余量。
	waitFor(t, 3*time.Second, func() bool { return hub.Count() == 1 }, "silent client kicked")

	// 存活面复证：正常客户端仍能收到广播。
	hub.Broadcast([]byte("still-alive"))
	select {
	case msg := <-normalMsgs:
		if msg != "still-alive" {
			t.Fatalf("normal client got %q", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("normal client received nothing after kick")
	}
}
