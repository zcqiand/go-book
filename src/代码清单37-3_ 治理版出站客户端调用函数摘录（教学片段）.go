// 摘自 lab/ch037/chaos-verify/internal/govclient/govclient.go L46-74 摘录；写作期引入，非冻结 tag v0.2.6-20261210 存量。
// Call 单次上游调用：熔断判定 → 2s 级超时包装 → 结果回灌熔断器。
func (c *Client) Call(ctx context.Context, path string, body []byte) (json.RawMessage, error) {
	if err := c.br.Allow(); err != nil {
		return nil, ErrUnavailable{Cause: err} // open 期：零上游消耗快速失败
	}
	cctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, c.base+path, bytesReader(body))
	if err != nil {
		return nil, ErrUnavailable{Cause: err}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err} // 网络/超时 → 失败计数+1
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err5xx(resp.StatusCode)}
	}
	var out json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err}
	}
	c.br.Record(true)
	return out, nil
}