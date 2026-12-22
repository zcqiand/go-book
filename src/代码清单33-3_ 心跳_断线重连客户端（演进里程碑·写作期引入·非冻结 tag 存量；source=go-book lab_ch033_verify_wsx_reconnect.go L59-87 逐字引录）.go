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