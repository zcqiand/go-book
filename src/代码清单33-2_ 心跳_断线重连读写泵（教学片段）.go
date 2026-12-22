// 摘自 lab/ch033/verify 教学片段工程 wsx/client.go L40-85 逐字引录（演进里程碑·写作期引入·非冻结 tag 存量）。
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