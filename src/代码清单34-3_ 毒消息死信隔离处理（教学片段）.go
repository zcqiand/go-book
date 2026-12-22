// 摘自 lab/ch034/verify 教学片段工程 taskq/taskq.go L134-179 逐字引录（写作期引入）。
// DLQEvent NATS max_deliver advisory 载荷（原始 JSON 由调用方逐字留存）。
type DLQEvent struct {
	Type       string `json:"type"`
	Stream     string `json:"stream"`
	Consumer   string `json:"consumer"`
	StreamSeq  uint64 `json:"stream_seq"`
	Deliveries int    `json:"deliveries"`
	Subject    string `json:"subject"`
}

// SubscribeMaxDeliverAdvisory 订阅 max-deliver advisory（尾段通配，不依赖流/消费者名大小写形态）。
func SubscribeMaxDeliverAdvisory(nc *nats.Conn, onEvent func(raw []byte, ev DLQEvent)) (*nats.Subscription, error) {
	return nc.Subscribe("$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>", func(m *nats.Msg) {
		var ev DLQEvent
		if err := json.Unmarshal(m.Data, &ev); err != nil {
			return
		}
		onEvent(m.Data, ev)
	})
}

// CopyToDLQ 按 advisory 把原消息复制进 REPORT_DLQ（自建死信隔离面）。
// 注意教学口径: 复制不是搬移——原消息仍留存源流（ack 是消费者层语义，不是删除）。
func CopyToDLQ(ctx context.Context, js jetstream.JetStream, ev DLQEvent, reason string) (*jetstream.RawStreamMsg, *jetstream.PubAck, error) {
	srcSt, err := js.Stream(ctx, ev.Stream)
	if err != nil {
		return nil, nil, err
	}
	orig, err := srcSt.GetMsg(ctx, ev.StreamSeq)
	if err != nil {
		return nil, nil, err
	}
	if _, err := EnsureDLQStream(ctx, js); err != nil {
		return nil, nil, err
	}
	hdr := nats.Header{}
	hdr.Set(HeaderDLQReason, reason)
	hdr.Set(HeaderDLQDeliveries, strconv.Itoa(ev.Deliveries))
	hdr.Set(HeaderDLQSource, ev.Stream)
	ack, err := js.PublishMsg(ctx, &nats.Msg{
		Subject: DLQSubjectPfx + orig.Subject,
		Data:    orig.Data,
		Header:  hdr,
	})
	return orig, ack, err
}