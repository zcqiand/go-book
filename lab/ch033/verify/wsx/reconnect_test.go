// ch033 教学片段单测：断线重连恢复（服务重启→自动重拨→广播续收）。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
package wsx

import (
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

// TestReconnectRecovery 客户端经历一次服务端掉线后自动重连并续收广播。
func TestReconnectRecovery(t *testing.T) {
	cfg := Config{PongWait: 2 * time.Second, PingPeriod: 1 * time.Second, SendBuf: 16}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := listener.Addr().String()

	newHubAndServer := func(l net.Listener) (*Hub, *http.Server) {
		hub := NewHub(cfg)
		go hub.Run()
		mux := http.NewServeMux()
		mux.HandleFunc("/ws", hub.ServeWS)
		srv := &http.Server{Handler: mux}
		go srv.Serve(l)
		return hub, srv
	}

	hub1, srv1 := newHubAndServer(listener)
	url := "ws://" + addr + "/ws"

	rc := NewReconnectClient(url)
	var got []string
	var mu sync.Mutex
	rc.OnMessage = func(p []byte) {
		mu.Lock()
		got = append(got, string(p))
		mu.Unlock()
	}
	rc.Start()
	t.Cleanup(rc.Close)

	// 阶段一：首连成功并收到广播。
	waitFor(t, 2*time.Second, rc.Connected, "first connect")
	waitFor(t, 2*time.Second, func() bool { return hub1.Count() == 1 }, "hub sees client")
	hub1.Broadcast([]byte("before-drop"))
	waitFor(t, 2*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 1 && got[0] == "before-drop"
	}, "message before drop")

	// 阶段二：掐掉服务端（hub 停机+listener 关闭），客户端感知 lost。
	hub1.Close()
	srv1.Close()

	// 阶段三：同端口起新服务，客户端按退避自动重拨接上。
	var hub2 *Hub
	var srv2 *http.Server
	deadline := time.Now().Add(5 * time.Second)
	for {
		if l, err := net.Listen("tcp", addr); err == nil {
			hub2, srv2 = newHubAndServer(l)
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("cannot re-listen on %s", addr)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Cleanup(func() { srv2.Close(); hub2.Close() })

	waitFor(t, 5*time.Second, func() bool { return hub2.Count() == 1 }, "client reconnected to new hub")

	// 阶段四：恢复面复证——新 hub 广播能续收。
	hub2.Broadcast([]byte("after-recover"))
	waitFor(t, 2*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 2 && got[1] == "after-recover"
	}, "message after recover")

	// 状态变迁序列应为 connected → lost → connected。
	evs := rc.Events()
	if len(evs) < 3 || evs[0].Kind != "connected" || evs[len(evs)-1].Kind != "connected" {
		t.Fatalf("unexpected events: %+v", evs)
	}
	foundLost := false
	for _, e := range evs[1 : len(evs)-1] {
		if e.Kind == "lost" {
			foundLost = true
		}
	}
	if !foundLost {
		t.Fatalf("no lost event between connects: %+v", evs)
	}
}
