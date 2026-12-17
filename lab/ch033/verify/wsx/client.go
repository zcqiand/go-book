// ch033 教学片段：服务端单连接读/写泵（心跳 ping/pong + 超时踢除）。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
package wsx

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// maxMsgSize 单帧上行上限（教学片段口径）。
const maxMsgSize = 4096

// writeWait 单次写帧超时。
const writeWait = 10 * time.Second

// Client 服务端视角的一条连接。
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// ServeWS HTTP 升级入口：升级成功即注册进 hub 并起双泵。
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 1024}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("upgrade failed", "err", err)
		return
	}
	c := &Client{hub: h, conn: conn, send: make(chan []byte, h.cfg.SendBuf)}
	h.register <- c
	go c.writePump()
	go c.readPump()
}

// readPump 上行泵：读上限+读超时（pong 到来即续窗），超时/断开即注销。
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMsgSize)
	c.conn.SetReadDeadline(time.Now().Add(c.hub.cfg.PongWait))
	// 收到 pong 即重置读死线——这就是心跳存活的判定点。
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(c.hub.cfg.PongWait))
	})
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			return // 超时或断开：defer 走注销+关连接
		}
		c.hub.broadcast <- msg // 上行消息广播给全量（聊天室模型）
	}
}

// writePump 下行泵：转发 hub 扇出帧 + 周期性 ping。
func (c *Client) writePump() {
	ticker := time.NewTicker(c.hub.cfg.PingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close() // 与 readPump 双方都会 Close，后到者为幂等错误
	}()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return // send 被 hub 关闭（注销/慢踢/停机）
			}
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
