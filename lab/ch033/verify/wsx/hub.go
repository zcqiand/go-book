// Package wsx —— ch033 教学片段：WebSocket 连接注册表 + 广播（hub 模式）。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
// 依赖钉版：github.com/gorilla/websocket v1.5.3（go proxy 实拉，见 version-lock.json）。
// 本包为独立可编译教学工程，不进 lab-management-system-go /
// saas-identity-platform-go 两仓冻结依赖；正文引用时禁冒述为冻结 tag 功能。
package wsx

import (
	"log/slog"
	"sync"
	"time"
)

// Config 心跳与缓冲参数（可注入以便测试用短超时）。
type Config struct {
	// PongWait 读超时：客户端超过该时长未送来任何帧（含 pong）即被踢除。
	PongWait time.Duration
	// PingPeriod 服务端发 ping 周期，必须小于 PongWait。
	PingPeriod time.Duration
	// SendBuf 每个客户端的发送缓冲长度（慢客户端保护的上限）。
	SendBuf int
}

// DefaultConfig 生产教学默认值：pong 窗口 30s、ping 周期 20s（< 窗口）、缓冲 256。
func DefaultConfig() Config {
	return Config{PongWait: 30 * time.Second, PingPeriod: 20 * time.Second, SendBuf: 256}
}

// Hub 连接注册表 + 广播中心。单一 goroutine（Run）拥有 clients 与各 send 通道的关闭权。
type Hub struct {
	cfg        Config
	logger     *slog.Logger
	clients    map[*Client]struct{}
	mu         sync.Mutex // 仅护 clients 读写；send 关闭权独占于 Run
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	done       chan struct{}
	closeOnce  sync.Once
}

// broadcastBuf 广播入口缓冲：吸收微突发；满载时 Broadcast 非阻塞丢弃（无背压设计，
// 突发超限的丢帧行为是教学内容本身——ch033 实测首跑全速突发即触发丢帧）。
const broadcastBuf = 256

// NewHub 构造 hub；调用方须另起 goroutine 执行 Run。
func NewHub(cfg Config) *Hub {
	return &Hub{
		cfg:        cfg,
		logger:     slog.Default(),
		clients:    make(map[*Client]struct{}),
		broadcast:  make(chan []byte, broadcastBuf),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		done:       make(chan struct{}),
	}
}

// Run hub 主循环：注册 / 注销 / 扇出三路复用。
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			h.mu.Unlock()
		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send) // 唤醒 writePump 退出（send 由 Run 独占关闭）
			}
			h.mu.Unlock()
		case msg := <-h.broadcast:
			h.mu.Lock()
			for c := range h.clients {
				select {
				case c.send <- msg:
				default:
					// 慢客户端缓冲满：立即踢除，防单连接拖垮整轮扇出。
					delete(h.clients, c)
					close(c.send)
					c.conn.Close()
				}
			}
			h.mu.Unlock()
		case <-h.done:
			h.mu.Lock()
			for c := range h.clients {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()
			return
		}
	}
}

// Broadcast 非阻塞投递：缓冲满即丢弃并打点（教学片段不重试，正文如实交代取舍）。
func (h *Hub) Broadcast(msg []byte) {
	select {
	case h.broadcast <- msg:
	default:
		h.logger.Warn("hub broadcast queue full, message dropped")
	}
}

// Count 当前在线连接数（线程安全快照）。
func (h *Hub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// Close 停止 hub 并关闭全部客户端 send。
func (h *Hub) Close() {
	h.closeOnce.Do(func() { close(h.done) })
}
