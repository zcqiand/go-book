// 摘自 lab/ch034/verify 教学片段工程 taskq/taskq.go L66-132 逐字引录（写作期引入）。
// StartEmbedded 进程内嵌入 nats-server: JetStream 开、随机端口(-1)、文件存储目录 storeDir。
// 同一 storeDir 重启即恢复全部持久化流状态（面一 kill 重启实测的基础）。
func StartEmbedded(storeDir string) (*server.Server, *nats.Conn, error) {
	srv, err := server.NewServer(&server.Options{
		JetStream: true,
		StoreDir:  storeDir,
		Port:      -1,
		NoLog:     true,
	})
	if err != nil {
		return nil, nil, err
	}
	go srv.Start()
	if !srv.ReadyForConnections(10 * time.Second) {
		srv.Shutdown()
		return nil, nil, fmt.Errorf("embedded nats-server not ready in 10s")
	}
	nc, err := nats.Connect(srv.ClientURL())
	if err != nil {
		srv.Shutdown()
		return nil, nil, err
	}
	return srv, nc, nil
}

// EnsureTaskStream 取或建 REPORT_TASKS 流（FileStorage 文件持久化，subject task.>）。
func EnsureTaskStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	st, err := js.Stream(ctx, StreamName)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, jetstream.ErrStreamNotFound) {
		return nil, err
	}
	return js.CreateStream(ctx, jetstream.StreamConfig{
		Name:     StreamName,
		Storage:  jetstream.FileStorage,
		Subjects: []string{TaskSubjectPfx + ">"},
	})
}

// EnsureDLQStream 取或建 REPORT_DLQ 死信流（FileStorage，subject dlq.>）。
func EnsureDLQStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	st, err := js.Stream(ctx, DLQStreamName)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, jetstream.ErrStreamNotFound) {
		return nil, err
	}
	return js.CreateStream(ctx, jetstream.StreamConfig{
		Name:     DLQStreamName,
		Storage:  jetstream.FileStorage,
		Subjects: []string{DLQSubjectPfx + ">"},
	})
}

// EnsureConsumer 取或建 durable 显式 ack 消费者（AckExplicit 是重试/死信/幂等三面的语义基础）。
func EnsureConsumer(ctx context.Context, js jetstream.JetStream, durable, filter string, maxDeliver int, ackWait time.Duration) (jetstream.Consumer, error) {
	return js.CreateOrUpdateConsumer(ctx, StreamName, jetstream.ConsumerConfig{
		Durable:       durable,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       ackWait,
		MaxDeliver:    maxDeliver,
		FilterSubject: filter,
	})
}