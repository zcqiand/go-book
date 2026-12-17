// ch033 教学片段：断线重连客户端（指数退避）。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
package wsx

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// ReconnectEvent 连接状态变迁记录（供测试/实测对账）。
type ReconnectEvent struct {
	At   time.Time
	Kind string // "connected" / "lost"
}

// ReconnectClient 断线重连客户端：掉线后按指数退避重拨，直到 Close 或成功重连。
type ReconnectClient struct {
	URL        string
	Backoff    time.Duration // 初始退避（默认 100ms）
	MaxBackoff time.Duration // 退避上限（默认 2s）
	// OnMessage 收到文本帧时在读 goroutine 内回调。
	OnMessage func(payload []byte)

	events   []ReconnectEvent
	eventsMu sync.Mutex
	connMu   sync.Mutex
	conn     *websocket.Conn
	connected atomic.Bool
	closed    atomic.Bool
}

// NewReconnectClient 构造；零值退避字段取默认。
func NewReconnectClient(url string) *ReconnectClient {
	return &ReconnectClient{URL: url, Backoff: 100 * time.Millisecond, MaxBackoff: 2 * time.Second}
}

// Events 返回至今全部状态变迁快照。
func (c *ReconnectClient) Events() []ReconnectEvent {
	c.eventsMu.Lock()
	defer c.eventsMu.Unlock()
	out := make([]ReconnectEvent, len(c.events))
	copy(out, c.events)
	return out
}

// Connected 当前是否处于已连接态。
func (c *ReconnectClient) Connected() bool { return c.connected.Load() }

func (c *ReconnectClient) record(kind string) {
	c.eventsMu.Lock()
	c.events = append(c.events, ReconnectEvent{At: time.Now(), Kind: kind})
	c.eventsMu.Unlock()
}

// Start 起重连循环 goroutine（非阻塞）。
func (c *ReconnectClient) Start() {
	go func() {
		backoff := c.Backoff
		for !c.closed.Load() {
			conn, _, err := websocket.DefaultDialer.Dial(c.URL, nil)
			if err != nil {
				if c.closed.Load() {
					return
				}
				time.Sleep(backoff)
				backoff *= 2
				if backoff > c.MaxBackoff {
					backoff = c.MaxBackoff
				}
				continue
			}
			backoff = c.Backoff // 连上即复位退避
			c.connMu.Lock()
			c.conn = conn
			c.connMu.Unlock()
			c.connected.Store(true)
			c.record("connected")
			c.readLoop(conn)
			c.connected.Store(false)
			c.record("lost")
		}
	}()
}

// readLoop 阻塞读直到对端断开；返回后由 Start 循环决定重连。
func (c *ReconnectClient) readLoop(conn *websocket.Conn) {
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if c.closed.Load() {
			return
		}
		if c.OnMessage != nil {
			c.OnMessage(msg)
		}
	}
}

// Close 主动停止：置位后关当前连接令读循环退出，循环见 closed 即止。
func (c *ReconnectClient) Close() {
	c.closed.Store(true)
	c.connMu.Lock()
	if c.conn != nil {
		c.conn.Close()
	}
	c.connMu.Unlock()
}
