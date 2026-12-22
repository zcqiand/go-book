package main

// main.go — ch035 两级缓存实测臂入口（段二b 整体替换段二a 占位件）。
// 依赖环境：本机 PG 127.0.0.1:54321（postgres/postgres），隔离库 x029_ch035_verify
// （段一已建库灌种，本入口计数校验一致则只读消费）；Redis 语义用 miniredis 兼容实现
// （环境无 redis-server/memurai/docker，ch20 同口径）。
// 用法：go run . <raw 目录>（默认 ./raw；目录内须有 schema.sql）。
// 五面实测：exp1 命中率同口径 / exp1b 三层画像 / exp2 一致性窗口(L2 面三口径+L1 新量纲) /
// exp3 击穿 / exp4 穿透 / exp5 雪崩。五口径分记禁混；读数只进 raw+receipt。

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func main() {
	rawDir := "./raw"
	if len(os.Args) > 1 {
		rawDir = os.Args[1]
	}
	if _, err := os.Stat(rawDir + "/schema.sql"); err != nil {
		fmt.Fprintln(os.Stderr, "raw 目录不存在或缺 schema.sql:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	// 1) PG 隔离库：计数校验（一致则只读消费；不符才幂等重灌）
	store, err := setupDB(ctx, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "建库失败:", err)
		os.Exit(1)
	}
	defer store.Close()

	// 2) exp1 + exp1b 共用一台 miniredis（默认虚拟时钟；此两面不涉 TTL 到期观察）
	mr1, err := miniredis.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "miniredis 启动失败:", err)
		os.Exit(1)
	}
	rdb1 := redis.NewClient(&redis.Options{Addr: mr1.Addr()})
	s1, err := Exp1(ctx, rdb1, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp1 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s1)
	s1b, err := Exp1b(ctx, rdb1, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp1b 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s1b)
	rdb1.Close()
	mr1.Close()

	// 3) exp2：一致性窗口（L2 面三口径 + L1 新量纲），各自独立 miniredis 实例
	s2, err := Exp2(ctx, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp2 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s2)
	s2l1, err := Exp2L1(ctx, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp2(L1) 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s2l1)

	// 4) exp3 / exp4 / exp5
	s3, err := Exp3(ctx, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp3 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s3)
	s4, err := Exp4(ctx, store, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp4 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s4)
	s5, err := Exp5(ctx, rawDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exp5 失败:", err)
		os.Exit(1)
	}
	fmt.Println(s5)
	fmt.Println("ALL DONE")
}
