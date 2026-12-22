// 教学片段——非仓内文件：Redis Stream 事件发布/消费（演进里程碑·写作期新增，
// saas 冻结 tag internal 全域检索 redis/Stream/EventBus/Publish 零命中，本清单
// 不属任何冻结 tag 文件）；客户端 go-redis/v9 v9.24.1，实测环境 miniredis
// v2.41.0 进程内兼容实现；payload=邀请成员领域事件 JSON（member.invited，
// 教学口径，只在验证工程）。
const StreamKey = "events:tenant:member"
const EventInvited = "member.invited"

// Publish 写路径完成后发布领域事件：一次 XADD，事件体 JSON，不感知消费者。
func Publish(ctx context.Context, rdb redis.Cmdable, ev MemberInvited) error {
	buf, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: StreamKey,
		Values: map[string]any{"type": EventInvited, "payload": string(buf)},
	}).Err()
}

// Consume 消费组循环：XREADGROUP 以 > 只取本组未投递条目，逐条处理逐条 XACK。
// Block 零值语义坑：0 = 显式 BLOCK 0 无限阻塞（首跑 300s 挂死实锤），
// 非阻塞轮询必须显式 Block: -1。
func Consume(ctx context.Context, rdb redis.Cmdable, group, consumer string) error {
	for {
		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    group,
			Consumer: consumer,
			Streams:  []string{StreamKey, ">"},
			Count:    10,
			Block:    -1,
		}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue
			}
			return err
		}
		for _, s := range res {
			for _, m := range s.Messages {
				if err := handle(ctx, m); err != nil {
					return err // 不 ack：条目留 pending，交 XAUTOCLAIM 接管
				}
				_ = rdb.XAck(ctx, StreamKey, group, m.ID).Err()
			}
		}
	}
}

// Recover 崩溃重投：接管方按 min-idle 认领他人长期未 ack 的 pending 条目。
// miniredis v2.41.0 支持 XAUTOCLAIM；go-redis v9.24.1 以 XAutoClaimArgs 收参。
func Recover(ctx context.Context, rdb redis.Cmdable, group, consumer string, minIdle time.Duration) (int, error) {
	msgs, _, err := rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   StreamKey,
		Group:    group,
		Consumer: consumer,
		MinIdle:  minIdle,
		Start:    "0-0",
		Count:    100,
	}).Result()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, m := range msgs {
		if err := handle(ctx, m); err != nil {
			return n, err
		}
		_ = rdb.XAck(ctx, StreamKey, group, m.ID).Err()
		n++
	}
	return n, nil
}