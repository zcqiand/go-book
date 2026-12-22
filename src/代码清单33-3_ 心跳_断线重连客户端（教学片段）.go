// 摘自 lab/ch033/verify 教学片段工程 wsx/reconnect.go L59-87 逐字引录（演进里程碑·写作期引入·非冻结 tag 存量）。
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